package gateway

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"emby/internal/media"
	"emby/internal/netx"
)

func TestGatewayRange302ScrubsAuthAndConvertsSubtitle(t *testing.T) {
	mediaBytes := bytes.Repeat([]byte("M"), 65536)
	var cdnGotAuth atomic.Bool

	cdn := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Emby-Token") != "" || r.Header.Get("Authorization") != "" {
			cdnGotAuth.Store(true)
		}
		if r.Header.Get("Range") == "" {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(mediaBytes)
			return
		}
		var start, end int64
		_, _ = fmt.Sscanf(r.Header.Get("Range"), "bytes=%d-%d", &start, &end)
		if end >= int64(len(mediaBytes)) {
			end = int64(len(mediaBytes)) - 1
		}
		w.Header().Set("Accept-Ranges", "bytes")
		w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, len(mediaBytes)))
		w.WriteHeader(http.StatusPartialContent)
		_, _ = w.Write(mediaBytes[start : end+1])
	}))
	defer cdn.Close()

	embySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/stream":
			http.Redirect(w, r, cdn.URL+"/asset.mp4", http.StatusFound)
		case "/sub.srt":
			if r.Header.Get("X-Emby-Token") != "tok-1" {
				http.Error(w, "missing token", http.StatusUnauthorized)
				return
			}
			_, _ = io.WriteString(w, "1\n00:00:01,000 --> 00:00:02,000\n测试字幕\n")
		case "/master.m3u8":
			w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
			_, _ = io.WriteString(w, "#EXTM3U\n#EXTINF:4.0,\nseg0.ts\n")
		default:
			http.NotFound(w, r)
		}
	}))
	defer embySrv.Close()

	mgr := netx.NewManager(netx.Policy{Enable302Cache: true, TurboEnabled: true, TurboConcurrency: 2})
	gw, err := Start(mgr)
	if err != nil {
		t.Fatalf("gateway Start: %v", err)
	}
	defer gw.Close()

	reg := gw.Register(media.PlaybackPlan{
		ItemID:      "it-1",
		UpstreamURL: embySrv.URL + "/stream",
		Headers:     http.Header{"X-Emby-Token": {"tok-1"}},
		Version:     media.MediaSourceInfo{Container: "mp4"},
		Subtitles: []media.UpstreamSubtitle{
			{Index: 2, Title: "中文", Language: "chi", Format: "srt", UpstreamURL: embySrv.URL + "/sub.srt", Headers: http.Header{"X-Emby-Token": {"tok-1"}}},
		},
	}, "s2t")

	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, reg.StreamURL, nil)
	req.Header.Set("Range", "bytes=0-1023")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("range GET failed: %v", err)
	}
	got, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusPartialContent || len(got) != 1024 {
		t.Fatalf("expected 206 with 1024 bytes, got status=%d len=%d", resp.StatusCode, len(got))
	}
	if cdnGotAuth.Load() {
		t.Fatal("CDN leaked Emby auth headers")
	}

	subResp, err := http.Get(reg.RawSubtitleURLs[2])
	if err != nil {
		t.Fatalf("subtitle GET failed: %v", err)
	}
	subBytes, _ := io.ReadAll(subResp.Body)
	subResp.Body.Close()
	if !strings.Contains(string(subBytes), "00:00:01,000") || !strings.Contains(string(subBytes), "測試字幕") {
		t.Fatalf("unexpected converted native subtitle: %q", string(subBytes))
	}

	// Verify HLS rewrite preserves loopback token proxy.
	hlsReg := gw.Register(media.PlaybackPlan{
		ItemID:      "it-2",
		IsHLS:       true,
		UpstreamURL: embySrv.URL + "/master.m3u8",
		Headers:     http.Header{"X-Emby-Token": {"tok-1"}},
	}, "off")
	hlsResp, err := http.Get(hlsReg.StreamURL)
	if err != nil {
		t.Fatalf("hls GET failed: %v", err)
	}
	hlsBody, _ := io.ReadAll(hlsResp.Body)
	hlsResp.Body.Close()
	if !strings.Contains(string(hlsBody), "/hls/proxy?u=") {
		t.Fatalf("expected rewritten HLS segment URL, got %q", string(hlsBody))
	}
}
