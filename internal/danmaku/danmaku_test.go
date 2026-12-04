package danmaku

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"sync/atomic"
	"testing"

	"emby/internal/netx"
)

func TestConfiguredSourceRootAndDenial(t *testing.T) {
	var calls atomic.Int32
	status := http.StatusOK
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.URL.Path != "/token/api/v2/search/episodes" {
			t.Errorf("unexpected request: %s", r.URL.Path)
		}
		if r.Header.Get("X-AppId") != "" {
			t.Error("official credentials sent to custom source")
		}
		w.WriteHeader(status)
		io.WriteString(w, `{"animes":[{"animeTitle":"A","episodes":[{"episodeId":"7","episodeTitle":"第1集"}]}]}`)
	}))
	defer server.Close()
	c := NewClient(nil)
	rows, err := c.Search(t.Context(), server.URL+"/token", "A", "1")
	if err != nil || len(rows) != 1 || calls.Load() != 1 {
		t.Fatalf("search %+v %v, calls=%d", rows, err, calls.Load())
	}
	status = http.StatusForbidden
	if _, err := c.Search(t.Context(), server.URL+"/token/api/v2/", "A", "1"); err == nil || calls.Load() != 2 {
		t.Fatalf("denied search %v, calls=%d", err, calls.Load())
	}
	if matchesEpisode("第11集", "1") || !matchesEpisode("S01E01 试播", "1") {
		t.Fatal("episode number conflated")
	}
}

// Optional end-to-end smoke against an explicitly selected compatible provider.
func TestLiveDanmakuSource(t *testing.T) {
	base, id := os.Getenv("EMBY_TEST_DANMAKU_SOURCE"), os.Getenv("EMBY_TEST_DANMAKU_EPISODE")
	if base == "" || id == "" {
		t.Skip("requires an explicit provider and episode")
	}
	comments, err := NewClient(nil).LoadComments(t.Context(), base, id, "off", "")
	if err != nil || len(comments) == 0 {
		t.Fatalf("received %d comments: %v", len(comments), err)
	}
	t.Logf("decoded %d comments", len(comments))
}

func TestSearchThreeWayRecallAndLoadFilteredComments(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v2/search/episodes":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"animes": []map[string]any{
					{
						"animeTitle": "人生切割术",
						"episodes": []map[string]any{
							{"episodeId": 1001, "episodeTitle": "第1集 试播"},
						},
					},
				},
			})
		case "/api/v2/search/anime":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"animes": []map[string]any{
					{"animeId": 77, "animeTitle": "人生切割术 第二季"},
				},
			})
		case "/api/v2/bangumi/77":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"bangumi": map[string]any{
					"animeTitle": "人生切割术 第二季",
					"episodes": []map[string]any{
						{"episodeId": 1001, "episodeTitle": "第1集 试播"},
						{"episodeId": 1002, "episodeTitle": "第4集 失落的坐标"},
					},
				},
			})
		case "/api/v2/match":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"isMatched": true,
				"matches": []map[string]any{
					{"episodeId": 1002, "animeTitle": "人生切割术", "episodeTitle": "第4集"},
				},
			})
		case "/api/v2/comment/1002":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"comments": []map[string]any{
					{"p": "22.5,5,16777215,u1", "m": "前方高能名场面"},
					{"p": "12.0,1,16777215,u2", "m": "剧透警告"},
					{"p": "5.0,4,16711680,u3", "m": "aa"},
					{"p": "8.0,1,16777215,u4", "m": "画面真不错"},
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	c := NewClient(netx.NewManager(netx.Policy{}))
	base := srv.URL + "/api/v2"

	matches, err := c.Search(context.Background(), base, "[1080p] 人生切割术 [HEVC]", "4")
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(matches) != 2 || matches[0].EpisodeID != "1002" {
		t.Fatalf("expected deduplicated episode-prioritized results, got %+v", matches)
	}

	auto, err := c.AutoMatch(context.Background(), base, "Severance.S02E04.mkv", 2700, "人生切割术", "4")
	if err != nil || auto == nil || auto.EpisodeID != "1002" {
		t.Fatalf("unexpected AutoMatch: %+v, err=%v", auto, err)
	}

	comments, err := c.LoadComments(context.Background(), base, "1002", "s2t", "剧透, /^.{1,2}$/")
	if err != nil {
		t.Fatalf("LoadComments: %v", err)
	}
	if len(comments) != 2 {
		t.Fatalf("expected 2 filtered comments sorted by time, got %+v", comments)
	}
	if comments[0].TimeSeconds != 8.0 || comments[0].Mode != "scroll" {
		t.Fatalf("expected sorted first comment at 8s scroll, got %+v", comments[0])
	}
	if comments[1].Text != "前方高能名場面" || comments[1].Mode != "top" {
		t.Fatalf("expected Traditional converted second comment at 22.5s top, got %+v", comments[1])
	}
}

func TestLoadCommentsCancellationMidBodyReturnsContextError(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, `{"comments":[`)
		if flusher, ok := w.(http.Flusher); ok {
			flusher.Flush()
		}
		close(started)
		select {
		case <-r.Context().Done():
		case <-release:
		}
	}))
	defer srv.Close()
	defer close(release)

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	go func() {
		<-started
		cancel()
	}()
	_, err := NewClient(nil).LoadComments(ctx, srv.URL, "1", "off", "")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled on mid-body abort, got %v", err)
	}
}
