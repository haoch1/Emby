//go:build windows && amd64

package mpv

import (
	"encoding/binary"
	"image"
	"image/color"
	"image/gif"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
	"unsafe"

	"emby/internal/gateway"
	"emby/internal/media"
	"emby/internal/netx"
	"golang.org/x/sys/windows"
)

func TestNativeLibmpvSmoke(t *testing.T) {
	path := os.Getenv("EMBY_TEST_LIBMPV_DLL")
	if path == "" {
		t.Skip("set EMBY_TEST_LIBMPV_DLL to the verified libmpv-2.dll")
	}
	t.Setenv("EMBY_LIBMPV_PATH", path)
	caps := Probe()
	if !caps.Available() {
		t.Fatalf("official libmpv failed to load: %+v", caps)
	}
	lib, _ := loadLibrary()
	req := OpenRequest{WID: 1, URL: makeWaveFile(t), Paused: true, AudioTrackID: -1,
		Volume: 65, Headers: map[string]string{"X-Test": "one,two\\three"}}
	req, options, err := prepare(req)
	if err != nil {
		t.Fatal(err)
	}
	options["ao"] = "null"
	b, err := lib.open(backendConfig{req: req, settings: options, vo: "gpu-next"})
	if err != nil {
		t.Fatal(err)
	}
	defer b.close()

	deadline := time.Now().Add(3 * time.Second)
	timedWait := false
	for time.Now().Before(deadline) {
		start := time.Now()
		if e := b.wait(0.025); e.kind == backendNone {
			if time.Since(start) < 10*time.Millisecond {
				t.Fatal("mpv_wait_event did not honor its double timeout")
			}
			timedWait = true
			break
		}
	}
	if !timedWait {
		t.Fatal("initial libmpv events never drained")
	}
	config, err := normalizeColorPipeline(ColorPipelineConfig{DynamicRange: "hdr", ToneMapping: "spline", RangeBoost: "medium", ColorMode: "vivid"})
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range colorPipelineOptions(config, VideoAdjust{}, "gpu-next") {
		if err := b.set(p.name, p.value); err != nil {
			t.Fatal(err)
		}
	}
	if err := b.command("loadfile", req.URL, "replace"); err != nil {
		t.Fatal(err)
	}
	var entry int64
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); {
		e := b.wait(0.025)
		switch e.kind {
		case backendStart:
			entry = e.entry
		case backendLoaded:
			tracks := parseTracks(b.get("track-list"), 0)
			if entry <= 0 || len(tracks) != 1 || tracks[0].Type != "audio" || asFloat(b.get("duration")) < 0.9 {
				t.Fatalf("unexpected audio properties: entry=%d tracks=%+v", entry, tracks)
			}
			return
		case backendEnd:
			t.Fatalf("load failed: %+v", e)
		}
	}
	t.Fatal("official DLL did not load local WAV")
}

func makeWaveFile(t *testing.T) string {
	t.Helper()
	data := make([]byte, 44+16000)
	copy(data, "RIFF")
	binary.LittleEndian.PutUint32(data[4:], uint32(len(data)-8))
	copy(data[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(data[16:], 16)
	binary.LittleEndian.PutUint16(data[20:], 1)
	binary.LittleEndian.PutUint16(data[22:], 1)
	binary.LittleEndian.PutUint32(data[24:], 8000)
	binary.LittleEndian.PutUint32(data[28:], 16000)
	binary.LittleEndian.PutUint16(data[32:], 2)
	binary.LittleEndian.PutUint16(data[34:], 16)
	copy(data[36:], "data")
	binary.LittleEndian.PutUint32(data[40:], 16000)
	path := filepath.Join(t.TempDir(), "测试.wav")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestNativeVideoFirstFrame(t *testing.T) {
	path := os.Getenv("EMBY_TEST_LIBMPV_DLL")
	if path == "" || os.Getenv("EMBY_TEST_LIBMPV_VIDEO") != "1" {
		t.Skip("enable EMBY_TEST_LIBMPV_VIDEO on a Windows desktop with D3D11")
	}
	t.Setenv("EMBY_LIBMPV_PATH", path)
	host := nativeTestVideoWindow(t)
	c, err := NewController(nil)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	file := filepath.Join(t.TempDir(), "frames.gif")
	out, err := os.Create(file)
	if err != nil {
		t.Fatal(err)
	}
	palette := color.Palette{color.Black, color.White}
	first := image.NewPaletted(image.Rect(0, 0, 32, 24), palette)
	last := image.NewPaletted(first.Bounds(), palette)
	for i := range last.Pix {
		last.Pix[i] = 1
	}
	err = gif.EncodeAll(out, &gif.GIF{Image: []*image.Paletted{first, last}, Delay: []int{100, 100}, LoopCount: -1})
	if closeErr := out.Close(); err != nil || closeErr != nil {
		t.Fatalf("write video fixture: %v %v", err, closeErr)
	}
	var streamRequests, subtitleRequests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/System/Info/Public":
			_, _ = io.WriteString(w, `{"ServerName":"Test","Id":"fixture"}`)
		case "/Users/viewer/Items/movie":
			_, _ = io.WriteString(w, `{"Id":"movie","Name":"Fixture","Type":"Movie"}`)
		case "/Items/movie/PlaybackInfo":
			_, _ = io.WriteString(w, `{"MediaSources":[{"Id":"source","SupportsDirectPlay":true,"MediaStreams":[{"Index":2,"Type":"Subtitle","Codec":"srt","IsExternal":true,"DeliveryUrl":"/captions/primary.srt"}]}],"PlaySessionId":"session"}`)
		case "/captions/primary.srt":
			subtitleRequests.Add(1)
			if r.Header.Get("X-Emby-Token") != "test" {
				t.Error("subtitle request lost its credentials")
			}
			_, _ = io.WriteString(w, "1\n00:00:00,050 --> 00:00:01,900\n字幕测试\n")
		case "/Videos/movie/stream":
			streamRequests.Add(1)
			if r.Header.Get("X-Emby-Token") != "test" || r.URL.Query().Get("PlaySessionId") != "session" || r.URL.Query().Get("MediaSourceId") != "source" {
				t.Error("stream request lost its credentials or negotiated session")
				w.WriteHeader(http.StatusForbidden)
				return
			}
			http.ServeFile(w, r, file)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	manager := netx.NewManager(netx.Policy{ProxyMode: "direct"})
	ep := media.Endpoint{Address: server.URL, ServerID: "fixture", UserID: "viewer", AccessToken: "test"}
	plan, err := media.NewClient(manager).PlanPlayback(t.Context(), ep, "movie", media.PlaybackOptions{})
	if err != nil {
		t.Fatal(err)
	}
	gw, err := gateway.Start(manager)
	if err != nil {
		t.Fatal(err)
	}
	defer gw.Close()
	reg := gw.Register(plan, "off")
	if err := c.Open(OpenRequest{WID: host, URL: reg.StreamURL, HWDec: "no", Paused: true}); err != nil {
		t.Fatal(err)
	}
	s := waitSnapshot(t, c, func(s Snapshot) bool { return s.FirstFrameReady || s.Ended })
	if s.Ended || streamRequests.Load() == 0 || s.VideoOutput == "" || s.Telemetry.Width != 32 || s.Telemetry.Height != 24 {
		t.Fatalf("official DLL did not present a frame: %+v", s)
	}
	if subtitleRequests.Load() != 0 {
		t.Fatal("unused subtitle fetched before selection")
	}
	if err := c.AddExternalSub(ExternalSub{URL: reg.RawSubtitleURLs[2], Title: "Fixture caption", Language: "chi", Select: true}); err != nil {
		t.Fatal(err)
	}
	s = waitSnapshot(t, c, func(s Snapshot) bool { return s.PrimarySubID > 0 || s.Ended })
	for _, track := range s.Tracks {
		if track.ID == s.PrimarySubID && track.Type == "sub" && track.External && track.Title == "Fixture caption" && subtitleRequests.Load() == 1 {
			return
		}
	}
	t.Fatalf("native subtitle was not selected: %+v, requests %d", s.Tracks, subtitleRequests.Load())
}

func nativeTestVideoWindow(t *testing.T) uintptr {
	t.Helper()
	user32 := windows.NewLazySystemDLL("user32.dll")
	create := user32.NewProc("CreateWindowExW")
	destroy := user32.NewProc("DestroyWindow")
	getMessage := user32.NewProc("GetMessageW")
	dispatch := user32.NewProc("DispatchMessageW")
	postMessage := user32.NewProc("PostThreadMessageW")
	type window struct {
		handle uintptr
		thread uint32
		err    error
	}
	ready, done := make(chan window, 1), make(chan struct{})
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		defer close(done)
		name, _ := windows.UTF16PtrFromString("STATIC")
		handle, _, err := create.Call(0, uintptr(unsafe.Pointer(name)), 0, 0x80000000,
			0, 0, 320, 240, 0, 0, 0, 0)
		ready <- window{handle, windows.GetCurrentThreadId(), err}
		if handle == 0 {
			return
		}
		defer destroy.Call(handle)
		// MSG is 48 bytes on Win64 and requires pointer alignment.
		var msg [6]uintptr
		for {
			result, _, _ := getMessage.Call(uintptr(unsafe.Pointer(&msg[0])), 0, 0, 0)
			if int32(result) <= 0 {
				return
			}
			dispatch.Call(uintptr(unsafe.Pointer(&msg[0])))
		}
	}()
	w := waitFor(t, ready)
	if w.handle == 0 {
		t.Fatalf("create D3D11 fixture window: %v", w.err)
	}
	t.Cleanup(func() {
		postMessage.Call(uintptr(w.thread), 0x12, 0, 0) // WM_QUIT
		waitFor(t, done)
	})
	return w.handle
}
