package netx

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	defaultRedirectTTL = 5 * time.Minute

	maxRedirectTTL  = 30 * time.Minute
	redirectMargin  = 30 * time.Second
	maxRedirectHops = 8
)

// ResolvedTarget holds a cached upstream playback URL after 302 chain traversal.
type ResolvedTarget struct {
	FinalURL      string
	CrossOrigin   bool
	StatusCode    int
	RetryAfter    string
	ContentType   string
	ContentLength int64
	AcceptRanges  bool
	ExpiresAt     time.Time
}

type redirectKey struct {
	url   string
	scope [32]byte
}

type resolveCall struct {
	done        chan struct{}
	res         ResolvedTarget
	err         error
	interrupted bool
}

// RedirectCache resolves and caches HTTP 301/302/307/308 playback URLs with strict
// cross-origin credential stripping and single-flight request deduplication.
type RedirectCache struct {
	mu         sync.Mutex
	enabled    bool
	entries    map[redirectKey]ResolvedTarget
	inflight   map[redirectKey]*resolveCall
	now        func() time.Time
	generation uint64
}

// NewRedirectCache creates a RedirectCache.
func NewRedirectCache(enabled bool) *RedirectCache {
	return &RedirectCache{
		enabled:  enabled,
		entries:  make(map[redirectKey]ResolvedTarget),
		inflight: make(map[redirectKey]*resolveCall),
		now:      time.Now,
	}
}

// Enabled reports whether 302 target caching is currently active.
func (c *RedirectCache) Enabled() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.enabled
}

// SetEnabled enables or disables 302 target caching. Disabling clears existing entries.
func (c *RedirectCache) SetEnabled(enabled bool) {
	c.mu.Lock()
	c.enabled = enabled
	if !enabled {
		clear(c.entries)
		clear(c.inflight)
		c.generation++
	}
	c.mu.Unlock()
}

// Invalidate drops a cached resolution (for instance after an upstream 401/403/410 expiry).
func (c *RedirectCache) Invalidate(rawURL string) {
	c.mu.Lock()
	for key := range c.entries {
		if key.url == rawURL {
			delete(c.entries, key)
		}
	}
	for key := range c.inflight {
		if key.url == rawURL {
			delete(c.inflight, key)
		}
	}
	c.generation++
	c.mu.Unlock()
}

// Clear removes all cached redirect entries.
func (c *RedirectCache) Clear() {
	c.mu.Lock()
	clear(c.entries)
	clear(c.inflight)
	c.generation++
	c.mu.Unlock()
}

// Resolve walks redirect hops starting at rawURL without draining the media payload,
// stripping Emby auth/cookies/Referer whenever hopping across origins.
func (c *RedirectCache) Resolve(
	ctx context.Context,
	client *http.Client,
	rawURL string,
	headers http.Header,
) (ResolvedTarget, error) {
	if rawURL == "" {
		return ResolvedTarget{}, errors.New("empty url")
	}

	key := redirectKey{url: rawURL, scope: headerScope(headers)}
	var call *resolveCall
	var generation uint64
	for {
		if err := ctx.Err(); err != nil {
			return ResolvedTarget{}, err
		}
		c.mu.Lock()
		if c.enabled {
			if cached, ok := c.entries[key]; ok && c.now().Before(cached.ExpiresAt) {
				c.mu.Unlock()
				return cached, nil
			}
			delete(c.entries, key)
		}
		call = c.inflight[key]
		if call == nil {
			call = &resolveCall{done: make(chan struct{})}
			c.inflight[key] = call
			generation = c.generation
			c.mu.Unlock()
			break
		}
		c.mu.Unlock()
		select {
		case <-call.done:
			// A seek can cancel the old reader while its replacement is waiting.
			if call.interrupted {
				continue
			}
			return call.res, call.err
		case <-ctx.Done():
			return ResolvedTarget{}, ctx.Err()
		}
	}

	res, cacheable, err := c.walkHops(ctx, client, rawURL, headers)

	c.mu.Lock()
	if c.inflight[key] == call {
		delete(c.inflight, key)
	}
	if err == nil && c.enabled && cacheable && generation == c.generation {
		if len(c.entries) > 512 {
			now := c.now()
			for k, v := range c.entries {
				if !now.Before(v.ExpiresAt) {
					delete(c.entries, k)
				}
			}
			if len(c.entries) > 512 {
				clear(c.entries)
			}
		}
		c.entries[key] = res
	}
	call.res = res
	call.err = err
	call.interrupted = err != nil && ctx.Err() != nil
	close(call.done)
	c.mu.Unlock()

	return res, err
}

func (c *RedirectCache) walkHops(
	ctx context.Context,
	client *http.Client,
	rawURL string,
	headers http.Header,
) (ResolvedTarget, bool, error) {
	initialURL, err := url.Parse(rawURL)
	if err != nil {
		return ResolvedTarget{}, false, fmt.Errorf("invalid media url: %w", err)
	}

	noFollow := &http.Client{
		Transport:     client.Transport,
		Timeout:       15 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}

	if initialURL.User != nil || initialURL.Hostname() == "" || (initialURL.Scheme != "http" && initialURL.Scheme != "https") {
		return ResolvedTarget{}, false, errors.New("invalid media URL")
	}
	curURL := initialURL
	crossedOrigin := false
	probeCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	minTTL := time.Duration(0)
	noStore := false

	for hop := 0; hop <= maxRedirectHops; hop++ {
		req, err := http.NewRequestWithContext(probeCtx, http.MethodGet, curURL.String(), nil)
		if err != nil {
			return ResolvedTarget{}, false, err
		}
		req.Header = CloneSameOriginHeaders(headers, initialURL, curURL)
		if crossedOrigin {
			StripSensitiveHeaders(req.Header)
		}
		req.Header.Set("Range", "bytes=0-0")
		req.Header.Set("Accept-Encoding", "identity")

		resp, err := noFollow.Do(req)
		if err != nil {
			return ResolvedTarget{}, false, err
		}

		ccTTL, skipStore := parseCacheControlTTL(resp.Header.Get("Cache-Control"))
		if skipStore {
			noStore = true
		}
		if ccTTL > 0 && (minTTL == 0 || ccTTL < minTTL) {
			minTTL = ccTTL
		}

		loc := resp.Header.Get("Location")
		status := resp.StatusCode
		contentRange := resp.Header.Get("Content-Range")
		contentLen := resp.ContentLength
		_, _ = io.CopyN(io.Discard, resp.Body, 512)
		resp.Body.Close()

		if isRedirectStatus(status) && loc != "" {
			if hop == maxRedirectHops {
				break
			}
			nextRef, parseErr := url.Parse(loc)
			if parseErr != nil {
				return ResolvedTarget{}, false, parseErr
			}
			nextURL := curURL.ResolveReference(nextRef)
			if nextURL.User != nil || nextURL.Hostname() == "" || nextURL.Scheme != "http" && nextURL.Scheme != "https" {
				return ResolvedTarget{}, false, fmt.Errorf("unsupported redirect scheme: %s", nextURL.Scheme)
			}
			crossedOrigin = crossedOrigin || !SameOrigin(initialURL, nextURL)
			curURL = nextURL
			continue
		}

		totalLen := parseTotalLength(contentRange, status, contentLen)
		acceptRanges := totalLen > 0 && status == http.StatusPartialContent && contentRange == fmt.Sprintf("bytes 0-0/%d", totalLen)
		if minTTL <= 0 {
			minTTL = defaultRedirectTTL
		}

		res := ResolvedTarget{
			FinalURL:      curURL.String(),
			CrossOrigin:   crossedOrigin,
			StatusCode:    status,
			RetryAfter:    resp.Header.Get("Retry-After"),
			ContentType:   resp.Header.Get("Content-Type"),
			ContentLength: totalLen,
			AcceptRanges:  acceptRanges,
			ExpiresAt:     c.now().Add(minTTL),
		}
		cacheable := status >= 200 && status < 300 && !noStore
		return res, cacheable, nil
	}

	return ResolvedTarget{}, false, errors.New("too many media redirects")
}

func isRedirectStatus(code int) bool {
	switch code {
	case http.StatusMovedPermanently,
		http.StatusFound,
		http.StatusSeeOther,
		http.StatusTemporaryRedirect,
		http.StatusPermanentRedirect:
		return true
	default:
		return false
	}
}

func parseCacheControlTTL(header string) (ttl time.Duration, noStore bool) {
	for _, part := range strings.Split(header, ",") {
		part = strings.ToLower(strings.TrimSpace(part))
		switch part {
		case "no-store", "no-cache":
			return 0, true
		}
		value, ok := strings.CutPrefix(part, "max-age=")
		if !ok {
			continue
		}
		seconds, err := strconv.ParseInt(strings.Trim(value, `"`), 10, 64)
		if err != nil || seconds < 0 {
			continue
		}
		if seconds == 0 {
			return 0, true
		}
		window := time.Duration(min(seconds, int64((maxRedirectTTL+redirectMargin)/time.Second))) * time.Second
		ttl = min(maxRedirectTTL, max(window/2, window-redirectMargin))
	}
	return ttl, false
}

func parseTotalLength(contentRange string, status int, contentLen int64) int64 {
	if contentRange != "" {
		if idx := strings.LastIndexByte(contentRange, '/'); idx >= 0 {
			tail := strings.TrimSpace(contentRange[idx+1:])
			if tail != "*" {
				if n, err := strconv.ParseInt(tail, 10, 64); err == nil && n > 0 {
					return n
				}
			}
		}
	}
	if status == http.StatusOK && contentLen > 0 {
		return contentLen
	}
	return -1
}
