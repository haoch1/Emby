package media

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"emby/internal/netx"
	"emby/internal/store"
)

func TestHomeIsolatesShelfFailures(t *testing.T) {
	client, ep := libraryFixture(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/Users/u/Views":
			io.WriteString(w, `{"Items":[{"Id":"a","Name":"A"},{"Id":"b","Name":"B"}]}`)
		case "/Users/u/Items/Resume":
			w.WriteHeader(http.StatusInternalServerError)
		case "/Users/u/Items/Latest":
			if r.URL.Query().Get("ParentId") == "a" {
				http.NotFound(w, r)
				return
			}
			io.WriteString(w, `[{"Id":"movie","BackdropImageTags":["art"]}]`)
		default:
			t.Errorf("unexpected request %s", r.URL)
		}
	})
	home, err := client.GetHomeData(t.Context(), ep, store.ServerProfile{}, store.Preferences{})
	if err != nil || len(home.LatestShelves) != 1 || home.LatestShelves[0].LibraryID != "b" || len(home.HeroItems) != 1 ||
		!strings.Contains(home.ShelfError, "500") || !strings.Contains(home.ShelfError, "404") {
		t.Fatalf("home = %+v, error = %v", home, err)
	}
}

func TestSparseItemSpecsAndChapterIndices(t *testing.T) {
	client, ep := libraryFixture(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/Users/u/Items/episode" {
			t.Errorf("unexpected request %s", r.URL)
		}
		io.WriteString(w, `{"Id":"episode","Type":"Episode","People":[{"Name":"Actor"}],
			"Width":3840,"Height":1600,"Size":9000000000,"VideoCodec":"hevc","AudioCodec":"aac","AverageFrameRate":23.976,
			"Chapters":[{"MarkerType":"IntroStart"},{"ImageTag":"x","ChapterIndex":0},{"ImageTag":"y","ChapterIndex":6},{"ImageTag":"z"}]}`)
	})
	detail, err := client.GetItemDetail(t.Context(), ep, "episode")
	if err != nil {
		t.Fatal(err)
	}
	item := detail.Item
	if item.ResolutionLabel != "4K" || item.VideoCodec != "hevc" || item.AudioCodec != "aac" || item.FrameRate != 23.976 || item.FileSizeBytes != 9000000000 {
		t.Fatalf("sparse item lost metadata: %+v", item)
	}
	chapters := detail.Chapters
	if len(chapters) != 4 || chapters[0].ImageURL != "" || !strings.Contains(chapters[1].ImageURL, "/chapter-0?") ||
		!strings.Contains(chapters[2].ImageURL, "/chapter-6?") || !strings.Contains(chapters[3].ImageURL, "/chapter-3?") {
		t.Fatalf("unexpected chapter images: %+v", chapters)
	}
}

func TestHomeKeepsDenialWhenSiblingIsCanceled(t *testing.T) {
	for _, denied := range []string{"resume", "latest"} {
		t.Run(denied, func(t *testing.T) {
			siblingStarted := make(chan struct{})
			client, ep := libraryFixture(t, func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/Users/u/Views":
					io.WriteString(w, `{"Items":[{"Id":"a","Name":"A"},{"Id":"b","Name":"B"}]}`)
				case "/Users/u/Items/Resume", "/Users/u/Items/Latest":
					if r.URL.Query().Get("ParentId") == "b" {
						t.Error("requested another shelf after denial")
						return
					}
					if strings.HasSuffix(strings.ToLower(r.URL.Path), denied) {
						select {
						case <-siblingStarted:
							w.WriteHeader(http.StatusForbidden)
						case <-r.Context().Done():
						}
						return
					}
					close(siblingStarted)
					<-r.Context().Done()
				default:
					t.Errorf("unexpected request %s", r.URL)
				}
			})
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			home, err := client.GetHomeData(ctx, ep, store.ServerProfile{}, store.Preferences{})
			if err != nil || !strings.Contains(home.ShelfError, "403") || strings.Contains(home.ShelfError, "context canceled") {
				t.Fatalf("shelf errors = %q, error = %v", home.ShelfError, err)
			}
		})
	}
}

func BenchmarkMediaCards(b *testing.B) {
	streams := []rawStreamDTO{
		{Type: "Video", Codec: "hevc", Width: 3840, Height: 2160, VideoRangeType: "HDR10"},
		{Type: "Audio", Codec: "aac", Channels: 2},
	}
	for index := range 8 {
		streams = append(streams, rawStreamDTO{Type: "Subtitle", Index: index + 2, Language: "en", DeliveryURL: "/Videos/1/Subtitles/file.vtt?api_key=test"})
	}
	items := make([]rawItemDTO, 60)
	for i := range items {
		items[i] = rawItemDTO{ID: strconv.Itoa(i), Type: "Movie", MediaStreams: streams}
	}
	client := &Client{}
	b.ReportAllocs()
	for b.Loop() {
		client.mapItems(Endpoint{}, items)
	}
}

func libraryFixture(t *testing.T, handle http.HandlerFunc) (*Client, Endpoint) {
	t.Helper()
	server := httptest.NewServer(handle)
	t.Cleanup(server.Close)
	client := NewClient(netx.NewManager(netx.Policy{ProxyMode: "direct"}))
	client.prefixes.Store(server.URL, "")
	return client, Endpoint{Address: server.URL, ServerID: "s", UserID: "u"}
}

func TestDetailGetsOnlySelectedCreditsAndSeriesCast(t *testing.T) {
	var projected atomic.Int32
	const guest = `{"Id":"7","Name":"客串","Role":"旅客","Type":"GuestStar","PrimaryImageTag":"guest"}`
	const regular = `{"Id":"8","Name":"常驻","Role":"医生","Type":"Actor","PrimaryImageTag":"photo"}`
	client, ep := libraryFixture(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/Users/u/Items/11":
			io.WriteString(w, `{"Id":"11","Name":"冬天","Type":"Episode","SeriesId":"10","IndexNumber":2}`)
		case "/Users/u/Items":
			q := r.URL.Query()
			if q.Get("Ids") != "11,10" || q.Get("Fields") != "People" || q.Get("Limit") != "2" || q.Has("Recursive") {
				t.Errorf("unscoped cast request: %s", r.URL)
			}
			projected.Add(1)
			io.WriteString(w, `{"Items":[{"Id":"10","Type":"Series","ImageTags":{"Logo":"logo"},"People":[`+regular+`,{"Name":"整剧导演","Type":"Director"}]},{"Id":"11","People":[`+guest+`,`+regular+`]}]}`)
		default:
			t.Errorf("unexpected %s", r.URL)
			http.NotFound(w, r)
		}
	})
	detail, err := client.GetItemDetail(t.Context(), ep, "11")
	if err != nil || projected.Load() != 1 || detail.PeopleError != "" || len(detail.People) != 2 || detail.People[0].Role != "旅客" ||
		detail.People[1].PrimaryImageURL != "/artwork/s/8/primary?maxWidth=320&tag=photo" || !strings.Contains(detail.Item.LogoImageURL, "/10/logo?") {
		t.Fatalf("credits %+v / logo %q / error %v", detail.People, detail.Item.LogoImageURL, err)
	}
}

func TestSeasonFailurePreservesExistingPeople(t *testing.T) {
	client, ep := libraryFixture(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/Users/u/Items/10":
			io.WriteString(w, `{"Id":"10","Type":"Series","People":[{"Id":"5","Name":"演员","Role":"角色","Type":"Actor"}]}`)
		case "/Shows/10/Seasons":
			w.WriteHeader(http.StatusForbidden)
		default:
			t.Errorf("unexpected %s", r.URL)
		}
	})
	detail, err := client.GetItemDetail(t.Context(), ep, "10")
	if err != nil || len(detail.People) != 1 || detail.People[0].Name != "演员" || !strings.Contains(detail.SeasonsError, "403") {
		t.Fatalf("%+v, %v", detail, err)
	}
}

func TestEpisodeSelectorReadsOneItem(t *testing.T) {
	var hits atomic.Int32
	client, ep := libraryFixture(t, func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		q := r.URL.Query()
		if r.URL.Path != "/Users/u/Items" || q.Get("Ids") != "11" || q.Get("Limit") != "1" || !strings.Contains(q.Get("Fields"), "People") || !strings.Contains(q.Get("Fields"), "MediaSources") {
			t.Errorf("unexpected %s", r.URL)
		}
		io.WriteString(w, `{"Items":[{"Id":"11","SeriesId":"10","Type":"Episode","People":[{"Id":"5","Name":"客串","Type":"GuestStar"}],"MediaSources":[{"Id":"9","Container":"mkv"}]}]}`)
	})
	detail, err := client.GetEpisodeDetail(t.Context(), ep, "11")
	if err != nil || hits.Load() != 1 || len(detail.MediaSources) != 1 || len(detail.People) != 1 {
		t.Fatalf("%+v, %v", detail, err)
	}
}

func TestHomeKeepsAllLibraryLinksAndLimitsAutomaticPreviews(t *testing.T) {
	var previews atomic.Int32
	client, ep := libraryFixture(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/Users/u/Views":
			io.WriteString(w, `{"Items":[{"Id":"1"},{"Id":"2"},{"Id":"3"},{"Id":"4"},{"Id":"5"}]}`)
		case "/Users/u/Items/Resume":
			io.WriteString(w, `{"Items":[]}`)
		case "/Users/u/Items/Latest":
			count := previews.Add(1)
			q := r.URL.Query()
			if q.Get("ParentId") != fmt.Sprint(count) || q.Get("GroupItems") != "true" || q.Get("MediaTypes") != "Video" {
				t.Errorf("unexpected latest: %s", r.URL)
			}
			io.WriteString(w, `[]`)
		default:
			t.Errorf("unexpected %s", r.URL)
		}
	})
	home, err := client.GetHomeData(t.Context(), ep, store.ServerProfile{ID: ep.ServerID}, store.Preferences{})
	if err != nil || home.ShelfError != "" || len(home.Libraries) != 5 || len(home.LatestShelves) != 2 || previews.Load() != 2 {
		t.Fatalf("%+v, %v", home, err)
	}
}

func TestPersonLookupUsesPersonsEndpointAndNeverReadsUnfilteredWork(t *testing.T) {
	client, ep := libraryFixture(t, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.URL.Path != "/Persons" || q.Get("SearchTerm") != "actor" || q.Get("Limit") != "100" || q.Get("UserId") != "u" {
			t.Errorf("unexpected %s", r.URL)
		}
		io.WriteString(w, `{"Items":[{"Id":"8","Name":"Actor","Type":"Person","PrimaryImageTag":"tag","PrimaryImageItemId":"8"}],"TotalRecordCount":1}`)
	})
	page, err := client.SearchPeople(t.Context(), ep, " actor ", 0, 999)
	if err != nil || len(page.Items) != 1 || page.Items[0].PrimaryImageURL != "/artwork/s/8/primary?maxWidth=480&tag=tag" {
		t.Fatalf("%+v, %v", page, err)
	}
	if _, err := client.GetPersonItems(t.Context(), ep, "  ", 30); err == nil {
		t.Fatal("empty person ID was accepted")
	}
}

func TestLibraryFiltersUsesDocumentedRouteAndHonorsDenial(t *testing.T) {
	for _, tc := range []struct {
		status   int
		fallback bool
	}{{200, false}, {404, true}, {403, false}} {
		t.Run(http.StatusText(tc.status), func(t *testing.T) {
			var fallback atomic.Bool
			client, ep := libraryFixture(t, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Query().Get("ParentId") != "lib" {
					t.Errorf("wrong library: %s", r.URL)
				}
				switch r.URL.Path {
				case "/Items/Filters":
					w.WriteHeader(tc.status)
					if tc.status == 200 {
						io.WriteString(w, `{"Genres":["Drama"],"Years":[2024,2026]}`)
					}
				case "/Items/Filters2":
					fallback.Store(true)
					io.WriteString(w, `{"Genres":[{"Id":42,"Name":"Drama"}],"Years":[2024,2026]}`)
				default:
					t.Errorf("unexpected %s", r.URL)
				}
			})
			got, err := client.GetLibraryFilters(t.Context(), ep, "lib")
			if fallback.Load() != tc.fallback || (tc.status == 403) != (err != nil) {
				t.Fatalf("%+v, %v, fallback=%t", got, err, fallback.Load())
			}
			if err == nil && (!slices.Equal(got.Genres, []string{"Drama"}) || !slices.Equal(got.Years, []int{2026, 2024})) {
				t.Fatalf("filters: %+v", got)
			}
		})
	}
}
