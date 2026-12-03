package service

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"emby/internal/store"
)

func TestGetAggregatedViewSectionsPrivacyFilteringAndErrors(t *testing.T) {
	a := newTestApp(t, Options{})

	srv1 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/Users/u1/Items/Resume":
			_, _ = w.Write([]byte(`{"Items":[{"Id":"r1","Name":"Resume One","Type":"Movie"}]}`))
		case "/Users/u1/Items":
			if r.URL.Query().Get("Filters") == "IsFavorite" {
				_, _ = w.Write([]byte(`{"Items":[{"Id":"f1","Name":"Fav One","Type":"Series"}]}`))
				return
			}
			http.NotFound(w, r)
		case "/Users/u1/Views":
			_, _ = w.Write([]byte(`{"Items":[{"Id":"lib-a","Name":"Movies"},{"Id":"lib-hidden","Name":"Hidden"}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv1.Close()

	srv2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/Users/u2/Items/Resume":
			http.Error(w, "upstream down", http.StatusInternalServerError)
		case "/Users/u2/Items":
			if r.URL.Query().Get("Filters") == "IsFavorite" {
				_, _ = w.Write([]byte(`{"Items":[{"Id":"f2","Name":"Fav Two","Type":"Movie"}]}`))
				return
			}
			http.NotFound(w, r)
		case "/Users/u2/Views":
			_, _ = w.Write([]byte(`{"Items":[{"Id":"lib-hidden","Name":"Visible On Two"}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv2.Close()

	srvPriv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/Users/u3/Items/Resume":
			_, _ = w.Write([]byte(`{"Items":[{"Id":"r3","Name":"Private Resume","Type":"Episode"}]}`))
		case "/Users/u3/Items":
			_, _ = w.Write([]byte(`{"Items":[{"Id":"f3","Name":"Private Fav","Type":"Movie"}]}`))
		case "/Users/u3/Views":
			_, _ = w.Write([]byte(`{"Items":[{"Id":"lib-priv","Name":"Private Vault"}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srvPriv.Close()

	if _, err := a.store.UpsertServer(store.ServerProfile{
		ID: "s1", Name: "Alpha", ServerType: "emby", Address: srv1.URL, UserID: "u1",
	}, "tok1", true); err != nil {
		t.Fatal(err)
	}
	if _, err := a.store.UpsertServer(store.ServerProfile{
		ID: "s2", Name: "Beta", ServerType: "jellyfin", Address: srv2.URL, UserID: "u2",
	}, "tok2", false); err != nil {
		t.Fatal(err)
	}
	if _, err := a.store.UpsertServer(store.ServerProfile{
		ID: "s3", Name: "Vault", ServerType: "emby", Address: srvPriv.URL, UserID: "u3", Private: true,
	}, "tok3", false); err != nil {
		t.Fatal(err)
	}

	prefs := a.store.GetPreferences()
	prefs.HiddenLibraryIDs = []string{"s1:lib-hidden"}
	if _, err := a.SavePreferences(prefs); err != nil {
		t.Fatal(err)
	}

	ctx := t.Context()

	if _, err := a.GetAggregatedView(ctx, "unknown", false); err == nil {
		t.Fatal("expected error for invalid section")
	}

	// Resume: excludes inactive private server s3, isolates s2 failure without failing s1.
	resumeGroups, err := a.GetAggregatedView(ctx, "resume", false)
	if err != nil {
		t.Fatalf("resume failed: %v", err)
	}
	if len(resumeGroups) != 2 {
		t.Fatalf("got %d resume groups, want 2", len(resumeGroups))
	}
	if resumeGroups[0].ServerID != "s1" || resumeGroups[0].ServerType != "emby" || len(resumeGroups[0].Items) != 1 || resumeGroups[0].Items[0].ID != "r1" || resumeGroups[0].Error != "" {
		t.Fatalf("unexpected s1 resume group: %+v", resumeGroups[0])
	}
	if resumeGroups[0].Libraries == nil {
		t.Fatal("expected non-nil empty Libraries slice on resume group")
	}
	if resumeGroups[1].ServerID != "s2" || resumeGroups[1].Error == "" || resumeGroups[1].Items == nil || len(resumeGroups[1].Items) != 0 {
		t.Fatalf("expected isolated error and non-nil empty slices on s2: %+v", resumeGroups[1])
	}

	// Resume with includePrivate=true includes s3.
	withPrivate, err := a.GetAggregatedView(ctx, "resume", true)
	if err != nil || len(withPrivate) != 3 || withPrivate[2].ServerID != "s3" || len(withPrivate[2].Items) != 1 {
		t.Fatalf("includePrivate resume: %+v, err=%v", withPrivate, err)
	}

	// Favorites across all servers including private.
	favGroups, err := a.GetAggregatedView(ctx, "favorites", true)
	if err != nil || len(favGroups) != 3 {
		t.Fatalf("favorites failed: %+v, err=%v", favGroups, err)
	}
	if favGroups[0].Items[0].ID != "f1" || favGroups[1].Items[0].ID != "f2" || favGroups[2].Items[0].ID != "f3" {
		t.Fatalf("unexpected favorite items: %+v", favGroups)
	}

	// Libraries respects server-scoped HiddenLibraryIDs ("s1:lib-hidden" hidden on s1, kept on s2).
	libGroups, err := a.GetAggregatedView(ctx, "libraries", false)
	if err != nil || len(libGroups) != 2 {
		t.Fatalf("libraries failed: %+v, err=%v", libGroups, err)
	}
	if len(libGroups[0].Libraries) != 1 || libGroups[0].Libraries[0].ID != "lib-a" {
		t.Fatalf("expected s1 lib-hidden filtered, got: %+v", libGroups[0].Libraries)
	}
	if len(libGroups[1].Libraries) != 1 || libGroups[1].Libraries[0].ID != "lib-hidden" {
		t.Fatalf("expected s2 lib-hidden preserved, got: %+v", libGroups[1].Libraries)
	}
}

func TestMarkPlayedClearsResumeProgress(t *testing.T) {
	var playedPosts, playedDeletes, userDataPosts atomic.Int32
	var lastSavedTicks atomic.Int64
	lastSavedTicks.Store(-1)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/Users/u1/PlayedItems/item-1":
			switch r.Method {
			case http.MethodPost:
				playedPosts.Add(1)
			case http.MethodDelete:
				playedDeletes.Add(1)
			}
			w.WriteHeader(http.StatusOK)
		case "/Users/u1/Items/item-1":
			_, _ = w.Write([]byte(`{"Id":"item-1","Name":"Test Movie","Type":"Movie","UserData":{"PlaybackPositionTicks":1234560000,"PlayedPercentage":42.5,"Played":true}}`))
		case "/Users/u1/Items/item-1/UserData":
			if r.Method != http.MethodPost {
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
				return
			}
			var payload struct {
				PlaybackPositionTicks int64   `json:"PlaybackPositionTicks"`
				PlayedPercentage      float64 `json:"PlayedPercentage"`
			}
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				t.Errorf("decode UserData: %v", err)
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			lastSavedTicks.Store(payload.PlaybackPositionTicks)
			if payload.PlayedPercentage != 0 {
				t.Errorf("expected PlayedPercentage 0, got %v", payload.PlayedPercentage)
			}
			userDataPosts.Add(1)
			w.WriteHeader(http.StatusOK)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	a := newTestApp(t, Options{})
	if _, err := a.store.UpsertServer(store.ServerProfile{
		ID: "s1", Name: "Emby", ServerType: "emby", Address: srv.URL, UserID: "u1",
	}, "tok1", true); err != nil {
		t.Fatal(err)
	}

	ctx := t.Context()
	ok, err := a.MarkPlayed(ctx, "item-1", true)
	if err != nil || !ok {
		t.Fatalf("MarkPlayed(true): ok=%v err=%v", ok, err)
	}
	if playedPosts.Load() != 1 || userDataPosts.Load() != 1 || lastSavedTicks.Load() != 0 {
		t.Fatalf("expected played POST + UserData reset to 0 ticks, got posts=%d resets=%d ticks=%d",
			playedPosts.Load(), userDataPosts.Load(), lastSavedTicks.Load())
	}

	ok, err = a.MarkPlayed(ctx, "item-1", false)
	if err != nil || ok {
		t.Fatalf("MarkPlayed(false): ok=%v err=%v", ok, err)
	}
	if playedDeletes.Load() != 1 || userDataPosts.Load() != 1 {
		t.Fatalf("expected played DELETE without extra progress reset, got deletes=%d resets=%d",
			playedDeletes.Load(), userDataPosts.Load())
	}
}
