package media

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestOverviewReturnsMetadataBeforeOptionalRequests(t *testing.T) {
	var optional atomic.Int32
	done := make(chan struct{})
	client, ep := libraryFixture(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/Users/u/Items/film" {
			optional.Add(1)
			select {
			case <-done:
			case <-r.Context().Done():
			}
			http.Error(w, "slow supplement", http.StatusServiceUnavailable)
			return
		}
		io.WriteString(w, `{"Id":"film","Type":"Series","Name":"测试剧","BackdropImageTags":["one","","three"],
			"Studios":[{"Id":9007199254740993,"Name":"甲"},{"Id":"legacy-id","Name":"乙"},{"Name":"丙"}],
			"ExternalUrls":[{"Name":"官方网站","Url":"https://example.org/work"},{"Url":"https://example.org/work"},{"Url":"https://example.net/film"},{"Url":"file:///C:/bad"},{"Url":"https://user:pass@example.org"}]}`)
	})
	defer close(done)
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	detail, err := client.GetItemDetailOverview(ctx, ep, "film")
	if err != nil || optional.Load() != 0 || detail.Item.Name != "测试剧" {
		t.Fatalf("overview waited for supplements: count=%d, detail=%+v, error=%v", optional.Load(), detail, err)
	}
	if len(detail.Gallery) != 2 || detail.Gallery[0].Type != "Backdrop" || !strings.Contains(detail.Gallery[1].URL, "/film/backdrop-2?") ||
		len(detail.Studios) != 3 || detail.Studios[0].ID != "9007199254740993" || detail.Studios[1].ID != "legacy-id" || detail.Studios[2].ID != "" ||
		len(detail.ExternalURLs) != 2 || detail.ExternalURLs[0].Name != "官方网站" || detail.ExternalURLs[1].Name != "example.net" {
		t.Fatalf("detail metadata incomplete: %+v", detail)
	}
}

func TestGalleryLoadsTypedImagesAndForwardsCorrectIndex(t *testing.T) {
	var imageHits atomic.Int32
	client, ep := libraryFixture(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Emby-Token") != "test-token" || r.URL.Query().Has("api_key") {
			t.Errorf("wrong image authentication at %v", r.URL)
		}
		switch r.URL.Path {
		case "/Items/film/Images":
			io.WriteString(w, `[{"ImageType":"Primary"},{"ImageType":"Backdrop","ImageIndex":0},{"ImageType":"Screenshot","ImageIndex":3,"Path":"private-path","ImageTag":"tag"},{"ImageType":"Screenshot","ImageIndex":3},{"ImageType":"Screenshot","ImageIndex":-1},{"ImageType":"Chapter","ImageIndex":2}]`)
		case "/Items/film/Images/Screenshot/3":
			imageHits.Add(1)
			if r.URL.Query().Get("tag") != "tag" {
				t.Error("missing image tag")
			}
			w.Header().Set("Content-Type", "image/png")
			io.WriteString(w, "fixture bytes")
		default:
			t.Errorf("unexpected request %s", r.URL)
		}
	})
	ep.AccessToken = "test-token"
	images, err := client.GetItemGallery(t.Context(), ep, "film")
	if err != nil || len(images) != 2 || images[1].Type != "Screenshot" || images[1].URL != "/artwork/s/film/screenshot-3?maxWidth=1920&tag=tag" {
		t.Fatalf("images=%+v error=%v", images, err)
	}
	payload, _ := json.Marshal(images)
	if strings.Contains(string(payload), "private-path") || strings.Contains(string(payload), ep.AccessToken) {
		t.Fatalf("gallery exposed upstream details: %s", payload)
	}
	data, ct, err := client.FetchArtwork(t.Context(), ep, "film", "screenshot-3", "tag", 1920, 92)
	if err != nil || ct != "image/png" || string(data) != "fixture bytes" || imageHits.Load() != 1 {
		t.Fatalf("artwork request failed: %q %q %v", data, ct, err)
	}
	for _, invalid := range []string{"screenshot--2", "backdrop-1/2", "foo", "thumb-2"} {
		if _, valid := ArtworkImageType(invalid); valid {
			t.Fatalf("accepted invalid image type: %q", invalid)
		}
	}
}

func TestStudioAndSimilarRequestErrorsStayScoped(t *testing.T) {
	var count atomic.Int32
	client, ep := libraryFixture(t, func(w http.ResponseWriter, r *http.Request) {
		count.Add(1)
		switch r.URL.Path {
		case "/Users/u/Items/film":
			io.WriteString(w, `{"Id":"film","Type":"Movie","Name":"Film","People":[{"Id":"p","Name":"演员"}],"ParentBackdropItemId":"parent","ParentBackdropImageTags":["tag"]}`)
		case "/Items/film/Similar":
			http.Error(w, "permission denied", http.StatusForbidden)
		case "/Users/u/Items":
			q := r.URL.Query()
			if q.Get("StudioIds") != "42" || q.Get("Limit") != "100" || q.Get("Recursive") != "true" {
				t.Errorf("invalid studio query: %s", r.URL)
			}
			io.WriteString(w, `{"Items":[{"Id":"f","Type":"Movie","Name":"Film"}]}`)
		default:
			t.Errorf("unexpected request %s", r.URL)
		}
	})
	detail, err := client.GetItemDetail(t.Context(), ep, "film")
	if err != nil || detail.Item.ID != "film" || !strings.Contains(detail.SimilarError, "403") ||
		len(detail.Gallery) != 1 || !strings.Contains(detail.Gallery[0].URL, "/parent/backdrop-0?") {
		t.Fatalf("detail lost metadata on denied recommendations: %+v, %v", detail, err)
	}
	for _, id := range []string{"", "1|2", "1,2"} {
		if _, err := client.GetStudioItems(t.Context(), ep, id, 1); err == nil {
			t.Fatalf("accepted invalid studio %q", id)
		}
	}
	items, err := client.GetStudioItems(t.Context(), ep, "42", 999)
	if err != nil || len(items) != 1 || count.Load() != 3 {
		t.Fatalf("studio results %+v, requests %d, error %v", items, count.Load(), err)
	}
}
