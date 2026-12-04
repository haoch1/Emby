package service

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"emby/internal/store"
)

func TestGalleryArtworkMiddlewareUsesIndexedCache(t *testing.T) {
	var covers, shots atomic.Int32
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Emby-Token") != "secret" {
			t.Error("missing artwork credential")
		}
		w.Header().Set("Content-Type", "image/jpeg")
		switch r.URL.Path {
		case "/Items/item/Images/Backdrop/2":
			fmt.Fprint(w, covers.Add(1))
		case "/Items/item/Images/Screenshot/3":
			fmt.Fprint(w, shots.Add(1))
		default:
			t.Errorf("unexpected route %s", r.URL)
		}
	}))
	defer up.Close()
	a := newTestApp(t, Options{})
	prefix := ""
	p, err := a.store.UpsertServer(store.ServerProfile{ID: "s", Address: up.URL, UserID: "u", APIPrefix: &prefix}, "secret", true)
	if err != nil {
		t.Fatal(err)
	}
	h := ArtworkMiddleware(a, http.NotFoundHandler())
	for _, route := range []string{"backdrop-2?tag=cover", "screenshot-3", "backdrop-2?tag=cover", "screenshot-3", "screenshot--1"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/artwork/"+p.ID+"/item/"+route, nil))
		if strings.Contains(route, "--") {
			if rec.Code != 404 {
				t.Fatalf("invalid route returned %d", rec.Code)
			}
		} else if rec.Code != 200 || rec.Header().Get("Content-Type") != "image/jpeg" {
			t.Fatalf("%s: %v %s", route, rec.Code, rec.Body)
		}
	}
	if covers.Load() != 1 || shots.Load() != 2 {
		t.Fatalf("upstream requests: covers %d unversioned screenshots %d", covers.Load(), shots.Load())
	}
}
