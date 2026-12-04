package media

import (
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"

	"emby/internal/store"
)

func TestLibraryCardProjectionAndDetailTracks(t *testing.T) {
	// Independent allowlist from Emby's ItemFields enum. DTO response properties
	// aren't necessarily valid Fields query parameters (for example TmdbRating).
	// https://dev.emby.media/reference/pluginapi/MediaBrowser.Model.Querying.ItemFields.html
	documented := strings.Fields("AudioCodec AverageFrameRate Chapters ChildCount CommunityRating Container CriticRating ExternalUrls Genres Height MediaSources MediaStreams OriginalTitle Overview People ProviderIds RealFrameRate Size Studios Taglines VideoCodec Width")
	client, ep := libraryFixture(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/Users/u/Views" {
			io.WriteString(w, `{"Items":[{"Id":"lib","Name":"Films"}]}`)
			return
		}
		detail := r.URL.Path == "/Users/u/Items/film"
		fields := documented
		if detail {
			if r.URL.RawQuery != "" {
				http.Error(w, "single-item request has no query parameters", http.StatusBadRequest)
				return
			}
		} else {
			fields = strings.Split(r.URL.Query().Get("Fields"), ",")
			for _, field := range fields {
				if !slices.Contains(documented, field) {
					t.Errorf("unsupported Emby ItemFields value %q", field)
					http.Error(w, "unrecognized Fields", http.StatusBadRequest)
					return
				}
			}
			for _, field := range []string{"MediaSources", "MediaStreams", "People", "Chapters"} {
				if slices.Contains(fields, field) {
					t.Errorf("%s: unexpected %s in Fields %q", r.URL.Path, field, fields)
				}
			}
		}
		metadata := map[string]any{
			"Width": 3840, "Height": 1600, "Size": int64(12000000000), "VideoCodec": "hevc", "AudioCodec": "aac",
			"AverageFrameRate": 23.976, "Container": "mkv", "CommunityRating": 8.5,
			"ProviderIds": map[string]string{"Tmdb": "42"},
			"MediaSources": []map[string]any{{"Id": "source", "MediaStreams": []map[string]any{
				{"Index": 0, "Type": "Video", "Codec": "hevc", "Width": 3840, "Height": 1600, "ExtendedVideoType": "Hdr10"},
				{"Index": 1, "Type": "Subtitle", "Codec": "ass"},
			}}},
		}
		item := map[string]any{"Id": "film", "Type": "Movie", "Name": "Film", "BackdropImageTags": []string{"art"}}
		for _, f := range fields {
			if value, ok := metadata[f]; ok {
				item[f] = value
			}
		}
		switch r.URL.Path {
		case "/Users/u/Items/Resume", "/Users/u/Items":
			json.NewEncoder(w).Encode(map[string]any{"Items": []any{item}, "TotalRecordCount": 1})
		case "/Users/u/Items/Latest":
			json.NewEncoder(w).Encode([]any{item})
		case "/Users/u/Items/film":
			json.NewEncoder(w).Encode(item)
		default:
			t.Errorf("unexpected request %s", r.URL)
		}
	})
	home, err := client.GetHomeData(t.Context(), ep, store.ServerProfile{}, store.Preferences{})
	if err != nil || len(home.HeroItems) != 1 || len(home.ContinueWatching) != 1 || len(home.LatestShelves) != 1 || len(home.LatestShelves[0].Items) != 1 {
		t.Fatalf("home projection: %+v %v", home, err)
	}
	page, err := client.GetLibraryItems(t.Context(), ep, LibraryQuery{LibraryID: "lib"})
	if err != nil || len(page.Items) != 1 {
		t.Fatalf("library projection: %+v %v", page, err)
	}
	for _, item := range []MediaItem{home.HeroItems[0], home.ContinueWatching[0], home.LatestShelves[0].Items[0], page.Items[0]} {
		if item.ResolutionLabel != "4K" || item.FileSizeBytes != 12000000000 || item.VideoCodec != "hevc" || item.AudioCodec != "aac" || item.FrameRate != 23.976 ||
			item.CommunityRating != 8.5 || item.TMDBRating != 0 || item.BackdropImageURL == "" {
			t.Fatalf("lost list metadata or invented rating: %+v", item)
		}
	}
	result, err := client.GetItemDetailOverview(t.Context(), ep, "film")
	if err != nil || len(result.MediaSources) != 1 || len(result.MediaSources[0].MediaStreams) != 2 || result.Item.HDRLabel != "HDR10" ||
		result.ExternalIDs["Tmdb"] != "42" || result.Item.TMDBRating != 0 || result.Item.CommunityRating != 8.5 {
		t.Fatalf("detail spec/score mismatch: %+v error=%v", result, err)
	}
}
