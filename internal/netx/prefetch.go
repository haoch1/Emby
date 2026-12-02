package netx

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

const (
	defaultChunkSize = int64(2 << 20) // 2 MiB aligned chunks
	maxCachedChunks  = 24             // ~48 MiB bounded memory footprint
)

// ErrRangeNotSupported indicates upstream answered 200 OK instead of 206 Partial Content.
var ErrRangeNotSupported = errors.New("upstream does not support byte ranges")

type chunkKey struct {
	url   string
	scope [32]byte
	index int64
	total int64
}

type chunkCall struct {
	done chan struct{}
	data []byte
	err  error
}

type chunkEntry struct {
	expires time.Time
	data    []byte
	seq     uint64
}

// RangePrefetcher implements Donby Turbo bounded concurrent multi-range HTTP prefetching.
type RangePrefetcher struct {
	mu          sync.Mutex
	enabled     bool
	concurrency int
	chunkSize   int64
	maxEntries  int
	seq         uint64
	cache       map[chunkKey]chunkEntry
	inflight    map[chunkKey]*chunkCall
	generation  uint64
	lookahead   int
}

// NewRangePrefetcher constructs a prefetcher with bounded LRU chunk storage.
func NewRangePrefetcher(enabled bool, concurrency int) *RangePrefetcher {
	p := &RangePrefetcher{
		chunkSize:  defaultChunkSize,
		maxEntries: maxCachedChunks,
		cache:      make(map[chunkKey]chunkEntry),
		inflight:   make(map[chunkKey]*chunkCall),
	}
	p.Configure(enabled, concurrency)
	return p
}

// Configure updates Turbo enablement and worker concurrency safely at runtime.
func (p *RangePrefetcher) Configure(enabled bool, concurrency int) {
	if concurrency < 1 {
		concurrency = 1
	}
	if concurrency > 8 {
		concurrency = 8
	}
	p.mu.Lock()
	p.enabled = enabled
	p.concurrency = concurrency
	if !enabled {
		clear(p.cache)
		p.generation++
	}
	p.mu.Unlock()
}

// Enabled reports whether Turbo range prefetching is currently active.
func (p *RangePrefetcher) Enabled() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.enabled
}

// Concurrency returns the active worker count.
func (p *RangePrefetcher) Concurrency() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.concurrency
}

// Clear drops all buffered chunks from memory.
func (p *RangePrefetcher) Clear() {
	p.mu.Lock()
	clear(p.cache)
	p.generation++
	p.mu.Unlock()
}

// StreamRange serves [start, end] inclusive bytes from cache + concurrent upstream prefetch
// when enabled and totalLen > 0, or streams directly as fallback when ranges are unsupported.
func (p *RangePrefetcher) StreamRange(
	ctx context.Context,
	client *http.Client,
	targetURL string,
	headers http.Header,
	start, end, totalLen int64,
	w io.Writer,
) error {
	return p.StreamSessionRange(ctx, client, "", targetURL, headers, start, end, totalLen, w)
}

// StreamSessionRange scopes buffered bytes to a playback session as well as the upstream headers.
func (p *RangePrefetcher) StreamSessionRange(
	ctx context.Context, client *http.Client, namespace, targetURL string, headers http.Header,
	start, end, totalLen int64, w io.Writer,
) error {
	if start < 0 || end < start || end >= totalLen || totalLen <= 0 || !p.Enabled() {
		return ErrRangeNotSupported
	}

	firstChunk := start / p.chunkSize
	lastChunk := end / p.chunkSize
	scope := headerScope(headers)
	if namespace != "" {
		scope = sha256.Sum256(append(scope[:], namespace...))
	}

	for idx := firstChunk; idx <= lastChunk; idx++ {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		chunkStart := idx * p.chunkSize
		chunkData, err := p.fetchChunk(ctx, client, targetURL, headers, scope, idx, totalLen)
		if err != nil {
			return err
		}
		p.scheduleLookahead(ctx, client, targetURL, headers, scope, idx+1, totalLen)

		sliceFrom := int64(0)
		if start > chunkStart {
			sliceFrom = start - chunkStart
		}
		sliceTo := int64(len(chunkData))
		if chunkEnd := chunkStart + sliceTo - 1; chunkEnd > end {
			sliceTo = end - chunkStart + 1
		}
		if sliceFrom < sliceTo {
			n, werr := w.Write(chunkData[sliceFrom:sliceTo])
			if werr != nil {
				return werr
			}
			if int64(n) != sliceTo-sliceFrom {
				return io.ErrShortWrite
			}
		}
	}
	return nil
}

func (p *RangePrefetcher) scheduleLookahead(ctx context.Context, client *http.Client, targetURL string, headers http.Header, scope [32]byte, startChunk, totalLen int64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.enabled {
		return
	}
	last := min((totalLen-1)/p.chunkSize, startChunk+int64(p.concurrency)-2)
	for idx := startChunk; idx <= last && p.lookahead < p.concurrency-1; idx++ {
		key := chunkKey{url: targetURL, scope: scope, index: idx, total: totalLen}
		if hit, ok := p.cache[key]; ok && time.Now().Before(hit.expires) {
			continue
		}
		if p.inflight[key] != nil {
			continue
		}
		p.lookahead++
		go func(chunk int64) {
			_, _ = p.fetchChunk(context.WithoutCancel(ctx), client, targetURL, headers, scope, chunk, totalLen)
			p.mu.Lock()
			p.lookahead--
			p.mu.Unlock()
		}(idx)
	}
}

// Stats returns the number of resident bytes and chunks.
func (p *RangePrefetcher) Stats() (int64, int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	var bytes int64
	now := time.Now()
	for key, entry := range p.cache {
		if now.Before(entry.expires) {
			bytes += int64(len(entry.data))
		} else {
			delete(p.cache, key)
		}
	}
	return bytes, len(p.cache)
}

func (p *RangePrefetcher) fetchChunk(
	ctx context.Context,
	client *http.Client,
	targetURL string,
	headers http.Header,
	scope [32]byte,
	index, totalLen int64,
) ([]byte, error) {
	key := chunkKey{url: targetURL, scope: scope, index: index, total: totalLen}

	p.mu.Lock()
	if hit, ok := p.cache[key]; ok && time.Now().Before(hit.expires) {
		p.seq++
		hit.seq = p.seq
		p.cache[key] = hit
		p.mu.Unlock()
		return hit.data, nil
	}
	if call, ok := p.inflight[key]; ok {
		p.mu.Unlock()
		select {
		case <-call.done:
			if errors.Is(call.err, context.Canceled) && ctx.Err() == nil {
				return p.fetchChunk(ctx, client, targetURL, headers, scope, index, totalLen)
			}
			return call.data, call.err
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	call := &chunkCall{done: make(chan struct{})}
	p.inflight[key] = call
	generation := p.generation
	p.mu.Unlock()

	start := index * p.chunkSize
	end := start + min(p.chunkSize, totalLen-start) - 1
	fetchCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	data, err := doRangeRequest(fetchCtx, client, targetURL, headers, start, end, totalLen)

	p.mu.Lock()
	delete(p.inflight, key)
	if err == nil && p.enabled && generation == p.generation {
		p.insertCacheLocked(key, data)
	}
	call.data = data
	call.err = err
	close(call.done)
	p.mu.Unlock()

	return data, err
}

func (p *RangePrefetcher) insertCacheLocked(key chunkKey, data []byte) {
	if len(p.cache) >= p.maxEntries {
		var oldestKey chunkKey
		oldestSeq := ^uint64(0)
		for k, entry := range p.cache {
			if entry.seq < oldestSeq {
				oldestSeq = entry.seq
				oldestKey = k
			}
		}
		delete(p.cache, oldestKey)
	}
	p.seq++
	p.cache[key] = chunkEntry{expires: time.Now().Add(time.Minute), data: data, seq: p.seq}
}

func doRangeRequest(
	ctx context.Context,
	client *http.Client,
	targetURL string,
	headers http.Header,
	start, end, total int64,
) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return nil, err
	}
	if headers != nil {
		req.Header = headers.Clone()
	}
	req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", start, end))
	req.Header.Set("Accept-Encoding", "identity")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		return nil, ErrRangeNotSupported
	}
	if resp.StatusCode != http.StatusPartialContent {
		return nil, fmt.Errorf("upstream status %d", resp.StatusCode)
	}
	expected := end - start + 1
	if resp.Header.Get("Content-Range") != fmt.Sprintf("bytes %d-%d/%d", start, end, total) ||
		(resp.ContentLength >= 0 && resp.ContentLength != expected) ||
		(resp.Header.Get("Content-Encoding") != "" && resp.Header.Get("Content-Encoding") != "identity") {
		return nil, errors.New("upstream returned an invalid prefetch range")
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, expected+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) != expected {
		return nil, errors.New("upstream returned an invalid prefetch length")
	}
	return data, nil
}
