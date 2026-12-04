package gateway

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"emby/internal/media"
	"emby/internal/netx"
)

func TestFailedFirstRangeChunkReturnsBadGateway(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Range") == "bytes=0-0" {
			w.Header().Set("Content-Range", "bytes 0-0/65536")
			w.WriteHeader(http.StatusPartialContent)
			_, _ = io.WriteString(w, "X")
			return
		}
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
	}))
	defer upstream.Close()
	gw, err := Start(netx.NewManager(netx.Policy{TurboEnabled: true, TurboConcurrency: 2}))
	if err != nil {
		t.Fatal(err)
	}
	defer gw.Close()
	session := gw.Register(media.PlaybackPlan{UpstreamURL: upstream.URL}, "off")
	req, err := http.NewRequest(http.MethodGet, session.StreamURL, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Range", "bytes=0-99")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil || resp.StatusCode != http.StatusBadGateway || resp.Header.Get("Content-Range") != "" ||
		!strings.Contains(string(body), "upstream range unavailable") {
		t.Fatalf("range status %d headers %v body %q %v", resp.StatusCode, resp.Header, string(body), err)
	}
}

func TestDeniedProbeDoesNotRepeatStreamRequest(t *testing.T) {
	for _, status := range []int{401, 403, 429, 503} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			var requests atomic.Int32
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests.Add(1)
				if r.Header.Get("Range") != "bytes=0-0" {
					t.Error("unexpected media request after probe")
				}
				w.Header().Set("Retry-After", "180")
				w.WriteHeader(status)
			}))
			defer upstream.Close()
			gw, err := Start(netx.NewManager(netx.Policy{Enable302Cache: true}))
			if err != nil {
				t.Fatal(err)
			}
			defer gw.Close()
			reg := gw.Register(media.PlaybackPlan{UpstreamURL: upstream.URL}, "off")
			resp, err := http.Get(reg.StreamURL)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			if requests.Load() != 1 || resp.StatusCode != status || resp.Header.Get("Retry-After") != "180" {
				t.Fatalf("requests %d, status %d, headers %v", requests.Load(), resp.StatusCode, resp.Header)
			}
		})
	}
}

func TestRangePlaylistIsRewrittenBeforeReachingPlayer(t *testing.T) {
	source := "#EXTM3U\n#EXTINF:2,\nsegment.ts"
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Range") != "" {
			t.Error("unexpected byte range on playlist")
		}
		w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
		w.Header().Set("Content-Range", fmt.Sprintf("bytes 0-%d/%d", len(source)-1, len(source)))
		w.WriteHeader(http.StatusPartialContent)
		_, _ = io.WriteString(w, source)
	}))
	defer up.Close()
	gw, err := Start(nil)
	if err != nil {
		t.Fatal(err)
	}
	defer gw.Close()
	reg := gw.Register(media.PlaybackPlan{UpstreamURL: up.URL + "/playlist", IsHLS: true}, "off")
	req, err := http.NewRequest(http.MethodGet, reg.StreamURL, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Range", "bytes=0-")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	b, err := io.ReadAll(res.Body)
	if err != nil || res.StatusCode != 200 || !strings.Contains(string(b), gw.BaseURL()+"/s/") || strings.Contains(string(b), "segment.ts") {
		t.Fatalf("playlist status %d: %q, %v", res.StatusCode, b, err)
	}
}

func TestStaticEmbyStreamServesRedirectedHLS(t *testing.T) {
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/Videos/item/stream":
			http.Redirect(w, r, "/cdn/master", http.StatusFound)
		case "/cdn/master":
			w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
			_, _ = io.WriteString(w, "#EXTM3U\n#EXTINF:2,\nfirst.ts")
		case "/cdn/first.ts":
			_, _ = io.WriteString(w, "first segment")
		default:
			http.NotFound(w, r)
		}
	}))
	defer up.Close()
	gw, err := Start(nil)
	if err != nil {
		t.Fatal(err)
	}
	defer gw.Close()
	reg := gw.Register(media.PlaybackPlan{UpstreamURL: up.URL + "/Videos/item/stream"}, "off")
	lines := strings.Split(string(getBody(t, reg.StreamURL, 200)), "\n")
	if len(lines) != 3 || !strings.HasPrefix(lines[2], gw.BaseURL()+"/s/") {
		t.Fatalf("unproxied playlist %q", lines)
	}
	if got := string(getBody(t, lines[2], 200)); got != "first segment" {
		t.Fatal(got)
	}
}

func TestKnownHLSWithoutExtensionOrMIME(t *testing.T) {
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/octet-stream")
		switch r.URL.Path {
		case "/Users/u/Items/item":
			io.WriteString(w, `{"Id":"item","Type":"Movie"}`)
		case "/Items/item/PlaybackInfo":
			io.WriteString(w, `{"PlaySessionId":"fixture","MediaSources":[{"Id":"v","Container":"hls","SupportsDirectStream":true,"DirectStreamUrl":"/entry"}]}`)
		case "/entry":
			http.Redirect(w, r, "/cdn/manifest", http.StatusFound)
		case "/cdn/manifest":
			io.WriteString(w, "#EXTM3U\n#EXTINF:2,\nsegment.ts")
		case "/cdn/segment.ts":
			io.WriteString(w, "video")
		default:
			http.NotFound(w, r)
		}
	}))
	defer up.Close()
	gw, err := Start(nil)
	if err != nil {
		t.Fatal(err)
	}
	defer gw.Close()
	prefix := ""
	plan, err := media.NewClient(nil).PlanPlayback(t.Context(), media.Endpoint{Address: up.URL, UserID: "u", APIPrefix: &prefix}, "item", media.PlaybackOptions{})
	if err != nil || !plan.IsHLS || plan.PlayMethod != "DirectStream" {
		t.Fatalf("HLS negotiation failed: %+v, %v", plan, err)
	}
	session := gw.Register(plan, "off")
	lines := strings.Split(string(getBody(t, session.StreamURL, http.StatusOK)), "\n")
	if len(lines) != 3 || !strings.HasPrefix(lines[2], gw.BaseURL()+"/s/") {
		t.Fatalf("gateway returned unresolved media links: %v", lines)
	}
	if got := string(getBody(t, lines[2], http.StatusOK)); got != "video" {
		t.Fatalf("wrong segment: %q", got)
	}
}

func TestExtensionlessPlaylistDiscoveredByPartialRange(t *testing.T) {
	const manifest = "#EXTM3U\n#EXTINF:2,\nsegment.ts"
	var requests atomic.Int32
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
		http.ServeContent(w, r, "entry", time.Time{}, strings.NewReader(manifest))
	}))
	defer up.Close()
	gw, err := Start(nil)
	if err != nil {
		t.Fatal(err)
	}
	defer gw.Close()
	session := gw.Register(media.PlaybackPlan{UpstreamURL: up.URL + "/entry"}, "off")
	req, err := http.NewRequest(http.MethodGet, session.StreamURL, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Range", "bytes=0-1")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil || resp.StatusCode != http.StatusOK || requests.Load() != 2 || !strings.Contains(string(body), gw.BaseURL()+"/s/") {
		t.Fatalf("partial manifest result: HTTP %d, requests=%d, body=%q, err=%v", resp.StatusCode, requests.Load(), body, err)
	}
}

func TestImportedRawSubtitlesPreserveASSAndApplyIndependentTiming(t *testing.T) {
	dir := t.TempDir()
	primary := filepath.Join(dir, "movie.ass")
	secondary := filepath.Join(dir, "movie.en.srt")
	raw := []byte("[Script Info]\r\nTitle: 测试\r\n[V4+ Styles]\r\n" +
		"Format: Name, Fontname, Fontsize, PrimaryColour, SecondaryColour, OutlineColour, BackColour, Bold, Italic, Underline, StrikeOut, ScaleX, ScaleY, Spacing, Angle, BorderStyle, Outline, Shadow, Alignment, MarginL, MarginR, MarginV, Encoding\r\n" +
		"Style: Default,Arial,20,&H00FFFFFF,&H00FFFFFF,&H00000000,&H00000000,0,0,0,0,100,100,0,0,1,2,1,2,10,10,10,1\r\n" +
		"[Events]\r\nFormat: Layer, Start, End, Style, Name, MarginL, MarginR, MarginV, Effect, Text\r\n" +
		`Dialogue: 0,0:00:01.00,0:00:02.00,Default,,0,0,0,,{\i1}测试\N字幕` + "\r\n")
	for path, content := range map[string][]byte{primary: raw, secondary: []byte("1\n00:00:03,000 --> 00:00:04,000\nEnglish\n")} {
		if err := os.WriteFile(path, content, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	gw, err := Start(nil)
	if err != nil {
		t.Fatal(err)
	}
	defer gw.Close()
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, "media") }))
	defer upstream.Close()
	session := gw.Register(media.PlaybackPlan{UpstreamURL: upstream.URL}, "s2t")
	online := media.RemoteSubtitleOption{ID: "english", Title: "Online", Language: "eng", Format: "srt"}
	if _, _, err := gw.RegisterProviderSubtitle(session.Token, online, []byte("<html>login</html>")); err == nil {
		t.Fatal("accepted a provider error page as subtitles")
	}
	cue := "1\n00:00:01,000 --> 00:00:02,000\nHello\n"
	loaded, onlineURL, err := gw.RegisterProviderSubtitle(session.Token, online, []byte(cue))
	if err != nil || loaded.Language != "eng" || string(getBody(t, onlineURL, http.StatusOK)) != cue {
		t.Fatalf("provider track: %+v %v", loaded, err)
	}
	if _, _, err := gw.RegisterLocalSubtitle(session.Token, filepath.Join(dir, "movie.mp4")); err == nil {
		t.Fatal("allowed a video path")
	}
	p, pURL, err := gw.RegisterLocalSubtitle(session.Token, primary)
	if err != nil {
		t.Fatal(err)
	}
	q, qURL, err := gw.RegisterLocalSubtitle(session.Token, secondary)
	if err != nil {
		t.Fatal(err)
	}
	original, err := gw.SubtitleRaw(context.Background(), session.Token, p.Index)
	if err != nil || !bytes.Equal(original, raw) {
		t.Fatal("source bytes changed")
	}
	if err := gw.SetSubtitleTiming(session.Token, p.Index, 1.25, 1); err != nil {
		t.Fatal(err)
	}
	if err := gw.SetSubtitleTiming(session.Token, q.Index, -.5, 1); err != nil {
		t.Fatal(err)
	}
	zh := getBody(t, pURL, http.StatusOK)
	if !strings.Contains(string(zh), "0:00:02.25") || !strings.Contains(string(zh), `{\i1}測試\N字幕`) {
		t.Fatalf("primary: %q", zh)
	}
	en := getBody(t, qURL, http.StatusOK)
	if !strings.Contains(string(en), "00:00:02,500") || !strings.Contains(string(en), "English") {
		t.Fatalf("secondary: %q", en)
	}
	gw.Unregister(session.Token)
	getBody(t, session.StreamURL, http.StatusNotFound)
	getBody(t, pURL, http.StatusNotFound)
}

func TestEmbyTranscodeRewritesRedirectedPlaylistAndChecksTargets(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/entry", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/broadcast/playlist.m3u8", http.StatusFound)
	})
	mux.HandleFunc("/broadcast/playlist.m3u8", func(w http.ResponseWriter, r *http.Request) {
		if r.UserAgent() != "Live Client" || r.Header.Get("X-Custom") != "channel-secret" {
			t.Errorf("playlist headers: %v", r.Header)
		}
		_, _ = io.WriteString(w, "#EXTM3U\n#EXT-X-KEY:METHOD=AES-128,URI=\"key\"\n#EXTINF:4,\nsegment.ts?token=secret")
	})
	mux.HandleFunc("/broadcast/segment.ts", func(w http.ResponseWriter, r *http.Request) {
		if r.UserAgent() != "Live Client" || r.Header.Get("X-Custom") != "channel-secret" || r.URL.Query().Get("token") != "secret" {
			t.Errorf("segment headers: %v", r.Header)
		}
		_, _ = io.WriteString(w, "segment")
	})
	mux.HandleFunc("/broadcast/key", func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, "key") })
	upstream := httptest.NewServer(mux)
	defer upstream.Close()
	gw, err := Start(nil)
	if err != nil {
		t.Fatal(err)
	}
	defer gw.Close()
	reg := gw.Register(media.PlaybackPlan{UpstreamURL: upstream.URL + "/entry", IsHLS: true,
		Headers: http.Header{"User-Agent": {"Live Client"}, "X-Custom": {"channel-secret"}}}, "off")
	playlist := string(getBody(t, reg.StreamURL, http.StatusOK))
	lines := strings.Split(playlist, "\n")
	if len(lines) != 4 || strings.Contains(playlist, "token=secret") || !strings.HasPrefix(lines[3], gw.BaseURL()) {
		t.Fatalf("playlist: %q", playlist)
	}
	if got := getBody(t, lines[3], http.StatusOK); string(got) != "segment" {
		t.Fatalf("segment: %q", got)
	}
	key := strings.TrimSuffix(strings.Split(lines[1], `URI="`)[1], `"`)
	if got := getBody(t, key, http.StatusOK); string(got) != "key" {
		t.Fatalf("key: %q", got)
	}
	target, err := url.Parse(lines[3])
	if err != nil {
		t.Fatal(err)
	}
	q := target.Query()
	q.Set("u", q.Get("u")+"AAAA")
	target.RawQuery = q.Encode()
	getBody(t, target.String(), http.StatusNotFound)
}

func TestRawPGSRangeIsBytePreserving(t *testing.T) {
	pgs := []byte{'P', 'G', 0, 0xFF, 0x11, 0x03}
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/octet-stream")
		http.ServeContent(w, r, "sample.sup", time.Time{}, bytes.NewReader(pgs))
	}))
	defer upstream.Close()
	gw, err := Start(nil)
	if err != nil {
		t.Fatal(err)
	}
	defer gw.Close()
	reg := gw.Register(media.PlaybackPlan{UpstreamURL: upstream.URL, Subtitles: []media.UpstreamSubtitle{{Index: 2, Format: "sup", UpstreamURL: upstream.URL}}}, "s2t")
	if !strings.HasSuffix(reg.RawSubtitleURLs[2], "/sub/"+reg.Token+"/2.raw") {
		t.Fatal("unexpected raw route")
	}
	request, err := http.NewRequest(http.MethodGet, reg.RawSubtitleURLs[2], nil)
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Range", "bytes=2-4")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	got, err := io.ReadAll(response.Body)
	if err != nil || response.StatusCode != http.StatusPartialContent || !bytes.Equal(got, pgs[2:5]) {
		t.Fatalf("PGS response: status %d, bytes %v, err %v", response.StatusCode, got, err)
	}
}

func TestCanceledSeekPreservesRedirectCache(t *testing.T) {
	var redirectHits atomic.Int32
	started := make(chan struct{})
	release := make(chan struct{})
	cdn := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Header.Get("Range") {
		case "bytes=0-0":
			w.Header().Set("Accept-Ranges", "bytes")
			w.Header().Set("Content-Range", "bytes 0-0/1024")
			w.WriteHeader(http.StatusPartialContent)
			_, _ = io.WriteString(w, "A")
		case "bytes=100-199":
			close(started)
			select {
			case <-r.Context().Done():
			case <-release:
			}
		default:
			w.Header().Set("Accept-Ranges", "bytes")
			w.Header().Set("Content-Range", "bytes 200-203/1024")
			w.WriteHeader(http.StatusPartialContent)
			_, _ = io.WriteString(w, "DATA")
		}
	}))
	defer cdn.Close()
	defer close(release)

	embySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		redirectHits.Add(1)
		http.Redirect(w, r, cdn.URL+"/movie.mp4", http.StatusFound)
	}))
	defer embySrv.Close()

	gw, err := Start(netx.NewManager(netx.Policy{Enable302Cache: true}))
	if err != nil {
		t.Fatal(err)
	}
	defer gw.Close()
	reg := gw.Register(media.PlaybackPlan{UpstreamURL: embySrv.URL + "/stream"}, "off")

	ctx, cancel := context.WithCancel(t.Context())
	req1, _ := http.NewRequestWithContext(ctx, http.MethodGet, reg.StreamURL, nil)
	req1.Header.Set("Range", "bytes=100-199")
	done := make(chan struct{})
	go func() {
		defer close(done)
		resp, err := http.DefaultClient.Do(req1)
		if err == nil {
			resp.Body.Close()
		}
	}()
	<-started
	cancel()
	<-done

	req2, _ := http.NewRequestWithContext(t.Context(), http.MethodGet, reg.StreamURL, nil)
	req2.Header.Set("Range", "bytes=200-203")
	resp, err := http.DefaultClient.Do(req2)
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil || string(body) != "DATA" {
		t.Fatalf("second range: status=%d body=%q err=%v", resp.StatusCode, body, err)
	}
	if hits := redirectHits.Load(); hits != 1 {
		t.Fatalf("canceled seek invalidated 302 redirect cache: got %d upstream redirect hits, want 1", hits)
	}
}

func getBody(t *testing.T, target string, status int) []byte {
	t.Helper()
	resp, err := http.Get(target)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil || resp.StatusCode != status {
		t.Fatal(fmt.Errorf("status %d want %d, body %q: %v", resp.StatusCode, status, body, err))
	}
	return body
}
