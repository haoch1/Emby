package media

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"emby/internal/netx"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
)

func TestClientPrefixDetectionAndLibraryMetadata(t *testing.T) {
	var playedMarked atomic.Bool

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/emby/Users/AuthenticateByName":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"AccessToken": "tok-emby",
				"ServerId":    "srv-uuid",
				"User":        map[string]any{"Id": "u-42", "Name": "Alice"},
			})
		case "/emby/System/Info", "/emby/System/Info/Public":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"ServerName": "Polaris Emby",
				"Id":         "srv-uuid",
			})
		case "/emby/Users/u-42/Items/movie-1":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"Id":                "movie-1",
				"Name":              "花样年华",
				"Type":              "Movie",
				"ProductionYear":    2000,
				"CommunityRating":   9.2,
				"OfficialRating":    "PG",
				"Genres":            []string{"爱情", "剧情"},
				"RunTimeTicks":      58800000000,
				"ImageTags":         map[string]string{"Primary": "tag-p", "Logo": "tag-l"},
				"BackdropImageTags": []string{"tag-b"},
				"People": []map[string]any{
					{"Id": "p-1", "Name": "王家卫", "Role": "导演", "Type": "Director", "PrimaryImageTag": "pt-1"},
				},
				"Chapters": []map[string]any{
					{"Name": "Intro", "StartPositionTicks": 0},
					{"Name": "Main", "StartPositionTicks": 900_000_000},
					{"Name": "Ending Credits", "StartPositionTicks": 55_000_000_000},
				},
				"MediaSources": []map[string]any{
					{
						"Id":                 "ms-4k",
						"Name":               "4K HDR Remux",
						"Container":          "mkv",
						"Bitrate":            64000000,
						"SupportsDirectPlay": true,
						"MediaStreams": []map[string]any{
							{"Index": 0, "Type": "Video", "Codec": "hevc", "Width": 3840, "Height": 2160, "VideoRange": "HDR10", "BitDepth": 10},
							{"Index": 1, "Type": "Audio", "Codec": "aac", "Channels": 6, "ChannelLayout": "5.1"},
							{"Index": 2, "Type": "Subtitle", "Codec": "srt", "Language": "chi", "DisplayTitle": "简体中文", "IsDefault": true},
						},
					},
				},
			})
		case "/emby/Users/u-42/PlayedItems/movie-1":
			playedMarked.Store(r.Method == http.MethodPost)
			w.WriteHeader(http.StatusOK)
		case "/emby/Items/movie-1/Similar":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"Items": []map[string]any{
					{"Id": "movie-2", "Name": "2046", "Type": "Movie"},
				},
				"TotalRecordCount": 1,
			})
		case "/emby/Items/movie-1/PlaybackInfo":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"PlaySessionId": "ps-1",
				"MediaSources": []map[string]any{
					{
						"Id":                 "ms-4k",
						"Name":               "4K HDR Remux",
						"Container":          "mkv",
						"Bitrate":            64000000,
						"SupportsDirectPlay": true,
						"TranscodingUrl":     "/Videos/movie-1/master.m3u8?MediaSourceId=ms-4k",
						"MediaStreams": []map[string]any{
							{"Index": 0, "Type": "Video", "Codec": "hevc", "Width": 3840, "Height": 2160},
							{"Index": 1, "Type": "Audio", "Codec": "aac"},
							{"Index": 2, "Type": "Subtitle", "Codec": "srt", "Language": "chi", "IsDefault": true},
						},
					},
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	client := NewClient(netx.NewManager(netx.Policy{}))
	auth, err := client.Authenticate(context.Background(), srv.URL, "alice", "pass")
	if err != nil {
		t.Fatalf("Authenticate failed: %v", err)
	}
	if auth.AccessToken != "tok-emby" || auth.ServerName != "Polaris Emby" {
		t.Fatalf("unexpected auth result: %+v", auth)
	}

	ep := Endpoint{ServerID: "s1", ServerName: "Polaris", Address: srv.URL, UserID: auth.UserID, AccessToken: auth.AccessToken}
	detail, err := client.GetItemDetail(context.Background(), ep, "movie-1")
	item := detail.Item
	if err != nil {
		t.Fatalf("GetItem failed: %v", err)
	}
	if item.LogoImageURL != "/artwork/s1/movie-1/logo?maxWidth=560&tag=tag-l" {
		t.Fatalf("unexpected LogoImageURL: %q", item.LogoImageURL)
	}
	if len(detail.MediaSources) != 1 || detail.MediaSources[0].VideoRange != "HDR10" {
		t.Fatalf("unexpected media versions: %+v", detail.MediaSources)
	}

	if err := client.SetPlayed(context.Background(), ep, "movie-1", true); err != nil {
		t.Fatalf("SetPlayed failed: %v", err)
	}
	if !playedMarked.Load() {
		t.Fatal("expected POST PlayedItems")
	}

	sim, err := client.GetSimilarItems(context.Background(), ep, "movie-1", 10)
	if err != nil || len(sim) != 1 || sim[0].Name != "2046" {
		t.Fatalf("unexpected GetSimilarItems: %+v, err=%v", sim, err)
	}

	nativePlan, err := client.PlanPlayback(context.Background(), ep, "movie-1", PlaybackOptions{})
	if err != nil {
		t.Fatalf("PlanPlayback native: %v", err)
	}
	if nativePlan.PlayMethod != "DirectPlay" || nativePlan.IsHLS || len(nativePlan.Subtitles) != 1 || nativePlan.SkipIntroEnd == nil || *nativePlan.SkipIntroEnd != 90 {
		t.Fatalf("unexpected native plan: %+v", nativePlan)
	}
}

func TestSearchIncludesPeopleWithArtwork(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/System/Info/Public":
			_, _ = io.WriteString(w, `{}`)
		case "/Users/u-42/Items":
			if got := r.URL.Query().Get("IncludeItemTypes"); got != "Movie,Series,Episode,BoxSet,Video,Person" {
				t.Errorf("IncludeItemTypes = %q, want media types and Person", got)
				http.Error(w, "unexpected item types", http.StatusBadRequest)
				return
			}
			_, _ = io.WriteString(w, `{"Items":[{"Id":"p-1","Name":"Jane Doe","Type":"Person","ImageTags":{"Primary":"photo"}}],"TotalRecordCount":1}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	client := NewClient(netx.NewManager(netx.Policy{}))
	ep := Endpoint{ServerID: "s1", Address: srv.URL, UserID: "u-42"}
	page, err := client.Search(t.Context(), ep, "Jane Doe", 0, 20)
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != 1 || len(page.Items) != 1 {
		t.Fatalf("unexpected search results: %+v", page)
	}
	person := page.Items[0]
	if person.ID != "p-1" || person.Type != "Person" || person.PrimaryImageURL != "/artwork/s1/p-1/primary?maxWidth=480&tag=photo" {
		t.Fatalf("unexpected person result: %+v", person)
	}
}

func TestDecodeSubtitleTextPreservesNativeTimingAndGB18030(t *testing.T) {
	srtUTF8 := "1\n00:00:01,000 --> 00:00:03,500\n欢迎观看电影\n"
	gbRaw, err := io.ReadAll(transform.NewReader(bytes.NewBufferString(srtUTF8), simplifiedchinese.GB18030.NewEncoder()))
	if err != nil {
		t.Fatalf("encode GB18030: %v", err)
	}

	text, err := DecodeSubtitleText(gbRaw)
	if err != nil || text != srtUTF8 {
		t.Fatalf("decoded subtitle = %q, %v", text, err)
	}
}

func TestMapRawItemRestrictsUnplayedCountToContainers(t *testing.T) {
	client := NewClient(netx.NewManager(netx.Policy{}))
	ep := Endpoint{ServerID: "s1"}

	cases := []struct {
		itemType string
		want     int
	}{
		{"Series", 7},
		{"Season", 7},
		{"BoxSet", 7},
		{"Movie", 0},
		{"Episode", 0},
	}

	for _, tc := range cases {
		item := client.mapRawItem(ep, rawItemDTO{
			ID:   "id-" + tc.itemType,
			Name: tc.itemType,
			Type: tc.itemType,
			UserData: &rawUserDataDTO{
				UnplayedItemCount: 7,
			},
		})
		if item.UnplayedCount != tc.want {
			t.Errorf("type %s: got UnplayedCount=%d, want %d", tc.itemType, item.UnplayedCount, tc.want)
		}
	}
}

func TestArtworkURLFastPathMatchesQueryEscaping(t *testing.T) {
	if got := artworkURL("srv 1", "item/2", "primary", "tag+a b", 480); got != "/artwork/srv%201/item%2F2/primary?maxWidth=480&tag=tag%2Ba+b" {
		t.Fatalf("escaped artworkURL = %q", got)
	}
	if got := artworkURL("s1", "i1", "backdrop", "", 1280); got != "/artwork/s1/i1/backdrop?maxWidth=1280" {
		t.Fatalf("width-only artworkURL = %q", got)
	}
	if got := artworkURL("s1", "i1", "logo", "t1", 0); got != "/artwork/s1/i1/logo?tag=t1" {
		t.Fatalf("tag-only artworkURL = %q", got)
	}
	if got := artworkURL("s1", "i1", "thumb", "", 0); got != "/artwork/s1/i1/thumb" {
		t.Fatalf("bare artworkURL = %q", got)
	}
}
