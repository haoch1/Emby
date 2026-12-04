package media

import (
	"io"
	"net/http"
	"slices"
	"sync/atomic"
	"testing"
)

func TestStudioNameFilterKeepsScopeOnCompatibleRoutes(t *testing.T) {
	const studio = "光影 & Partners, Inc."
	for _, tc := range []struct {
		name                string
		first, calls, count int
		wantError           bool
	}{
		{"empty results", 200, 1, 0, false},
		{"route missing", 404, 2, 1, false},
		{"method unsupported", 405, 2, 1, false},
		{"forbidden", 403, 1, 0, true},
		{"rate limited", 429, 1, 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var requests atomic.Int32
			client, ep := libraryFixture(t, func(w http.ResponseWriter, r *http.Request) {
				requests.Add(1)
				q := r.URL.Query()
				if q.Get("Studios") != studio || q.Has("StudioIds") || q.Has("SearchTerm") ||
					q.Get("Limit") != "12" || q.Get("Recursive") != "true" {
					t.Errorf("incorrect filter: %v", q)
				}
				switch r.URL.Path {
				case "/Users/u/Items":
					w.WriteHeader(tc.first)
					if tc.first == 200 {
						io.WriteString(w, `{"Items":[]}`)
					}
				case "/Items":
					if q.Get("UserId") != "u" {
						t.Error("missing user scope on alternate route")
					}
					io.WriteString(w, `{"Items":[{"Id":"f","Type":"Movie","Name":"Film"}]}`)
				default:
					t.Errorf("unexpected path %s", r.URL)
				}
			})
			for _, invalid := range []string{"  ", "A|B"} {
				if _, err := client.GetStudioItemsByName(t.Context(), ep, invalid, 12); err == nil || requests.Load() != 0 {
					t.Fatalf("invalid studio name issued a query: %q", invalid)
				}
			}
			items, err := client.GetStudioItemsByName(t.Context(), ep, " "+studio+" ", 12)
			if (err != nil) != tc.wantError || int(requests.Load()) != tc.calls || len(items) != tc.count {
				t.Fatalf("requests=%d, items=%v, err=%v", requests.Load(), items, err)
			}
		})
	}
}

func TestExternalURLsFallbackUsesOnlyKnownProviderTitleIDs(t *testing.T) {
	official := ExternalURL{Name: "资料页", URL: "https://example.org/official"}
	imdb := ExternalURL{Name: "IMDb", URL: "https://www.imdb.com/title/tt0137523/"}
	film := ExternalURL{Name: "TMDB", URL: "https://www.themoviedb.org/movie/550"}
	series := ExternalURL{Name: "TMDB", URL: "https://www.themoviedb.org/tv/550"}
	ids := providerIDs{"iMdB": "tt0137523", "Tmdb": "550"}
	for _, tc := range []struct {
		name, kind     string
		ids            providerIDs
		explicit, want []ExternalURL
	}{
		{"explicit links take precedence", "Movie", ids, []ExternalURL{official}, []ExternalURL{official}},
		{"movie", "Movie", ids, nil, []ExternalURL{imdb, film}},
		{"series", "Series", ids, nil, []ExternalURL{imdb, series}},
		{"episode has its own IMDb ID", "Episode", ids, nil, []ExternalURL{imdb}},
		{"season", "Season", providerIDs{"Tmdb": "550"}, nil, nil},
		{"malformed", "Movie", providerIDs{"Imdb": "tt0137523/external", "Tmdb": "-1"}, nil, nil},
		{"zero IDs", "Movie", providerIDs{"Imdb": "tt0000000", "Tmdb": "0"}, nil, nil},
		{"person ID and unknown provider", "Person", providerIDs{"Imdb": "nm0000001", "Other": "123"}, nil, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := itemExternalURLs(tc.explicit, tc.ids, tc.kind)
			if !slices.Equal(got, tc.want) {
				t.Errorf("links=%+v want %+v", got, tc.want)
			}
		})
	}
}
