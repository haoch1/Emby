package service

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"emby/internal/store"
)

func TestArtworkRejectsMislabeledPagesAndRepairsPreviousCache(t *testing.T) {
	var hits atomic.Int32
	image := "\x89PNG\r\n\x1a\nfixture"
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		if r.URL.Query().Get("maxWidth") != "480" {
			t.Errorf("lost size cap: %s", r.URL)
		}
		if hits.Add(1) == 1 {
			io.WriteString(w, "<html><title>Service unavailable</title></html>")
			return
		}
		io.WriteString(w, image)
	}))
	defer upstream.Close()
	app := newTestApp(t, Options{})
	prefix := ""
	_, err := app.store.UpsertServer(store.ServerProfile{ID: "s", Address: upstream.URL, UserID: "u", APIPrefix: &prefix}, "token", true)
	if err != nil {
		t.Fatal(err)
	}
	key := strings.Join([]string{"s", upstream.URL, "u", "item", "primary", "version", "480"}, "\x00")
	if err := app.cache.Put(key, "image/png", []byte("<!DOCTYPE html><html>old response</html>")); err != nil {
		t.Fatal(err)
	}
	handler := ArtworkMiddleware(app, http.NotFoundHandler())
	for i, status := range []int{502, 200, 200} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/artwork/s/item/primary?maxWidth=480&tag=version", nil))
		if rec.Code != status || (status == 200 && rec.Body.String() != image) ||
			(status == 502 && rec.Header().Get("Cache-Control") != "no-store") {
			t.Fatalf("attempt %d: HTTP %d, cache %s, body %q", i, rec.Code, rec.Header().Get("Cache-Control"), rec.Body.String())
		}
	}
	if hits.Load() != 2 {
		t.Fatalf("requested upstream image %d times", hits.Load())
	}
}

func TestArtworkCachePolicyDistinguishesMissingAndTemporaryFailures(t *testing.T) {
	for _, status := range []int{http.StatusNotFound, http.StatusForbidden, http.StatusTooManyRequests, http.StatusServiceUnavailable} {
		up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(status) }))
		t.Cleanup(up.Close)
		app := newTestApp(t, Options{})
		prefix := ""
		if _, err := app.store.UpsertServer(store.ServerProfile{ID: "s", Address: up.URL, UserID: "u", APIPrefix: &prefix}, "token", true); err != nil {
			t.Fatal(err)
		}
		rec := httptest.NewRecorder()
		ArtworkMiddleware(app, http.NotFoundHandler()).ServeHTTP(rec, httptest.NewRequest("GET", "/artwork/s/item/primary?tag=v", nil))
		expected := "no-store"
		if status == http.StatusNotFound {
			expected = "private, max-age=30"
		}
		if rec.Code != status || rec.Header().Get("Cache-Control") != expected {
			t.Fatalf("upstream %d: local %d, cache %s", status, rec.Code, rec.Header().Get("Cache-Control"))
		}
	}
}
