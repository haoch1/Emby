package mpv

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
	"testing"
	"time"
	"unsafe"
)

func TestMissingDLLProbe(t *testing.T) {
	path := filepath.Join(t.TempDir(), "libmpv-2.dll")
	t.Setenv("EMBY_LIBMPV_PATH", path)
	caps := Probe()
	if caps.Available() || caps.DLLFound || caps.Error == "" {
		t.Fatalf("missing DLL probe: %+v", caps)
	}
	if controller, err := NewController(nil); controller != nil || !errors.Is(err, ErrUnavailable) {
		t.Fatalf("missing DLL constructor: %v, %v", controller, err)
	}
	if err := os.WriteFile(path, []byte("invalid library"), 0o600); err != nil {
		t.Fatal(err)
	}
	caps = probePaths([]string{path}, func(_ string, cap *Capabilities) error {
		cap.APIVersion = 2<<16 | 5
		return errors.New("unsupported client API")
	})
	if caps.Available() || !caps.DLLFound || caps.DLLPath != path {
		t.Fatalf("bad API probe: %+v", caps)
	}
}

func TestOpenOptionsAndHeaders(t *testing.T) {
	headers := map[string]string{"Cookie": `a=1, b=2\`, "X-Token": "你好"}
	fields, err := headerFields(headers)
	if err != nil || !slices.Equal(fields, []string{`Cookie: a=1, b=2\`, "X-Token: 你好"}) {
		t.Fatalf("headers: %q, %v", fields, err)
	}
	for _, headers := range []map[string]string{
		{"Bad Header": "x"}, {"X": "a\r\nb"}, {"X": "a\x00"}, {"foo": "a", "FOO": "b"},
	} {
		if _, err := headerFields(headers); err == nil {
			t.Errorf("accepted %q", headers)
		}
	}
	req, opts, err := prepare(OpenRequest{WID: 123, URL: "https://test.invalid/a,b", Headers: headers, AudioTrackID: -1, PrimarySubID: 2, HWDec: "sw"})
	if err != nil {
		t.Fatal(err)
	}
	defaultPipeline := ColorPipelineConfig{DynamicRange: "auto", ToneMapping: "auto", RangeBoost: "off", ColorMode: "standard"}
	if req.HWDec != "no" || req.ColorPipeline != defaultPipeline || opts["aid"] != "auto" || opts["sid"] != "2" ||
		opts["secondary-sid"] != "no" || opts["speed"] != "1" || opts["volume"] != "0" {
		t.Fatalf("defaults: %+v", opts)
	}
	if _, _, err := prepare(OpenRequest{URL: "file.mkv"}); err == nil {
		t.Fatal("accepted desktop HWND")
	}
	if _, _, err := prepare(OpenRequest{WID: 1, URL: "file.mkv", StartSeconds: math.Inf(1)}); err == nil {
		t.Fatal("accepted non-finite playback time")
	}
	options, err := adjustOptions(VideoAdjust{Aspect: "16:9", Zoom: 2, Brightness: 120})
	if err != nil || !slices.Contains(options, option{"video-zoom", "1"}) || !slices.Contains(options, option{"brightness", "100"}) {
		t.Fatalf("video adjustment: %v, %v", options, err)
	}
	options, err = subtitleOptions(SubtitleStyleOptions{DualLayoutMode: 1, OverrideASS: "no"})
	if err != nil || !slices.Contains(options, option{"secondary-sub-pos", "8"}) ||
		!slices.Contains(options, option{"secondary-sub-ass-override", "no"}) {
		t.Fatalf("subtitle style: %v, %v", options, err)
	}
	options, err = subtitleOptions(SubtitleStyleOptions{
		VerticalPos: 93, SecondaryVerticalPos: 12, OverrideASS: "no", SecondaryOverrideASS: "force",
	})
	if err != nil || !slices.Contains(options, option{"sub-pos", "93"}) || !slices.Contains(options, option{"secondary-sub-pos", "12"}) ||
		!slices.Contains(options, option{"sub-ass-override", "no"}) || !slices.Contains(options, option{"secondary-sub-ass-override", "force"}) {
		t.Fatalf("independent subtitle controls: %v, %v", options, err)
	}
}

func TestSubtitleBackgroundColor(t *testing.T) {
	b := newFake()
	var openColor string
	c := newController(func(cfg backendConfig) (backend, error) {
		openColor = cfg.settings["sub-back-color"]
		return b, nil
	}, nil)
	t.Cleanup(func() { _ = c.Close() })
	if err := c.Open(OpenRequest{WID: 1, URL: "file.mkv", SubStyle: SubtitleStyleOptions{BGOpacity: 0.5}}); err != nil {
		t.Fatal(err)
	}
	if openColor != "#80000000" {
		t.Fatalf("Open sub-back-color = %q, want #80000000", openColor)
	}

	for _, test := range []struct {
		opacity float64
		want    string
	}{
		{-0.25, "#00000000"},
		{0, "#00000000"},
		{0.1, "#1A000000"},
		{0.5, "#80000000"},
		{1, "#FF000000"},
		{1.25, "#FF000000"},
	} {
		if err := c.SetSubtitleStyle(SubtitleStyleOptions{BGOpacity: test.opacity}); err != nil {
			t.Fatal(err)
		}
		if got := b.get("sub-back-color"); got != test.want {
			t.Errorf("SetSubtitleStyle(%g) sub-back-color = %q, want %q", test.opacity, got, test.want)
		}
	}
}

func TestColorPipelineOptions(t *testing.T) {
	tests := []struct {
		config ColorPipelineConfig
		vo     string
		want   []option
	}{
		{ColorPipelineConfig{}, "gpu-next", []option{{"target-colorspace-hint", "auto"}, {"target-peak", "auto"}, {"tone-mapping", "auto"}, {"deinterlace", "no"}}},
		{ColorPipelineConfig{DynamicRange: "hdr", ToneMapping: "spline", RangeBoost: "high", ColorMode: "vivid", Deinterlace: true},
			"gpu-next", []option{{"target-colorspace-hint", "yes"}, {"target-trc", "pq"}, {"target-peak", "1000"}, {"tone-mapping", "spline"}, {"saturation", "15"}, {"deinterlace", "yes"}}},
		{ColorPipelineConfig{DynamicRange: "sdr", ToneMapping: "bt.2446a", RangeBoost: "low", ColorMode: "cinema"},
			"gpu", []option{{"target-colorspace-hint", "no"}, {"target-prim", "bt.709"}, {"target-trc", "srgb"}, {"target-peak", "120"}, {"tone-mapping", "bt.2390"}, {"gamma", "-3"}}},
		{ColorPipelineConfig{DynamicRange: "sdr", ToneMapping: "hable", RangeBoost: "medium"},
			"gpu", []option{{"target-peak", "160"}, {"tone-mapping", "hable"}}},
	}
	for _, test := range tests {
		config, err := normalizeColorPipeline(test.config)
		if err != nil {
			t.Fatal(err)
		}
		got := colorPipelineOptions(config, VideoAdjust{Saturation: 3}, test.vo)
		for _, want := range test.want {
			if !slices.Contains(got, want) {
				t.Errorf("%+v on %s missing %v in %v", config, test.vo, want, got)
			}
		}
	}
}

func TestNodeTrackChapterAndTelemetryParsing(t *testing.T) {
	data := []byte("subtitle\x00")
	p := &data[0]
	if value := copyProperty(&mpvEventProperty{Format: formatString, Data: unsafe.Pointer(&p)}); value != "subtitle" {
		t.Fatalf("event string: %v", value)
	}
	trackNode := []any{
		map[string]any{"id": int64(2), "type": "sub", "external": true, "lang": "zh", "selected": true},
		map[string]any{"id": int64(1), "type": "video", "ff-index": int64(0), "selected": true, "dolby-vision-profile": int64(8)},
		map[string]any{"id": int64(0), "type": "audio"},
	}
	tracks := parseTracks(trackNode, 2)
	if len(tracks) != 2 || tracks[0].FFIndex != -1 || !tracks[0].SecondarySelected ||
		!tracks[0].External || tracks[1].FFIndex != 0 {
		t.Fatalf("tracks: %+v", tracks)
	}
	chapters := parseChapters([]any{map[string]any{"title": "Intro", "time": 0.0}, map[string]any{"title": "Act 1", "time": 7.5}})
	if len(chapters) != 2 || chapters[1] != (Chapter{Index: 1, Title: "Act 1", Seconds: 7.5}) {
		t.Fatalf("chapters: %+v", chapters)
	}
	stats := parseTelemetry(map[string]any{
		"video-params":        map[string]any{"w": int64(3840), "h": int64(2160), "gamma": "pq", "primaries": "bt.2020"},
		"video-target-params": map[string]any{"gamma": "srgb"}, "container-fps": 23.976, "video-bitrate": 18400000.0,
	}, tracks)
	if stats.HDRFormat != "Dolby Vision" || stats.TargetColorTransfer != "srgb" || stats.Width != 3840 || stats.FPS != 23.976 {
		t.Fatalf("telemetry: %+v", stats)
	}
}

func TestTimeUpdatesReuseTrackAndChapterSnapshots(t *testing.T) {
	a := actor{props: map[string]any{}}
	a.cacheProperty("track-list", []any{map[string]any{"id": int64(2), "type": "sub"}})
	a.cacheProperty("chapter-list", []any{map[string]any{"time": 0.0, "title": "opening"}})
	a.readProperties()
	track, chapter := &a.s.Tracks[0], &a.s.Chapters[0]
	a.cacheProperty("time-pos", 2.0)
	a.readProperties()
	if a.s.PositionSeconds != 2 || &a.s.Tracks[0] != track || &a.s.Chapters[0] != chapter {
		t.Fatal("position update rebuilt unchanged tracks or chapters")
	}
	a.cacheProperty("secondary-sid", int64(2))
	a.readProperties()
	if !a.s.Tracks[0].SecondarySelected || track.SecondarySelected {
		t.Fatal("a subtitle selection must update the new snapshot and preserve the published one")
	}
	a.cacheProperty("track-list", nil)
	a.cacheProperty("chapter-list", nil)
	a.readProperties()
	if len(a.s.Tracks) != 0 || len(a.s.Chapters) != 0 {
		t.Fatal("invalidated lists retained stale entries")
	}
	a.cacheProperty("video-params", map[string]any{"w": int64(1920), "h": int64(1080), "gamma": "pq"})
	a.readProperties()
	if a.s.Telemetry.Width != 1920 || a.s.Telemetry.HDRFormat != "HDR10" {
		t.Fatalf("telemetry did not update on video-params: %+v", a.s.Telemetry)
	}
	a.cacheProperty("time-pos", 5.0)
	a.readProperties()
	if a.s.PositionSeconds != 5 || a.s.Telemetry.Width != 1920 {
		t.Fatalf("position update clobbered telemetry: %+v", a.s.Telemetry)
	}
}

func TestNodeCopiesBorrowedMemory(t *testing.T) {
	text := []byte("zh\x00")
	key := []byte("lang\x00")
	var pin runtime.Pinner
	defer pin.Unpin()
	pin.Pin(&text[0])
	pin.Pin(&key[0])
	node := &mpvNode{Value: uint64(uintptr(unsafe.Pointer(&text[0]))), Format: formatString}
	keys := [1]*byte{&key[0]}
	list := &mpvNodeList{Count: 1, Values: node, Keys: &keys[0]}
	pin.Pin(list)
	root := &mpvNode{Value: uint64(uintptr(unsafe.Pointer(list))), Format: formatNodeMap}
	result := object(copyNode(root, 0))
	clear(text)
	clear(key)
	if result["lang"] != "zh" {
		t.Fatalf("borrowed data leaked into copy: %v", result)
	}
}

type fakeBackend struct {
	mu      sync.Mutex
	props   map[string]any
	events  chan backendEvent
	async   chan uint64
	closed  chan struct{}
	aborted chan uint64
}

func newFake() *fakeBackend {
	return &fakeBackend{props: make(map[string]any), events: make(chan backendEvent, 64),
		async: make(chan uint64, 8), closed: make(chan struct{}), aborted: make(chan uint64, 8)}
}

func (b *fakeBackend) command(...string) error                   { return nil }
func (b *fakeBackend) commandAsync(id uint64, _ ...string) error { b.async <- id; return nil }
func (b *fakeBackend) set(name, value string) error {
	switch value {
	case "yes":
		b.put(name, true)
	case "no":
		b.put(name, false)
	default:
		b.put(name, value)
	}
	return nil
}
func (b *fakeBackend) get(name string) any {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.props[name]
}
func (b *fakeBackend) put(name string, value any) {
	b.mu.Lock()
	b.props[name] = value
	b.mu.Unlock()
}
func (b *fakeBackend) wait(seconds float64) backendEvent {
	if seconds == 0 {
		select {
		case e := <-b.events:
			return e
		default:
			return backendEvent{}
		}
	}
	timer := time.NewTimer(time.Duration(seconds * float64(time.Second)))
	defer timer.Stop()
	select {
	case e := <-b.events:
		return e
	case <-timer.C:
		return backendEvent{}
	}
}
func (b *fakeBackend) abort(id uint64) { b.aborted <- id }
func (b *fakeBackend) close()          { close(b.closed) }

func waitFor[T any](t *testing.T, ch <-chan T) T {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for libmpv actor")
	}
	var zero T
	return zero
}

func waitSnapshot(t *testing.T, c *Controller, match func(Snapshot) bool) Snapshot {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if s := c.Snapshot(); match(s) {
			return s
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("unexpected native snapshot: %+v", c.Snapshot())
	return Snapshot{}
}

func TestActorLifecycleGenerationAndPlaylistGates(t *testing.T) {
	first, second := newFake(), newFake()
	backends := []*fakeBackend{first, second}
	c := newController(func(backendConfig) (backend, error) {
		next := backends[0]
		backends = backends[1:]
		return next, nil
	}, nil)
	t.Cleanup(func() { _ = c.Close() })
	if err := c.SetPaused(true); !errors.Is(err, ErrInactive) {
		t.Fatalf("inactive set: %v", err)
	}
	req := OpenRequest{WID: 1, URL: "first.mkv", ExternalSubURLs: []ExternalSub{{URL: "a.ass", Secondary: true}}}
	if err := c.Open(req); err != nil {
		t.Fatal(err)
	}

	first.put("track-list", []any{map[string]any{"id": int64(1), "type": "video", "selected": true}})
	first.put("current-vo", "gpu-next")
	first.put("video-out-params", map[string]any{"w": int64(1920)})
	first.events <- backendEvent{kind: backendLoaded} // before START_FILE, discarded
	first.events <- backendEvent{kind: backendStart, entry: 1}
	first.events <- backendEvent{kind: backendEnd, entry: 44, reason: 4} // stale playlist entry
	first.events <- backendEvent{kind: backendLoaded}
	first.events <- backendEvent{kind: backendRestart}
	s := waitSnapshot(t, c, func(s Snapshot) bool { return s.FirstFrameReady })
	if s.Generation != 1 || s.PlaylistEntryID != 1 || !s.Active || s.VideoOutput != "gpu-next" {
		t.Fatalf("first session: %+v", s)
	}
	id := waitFor(t, first.async)
	first.put("track-list", append(first.get("track-list").([]any), map[string]any{"id": int64(2), "type": "sub", "external": true}))
	first.events <- backendEvent{kind: backendCommandReply, reply: id}
	waitSnapshot(t, c, func(s Snapshot) bool { return s.SecondarySubID == 2 })

	if err := c.Open(OpenRequest{WID: 1, URL: "second.mkv", StartSeconds: 12, Paused: true}); err != nil {
		t.Fatal(err)
	}
	waitFor(t, first.closed)
	first.events <- backendEvent{kind: backendProperty, name: "time-pos", value: 999.0}  // old handle
	second.events <- backendEvent{kind: backendProperty, name: "time-pos", value: 888.0} // no START_FILE yet
	second.events <- backendEvent{kind: backendStart, entry: 9}
	s = waitSnapshot(t, c, func(s Snapshot) bool { return s.PlaylistEntryID == 9 })
	if s.Generation != 2 || !s.Paused || s.PositionSeconds != 12 || s.FirstFrameReady {
		t.Fatalf("second session: %+v", s)
	}
	if err := c.TogglePause(); err != nil {
		t.Fatal(err)
	}
	if c.Snapshot().Paused {
		t.Fatal("toggle did not update pause state")
	}
	if err := c.Stop(); err != nil {
		t.Fatal(err)
	}
	waitFor(t, second.closed)
	if s := c.Snapshot(); s.Active || !s.Ended || s.EndReason != EndStop {
		t.Fatalf("stopped: %+v", s)
	}
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
	if err := c.Open(req); !errors.Is(err, ErrClosed) {
		t.Fatalf("open after close: %v", err)
	}
}

func TestActorRecoveryIsBounded(t *testing.T) {
	type started struct {
		cfg backendConfig
		b   *fakeBackend
	}
	starts := make(chan started, 4)
	failures := make(chan Event, 1)
	c := newController(func(cfg backendConfig) (backend, error) {
		cfg.settings = cloneSettings(cfg.settings)
		b := newFake()
		starts <- started{cfg, b}
		return b, nil
	}, func(e Event) {
		if e.Kind == EventError {
			failures <- e
		}
	})
	t.Cleanup(func() { _ = c.Close() })
	if err := c.Open(OpenRequest{WID: 1, URL: "resume.mkv", Paused: true, AudioTrackID: 4}); err != nil {
		t.Fatal(err)
	}
	pass := waitFor(t, starts)
	pipeline := ColorPipelineConfig{DynamicRange: "sdr", ToneMapping: "spline", RangeBoost: "medium", ColorMode: "vivid", Deinterlace: true}
	adjust := VideoAdjust{Gamma: 2, Saturation: 10, Contrast: -2}
	if err := c.SetColorPipeline(pipeline); err != nil {
		t.Fatal(err)
	}
	if err := c.SetVideoAdjust(adjust); err != nil {
		t.Fatal(err)
	}
	if c.Snapshot().ColorPipeline != pipeline || pass.b.get("saturation") != "22" || pass.b.get("deinterlace") != true {
		t.Fatalf("pipeline or manual adjustments were lost: %+v", c.Snapshot().ColorPipeline)
	}
	pass.b.events <- backendEvent{kind: backendStart, entry: 1}
	pass.b.events <- backendEvent{kind: backendProperty, name: "time-pos", value: 23.75}
	pass.b.events <- backendEvent{kind: backendProperty, name: "aid", value: int64(4)}
	pass.b.events <- backendEvent{kind: backendLog, failure: classifyLog("vd", "D3D11 hardware decoding failed")}
	pass.b.events <- backendEvent{kind: backendEnd, entry: 1, reason: 4, code: -13}
	software := waitFor(t, starts)
	waitFor(t, pass.b.closed)
	if software.cfg.req.HWDec != "no" || software.cfg.vo != "gpu-next" || software.cfg.req.StartSeconds != 23.75 ||
		software.cfg.settings["aid"] != "4" || software.cfg.settings["pause"] != "yes" {
		t.Fatalf("software retry: %+v", software.cfg)
	}
	software.b.events <- backendEvent{kind: backendStart, entry: 3}
	software.b.events <- backendEvent{kind: backendEnd, entry: 3, reason: 4, code: -15}
	fallback := waitFor(t, starts)
	waitFor(t, software.b.closed)
	if fallback.cfg.vo != "gpu" || fallback.cfg.req.HWDec != "no" ||
		fallback.cfg.req.ColorPipeline != pipeline || fallback.cfg.adjust != adjust {
		t.Fatalf("VO retry: %+v", fallback.cfg)
	}
	fallback.b.events <- backendEvent{kind: backendStart, entry: 4}
	fallback.b.events <- backendEvent{kind: backendEnd, entry: 4, reason: 4, code: -15}
	e := waitFor(t, failures)
	waitFor(t, fallback.b.closed)
	if e.Err == nil || e.Snapshot.Generation != 1 || e.Snapshot.EndReason != EndError || e.Snapshot.Active {
		t.Fatalf("terminal error: %+v", e)
	}
	select {
	case extra := <-starts:
		t.Fatalf("unexpected retry: %+v", extra.cfg)
	default:
	}
}

func cloneSettings(src map[string]string) map[string]string {
	dst := make(map[string]string, len(src))
	for key, value := range src {
		dst[key] = value
	}
	return dst
}

func TestActorCanCloseFromCallbackAndAbortSubtitle(t *testing.T) {
	b := newFake()
	closed := make(chan error, 1)
	var c *Controller
	c = newController(func(backendConfig) (backend, error) { return b, nil }, func(e Event) {
		if e.Kind == EventFileLoaded {
			closed <- c.Close()
		}
	})
	t.Cleanup(func() { _ = c.Close() })
	err := c.Open(OpenRequest{WID: 1, URL: "slow-sub.mkv", ExternalSubURLs: []ExternalSub{{URL: "slow.ass"}}})
	if err != nil {
		t.Fatal(err)
	}
	b.events <- backendEvent{kind: backendStart, entry: 1}
	b.events <- backendEvent{kind: backendLoaded}
	async := waitFor(t, b.async)
	if err := waitFor(t, closed); err != nil {
		t.Fatal(err)
	}
	if aborted := waitFor(t, b.aborted); aborted != async {
		t.Fatalf("aborted %d, want %d", aborted, async)
	}
	waitFor(t, b.closed)
}
