package danmaku

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"emby/internal/netx"
)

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
