package media

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"

	"emby/internal/store"
)

func (c *Client) GetLibraries(ctx context.Context, ep Endpoint) ([]LibraryView, error) {
	return c.GetViews(ctx, ep)
}

func isLibraryHidden(hidden map[string]bool, serverID, libraryID string) bool {
	return hidden[serverID+":"+libraryID] || hidden[libraryID]
}

func (c *Client) GetHomeData(ctx context.Context, ep Endpoint, profile store.ServerProfile, prefs store.Preferences) (HomeData, error) {
	libraries, err := c.GetLibraries(ctx, ep)
	if err != nil {
		return HomeData{}, err
	}
	hidden := make(map[string]bool, len(prefs.HiddenLibraryIDs))
	for _, id := range prefs.HiddenLibraryIDs {
		hidden[id] = true
	}
	result := HomeData{Server: profile, HeroItems: []MediaItem{}, Libraries: []LibraryView{}, ContinueWatching: []MediaItem{}, LatestShelves: []HomeShelf{}}
	for _, library := range libraries {
		if !isLibraryHidden(hidden, ep.ServerID, library.ID) {
			result.Libraries = append(result.Libraries, library)
		}
	}
	// Render every library entry but only load two preview shelves on arrival,
	// running Continue Watching alongside the ordered preview shelf fetches (2 workers max).
	previewLibs := result.Libraries[:min(2, len(result.Libraries))]
	var resumeItems []MediaItem
	var resumeErr error
	shelfItems := make([][]MediaItem, len(previewLibs))
	shelfErrs := make([]error, len(previewLibs))

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var wg sync.WaitGroup
	wg.Go(func() {
		resumeItems, resumeErr = c.GetResumeItems(runCtx, ep, 24)
		if blocksLibraryRequests(resumeErr) {
			cancel()
		}
	})
	if len(previewLibs) > 0 {
		wg.Go(func() {
			for idx, library := range previewLibs {
				if runCtx.Err() != nil {
					return
				}
				items, err := c.GetLatestItems(runCtx, ep, library.ID, 20)
				shelfItems[idx], shelfErrs[idx] = items, err
				if blocksLibraryRequests(err) {
					cancel()
					return
				}
			}
		})
	}
	wg.Wait()

	if err := ctx.Err(); err != nil {
		return result, err
	}
	var shelfErrors []string
	if resumeErr != nil && !errors.Is(resumeErr, context.Canceled) {
		shelfErrors = append(shelfErrors, "继续观看加载失败："+resumeErr.Error())
	} else if resumeItems != nil {
		result.ContinueWatching = resumeItems
	}

	seen := make(map[string]bool)
	for idx, library := range previewLibs {
		if err := shelfErrs[idx]; err != nil && !errors.Is(err, context.Canceled) {
			shelfErrors = append(shelfErrors, library.Name+"最近添加加载失败："+err.Error())
		}
		if shelfItems[idx] == nil {
			continue
		}
		items := shelfItems[idx]
		result.LatestShelves = append(result.LatestShelves, HomeShelf{LibraryID: library.ID, Title: library.Name, Items: items})
		for _, item := range items {
			if item.BackdropImageURL != "" && !seen[item.ID] && len(result.HeroItems) < 12 {
				seen[item.ID] = true
				result.HeroItems = append(result.HeroItems, item)
			}
		}
	}
	result.ShelfError = strings.Join(shelfErrors, "；")
	return result, ctx.Err()
}

func (c *Client) GetItemDetail(ctx context.Context, ep Endpoint, itemID string) (MediaDetail, error) {
	raw, err := c.getRawItem(ctx, ep, itemID)
	if err != nil {
		return MediaDetail{}, err
	}
	// The single-item endpoint does not define a Fields parameter. Some servers
	// return credits only on the item query that explicitly projects People.
	var creditsErr error
	switch raw.Type {
	case "Movie", "Series", "Season", "Episode":
		creditsErr = c.fillItemCredits(ctx, ep, &raw, itemID, len(raw.People) == 0)
	}
	detail := c.mapDetail(ep, raw)
	if creditsErr != nil {
		detail.PeopleError = creditsErr.Error()
	}
	if blocksLibraryRequests(creditsErr) {
		return detail, ctx.Err()
	}
	if raw.Type == "Series" {
		seasons, err := c.GetSeasons(ctx, ep, itemID)
		if err != nil {
			detail.SeasonsError = err.Error()
			if blocksLibraryRequests(err) {
				return detail, ctx.Err()
			}
		} else {
			detail.Seasons = seasons
		}
	}
	if len(detail.Similar) == 0 && (raw.Type == "Movie" || raw.Type == "Series") {
		if related, err := c.GetSimilarItems(ctx, ep, itemID, 16); err == nil {
			detail.Similar = related
		} else {
			detail.SimilarError = err.Error()
		}
	}
	return detail, ctx.Err()
}

// GetItemDetailOverview serves the first paint from a single Emby item request.
// Credits, season lists, recommendations and the full gallery can load independently.
func (c *Client) GetItemDetailOverview(ctx context.Context, ep Endpoint, itemID string) (MediaDetail, error) {
	raw, err := c.getRawItem(ctx, ep, itemID)
	if err != nil {
		return MediaDetail{}, err
	}
	return c.mapDetail(ep, raw), nil
}

func blocksLibraryRequests(err error) bool {
	var status *httpStatusError
	return errors.As(err, &status) && (status.Status == http.StatusUnauthorized || status.Status == http.StatusForbidden || status.Status == http.StatusTooManyRequests)
}

// GetEpisodeDetail serves the track and cast selectors on a series page.
// The series credits are already visible. The selected season can have a different cast.
func (c *Client) GetEpisodeDetail(ctx context.Context, ep Endpoint, itemID string) (MediaDetail, error) {
	return c.GetEpisodeDetailForSeason(ctx, ep, itemID, "")
}

func (c *Client) GetEpisodeDetailForSeason(ctx context.Context, ep Endpoint, itemID, seasonID string) (MediaDetail, error) {
	itemID, seasonID = strings.TrimSpace(itemID), strings.TrimSpace(seasonID)
	if itemID == "" || strings.Contains(itemID+seasonID, ",") {
		return MediaDetail{}, errors.New("剧集 ID 无效")
	}
	q := url.Values{"Ids": {itemID}, "Fields": {detailItemFields}, "Limit": {"1"}}
	if seasonID != "" && seasonID != itemID {
		q.Set("Ids", itemID+","+seasonID)
		q.Set("Limit", "2")
	}
	var items itemsDTO
	err := c.userItemsQuery(ctx, ep, q, &items)
	if err == nil {
		var episode *rawItemDTO
		var seasonCast []rawPersonDTO
		for i := range items.Items {
			row := &items.Items[i]
			switch row.ID {
			case itemID:
				episode = row
			case seasonID:
				seasonCast = row.People
			}
		}
		if episode != nil {
			if seasonID != "" && episode.SeasonID == seasonID {
				episode.People = appendCast(episode.People, seasonCast)
			}
			return c.mapDetail(ep, *episode), nil
		}
	} else if !missingRoute(err) {
		return MediaDetail{}, err
	}
	raw, err := c.getRawItem(ctx, ep, itemID)
	if err != nil {
		return MediaDetail{}, err
	}
	return c.mapDetail(ep, raw), nil
}

func (c *Client) mapDetail(ep Endpoint, raw rawItemDTO) MediaDetail {
	chapters := raw.Chapters
	if len(chapters) == 0 && len(raw.MediaSources) > 0 {
		chapters = raw.MediaSources[0].Chapters
	}
	detail := MediaDetail{Item: c.mapRawItem(ep, raw), MediaSources: []MediaSourceInfo{}, Chapters: mapChapters(ep.ServerID, raw.ID, chapters),
		People: mapPeople(ep.ServerID, raw.People), Similar: c.mapItems(ep, raw.Similar), Seasons: []MediaItem{}, ExternalIDs: map[string]string{},
		Studios: itemStudios(raw), Gallery: itemGallery(ep, raw), ExternalURLs: itemExternalURLs(raw.ExternalURLs, raw.ProviderIDs, raw.Type)}
	for provider, id := range raw.ProviderIDs {
		detail.ExternalIDs[provider] = id
	}
	for _, source := range raw.MediaSources {
		detail.MediaSources = append(detail.MediaSources, mapMediaSource(mergeMediaSource(source, raw)))
	}
	if len(detail.MediaSources) == 0 && len(raw.MediaStreams) > 0 {
		detail.MediaSources = append(detail.MediaSources, mapMediaSource(rawMediaSourceDTO{Container: raw.Container, RunTimeTicks: raw.RunTimeTicks, MediaStreams: raw.MediaStreams}))
	}
	return detail
}

func (c *Client) GetPersonItems(ctx context.Context, ep Endpoint, personID string, limit int) ([]MediaItem, error) {
	personID = strings.TrimSpace(personID)
	if personID == "" || strings.Contains(personID, ",") {
		return nil, errors.New("服务器未提供有效的人员 ID")
	}
	return c.personWorks(ctx, ep, "PersonIds", personID, limit)
}

func (c *Client) ResetProgress(ctx context.Context, ep Endpoint, itemID string) error {
	raw, err := c.getRawItem(ctx, ep, itemID)
	if err != nil {
		return err
	}
	if raw.UserData == nil || raw.UserData.PlaybackPositionTicks == 0 {
		return nil
	}
	raw.UserData.PlaybackPositionTicks = 0
	raw.UserData.PlayedPercentage = 0
	path := "/Users/" + url.PathEscape(ep.UserID) + "/Items/" + url.PathEscape(itemID) + "/UserData"
	q := url.Values(nil)
	if ep.ServerType == "jellyfin" {
		path = "/UserItems/" + url.PathEscape(itemID) + "/UserData"
		q = url.Values{"UserId": {ep.UserID}}
	}
	return c.apiCall(ctx, ep, http.MethodPost, path, q, raw.UserData, nil)
}

type providerIDs map[string]string

func (ids *providerIDs) UnmarshalJSON(data []byte) error {
	var wire map[string]json.RawMessage
	if err := json.Unmarshal(data, &wire); err != nil {
		return err
	}
	out := make(providerIDs, len(wire))
	for name, raw := range wire {
		var value string
		if err := json.Unmarshal(raw, &value); err != nil {
			var number json.Number
			if json.Unmarshal(raw, &number) != nil {
				continue
			}
			value = number.String()
		}
		if value != "" {
			out[name] = value
		}
	}
	*ids = out
	return nil
}

func resolutionLabel(width, height int) string {
	switch {
	case width >= 7000 || height >= 4000:
		return "8K"
	case width >= 3800 || height >= 2000:
		return "4K"
	case width >= 2500 || height >= 1400:
		return "1440p"
	case width >= 1900 || height >= 1000:
		return "1080p"
	case width >= 1250 || height >= 700:
		return "720p"
	case height > 0:
		return strconv.Itoa(height) + "p"
	default:
		return ""
	}
}

func hdrLabel(st rawStreamDTO) string {
	info := strings.ToLower(st.ExtendedVideoType + " " + st.ExtendedVideoSubType + " " + st.VideoRangeType + " " + st.VideoRange + " " + st.ColorTransfer)
	switch {
	case containsAny(info, "dovi", "dolby vision", "dolbyvision"):
		return "Dolby Vision"
	case containsAny(info, "hdr10+", "hdr10plus"):
		return "HDR10+"
	case containsAny(info, "hlg", "hyperloggamma", "arib-std-b67"):
		return "HLG"
	case containsAny(info, "hdr10", "smpte2084"):
		return "HDR10"
	case strings.Contains(info, "hdr"):
		return "HDR"
	default:
		return ""
	}
}
