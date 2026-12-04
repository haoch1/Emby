package media

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestEmbyExtendedVideoRange(t *testing.T) {
	for _, tc := range []struct{ videoType, subtype, label string }{
		{"DolbyVision", "DoviProfile81", "Dolby Vision"},
		{"Hdr10Plus", "Hdr10Plus0", "HDR10+"},
		{"HyperLogGamma", "HyperLogGamma", "HLG"},
		{"None", "DoviProfile50", "Dolby Vision"},
	} {
		raw, _ := json.Marshal(map[string]string{"Type": "Video", "ExtendedVideoType": tc.videoType, "ExtendedVideoSubType": tc.subtype})
		var stream rawStreamDTO
		if err := json.Unmarshal(raw, &stream); err != nil {
			t.Fatal(err)
		}
		source := mapMediaSource(rawMediaSourceDTO{MediaStreams: []rawStreamDTO{stream}})
		if source.HDRLabel != tc.label || source.VideoRangeType == "" || source.MediaStreams[0].VideoRangeType != source.VideoRangeType {
			t.Fatalf("%s %s: source %+v", tc.videoType, tc.subtype, source)
		}
	}
}

func TestPlaybackURLBehindReverseProxy(t *testing.T) {
	const base = "https://example.test/proxy/emby"
	for _, path := range []string{"/proxy/emby/Videos/x?sig=abc%2Bxyz", "/emby/Videos/x?sig=abc%2Bxyz", "/Videos/x?sig=abc%2Bxyz"} {
		if got := resolveRelativeUpstream(base, path); got != base+"/Videos/x?sig=abc%2Bxyz" {
			t.Fatalf("%s became %s", path, got)
		}
	}
}

func TestPlanPlaybackUsesSingleItemContractAndFreshNegotiation(t *testing.T) {
	var requests atomic.Int32
	client, ep := libraryFixture(t, func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		switch r.URL.Path {
		case "/Users/u/Items/e":
			if r.Method != http.MethodGet || r.URL.RawQuery != "" {
				http.Error(w, "unsupported single-item parameters", http.StatusBadRequest)
				return
			}
			io.WriteString(w, `{"Id":"e","Type":"Episode","SeriesId":"show","ParentIndexNumber":2,"IndexNumber":4,"SeriesPrimaryImageTag":"cover",
			"UserData":{"PlaybackPositionTicks":120000000},"MediaSources":[{"Id":"v","Container":"mkv","RunTimeTicks":600000000,
			"MediaStreams":[{"Index":2,"Type":"Audio","Codec":"aac"}]}]}`)
		case "/Items/e/PlaybackInfo":
			if r.Method != http.MethodPost || r.URL.Query().Get("UserId") != "u" {
				t.Errorf("unexpected negotiation %s %s", r.Method, r.URL)
			}
			io.WriteString(w, `{"PlaySessionId":"live","MediaSources":[{"Id":"v","SupportsDirectPlay":true}]}`)
		default:
			t.Errorf("unexpected startup request %s", r.URL)
		}
	})
	plan, err := client.PlanPlayback(t.Context(), ep, "e", PlaybackOptions{})
	if err != nil || requests.Load() != 2 || plan.StartSeconds != 12 || plan.PlaySessionID != "live" ||
		plan.EpisodeCode != "S02E04" || !strings.Contains(plan.PosterURL, "/show/primary?") ||
		len(plan.MediaStreams) != 1 || len(plan.Version.MediaStreams) != 1 || plan.AudioIndex != 2 {
		t.Fatalf("unexpected playback plan after %d requests: %+v, %v", requests.Load(), plan, err)
	}
}

func TestDirectHLSUsesChosenSourceMetadata(t *testing.T) {
	for _, tc := range []struct {
		path, fields string
		want         bool
	}{
		{"/stream", `"Container":"hls,applehttp"`, true},
		{"/stream.hls", `"Container":"HLS"`, true},
		{"/stream", `"MimeType":"application/vnd.apple.mpegurl; charset=utf-8"`, true},
		{"/master.M3U", `"Container":"mkv"`, true},
		{"/stream.mp4", `"Container":"hls"`, false},
		{"/stream", `"Container":"mp4","TranscodingSubProtocol":"hls","TranscodingContainer":"hls","TranscodingUrl":"/transcode.m3u8"`, false},
		{"/stream", `"Protocol":"Http","Path":"/other.m3u8"`, false},
	} {
		var source rawMediaSourceDTO
		if err := json.Unmarshal([]byte("{"+tc.fields+"}"), &source); err != nil {
			t.Fatal(err)
		}
		if got := directStreamIsHLS(tc.path, source); got != tc.want {
			t.Errorf("direct %s %s: IsHLS=%t, want %t", tc.path, tc.fields, got, tc.want)
		}
	}
}

func TestNegotiatedSubtitleDeliveryFormat(t *testing.T) {
	const wire = `{"Id":"source","MediaStreams":[
		{"Type":"Subtitle","Index":1,"Codec":"subrip","DeliveryFormat":"webvtt","DeliveryUrl":"/captions/one"},
		{"Type":"Subtitle","Index":2,"Codec":"subrip","DeliveryUrl":"/captions/file.ass?sig=123"},
		{"Type":"Subtitle","Index":3,"Codec":"pgssub"},
		{"Type":"Subtitle","Index":4,"Codec":"srt","DeliveryFormat":"unsupported"}
	]}`
	var source rawMediaSourceDTO
	if err := json.Unmarshal([]byte(wire), &source); err != nil {
		t.Fatal(err)
	}
	tracks := extractUpstreamSubtitles("https://example.test/emby", "movie", source, 1)
	if len(tracks) != 3 || tracks[0].Format != "vtt" || tracks[1].Format != "ass" || tracks[2].Format != "sup" {
		t.Fatalf("wrong subtitle formats: %+v", tracks)
	}
}

func TestPlaybackRequiresAnAllowedNegotiatedSource(t *testing.T) {
	for _, tc := range []struct {
		name     string
		code     int
		reply    string
		wantPath string
	}{
		{"forbidden", 403, "", ""},
		{"rate limited", 429, "", ""},
		{"empty sources", 200, `{"MediaSources":[]}`, ""},
		{"concurrent stream limit", 200, `{"ErrorCode":"RateLimitExceeded","MediaSources":[{"Id":"current","SupportsDirectPlay":true}]}`, ""},
		{"all methods disabled", 200, `{"MediaSources":[{"Id":"current","DirectStreamUrl":"/unauthorized"}]}`, ""},
		{"transcode only", 200, `{"MediaSources":[{"Id":"current","SupportsTranscoding":true,"TranscodingUrl":"/transcode.m3u8"}]}`, ""},
		{"negotiated CDN URL", 200, `{"MediaSources":[{"Id":"current","SupportsDirectPlay":true,"SupportsDirectStream":true,"DirectStreamUrl":"/signed/video.mkv?sig=abc"}]}`, "/signed/video.mkv?sig=abc"},
		{"negotiated static URL", 200, `{"PlaySessionId":"negotiated-session","MediaSources":[{"Id":"current","SupportsDirectPlay":true}]}`, "/Videos/episode/stream?MediaSourceId=current&PlaySessionId=negotiated-session&Static=true"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var details, plans atomic.Int32
			up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/System/Info/Public":
					_, _ = io.WriteString(w, `{"ServerName":"Test","Id":"upstream"}`)
				case "/Users/user/Items/episode":
					details.Add(1)
					_, _ = io.WriteString(w, `{"Id":"episode","SeriesId":"series","MediaSources":[{"Id":"metadata-source","SupportsDirectPlay":true}]}`)
				case "/Items/episode/PlaybackInfo":
					plans.Add(1)
					w.WriteHeader(tc.code)
					_, _ = io.WriteString(w, tc.reply)
				default:
					t.Errorf("unexpected upstream request %s", r.URL.Path)
					http.NotFound(w, r)
				}
			}))
			defer up.Close()
			client := NewClient(nil)
			client.prefixes.Store(up.URL, "")
			var series string
			plan, err := client.PlanPlayback(t.Context(), Endpoint{Address: up.URL, UserID: "user"}, "episode", PlaybackOptions{
				ApplySeriesDefaults: func(id string, _ *PlaybackOptions) { series = id },
			})
			if series != "series" || details.Load() != 1 || plans.Load() != 1 {
				t.Fatalf("series defaults %q, item requests %d, negotiations %d", series, details.Load(), plans.Load())
			}
			if tc.wantPath == "" {
				if err == nil || plan.UpstreamURL != "" {
					t.Fatalf("denied playback produced plan: %+v", plan)
				}
			} else if err != nil || strings.TrimPrefix(plan.UpstreamURL, up.URL) != tc.wantPath || plan.Headers.Get("Accept") != "*/*" {
				t.Fatalf("negotiation got %q, %v", plan.UpstreamURL, err)
			}
		})
	}
}
