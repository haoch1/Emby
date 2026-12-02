package service

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"emby/internal/store"
)

type testSecretBox struct{}

func (testSecretBox) Protect(p []byte) ([]byte, error)   { return bytes.Clone(p), nil }
func (testSecretBox) Unprotect(p []byte) ([]byte, error) { return bytes.Clone(p), nil }

func newTestApp(t *testing.T, opts Options) *App {
	t.Helper()
	opts.DataDir = t.TempDir()
	opts.SecretBox = testSecretBox{}
	app, err := New(opts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { Shutdown(app) })
	return app
}

func TestServersLibraryLineProbeAndArtwork(t *testing.T) {
	var logins, artwork atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/Users/AuthenticateByName":
			logins.Add(1)
			_, _ = w.Write([]byte(`{"AccessToken":"test-token","User":{"Id":"user","Name":"viewer"}}`))
		case "/System/Info", "/System/Info/Public", "/System/Ping":
			_, _ = w.Write([]byte(`{"Id":"library-host","ServerName":"Media","ProductName":"Jellyfin"}`))
		case "/Users/user/Views":
			_, _ = w.Write([]byte(`{"Items":[{"Id":"lib","Name":"Films","CollectionType":"movies"}]}`))
		case "/Users/user/Items":
			_, _ = w.Write([]byte(`{"Items":[{"Id":"movie","Name":"Film","MediaSources":[{"Id":"source","Container":"mkv","SupportsDirectPlay":true}]}],"TotalRecordCount":1}`))
		case "/Videos/movie/stream.mkv":
			if !strings.HasPrefix(r.Header.Get("Range"), "bytes=0-") {
				t.Errorf("sample request omitted byte range: %v", r.Header)
			}
			payload := bytes.Repeat([]byte{1}, 4096)
			w.Header().Set("Content-Range", "bytes 0-4095/4096")
			w.WriteHeader(http.StatusPartialContent)
			_, _ = w.Write(payload)
		case "/Items/movie/Images/Primary":
			artwork.Add(1)
			if r.URL.Query().Get("api_key") != "" || r.Header.Get("X-Emby-Token") != "test-token" {
				t.Error("artwork auth was not sent in upstream headers")
			}
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write([]byte("fixture"))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(upstream.Close)
	a := newTestApp(t, Options{})
	ctx := t.Context()
	password := "test-password"
	profile, err := a.SaveServer(ctx, ServerInput{Address: upstream.URL, Username: "viewer", Password: &password})
	if err != nil || profile.ServerType != "jellyfin" || profile.ID == "" {
		t.Fatalf("save server: %+v, %v", profile, err)
	}
	empty := ""
	profile, err = a.SaveServer(ctx, ServerInput{ID: profile.ID, Address: profile.Address, Username: profile.Username, Name: "Renamed", Password: &empty})
	if err != nil || profile.Name != "Renamed" || logins.Load() != 1 {
		t.Fatalf("rename server: %+v, %v, %d logins", profile, err, logins.Load())
	}
	serverJSON, _ := json.Marshal(profile)
	if bytes.Contains(serverJSON, []byte(password)) || bytes.Contains(serverJSON, []byte("test-token")) {
		t.Fatal("server profile exposes credentials")
	}
	views, err := a.GetLibraries(ctx, "")
	if err != nil || len(views) != 1 || views[0].ID != "lib" {
		t.Fatalf("libraries: %+v, %v", views, err)
	}
	explicitViews, err := a.GetLibraries(ctx, profile.ID)
	if err != nil || len(explicitViews) != 1 || explicitViews[0].ID != "lib" {
		t.Fatalf("explicit server libraries: %+v, %v", explicitViews, err)
	}
	results, err := a.TestServerLines(ctx, profile.ID)
	if err != nil || len(results) != 1 || results[0].Error != "" || results[0].LatencyMs <= 0 {
		t.Fatalf("line samples: %+v, %v", results, err)
	}

	handler := ArtworkMiddleware(a, http.NotFoundHandler())
	for _, prefix := range []string{"/api/artwork/", "/artwork/"} {
		req := httptest.NewRequest(http.MethodGet, prefix+profile.ID+"/movie/primary?tag=t", nil)
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if res.Code != http.StatusOK || res.Body.String() != "fixture" || res.Header().Get("Content-Type") != "image/png" {
			t.Fatalf("%s: status=%d body=%q", prefix, res.Code, res.Body.String())
		}
	}
	if artwork.Load() != 1 {
		t.Fatalf("artwork fetched %d times", artwork.Load())
	}
	stats, err := a.ClearCache("artwork")
	if err != nil || stats.ArtworkFiles != 0 {
		t.Fatalf("clear cache: %+v, %v", stats, err)
	}
}

func TestPreferencesLogsAndWatchRecords(t *testing.T) {
	var themeChanges int
	a := newTestApp(t, Options{ThemeChanged: func() { themeChanges++ }})
	prefs, _ := a.GetPreferences()
	prefs.Theme, prefs.Network.ProxyMode, prefs.Network.PrefetchConcurrency = "dark", "direct", 2
	saved, err := a.SavePreferences(prefs)
	if err != nil || saved.Theme != "dark" || a.netMgr.Policy().ProxyMode != "direct" ||
		a.netMgr.Prefetcher().Concurrency() != 2 || themeChanges != 1 {
		t.Fatalf("save prefs: %+v, %v, %d theme changes", saved, err, themeChanges)
	}
	if _, err := a.ResetPreferences(); err != nil || themeChanges != 2 {
		t.Fatalf("reset prefs: %v, %d theme changes", err, themeChanges)
	}
	a.log("WARN", "records", "fixture")
	logs, err := a.GetRuntimeLogs("warn", "record", 1)
	if err != nil || len(logs) != 1 || logs[0].Message != "fixture" {
		t.Fatalf("filter logs: %+v, %v", logs, err)
	}
	record := store.WatchRecord{ServerID: "server", ItemID: "item", MediaSourceID: "source", PositionTicks: 30 * ticksPerSecond,
		DurationTicks: 90 * ticksPerSecond, ImageURL: "/artwork/server/item/primary"}
	if err := a.history.Upsert(record); err != nil {
		t.Fatal(err)
	}
	records, err := a.ListWatchRecords("resume")
	if err != nil || len(records) != 1 || records[0].ID != record.RecordID() ||
		records[0].PositionSeconds != 30 || records[0].DurationSeconds != 90 || records[0].PosterURL == "" || records[0].LastWatchedAt == "" {
		t.Fatalf("list records: %+v, %v", records, err)
	}
	if err := a.RemoveWatchRecord(records[0].ID); err != nil {
		t.Fatal(err)
	}
	if records, _ := a.ListWatchRecords("all"); len(records) != 0 {
		t.Fatalf("record not removed: %+v", records)
	}
}

func TestDanmakuPayloadAndSubtitlePicker(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.srt")
	a := newTestApp(t, Options{PickSubtitle: func() (string, error) { return path, nil }})
	if _, err := a.store.UpsertServer(store.ServerProfile{ID: "server", Address: "http://localhost", UserID: "u"}, "token", true); err != nil {
		t.Fatal(err)
	}
	picked, err := a.PickLocalSubtitleFile()
	if err != nil || picked.FilePath != path || picked.Cancelled {
		t.Fatalf("pick subtitle: %+v, %v", picked, err)
	}
	const xml = `<i><d p="12.0,1,25,16777215,0,0,0,0">测试</d></i>`
	payload, err := a.ImportDanmakuXML("item", xml)
	if err != nil || len(payload.Comments) != 1 || len(payload.Heatmap) != 120 || payload.Status.Count != 1 ||
		!payload.Status.Matched || payload.Comments[0].TimeSeconds != 12 {
		t.Fatalf("import XML: %+v, %v", payload, err)
	}
	status, err := a.GetDanmakuStatus(t.Context(), "item")
	if err != nil || status != payload.Status {
		t.Fatalf("danmaku status: %+v, %v", status, err)
	}
}
