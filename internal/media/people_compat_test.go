package media

import (
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
)

func TestScopedCreditsMergeLocalSeasonAndSeries(t *testing.T) {
	var requests atomic.Int32
	client, ep := libraryFixture(t, func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		q := r.URL.Query()
		if r.URL.Path != "/Users/u/Items" || q.Get("Ids") != "e,s,show" || q.Get("Fields") != "People" || q.Get("Limit") != "3" || q.Has("Recursive") {
			t.Errorf("unexpected query %s", r.URL)
		}
		io.WriteString(w, `{"Items":[
			{"Id":"show","People":[{"Name":"常驻","Id":"5","Type":"Actor"},{"Name":"整剧导演","Type":"Director"}]},
			{"Id":"s","People":[{"Name":"主演","Id":9007199254740993,"Type":"actor","Role":"医生","PrimaryImageTag":"face"},{"Name":"同名","Id":"1","Type":"Actor"},{"Name":"同名","Id":"2","Type":"Actor"}]},
			{"Id":"e","People":[{"Name":"客串","Type":"GuestStar"},{"Name":"主演","Type":"Actor","Role":"医生"},{"Name":"同名","Type":"Actor"}]}
		]}`)
	})
	people, err := client.GetItemCredits(t.Context(), ep, "e", "s", "show")
	if err != nil || requests.Load() != 1 || len(people) != 6 || people[0].Name != "客串" ||
		people[1].ID != "9007199254740993" || !strings.Contains(people[1].PrimaryImageURL, "/9007199254740993/primary?") ||
		people[2].ID != "" || people[3].ID != "1" || people[4].ID != "2" || people[5].Name != "常驻" {
		t.Fatalf("credits in %d requests: %+v, %v", requests.Load(), people, err)
	}
}

func TestEpisodeDetailForSeasonReadsTracksAndCastTogether(t *testing.T) {
	var requests atomic.Int32
	client, ep := libraryFixture(t, func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		q := r.URL.Query()
		if r.URL.Path != "/Users/u/Items" || q.Get("Ids") != "e,s" || q.Get("Limit") != "2" || !strings.Contains(q.Get("Fields"), "MediaSources") {
			t.Errorf("unexpected %s", r.URL)
		}
		io.WriteString(w, `{"Items":[{"Id":"s","People":[{"Name":"当季演员","Type":"Actor"},{"Name":"制片人","Type":"Producer"}]},
		{"Id":"e","Type":"Episode","SeasonId":"s","People":[{"Name":"客串","Type":"GuestStar"}],"MediaSources":[{"Id":"version","Container":"mkv"}]}]}`)
	})
	detail, err := client.GetEpisodeDetailForSeason(t.Context(), ep, "e", "s")
	if err != nil || requests.Load() != 1 || len(detail.MediaSources) != 1 || len(detail.People) != 2 || detail.People[1].Name != "当季演员" {
		t.Fatalf("episode in %d requests: %+v, %v", requests.Load(), detail, err)
	}
}

func TestPersonWorksByNameAndRouteFallback(t *testing.T) {
	var requests atomic.Int32
	client, ep := libraryFixture(t, func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		q := r.URL.Query()
		if q.Get("Person") != "李 & 周" || q.Has("PersonIds") || !q.Has("IncludeItemTypes") || q.Get("Limit") != "12" {
			t.Errorf("lost person filter: %s", r.URL)
		}
		switch r.URL.Path {
		case "/Users/u/Items":
			w.WriteHeader(http.StatusMethodNotAllowed)
		case "/Items":
			if q.Get("UserId") != "u" {
				t.Errorf("missing user scope: %s", r.URL)
			}
			io.WriteString(w, `{"Items":[{"Id":"film","Type":"Movie","Name":"电影"}]}`)
		default:
			t.Errorf("unexpected %s", r.URL)
		}
	})
	if _, err := client.GetPersonItemsByName(t.Context(), ep, "  ", 1); err == nil || requests.Load() != 0 {
		t.Fatal("empty name must not issue an unfiltered request")
	}
	items, err := client.GetPersonItemsByName(t.Context(), ep, " 李 & 周 ", 12)
	if err != nil || len(items) != 1 || requests.Load() != 2 {
		t.Fatalf("works: %+v, %v (%d requests)", items, err, requests.Load())
	}
}

func TestPeopleSearchFallbackOnlyForMissingRoute(t *testing.T) {
	for _, code := range []int{http.StatusNotFound, http.StatusForbidden, http.StatusTooManyRequests} {
		var requests atomic.Int32
		client, ep := libraryFixture(t, func(w http.ResponseWriter, r *http.Request) {
			requests.Add(1)
			if r.URL.Path == "/Persons" {
				w.WriteHeader(code)
				return
			}
			q := r.URL.Query()
			if r.URL.Path != "/Users/u/Items" || q.Get("IncludeItemTypes") != "Person" || q.Get("SearchTerm") != "张" || q.Get("Limit") != "5" {
				t.Errorf("unexpected fallback: %s", r.URL)
			}
			io.WriteString(w, `{"Items":[{"Id":"p","Name":"张"}]}`)
		})
		page, err := client.SearchPeople(t.Context(), ep, "张", 0, 5)
		if code == http.StatusNotFound {
			if err != nil || len(page.Items) != 1 || page.Items[0].Type != "Person" || requests.Load() != 2 {
				t.Fatalf("search: %+v, %v (%d requests)", page, err, requests.Load())
			}
		} else if err == nil || requests.Load() != 1 {
			t.Fatalf("%d should stop after one request: %v (%d requests)", code, err, requests.Load())
		}
	}
}
