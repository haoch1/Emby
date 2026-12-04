package service

import (
	"testing"

	"emby/internal/gateway"
	"emby/internal/media"
	"emby/internal/mpv"
	"emby/internal/store"
)

func TestExternalSubtitlesLoadOnSelection(t *testing.T) {
	p := playback{
		plan: media.PlaybackPlan{PrimarySubIndex: 3, SecondarySubIndex: -1, Subtitles: []media.UpstreamSubtitle{
			{Index: 3, Title: "English", Format: "srt", External: true}, {Index: 5, Title: "中文", Format: "ass", External: true},
		}},
		reg:       gateway.RegisteredSession{RawSubtitleURLs: map[int]string{3: "http://localhost/3", 5: "http://localhost/5"}},
		subtitles: make(map[int]subtitleTrack),
	}
	_, _, _, startup := p.initialTracks()
	if len(startup) != 1 || startup[0].URL != "http://localhost/3" {
		t.Fatalf("unexpected startup loads: %+v", startup)
	}
	n := mpv.Snapshot{PrimarySubID: 1, Tracks: []mpv.Track{{ID: 1, Type: "sub", Title: gatewayTrackTag + "3", External: true}}}
	_, menu := p.tracks(n)
	if len(menu) != 2 || menu[0].ID != 1 || menu[1].ID != -7 || menu[1].EmbyIndex == nil || *menu[1].EmbyIndex != 5 {
		t.Fatalf("missing deferred subtitle: %+v", menu)
	}
	n.Tracks = append(n.Tracks, mpv.Track{ID: 2, Type: "sub", Title: gatewayTrackTag + "5/1", External: true})
	_, menu = p.tracks(n)
	if len(menu) != 2 || menu[1].ID != 2 || menu[1].Title != "中文" {
		t.Fatalf("native track did not replace deferred menu: %+v", menu)
	}
}

func TestTrackMappingUsesSourceIndexesOnlyForEmbeddedTracks(t *testing.T) {
	p := playback{plan: media.PlaybackPlan{
		PlayMethod: "DirectPlay",
		MediaStreams: []media.MediaStream{
			{Type: "Subtitle", Index: 2}, {Type: "Subtitle", Index: 3},
		},
	}}
	n := mpv.Snapshot{Tracks: []mpv.Track{
		{ID: 1, Type: "sub", FFIndex: 2, External: true},
		{ID: 2, Type: "sub", FFIndex: 3},
		{ID: 3, Type: "sub", FFIndex: -1},
		{ID: 4, Type: "sub", FFIndex: 2, External: true, Title: gatewayTrackTag + "7"},
	}}
	for id, want := range map[int]int{1: -1, 2: 3, 3: 3, 4: 7} {
		if got := p.streamIndex(n, "sub", id); got != want {
			t.Errorf("track %d mapped to %d, want %d", id, got, want)
		}
	}
	p.plan.PlayMethod = "DirectStream"
	if got := p.streamIndex(n, "sub", 2); got != 2 {
		t.Errorf("remuxed track mapped to %d, want ordinal mapping to 2", got)
	}
}

func TestBufferPositionAndTelemetryDuration(t *testing.T) {
	p := playback{}
	n := mpv.Snapshot{PositionSeconds: 70, BufferedSeconds: 80, DurationSeconds: 100}
	if got := p.snapshot(n).BufferedSeconds; got != 80 {
		t.Errorf("timeline buffered position = %v, want 80", got)
	}
	if got := p.telemetry(n).BufferedSeconds; got != 10 {
		t.Errorf("remaining buffered duration = %v, want 10", got)
	}
}

func TestNativeSubtitleStyleBGOpacity(t *testing.T) {
	for _, tt := range []struct {
		name    string
		opacity float64
	}{
		{name: "transparent", opacity: 0},
		{name: "half_opaque", opacity: 0.5},
		{name: "opaque", opacity: 1.0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			style := store.SubtitleStyleConfig{BGOpacity: tt.opacity}
			if got := nativeSubtitleStyle(style, true).BGOpacity; got != tt.opacity {
				t.Errorf("BGOpacity = %v, want %v", got, tt.opacity)
			}
		})
	}
}

func TestNativeSubtitleStyleScaleAndPosition(t *testing.T) {
	style := store.SubtitleStyleConfig{
		FontSize:        54,
		Scale:           1.5,
		SecondaryScale:  0.5,
		BottomMarginPct: 18,
	}
	got := nativeSubtitleStyle(style, true)
	if got.Scale != 2.25 || got.SecondaryScale != 0.75 {
		t.Errorf("Scale = %v, SecondaryScale = %v, want 2.25 and 0.75", got.Scale, got.SecondaryScale)
	}
	if got.VerticalPos != 82 {
		t.Errorf("VerticalPos = %v, want 82", got.VerticalPos)
	}
}

func TestNativeSubtitleStyleHUDOffset(t *testing.T) {
	style := store.SubtitleStyleConfig{HUDLiftPct: 5}
	if got := nativeSubtitleStyle(style, true).HUDOffsetPx; got != 0 {
		t.Errorf("initial HUDOffsetPx = %v, want 0", got)
	}
	if got, want := nativeSubtitleStyle(style, false).HUDOffsetPx, style.HUDLiftPct*7.2; got != want {
		t.Errorf("updated HUDOffsetPx = %v, want %v", got, want)
	}
}
