package service

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"emby/internal/media"
	"emby/internal/store"
)

func TestAlternateAddressCheckedBeforeCredentials(t *testing.T) {
	var hits atomic.Int32
	foreign := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.Method != http.MethodGet || r.URL.Path != "/System/Info/Public" || r.Header.Get("X-Emby-Token") != "" || r.ContentLength > 0 {
			t.Error("unexpected credentialed request to changed address")
		}
		_, _ = fmt.Fprint(w, `{"Id":"different"}`)
	}))
	defer foreign.Close()
	a := newTestApp(t, Options{})
	pw := "do-not-send"
	p, err := a.store.SaveServer(store.ServerProfile{Address: "https://home.example", Username: "viewer", RemoteServerID: "my-server", UserID: "u"}, "token", &pw, true)
	if err != nil {
		t.Fatal(err)
	}
	input := ServerInput{ID: p.ID, Address: foreign.URL, Username: p.Username}
	if _, err := a.SaveServer(t.Context(), input); err == nil || hits.Load() != 0 {
		t.Fatal("moved saved password")
	}
	input.Password = &pw
	if _, err := a.SaveServer(t.Context(), input); err == nil {
		t.Fatal("accepted wrong server")
	}
	if _, err := a.SaveServerLine(t.Context(), p.ID, ServerLine{ServerLine: store.ServerLine{Address: foreign.URL}, Password: &pw}); err == nil {
		t.Fatal("accepted wrong backup line")
	}
	if hits.Load() != 2 {
		t.Fatalf("anonymous checks = %d", hits.Load())
	}
}

func TestConcurrentArtworkRequestsShareOneDownload(t *testing.T) {
	var art atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/System/Info/Public") {
			_, _ = fmt.Fprint(w, "{}")
			return
		}
		art.Add(1)
		w.Header().Set("Content-Type", "image/png")
		_, _ = fmt.Fprint(w, "fixture")
	}))
	defer srv.Close()
	a := newTestApp(t, Options{})
	ep := media.Endpoint{ServerID: "s", Address: srv.URL}
	start := make(chan struct{})
	var wg sync.WaitGroup
	for range 16 {
		wg.Go(func() {
			<-start
			data, ct, err := a.loadArtwork(t.Context(), "s-item", ep, "item", "primary", "tag", 100)
			if err != nil || string(data) != "fixture" || ct != "image/png" {
				t.Errorf("artwork %q %v", ct, err)
			}
		})
	}
	close(start)
	wg.Wait()
	if art.Load() != 1 {
		t.Fatalf("requested image %d times", art.Load())
	}
}

func TestSearchDefaultsToActiveAndHonorsPrivateServers(t *testing.T) {
	a := newTestApp(t, Options{})
	for i := range 3 {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = fmt.Fprint(w, `{"Items":[]}`) }))
		t.Cleanup(srv.Close)
		if _, err := a.store.UpsertServer(store.ServerProfile{ID: fmt.Sprint(i), Address: srv.URL, UserID: "u", Private: i == 2}, "token", i == 0); err != nil {
			t.Fatal(err)
		}
	}
	for scope, n := range map[string]int{"": 1, "all": 2, "2": 1} {
		rows, err := a.SearchMedia(t.Context(), "film", scope, 40)
		if err != nil || len(rows) != n {
			t.Fatalf("scope %q rows=%v err=%v", scope, rows, err)
		}
		if scope == "" && rows[0].ServerID != "0" {
			t.Fatal("default search reached inactive server")
		}
	}
}
