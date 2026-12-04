package media

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strconv"
	"strings"
)

// ArtworkImageType maps a local artwork route to an Emby image type and index.
func ArtworkImageType(kind string) (string, bool) {
	base, index, indexed := strings.Cut(strings.ToLower(kind), "-")
	switch base {
	case "primary", "logo", "thumb":
		if indexed {
			return "", false
		}
	case "backdrop":
	case "chapter", "screenshot":
		if !indexed {
			return "", false
		}
	default:
		return "", false
	}
	imageType := strings.ToUpper(base[:1]) + base[1:]
	if indexed {
		n, err := strconv.ParseUint(index, 10, 31)
		if err != nil {
			return "", false
		}
		imageType += "/" + strconv.FormatUint(n, 10)
	}
	return imageType, true
}

func galleryImage(ep Endpoint, id, kind string, index int, tag string) GalleryImage {
	route := strings.ToLower(kind) + "-" + strconv.Itoa(index)
	return GalleryImage{URL: artworkURL(ep.ServerID, id, route, tag, widthForQuality(1920, ep.ImageQuality)), Type: kind}
}

func itemGallery(ep Endpoint, raw rawItemDTO) []GalleryImage {
	images := []GalleryImage{}
	appendTags := func(id, kind string, tags []string) {
		for index, tag := range tags {
			if id != "" && tag != "" {
				images = append(images, galleryImage(ep, id, kind, index, tag))
			}
		}
	}
	appendTags(raw.ID, "Backdrop", raw.BackdropImageTags)
	if len(images) == 0 {
		appendTags(raw.ParentBackdropItemID, "Backdrop", raw.ParentBackdropTags)
	}
	appendTags(raw.ID, "Screenshot", raw.ScreenshotImageTags)
	if len(raw.ScreenshotImageTags) == 0 && raw.ID != "" && raw.ImageTags["Screenshot"] != "" {
		images = append(images, galleryImage(ep, raw.ID, "Screenshot", 0, raw.ImageTags["Screenshot"]))
	}
	return images
}

// GetItemGallery loads only the selected item's image index, when the album opens.
func (c *Client) GetItemGallery(ctx context.Context, ep Endpoint, itemID string) ([]GalleryImage, error) {
	itemID = strings.TrimSpace(itemID)
	if itemID == "" {
		return nil, errors.New("请选择媒体条目")
	}
	var rows []struct {
		ImageType  string
		ImageIndex *int
		ImageTag   string
	}
	if err := c.apiGet(ctx, ep, "/Items/"+url.PathEscape(itemID)+"/Images", nil, &rows); err != nil {
		return nil, err
	}
	images := []GalleryImage{}
	next := map[string]int{}
	seen := make(map[string]bool)
	for _, row := range rows {
		if row.ImageType != "Backdrop" && row.ImageType != "Screenshot" {
			continue
		}
		index := next[row.ImageType]
		if row.ImageIndex != nil {
			index = *row.ImageIndex
		}
		if index < 0 {
			continue
		}
		next[row.ImageType] = max(next[row.ImageType], index+1)
		key := row.ImageType + "-" + strconv.Itoa(index)
		if !seen[key] {
			seen[key] = true
			images = append(images, galleryImage(ep, itemID, row.ImageType, index, row.ImageTag))
		}
	}
	return images, nil
}

func itemStudios(raw rawItemDTO) []StudioInfo {
	studios := make([]StudioInfo, 0, len(raw.Studios))
	for _, studio := range raw.Studios {
		name := strings.TrimSpace(studio.Name)
		if name == "" {
			continue
		}
		var id string
		if len(studio.ID) > 0 && json.Unmarshal(studio.ID, &id) != nil {
			var number int64
			if json.Unmarshal(studio.ID, &number) == nil && number > 0 {
				id = strconv.FormatInt(number, 10)
			}
		}
		studios = append(studios, StudioInfo{ID: id, Name: name})
	}
	return studios
}

func (c *Client) GetStudioItems(ctx context.Context, ep Endpoint, studioID string, limit int) ([]MediaItem, error) {
	studioID = strings.TrimSpace(studioID)
	if studioID == "" || strings.ContainsAny(studioID, "|,") {
		return nil, errors.New("服务器未提供有效的工作室 ID")
	}
	return c.studioItems(ctx, ep, "StudioIds", studioID, limit)
}

func (c *Client) GetStudioItemsByName(ctx context.Context, ep Endpoint, name string, limit int) ([]MediaItem, error) {
	name = strings.TrimSpace(name)
	if name == "" || strings.Contains(name, "|") {
		return nil, errors.New("无法按此工作室名称筛选作品")
	}
	return c.studioItems(ctx, ep, "Studios", name, limit)
}

func (c *Client) studioItems(ctx context.Context, ep Endpoint, filter, value string, limit int) ([]MediaItem, error) {
	if limit <= 0 {
		limit = 40
	}
	q := url.Values{filter: {value}, "Recursive": {"true"}, "Limit": {strconv.Itoa(min(limit, 100))},
		"IncludeItemTypes": {"Movie,Series,Video"}, "Fields": {defaultItemFields}}
	var items itemsDTO
	if err := c.userItemsQuery(ctx, ep, q, &items); err != nil {
		return nil, err
	}
	return c.mapItems(ep, items.Items), nil
}

func itemExternalURLs(rows []ExternalURL, providers providerIDs, kind string) []ExternalURL {
	links := make([]ExternalURL, 0, len(rows))
	seen := make(map[string]bool)
	for _, row := range rows {
		link, err := url.Parse(strings.TrimSpace(row.URL))
		if err != nil || (link.Scheme != "https" && link.Scheme != "http") || link.Hostname() == "" || link.User != nil {
			continue
		}
		href := link.String()
		if seen[href] {
			continue
		}
		seen[href] = true
		name := strings.TrimSpace(row.Name)
		if name == "" {
			name = link.Hostname()
		}
		links = append(links, ExternalURL{Name: name, URL: href})
	}
	if len(links) > 0 {
		return links
	}
	var imdb, tmdb string
	for provider, value := range providers {
		id := strings.TrimSpace(value)
		switch strings.ToLower(provider) {
		case "imdb":
			digits, ok := strings.CutPrefix(id, "tt")
			n, err := strconv.ParseUint(digits, 10, 64)
			if ok && len(digits) >= 7 && err == nil && n > 0 {
				imdb = "https://www.imdb.com/title/" + id + "/"
			}
		case "tmdb":
			n, err := strconv.ParseUint(id, 10, 64)
			if err == nil && n > 0 {
				switch kind {
				case "Movie":
					tmdb = "https://www.themoviedb.org/movie/" + strconv.FormatUint(n, 10)
				case "Series":
					tmdb = "https://www.themoviedb.org/tv/" + strconv.FormatUint(n, 10)
				}
			}
		}
	}
	if imdb != "" {
		links = append(links, ExternalURL{Name: "IMDb", URL: imdb})
	}
	if tmdb != "" {
		links = append(links, ExternalURL{Name: "TMDB", URL: tmdb})
	}
	return links
}
