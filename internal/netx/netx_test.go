package netx

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestRedirectCacheStripsCrossOriginCredentialsAndRespectsMaxAge(t *testing.T) {
	var cdnHits atomic.Int32
	var cdnGotAuth atomic.Bool
	var cdnBadUA atomic.Bool

	cdn := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cdnHits.Add(1)
		if r.Header.Get("X-Emby-Token") != "" ||
			r.Header.Get("X-Emby-Authorization") != "" ||
			r.Header.Get("Authorization") != "" ||
			r.Header.Get("Referer") != "" ||
			r.Header.Get("Cookie") != "" {
			cdnGotAuth.Store(true)
		}
		if ua := r.Header.Get("User-Agent"); ua != DefaultUserAgent || strings.Contains(ua, "Go-http-client") {
			cdnBadUA.Store(true)
		}
		w.Header().Set("Cache-Control", "max-age=120")
		w.Header().Set("Accept-Ranges", "bytes")
		w.Header().Set("Content-Range", "bytes 0-0/4096")
		w.WriteHeader(http.StatusPartialContent)
		_, _ = w.Write([]byte("X"))
	}))
	defer cdn.Close()

	var originHits atomic.Int32
	var originGotToken atomic.Bool
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		originHits.Add(1)
		if r.Header.Get("X-Emby-Token") == "secret-token" {
			originGotToken.Store(true)
		}
		w.Header().Set("Location", cdn.URL+"/video.mkv?sign=abc")
		w.WriteHeader(http.StatusFound)
	}))
	defer origin.Close()

	mgr := NewManager(Policy{Enable302Cache: true})
	now := time.Now()
	mgr.Redirects().now = func() time.Time { return now }

	hdr := http.Header{
		"X-Emby-Token":         {"secret-token"},
		"X-Emby-Authorization": {"MediaBrowser Client=Emby"},
		"Authorization":        {"Bearer abc"},
		"Cookie":               {"sid=xyz"},
		"Referer":              {origin.URL + "/"},
	}

	res, err := mgr.Redirects().Resolve(context.Background(), mgr.MediaClient(), origin.URL+"/stream", hdr)
	if err != nil {
		t.Fatalf("resolve failed: %v", err)
	}
	if !res.CrossOrigin {
		t.Fatal("expected CrossOrigin=true")
	}
	if res.ContentLength != 4096 || !res.AcceptRanges {
		t.Fatalf("unexpected target metadata: %+v", res)
	}
	if !originGotToken.Load() {
		t.Fatal("expected initial same-origin request to receive token")
	}
	if cdnGotAuth.Load() {
		t.Fatal("cross-origin CDN received sensitive headers")
	}
	if cdnBadUA.Load() {
		t.Fatal("cross-origin CDN did not receive clean DefaultUserAgent")
	}

	// Within max-age - 30s (90s): second resolve hits cache with zero extra requests.
	now = now.Add(60 * time.Second)
	_, err = mgr.Redirects().Resolve(context.Background(), mgr.MediaClient(), origin.URL+"/stream", hdr)
	if err != nil {
		t.Fatalf("cached resolve failed: %v", err)
	}
	if originHits.Load() != 1 || cdnHits.Load() != 1 {
		t.Fatalf("expected cache hit; origin=%d cdn=%d", originHits.Load(), cdnHits.Load())
	}

	// Past TTL (91s > 120s-30s): re-resolves upstream.
	now = now.Add(40 * time.Second)
	_, err = mgr.Redirects().Resolve(context.Background(), mgr.MediaClient(), origin.URL+"/stream", hdr)
	if err != nil {
		t.Fatalf("expired resolve failed: %v", err)
	}
	if originHits.Load() != 2 {
		t.Fatalf("expected cache miss after TTL expiry, got originHits=%d", originHits.Load())
	}

	// Invalidate clears entry immediately.
	mgr.Redirects().Invalidate(origin.URL + "/stream")
	_, err = mgr.Redirects().Resolve(context.Background(), mgr.MediaClient(), origin.URL+"/stream", hdr)
	if err != nil {
		t.Fatalf("post-invalidate resolve failed: %v", err)
	}
	if originHits.Load() != 3 {
		t.Fatalf("expected 3rd upstream hit after invalidate, got %d", originHits.Load())
	}
}

func TestAPIClientRejectsCrossOriginRedirect(t *testing.T) {
	thirdParty := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatalf("API client followed redirect to cross-origin server")
	}))
	defer thirdParty.Close()

	embySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, thirdParty.URL+"/steal", http.StatusFound)
	}))
	defer embySrv.Close()

	mgr := NewManager(Policy{})
	req, _ := http.NewRequest(http.MethodGet, embySrv.URL+"/Users/Me", nil)
	req.Header.Set("X-Emby-Token", "top-secret")
	resp, err := mgr.APIClient().Do(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusFound {
		t.Fatalf("expected 302 unfollowed, got %d", resp.StatusCode)
	}
}

func TestRangePrefetcherServesChunksAndLookahead(t *testing.T) {
	payload := bytes.Repeat([]byte("0123456789ABCDEF"), 4096) // 64 KiB
	var requests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		var start, end int64
		if _, err := fmt.Sscanf(r.Header.Get("Range"), "bytes=%d-%d", &start, &end); err != nil {
			http.Error(w, "bad range", http.StatusBadRequest)
			return
		}
		if end >= int64(len(payload)) {
			end = int64(len(payload)) - 1
		}
		w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, len(payload)))
		w.WriteHeader(http.StatusPartialContent)
		_, _ = w.Write(payload[start : end+1])
	}))
	defer srv.Close()

	pf := NewRangePrefetcher(true, 3)
	pf.chunkSize = 16384 // 16 KiB -> 4 chunks

	var buf bytes.Buffer
	err := pf.StreamRange(context.Background(), srv.Client(), srv.URL+"/file", nil, 0, 32767, int64(len(payload)), &buf)
	if err != nil {
		t.Fatalf("StreamRange failed: %v", err)
	}
	if !bytes.Equal(buf.Bytes(), payload[:32768]) || requests.Load() != 2 {
		t.Fatalf("range mismatch or unexpected lookahead (%d requests)", requests.Load())
	}

	before := requests.Load()
	buf.Reset()
	err = pf.StreamRange(context.Background(), srv.Client(), srv.URL+"/file", nil, 16384, 32767, int64(len(payload)), &buf)
	if err != nil {
		t.Fatalf("second chunk StreamRange failed: %v", err)
	}
	if !bytes.Equal(buf.Bytes(), payload[16384:32768]) {
		t.Fatal("second chunk mismatch")
	}
	if requests.Load() != before {
		t.Fatalf("cached chunk was downloaded again (delta=%d)", requests.Load()-before)
	}
}

type testRangeWriter func([]byte) (int, error)

func (write testRangeWriter) Write(b []byte) (int, error) { return write(b) }

func TestLookaheadHonorsRequestedBytesAndAbortedWriter(t *testing.T) {
	lookahead, canceled := make(chan struct{}), make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Header.Get("Range") {
		case "bytes=1-2":
			w.Header().Set("Content-Range", "bytes 1-2/24")
			w.WriteHeader(206)
			_, _ = io.WriteString(w, "bc")
		case "bytes=2-7":
			w.Header().Set("Content-Range", "bytes 2-7/24")
			w.WriteHeader(206)
			_, _ = io.WriteString(w, "cdefgh")
		case "bytes=8-9":
			close(lookahead)
			select {
			case <-r.Context().Done():
				close(canceled)
			case <-time.After(3 * time.Second):
			}
		default:
			t.Errorf("read outside client range: %s", r.Header.Get("Range"))
			w.WriteHeader(416)
		}
	}))
	defer server.Close()
	pf := NewRangePrefetcher(true, 2)
	pf.chunkSize = 8
	var data bytes.Buffer
	if err := pf.StreamRange(t.Context(), server.Client(), server.URL, nil, 1, 2, 24, &data); err != nil || data.String() != "bc" {
		t.Fatalf("short range %q %v", data.String(), err)
	}
	// The next partial chunk must start while the current bytes are consumed
	// and must be canceled immediately when the downstream connection closes.
	writer := testRangeWriter(func(b []byte) (int, error) {
		select {
		case <-lookahead:
		case <-time.After(time.Second):
			t.Error("lookahead did not start during write")
		}
		return 0, io.ErrClosedPipe
	})
	if err := pf.StreamRange(t.Context(), server.Client(), server.URL, nil, 2, 9, 24, writer); err != io.ErrClosedPipe {
		t.Fatal(err)
	}
	select {
	case <-canceled:
	case <-time.After(time.Second):
		t.Fatal("prefetch continued after a seek/disconnect")
	}
}
