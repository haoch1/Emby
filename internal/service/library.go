package service

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"

	"emby/internal/media"
	"emby/internal/store"
)

func (a *App) GetHomeData(ctx context.Context) (media.HomeData, error) {
	ep, err := a.endpoint("")
	if err != nil {
		return media.HomeData{}, err
	}
	profile, ok := a.store.FindServer(ep.ServerID)
	if !ok {
		return media.HomeData{}, errors.New("服务器不存在")
	}
	return a.media.GetHomeData(ctx, ep, profile, a.store.GetPreferences())
}

// GetResumeItems lets the desktop render library tiles while resume items are loading.
func (a *App) GetResumeItems(ctx context.Context, serverID string) ([]media.MediaItem, error) {
	ep, err := a.endpoint(serverID)
	if err != nil {
		return nil, err
	}
	return a.media.GetResumeItems(ctx, ep, 24)
}

func (a *App) GetLibraries(ctx context.Context, serverID string) ([]media.LibraryView, error) {
	ep, err := a.endpoint(serverID)
	if err != nil {
		return nil, err
	}
	return a.media.GetLibraries(ctx, ep)
}

func (a *App) GetLatestShelf(ctx context.Context, serverID, libraryID string) ([]media.MediaItem, error) {
	if strings.TrimSpace(libraryID) == "" || serverID == "" {
		return nil, errors.New("请选择服务器和媒体库")
	}
	ep, err := a.endpoint(serverID)
	if err != nil {
		return nil, err
	}
	return a.media.GetLatestItems(ctx, ep, libraryID, 20)
}

func (a *App) GetLibraryItems(ctx context.Context, query media.LibraryQuery) (media.MediaPage, error) {
	ep, err := a.endpoint("")
	if err != nil {
		return media.MediaPage{}, err
	}
	return a.media.GetLibraryItems(ctx, ep, query)
}

func (a *App) GetLibraryFilters(ctx context.Context, libraryID string) (media.LibraryFilterOptions, error) {
	ep, err := a.endpoint("")
	if err != nil {
		return media.LibraryFilterOptions{}, err
	}
	return a.media.GetLibraryFilters(ctx, ep, libraryID)
}

func (a *App) GetItemDetail(ctx context.Context, itemID string) (media.MediaDetail, error) {
	ep, err := a.endpoint("")
	if err != nil {
		return media.MediaDetail{}, err
	}
	return a.media.GetItemDetail(ctx, ep, itemID)
}

func (a *App) GetItemCredits(ctx context.Context, itemID, seasonID, seriesID string) ([]media.PersonInfo, error) {
	ep, err := a.endpoint("")
	if err != nil {
		return nil, err
	}
	return a.media.GetItemCredits(ctx, ep, itemID, seasonID, seriesID)
}

func (a *App) GetItemDetailOverview(ctx context.Context, itemID string) (media.MediaDetail, error) {
	ep, err := a.endpoint("")
	if err != nil {
		return media.MediaDetail{}, err
	}
	return a.media.GetItemDetailOverview(ctx, ep, itemID)
}

func (a *App) GetSeasons(ctx context.Context, seriesID string) ([]media.MediaItem, error) {
	ep, err := a.endpoint("")
	if err != nil {
		return nil, err
	}
	return a.media.GetSeasons(ctx, ep, seriesID)
}

func (a *App) GetEpisodeDetail(ctx context.Context, itemID string) (media.MediaDetail, error) {
	ep, err := a.endpoint("")
	if err != nil {
		return media.MediaDetail{}, err
	}
	return a.media.GetEpisodeDetail(ctx, ep, itemID)
}

func (a *App) GetEpisodeDetailForSeason(ctx context.Context, itemID, seasonID string) (media.MediaDetail, error) {
	ep, err := a.endpoint("")
	if err != nil {
		return media.MediaDetail{}, err
	}
	return a.media.GetEpisodeDetailForSeason(ctx, ep, itemID, seasonID)
}

func (a *App) GetEpisodes(ctx context.Context, seriesID, seasonID string) ([]media.MediaItem, error) {
	ep, err := a.endpoint("")
	if err != nil {
		return nil, err
	}
	return a.media.GetEpisodes(ctx, ep, seriesID, seasonID)
}

func (a *App) GetSimilarItems(ctx context.Context, itemID string, limit int) ([]media.MediaItem, error) {
	ep, err := a.endpoint("")
	if err != nil {
		return nil, err
	}
	return a.media.GetSimilarItems(ctx, ep, itemID, limit)
}

func (a *App) GetStudioItems(ctx context.Context, studioID string, limit int) ([]media.MediaItem, error) {
	ep, err := a.endpoint("")
	if err != nil {
		return nil, err
	}
	return a.media.GetStudioItems(ctx, ep, studioID, limit)
}

func (a *App) GetStudioItemsByName(ctx context.Context, name string, limit int) ([]media.MediaItem, error) {
	ep, err := a.endpoint("")
	if err != nil {
		return nil, err
	}
	return a.media.GetStudioItemsByName(ctx, ep, name, limit)
}

func (a *App) GetItemGallery(ctx context.Context, itemID string) ([]media.GalleryImage, error) {
	ep, err := a.endpoint("")
	if err != nil {
		return nil, err
	}
	return a.media.GetItemGallery(ctx, ep, itemID)
}

func (a *App) GetPersonItems(ctx context.Context, personID string, limit int) ([]media.MediaItem, error) {
	ep, err := a.endpoint("")
	if err != nil {
		return nil, err
	}
	return a.media.GetPersonItems(ctx, ep, personID, limit)
}

func (a *App) GetPersonItemsByName(ctx context.Context, name string, limit int) ([]media.MediaItem, error) {
	ep, err := a.endpoint("")
	if err != nil {
		return nil, err
	}
	return a.media.GetPersonItemsByName(ctx, ep, name, limit)
}

func (a *App) SearchMedia(ctx context.Context, query, scopeServerID string, limit int) ([]media.SearchGroup, error) {
	return a.searchServers(ctx, query, scopeServerID, limit, a.media.Search)
}

func (a *App) SearchPeople(ctx context.Context, query, scopeServerID string, limit int) ([]media.SearchGroup, error) {
	return a.searchServers(ctx, query, scopeServerID, limit, a.media.SearchPeople)
}

func (a *App) searchServers(ctx context.Context, query, scopeServerID string, limit int, search func(context.Context, media.Endpoint, string, int, int) (media.MediaPage, error)) ([]media.SearchGroup, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return []media.SearchGroup{}, nil
	}
	profiles, activeID := a.store.Servers()
	if scopeServerID == "" {
		if activeID == "" {
			return []media.SearchGroup{}, nil
		}
		scopeServerID = activeID
	}
	if scopeServerID != "all" {
		profile, ok := a.store.FindServer(scopeServerID)
		if !ok {
			return nil, errors.New("服务器不存在")
		}
		profiles = []store.ServerProfile{profile}
	} else {
		profiles = slices.DeleteFunc(profiles, func(p store.ServerProfile) bool { return p.Private && p.ID != activeID })
	}
	result := make([]media.SearchGroup, len(profiles))
	var workers sync.WaitGroup
	count := min(2, len(profiles))
	for worker := range count {
		workers.Go(func() {
			for i := worker; i < len(profiles) && ctx.Err() == nil; i += count {
				p := profiles[i]
				result[i] = media.SearchGroup{ServerID: p.ID, ServerName: p.Name, Items: []media.MediaItem{}}
				ep, err := a.endpoint(p.ID)
				if err != nil {
					result[i].Error = "服务器连接不可用"
					continue
				}
				page, err := search(ctx, ep, query, 0, min(limit, 100))
				if err != nil {
					result[i].Error = "搜索此服务器失败"
					continue
				}
				result[i].Items, result[i].Total = page.Items, page.Total
			}
		})
	}
	workers.Wait()
	return result, ctx.Err()
}

func (a *App) GetAggregatedView(ctx context.Context, section string, includePrivate bool) ([]media.AggregatedServerGroup, error) {
	section = strings.TrimSpace(section)
	switch section {
	case "resume", "favorites", "libraries":
	default:
		return nil, errors.New("不支持的聚合视图类型")
	}

	profiles, activeID := a.store.Servers()
	if !includePrivate {
		profiles = slices.DeleteFunc(profiles, func(p store.ServerProfile) bool {
			return p.Private && p.ID != activeID
		})
	}
	if len(profiles) == 0 {
		return []media.AggregatedServerGroup{}, nil
	}

	var hidden map[string]bool
	if section == "libraries" {
		prefs := a.store.GetPreferences()
		hidden = make(map[string]bool, len(prefs.HiddenLibraryIDs))
		for _, id := range prefs.HiddenLibraryIDs {
			hidden[id] = true
		}
	}

	result := make([]media.AggregatedServerGroup, len(profiles))
	var workers sync.WaitGroup
	count := min(2, len(profiles))
	for worker := range count {
		workers.Go(func() {
			for i := worker; i < len(profiles) && ctx.Err() == nil; i += count {
				p := profiles[i]
				group := media.AggregatedServerGroup{
					ServerID:   p.ID,
					ServerName: p.Name,
					ServerType: p.ServerType,
					Items:      []media.MediaItem{},
					Libraries:  []media.LibraryView{},
				}
				ep, err := a.endpoint(p.ID)
				if err != nil {
					group.Error = "服务器连接不可用"
					result[i] = group
					continue
				}
				if group.ServerType == "" {
					group.ServerType = ep.ServerType
				}
				switch section {
				case "resume":
					items, err := a.media.GetResumeItems(ctx, ep, 16)
					if err != nil {
						group.Error = "继续观看加载失败：" + err.Error()
					} else if items != nil {
						group.Items = items
					}
				case "favorites":
					items, err := a.media.GetFavorites(ctx, ep, "", 48)
					if err != nil {
						group.Error = "收藏内容加载失败：" + err.Error()
					} else if items != nil {
						group.Items = items
					}
				case "libraries":
					libs, err := a.media.GetLibraries(ctx, ep)
					if err != nil {
						group.Error = "媒体库加载失败：" + err.Error()
					} else {
						for _, lib := range libs {
							if !hidden[ep.ServerID+":"+lib.ID] && !hidden[lib.ID] {
								group.Libraries = append(group.Libraries, lib)
							}
						}
					}
				}
				result[i] = group
			}
		})
	}
	workers.Wait()
	return result, ctx.Err()
}

func (a *App) ToggleFavorite(ctx context.Context, itemID string, favorite bool) (bool, error) {
	ep, err := a.endpoint("")
	if err != nil {
		return false, err
	}
	if err := a.media.SetFavorite(ctx, ep, itemID, favorite); err != nil {
		return false, err
	}
	return favorite, nil
}

func (a *App) MarkPlayed(ctx context.Context, itemID string, played bool) (bool, error) {
	ep, err := a.endpoint("")
	if err != nil {
		return false, err
	}
	if err := a.media.SetPlayed(ctx, ep, itemID, played); err != nil {
		return false, err
	}
	if played {
		_ = a.media.ResetProgress(ctx, ep, itemID)
	}
	return played, nil
}

func (a *App) ResetProgress(ctx context.Context, itemID string) error {
	ep, err := a.endpoint("")
	if err != nil {
		return err
	}
	return a.media.ResetProgress(ctx, ep, itemID)
}

func (a *App) GetFavorites(ctx context.Context, mediaType string, limit int) ([]media.MediaItem, error) {
	ep, err := a.endpoint("")
	if err != nil {
		return nil, err
	}
	return a.media.GetFavorites(ctx, ep, mediaType, limit)
}
