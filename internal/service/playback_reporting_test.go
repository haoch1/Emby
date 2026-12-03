package service

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"emby/internal/media"
	"emby/internal/mpv"
)

func TestNativeReportsAndSwitchWaitsForStop(t *testing.T) {
	type checkIn struct {
		path string
		data media.PlaybackCheckIn
	}
	events := make(chan checkIn, 3)
	details := make(chan struct{}, 1)
	stopRelease := make(chan struct{})
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		switch req.URL.Path {
		case "/Users/AuthenticateByName":
			_, _ = io.WriteString(w, `{"AccessToken":"test","User":{"Id":"user","Name":"user"}}`)
		case "/System/Info", "/System/Info/Public":
			_, _ = io.WriteString(w, `{"ServerName":"Emby","ProductName":"Emby Server","Id":"fixture"}`)
		case "/Sessions/Playing", "/Sessions/Playing/Progress", "/Sessions/Playing/Stopped":
			var data media.PlaybackCheckIn
			if err := json.NewDecoder(req.Body).Decode(&data); err != nil {
				t.Error(err)
			}
			events <- checkIn{path: req.URL.Path, data: data}
			if req.URL.Path == "/Sessions/Playing/Stopped" {
				select {
				case <-stopRelease:
				case <-req.Context().Done():
				}
			}
			w.WriteHeader(http.StatusNoContent)
		case "/Users/user/Items/next":
			details <- struct{}{}
			_, _ = io.WriteString(w, `{"Id":"next"}`)
		case "/Items/next/PlaybackInfo":
			w.WriteHeader(http.StatusForbidden)
		default:
			http.NotFound(w, req)
		}
	}))
	defer up.Close()
	target := make(chan struct{}, 1)
	app := newTestApp(t, Options{VideoTarget: func() (uintptr, bool) { target <- struct{}{}; return 1, true }})
	password := "fixture"
	profile, err := app.SaveServer(t.Context(), ServerInput{Address: up.URL, Username: "user", Password: &password})
	if err != nil {
		t.Fatal(err)
	}
	ep, err := app.endpoint(profile.ID)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	p := &playback{endpoint: ep, ctx: ctx, plan: media.PlaybackPlan{ItemID: "old", ServerID: profile.ID, MediaSourceID: "src", PlaySessionID: "play", PlayMethod: "DirectStream"}}
	n := mpv.Snapshot{FileLoaded: true, Active: true, Seekable: true, Volume: 63, Speed: 1, PositionSeconds: 4, DurationSeconds: 20}
	nextEvent := func() checkIn {
		t.Helper()
		select {
		case e := <-events:
			return e
		case <-time.After(2 * time.Second):
			t.Fatal("missing check-in")
			return checkIn{}
		}
	}
	app.updateReporting(p, n)
	if got := nextEvent(); got.path != "/Sessions/Playing" || got.data.PlaySessionID != "play" || got.data.PlayMethod != "DirectStream" || !got.data.CanSeek || got.data.PositionTicks != 4*ticksPerSecond {
		t.Fatalf("start %+v", got)
	}
	n.PositionSeconds = 5
	app.updateReporting(p, n)
	n.Paused = true
	app.updateReporting(p, n)
	if got := nextEvent(); got.path != "/Sessions/Playing/Progress" || got.data.EventName != "Pause" || !got.data.IsPaused || got.data.VolumeLevel != 63 {
		t.Fatalf("pause %+v", got)
	}
	cancel()
	p.lastReport = p.progress(n, "stop")
	app.finishReporting(p, n)
	if got := nextEvent(); got.path != "/Sessions/Playing/Stopped" || got.data.PositionTicks != 5*ticksPerSecond {
		t.Fatalf("stop %+v", got)
	}
	openResult := make(chan error, 1)
	go func() {
		_, err := app.OpenPlayback(t.Context(), media.PlaybackOpenRequest{ServerID: profile.ID, ItemID: "next"})
		openResult <- err
	}()
	select {
	case <-target:
	case <-time.After(2 * time.Second):
		t.Fatal("open did not start")
	}
	select {
	case <-details:
		t.Error("second session negotiated before stop finished")
	case <-time.After(60 * time.Millisecond):
	}
	close(stopRelease)
	select {
	case err := <-openResult:
		if err == nil {
			t.Fatal("expected next negotiation to be refused")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("open remained blocked")
	}
}
