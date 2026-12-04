package netx

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestStreamingPreferencesReuseConnections(t *testing.T) {
	policy := Policy{ProxyMode: "direct", Enable302Cache: true}
	m := NewManager(policy)
	defer m.CloseIdle()
	client, media, external := m.APIClient(), m.MediaClient(), m.ExternalClient()
	policy.Enable302Cache = false
	policy.TurboEnabled, policy.TurboConcurrency = true, 2
	m.Apply(policy)
	if client != m.APIClient() || media != m.MediaClient() || external != m.ExternalClient() {
		t.Fatal("changing prefetch or redirect caching replaced the connection pools")
	}
	if m.Redirects().Enabled() || !m.Prefetcher().Enabled() || m.Prefetcher().Concurrency() != 2 {
		t.Fatal("streaming preferences were not applied")
	}
	policy.IgnoreTLS = true
	m.Apply(policy)
	if client == m.APIClient() || external == m.ExternalClient() {
		t.Fatal("TLS policy change retained old clients")
	}
}

type waitingContext struct {
	context.Context
	once    sync.Once
	waiting chan struct{}
}

func (ctx *waitingContext) Done() <-chan struct{} {
	ctx.once.Do(func() { close(ctx.waiting) })
	return ctx.Context.Done()
}

func TestSeekWhileProbeIsPending(t *testing.T) {
	started := make(chan struct{})
	var hits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if hits.Add(1) == 1 {
			close(started)
			<-r.Context().Done()
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	cache := NewRedirectCache(true)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	old, seek := context.WithCancel(ctx)
	defer seek()
	first := make(chan error, 1)
	go func() {
		_, err := cache.Resolve(old, server.Client(), server.URL, nil)
		first <- err
	}()
	select {
	case <-started:
	case <-ctx.Done():
		t.Fatal("initial probe did not start")
	}
	newReader := &waitingContext{Context: ctx, waiting: make(chan struct{})}
	second := make(chan error, 1)
	go func() {
		_, err := cache.Resolve(newReader, server.Client(), server.URL, nil)
		second <- err
	}()
	select {
	case <-newReader.waiting:
	case <-ctx.Done():
		t.Fatal("second reader did not join the pending probe")
	}
	seek()
	if err := <-first; !errors.Is(err, context.Canceled) {
		t.Fatalf("old reader: %v", err)
	}
	if err := <-second; err != nil || hits.Load() != 2 {
		t.Fatalf("replacement reader: %v (upstream requests: %d)", err, hits.Load())
	}
}

func TestClearDetachesPendingRedirect(t *testing.T) {
	firstStarted, release := make(chan struct{}), make(chan struct{})
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if hits.Add(1) == 1 {
			close(firstStarted)
			select {
			case <-release:
			case <-r.Context().Done():
			}
			w.Header().Set("Content-Type", "video/old")
			return
		}
		w.Header().Set("Content-Type", "video/new")
	}))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	cache := NewRedirectCache(true)
	done := make(chan struct{})
	go func() {
		defer close(done)
		_, _ = cache.Resolve(ctx, srv.Client(), srv.URL, nil)
	}()
	select {
	case <-firstStarted:
	case <-ctx.Done():
		t.Fatal("initial probe did not start")
	}
	cache.Clear()
	res, err := cache.Resolve(ctx, srv.Client(), srv.URL, nil)
	close(release)
	<-done
	if err != nil || res.ContentType != "video/new" {
		t.Fatalf("after cache reset: %+v %v", res, err)
	}
	res, err = cache.Resolve(ctx, srv.Client(), srv.URL, nil)
	if err != nil || res.ContentType != "video/new" || hits.Load() != 2 {
		t.Fatalf("late completion replaced the new cache entry: %+v %v (hits %d)", res, err, hits.Load())
	}
}

func TestRangePrefetcherRefreshDoesNotEvictLiveEntries(t *testing.T) {
	p := NewRangePrefetcher(true, 2)
	p.maxEntries = 2
	k1 := chunkKey{url: "https://cdn.example/1", start: 0, end: 1, total: 10}
	k2 := chunkKey{url: "https://cdn.example/2", start: 0, end: 1, total: 10}
	p.mu.Lock()
	p.insertCacheLocked(k1, []byte("a"))
	p.insertCacheLocked(k2, []byte("b"))
	p.insertCacheLocked(k1, []byte("a2"))
	got1, ok1 := p.cache[k1]
	got2, ok2 := p.cache[k2]
	count := len(p.cache)
	p.mu.Unlock()
	if count != 2 || !ok1 || !ok2 || string(got1.data) != "a2" || string(got2.data) != "b" {
		t.Fatalf("unexpected cache state after refresh: count=%d ok1=%v (%q) ok2=%v (%q)", count, ok1, got1.data, ok2, got2.data)
	}
}
