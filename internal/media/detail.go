package media

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"strings"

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
	result.ContinueWatching, err = c.GetResumeItems(ctx, ep, 24)
	if err != nil {
		return HomeData{}, err
	}
	seen := make(map[string]bool)
	for _, library := range libraries {
		if isLibraryHidden(hidden, ep.ServerID, library.ID) {
			continue
		}
		result.Libraries = append(result.Libraries, library)
		items, err := c.GetLatestItems(ctx, ep, library.ID, 20)
		if err != nil {
			return HomeData{}, err
		}
		if len(items) == 0 {
			continue
		}
		result.LatestShelves = append(result.LatestShelves, HomeShelf{LibraryID: library.ID, Title: library.Name, Items: items})
		if prefs.ShowCarousel {
			for _, item := range items {
				if item.BackdropImageURL != "" && !seen[item.ID] && len(result.HeroItems) < 12 {
					seen[item.ID] = true
					result.HeroItems = append(result.HeroItems, item)
				}
			}
		}
	}
	return result, nil
}

func (c *Client) GetItemDetail(ctx context.Context, ep Endpoint, itemID string) (MediaDetail, error) {
	raw, err := c.getRawItem(ctx, ep, itemID)
	if err != nil {
		return MediaDetail{}, err
	}
	if raw.SeriesID != "" && raw.SeriesID != raw.ID && (raw.Type == "Episode" || raw.Type == "Season") &&
		raw.ImageTags["Logo"] == "" && raw.ParentLogoImageTag == "" && raw.SeriesLogoImageTag == "" {
		if series, err := c.getRawItem(ctx, ep, raw.SeriesID); err == nil {
			raw.SeriesLogoImageTag = series.ImageTags["Logo"]
		}
	}
	chapters := raw.Chapters
	if len(chapters) == 0 && len(raw.MediaSources) > 0 {
		chapters = raw.MediaSources[0].Chapters
	}
	detail := MediaDetail{Item: c.mapRawItem(ep, raw), MediaSources: []MediaSourceInfo{}, Chapters: mapChapters(ep.ServerID, raw.ID, chapters),
		People: []PersonInfo{}, Similar: c.mapItems(ep, raw.Similar), Seasons: []MediaItem{}, ExternalIDs: map[string]string{}}
	for provider, id := range raw.ProviderIDs {
		detail.ExternalIDs[provider] = id
	}
	for _, source := range raw.MediaSources {
		detail.MediaSources = append(detail.MediaSources, mapMediaSource(mergeMediaSource(source, raw)))
	}
	if len(detail.MediaSources) == 0 && len(raw.MediaStreams) > 0 {
		detail.MediaSources = append(detail.MediaSources, mapMediaSource(rawMediaSourceDTO{Container: raw.Container, RunTimeTicks: raw.RunTimeTicks, MediaStreams: raw.MediaStreams}))
	}
	for _, person := range raw.People {
		p := PersonInfo{ID: person.ID, Name: person.Name, Role: person.Role, Type: person.Type}
		if person.PrimaryImageTag != "" && person.ID != "" {
			p.PrimaryImageURL = artworkURL(ep.ServerID, person.ID, "primary", person.PrimaryImageTag, 320)
		}
		detail.People = append(detail.People, p)
	}
	if len(detail.Similar) == 0 {
		if related, err := c.GetSimilarItems(ctx, ep, itemID, 16); err == nil {
			detail.Similar = related
		}
	}
	if raw.Type == "Series" {
		seasons, err := c.GetSeasons(ctx, ep, itemID)
		if err != nil {
			return MediaDetail{}, err
		}
		detail.Seasons = seasons
	}
	if ctx.Err() != nil {
		return MediaDetail{}, ctx.Err()
	}
	return detail, nil
}

func (c *Client) GetPersonItems(ctx context.Context, ep Endpoint, personID string, limit int) ([]MediaItem, error) {
	if limit <= 0 {
		limit = 40
	}
	q := url.Values{"Recursive": {"true"}, "PersonIds": {personID}, "Limit": {strconv.Itoa(limit)},
		"Fields": {defaultItemFields}, "IncludeItemTypes": {"Movie,Series,Episode"}}
	var dto itemsDTO
	if err := c.apiGet(ctx, ep, "/Users/"+url.PathEscape(ep.UserID)+"/Items", q, &dto); err != nil {
		return nil, err
	}
	return c.mapItems(ep, dto.Items), nil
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

func (ids providerIDs) lookup(name string) string {
	for key, value := range ids {
		if strings.EqualFold(key, name) {
			return value
		}
	}
	return ""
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
	info := strings.ToLower(st.VideoRangeType + " " + st.VideoRange + " " + st.ColorTransfer)
	switch {
	case containsAny(info, "dovi", "dolby vision", "dolbyvision"):
		return "Dolby Vision"
	case containsAny(info, "hdr10+", "hdr10plus"):
		return "HDR10+"
	case containsAny(info, "hlg", "arib-std-b67"):
		return "HLG"
	case containsAny(info, "hdr10", "smpte2084"):
		return "HDR10"
	case strings.Contains(info, "hdr"):
		return "HDR"
	default:
		return ""
	}
}
