package media

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"

	"emby/internal/netx"
	"emby/internal/store"
)

func TestDetailAndNativePlaybackExposeDomainMetadata(t *testing.T) {
	const source = `{"Id":"a","Name":"Version A","Container":"mkv","RunTimeTicks":90000000,"SupportsDirectPlay":true,
		"DirectStreamUrl":"/emby/Videos/episode/remux.mp4","TranscodingUrl":"/emby/Videos/episode/master.m3u8",
		"MediaStreams":[
			{"Index":0,"Type":"Video","Codec":"hevc","Width":3840,"Height":2160,"RealFrameRate":23.976,"VideoRangeType":"DOVI","ColorTransfer":"smpte2084","Profile":"Main 10","BitDepth":10,"BitRate":50000000},
			{"Index":1,"Type":"Audio","Codec":"truehd","Channels":8,"Language":"jpn","IsDefault":true},
			{"Index":2,"Type":"Subtitle","Codec":"ass","Language":"chi","DisplayTitle":"简体中文 forced","IsDefault":true,"IsForced":true},
			{"Index":3,"Type":"Subtitle","Codec":"hdmv_pgs_subtitle","Language":"zh-Hans","DisplayTitle":"简体"},
			{"Index":4,"Type":"Subtitle","Codec":"srt","Language":"eng","DisplayTitle":"English (SDH)","IsExternal":true,"DeliveryUrl":"/emby/sub.srt?api_key=secret"},
			{"Index":5,"Type":"Subtitle","Codec":"ass","Language":"eng","DisplayTitle":"English"},
			{"Index":6,"Type":"Subtitle","Codec":"ass","Language":"chi","DisplayTitle":"繁體中文"}]}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/emby/System/Info", "/emby/System/Info/Public":
			_, _ = io.WriteString(w, `{"ProductName":"Emby"}`)
		case "/emby/Users/user/Items/episode":
			_, _ = fmt.Fprintf(w, `{"Id":"episode","Type":"Episode","Name":"Episode","OriginalTitle":"原題","CriticRating":94,
				"TmdbRating":8.3,"ImdbRating":8.4,"TmdbVoteCount":17,"ProviderIds":{"Imdb":"tt123","Tmdb":"456"},
				"PremiereDate":"2026-11-26","ParentIndexNumber":2,"IndexNumber":3,"SeriesName":"Show","ChildCount":2,
				"ParentLogoItemId":"parent","ParentLogoImageTag":"logo","ImageTags":{"Thumb":"thumb"},
				"People":[{"Id":"actor","Name":"Actor","PrimaryImageTag":"person"}],
				"Chapters":[{"Name":"Opening","StartPositionTicks":0,"ImageTag":"chapter"}],
				"Similar":[{"Id":"related","Name":"Related","Type":"Episode"}],"MediaSources":[%s]}`, source)
		case "/emby/Items/episode/PlaybackInfo":
			if ua := r.Header.Get("User-Agent"); ua == "" || strings.Contains(ua, "Go-http-client") {
				t.Errorf("unexpected User-Agent: %q", ua)
			}
			var payload map[string]json.RawMessage
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				t.Error(err)
			}
			if !strings.Contains(string(payload["DeviceProfile"]), "DirectPlayProfiles") || !strings.Contains(string(payload["DeviceProfile"]), "SubtitleProfiles") || string(payload["IsPlayback"]) != "true" {
				t.Errorf("missing original-media negotiation: %s", payload)
			}
			if string(payload["EnableTranscoding"]) != "false" {
				t.Errorf("expected EnableTranscoding=false, got %s", payload["EnableTranscoding"])
			}
			_, _ = fmt.Fprintf(w, `{"PlaySessionId":"play","MediaSources":[%s]}`, source)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	ctx := context.Background()
	client := NewClient(netx.NewManager(netx.Policy{ProxyMode: "direct"}))
	ep := Endpoint{Address: server.URL, ServerID: "server", UserID: "user", AccessToken: "token"}
	detail, err := client.GetItemDetail(ctx, ep, "episode")
	item := detail.Item
	streams := detail.MediaSources[0].MediaStreams
	if err != nil {
		t.Fatal(err)
	}
	if item.OriginalTitle != "原題" || item.CriticRating != 94 || detail.ExternalIDs["Imdb"] != "tt123" ||
		item.TMDBRating != 8.3 || item.IMDbRating != 8.4 ||
		len(streams) != 7 || streams[0].BitDepth != 10 || streams[0].FPS != 23.976 ||
		streams[0].VideoRangeType != "DOVI" || streams[4].DeliveryURL != "/emby/sub.srt" ||
		!strings.Contains(item.ThumbImageURL, "/thumb?") || !strings.Contains(item.LogoImageURL, "parent/logo") ||
		len(detail.Chapters) != 1 || !strings.Contains(detail.Chapters[0].ImageURL, "chapter-0") ||
		len(detail.People) != 1 || detail.People[0].PrimaryImageURL == "" || len(detail.Similar) != 1 {
		t.Fatalf("item metadata: %+v", item)
	}
	native, err := client.PlanPlayback(ctx, ep, "episode", PlaybackOptions{ExplicitSourceID: "a"})
	if err != nil {
		t.Fatal(err)
	}
	if native.PlayMethod != "DirectPlay" || native.EpisodeCode != "S02E03" || native.PrimarySubIndex != 3 || native.SecondarySubIndex != 5 ||
		native.MediaSourceID != "a" || len(native.AudioTracks) != 1 || len(native.Chapters) != 1 ||
		!strings.Contains(native.UpstreamURL, "/emby/Videos/episode/stream.mkv") {
		t.Fatalf("native plan %+v", native)
	}
	if native.Version.HDRLabel != "Dolby Vision" || native.Version.ResolutionLabel != "4K" || native.Subtitles[1].Format != "sup" {
		t.Fatalf("native metadata: %+v", native)
	}
	off := -2
	noSub, err := client.PlanPlayback(ctx, ep, "episode", PlaybackOptions{ExplicitSourceID: "a", SubtitleIndex: &off})
	if err != nil || noSub.PrimarySubIndex != -2 || noSub.SecondarySubIndex != -1 {
		t.Fatalf("explicit no subtitles: %+v %v", noSub, err)
	}

}

func TestServerLineMeasuresLatencyOnlyAndCancels(t *testing.T) {
	var mediaTouched atomic.Bool
	var infoHits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/System/Info/Public":
			if r.Header.Get("X-Emby-Token") != "" {
				t.Error("line probe sent credentials")
			}
			infoHits.Add(1)
			_, _ = io.WriteString(w, `{"ServerName":"Test"}`)
		case "/Users/user/Items", "/Videos/item/stream.mp4":
			mediaTouched.Store(true)
			http.Error(w, "unexpected media probe", http.StatusInternalServerError)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	client := NewClient(netx.NewManager(netx.Policy{ProxyMode: "direct"}))
	ep := Endpoint{Address: server.URL, UserID: "user", AccessToken: "access"}
	result, err := client.TestServerLine(context.Background(), ep, "line")
	if err != nil || result.ID != "line" || result.Error != "" || result.LatencyMs <= 0 || mediaTouched.Load() || infoHits.Load() != 1 {
		t.Fatalf("line result %+v, %v mediaTouched=%v infoHits=%d", result, err, mediaTouched.Load(), infoHits.Load())
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if result, err := client.TestServerLine(ctx, ep, "line"); err != context.Canceled || result.Error == "" {
		t.Fatalf("cancelled line %+v %v", result, err)
	}
}

func TestGetHomeDataScopesHiddenLibrariesPerServer(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/Users/user/Views":
			_, _ = io.WriteString(w, `{"Items":[{"Id":"lib-1","Name":"Movies"},{"Id":"lib-2","Name":"Series"}]}`)
		case "/Users/user/Items/Resume":
			_, _ = io.WriteString(w, `{"Items":[]}`)
		case "/Users/user/Items/Latest":
			parentID, _ := url.QueryUnescape(r.URL.Query().Get("ParentId"))
			_, _ = fmt.Fprintf(w, `[{"Id":"item-%s","Name":"Item %s","Type":"Movie"}]`, parentID, parentID)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := NewClient(netx.NewManager(netx.Policy{ProxyMode: "direct"}))
	prefs := store.Preferences{HiddenLibraryIDs: []string{"srv-a:lib-1", "lib-legacy"}}

	homeA, err := client.GetHomeData(context.Background(), Endpoint{Address: server.URL, ServerID: "srv-a", UserID: "user", AccessToken: "token"}, store.ServerProfile{ID: "srv-a"}, prefs)
	if err != nil || len(homeA.Libraries) != 1 || homeA.Libraries[0].ID != "lib-2" || len(homeA.LatestShelves) != 1 || homeA.LatestShelves[0].LibraryID != "lib-2" {
		t.Fatalf("srv-a home unexpected: %+v, %v", homeA, err)
	}

	homeB, err := client.GetHomeData(context.Background(), Endpoint{Address: server.URL, ServerID: "srv-b", UserID: "user", AccessToken: "token"}, store.ServerProfile{ID: "srv-b"}, prefs)
	if err != nil || len(homeB.Libraries) != 2 {
		t.Fatalf("srv-b home unexpected: %+v, %v", homeB, err)
	}

	legacyPrefs := store.Preferences{HiddenLibraryIDs: []string{"lib-1"}}
	homeLegacy, err := client.GetHomeData(context.Background(), Endpoint{Address: server.URL, ServerID: "srv-b", UserID: "user", AccessToken: "token"}, store.ServerProfile{ID: "srv-b"}, legacyPrefs)
	if err != nil || len(homeLegacy.Libraries) != 1 || homeLegacy.Libraries[0].ID != "lib-2" {
		t.Fatalf("legacy hidden library fallback failed: %+v, %v", homeLegacy, err)
	}
}

func TestParseServerTextImportsDonbyLinksJSONAndClipboard(t *testing.T) {
	const clipboard = `📛【服务器名称】：北极星
用户名：viewer
密码：a:b c
端口：8096
地址：nas.example.test
公网线路：https://backup.example.test/proxy/emby/web/index.html
IPv6 线路：http://[::1]:8096/emby`
	hint, err := ParseServerText(clipboard)
	if err != nil || hint.Name != "北极星" || hint.Username != "viewer" || hint.Password != "a:b c" ||
		hint.Address != "http://nas.example.test:8096" || hint.Port != 8096 || len(hint.Lines) != 3 ||
		!hint.Lines[0].Primary || hint.Lines[1].Address != "https://backup.example.test/proxy" || hint.Lines[2].Address != "http://[::1]:8096" {
		t.Fatalf("clipboard import: %+v, %v", hint, err)
	}
	for _, raw := range []string{
		`donby://import?type=jellyfin&address=https%3A%2F%2Fplay.example.test%2Femby&token=abc&userId=viewer&address1=https%3A%2F%2Fbackup.example.test&address1name=Backup`,
		`{"type":"jellyfin","address":"https://play.example.test/emby?api_key=abc&userid=viewer","backupLines":[{"name":"Backup","url":"https://backup.example.test"}]}`,
	} {
		hint, err := ParseServerText(raw)
		if err != nil || hint.ServerType != "jellyfin" || hint.Address != "https://play.example.test" ||
			hint.AccessToken != "abc" || hint.UserID != "viewer" || len(hint.Lines) != 2 || hint.Lines[1].Name != "Backup" {
			t.Fatalf("structured import: %+v, %v", hint, err)
		}
	}
	if _, err := ParseServerText("没有服务器地址"); err == nil {
		t.Fatal("accepted text with no server address")
	}
}

func TestPlaybackSkipMarkersFromEmbyChaptersAndJellyfinSegments(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/System/Info/Public":
			_, _ = io.WriteString(w, `{"ProductName":"Jellyfin"}`)
		case "/MediaSegments/episode":
			if !strings.Contains(r.Header.Get("Authorization"), `Token="token"`) {
				t.Error("missing MediaBrowser authorization")
			}
			_, _ = io.WriteString(w, `{"Items":[{"Type":"Intro","StartTicks":0,"EndTicks":600000000},{"Type":"Outro","StartTicks":5500000000,"EndTicks":6000000000}]}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer upstream.Close()
	c := NewClient(nil)
	chapters := []rawChapterDTO{
		{MarkerType: "CreditsStart", StartPositionTicks: 5_500_000_000},
		{MarkerType: "IntroEnd", StartPositionTicks: 600_000_000},
		{MarkerType: "IntroStart", StartPositionTicks: 0},
	}
	for _, tc := range []struct {
		kind     string
		chapters []rawChapterDTO
	}{{"emby", chapters}, {"jellyfin", nil}} {
		m := c.playbackMarkers(context.Background(), Endpoint{ServerType: tc.kind, Address: upstream.URL, AccessToken: "token"}, "episode", "Episode", tc.chapters, 600, PlaybackOptions{})
		if m.introStart == nil || *m.introStart != 0 || m.introEnd == nil || *m.introEnd != 60 || m.outroStart == nil || *m.outroStart != 550 {
			t.Fatalf("%s markers incorrect: %+v", tc.kind, m)
		}
	}
}
