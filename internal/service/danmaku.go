package service

import (
	"context"
	"encoding/json"
	"errors"
	"path"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"emby/internal/danmaku"
	"emby/internal/store"
)

type DanmakuMatchStatus struct {
	ItemID    string `json:"itemId"`
	EpisodeID int64  `json:"episodeId,omitempty"`
	SourceID  string `json:"sourceId,omitempty"`
	Matched   bool   `json:"matched"`
	Count     int    `json:"count"`
}

type DanmakuAnimeMatch struct {
	EpisodeID    int64  `json:"episodeId"`
	AnimeTitle   string `json:"animeTitle"`
	EpisodeTitle string `json:"episodeTitle"`
	SourceID     string `json:"sourceId"`
}

type DanmakuPayload struct {
	Comments []danmaku.Comment  `json:"comments"`
	Heatmap  []int              `json:"heatmap"`
	Status   DanmakuMatchStatus `json:"status"`
}

type danmakuItem struct {
	key                      string
	playbackID               string
	duration                 float64
	title, episode, filename string
}

func (i danmakuItem) samePlayback(other danmakuItem) bool {
	return i.key == other.key && i.playbackID == other.playbackID
}

func (a *App) danmakuItem(itemID string) (danmakuItem, error) {
	if strings.TrimSpace(itemID) == "" {
		return danmakuItem{}, errors.New("缺少媒体 ID")
	}
	a.playMu.Lock()
	defer a.playMu.Unlock()
	_, serverID := a.store.Servers()
	var item danmakuItem
	if p := a.play; p != nil && !p.finished && p.plan.ItemID == itemID {
		serverID = p.plan.ServerID
		item.playbackID, item.duration = p.session.SessionID, p.snapshot(p.controller.Snapshot()).DurationSeconds
		item.title, item.episode = p.plan.SeriesName, p.plan.EpisodeCode
		if item.title == "" {
			item.title = p.plan.ItemName
		}
		if p.plan.EpisodeNumber > 0 {
			item.episode = strconv.Itoa(p.plan.EpisodeNumber)
		}
		item.filename = path.Base(strings.ReplaceAll(p.plan.Version.Name, "\\", "/"))
		if item.filename == "." || path.Ext(item.filename) == "" {
			item.filename = strings.TrimSpace(p.plan.SeriesName + " " + p.plan.EpisodeCode + " " + p.plan.ItemName)
		}
	}
	if serverID == "" {
		return danmakuItem{}, errors.New("服务器不存在")
	}
	key, _ := json.Marshal([2]string{serverID, itemID})
	item.key = string(key)
	return item, nil
}

func (a *App) GetDanmakuStatus(ctx context.Context, itemID string) (DanmakuMatchStatus, error) {
	status := DanmakuMatchStatus{ItemID: itemID}
	item, err := a.danmakuItem(itemID)
	if err != nil {
		return status, err
	}
	prefs := a.store.GetPreferences().Danmaku
	binding, ok := a.store.GetDanmakuBinding(item.key)
	if !ok {
		if profiles, _ := a.store.Servers(); len(profiles) == 1 {
			binding, ok = a.store.GetDanmakuBinding(itemID)
		}
	}
	if ok && binding.Disabled {
		return status, nil
	}
	a.danmakuMu.Lock()
	if a.danmakuLoaded.samePlayback(item) && a.danmakuStatus.SourceID == "" && a.danmakuStatus.Matched {
		status = a.danmakuStatus
		a.danmakuMu.Unlock()
		return status, nil
	}
	a.danmakuMu.Unlock()
	if episodeID := numericEpisodeID(binding.EpisodeID); episodeID > 0 {
		for _, source := range prefs.Sources {
			if source.ID == binding.SourceID {
				status.EpisodeID, status.SourceID, status.Matched = episodeID, source.ID, true
				a.danmakuMu.Lock()
				if a.danmakuLoaded.samePlayback(item) && a.danmakuStatus.SourceID == source.ID && a.danmakuStatus.EpisodeID == episodeID {
					status.Count = a.danmakuStatus.Count
				}
				a.danmakuMu.Unlock()
				return status, nil
			}
		}
	}
	if !prefs.Enabled || !prefs.AutoMatch || item.title == "" {
		return status, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	for _, source := range prefs.Sources {
		match, err := a.danmaku.AutoMatch(ctx, source.Address, item.filename, item.duration, item.title, item.episode)
		if ctx.Err() != nil {
			break
		}
		if err != nil || match == nil {
			continue
		}
		if id := numericEpisodeID(match.EpisodeID); id > 0 {
			return DanmakuMatchStatus{ItemID: itemID, EpisodeID: id, SourceID: source.ID, Matched: true}, nil
		}
	}
	return status, nil
}

func (a *App) SearchDanmaku(ctx context.Context, keyword string) ([]DanmakuAnimeMatch, error) {
	keyword = strings.TrimSpace(keyword)
	sources := a.store.DanmakuSources()
	result := []DanmakuAnimeMatch{}
	if keyword == "" || len(sources) == 0 {
		return result, nil
	}
	matches := make([][]DanmakuAnimeMatch, len(sources))
	errs := make([]error, len(sources))
	var workers sync.WaitGroup
	count := min(4, len(sources))
	for worker := range count {
		workers.Go(func() {
			for i := worker; i < len(sources) && ctx.Err() == nil; i += count {
				source := sources[i]
				var found []danmaku.Match
				found, errs[i] = a.danmaku.Search(ctx, source.Address, keyword, "")
				for _, m := range found {
					if id := numericEpisodeID(m.EpisodeID); id > 0 {
						matches[i] = append(matches[i], DanmakuAnimeMatch{id, m.AnimeTitle, m.EpisodeTitle, source.ID})
					}
				}
			}
		})
	}
	workers.Wait()
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if !slices.Contains(errs, nil) {
		return nil, errors.New("无法搜索弹幕源")
	}
	for _, m := range matches {
		result = append(result, m...)
	}
	return result, nil
}

func (a *App) LoadDanmakuComments(ctx context.Context, itemID string, episodeID int64, sourceID string) (DanmakuPayload, error) {
	if episodeID <= 0 {
		return DanmakuPayload{}, errors.New("弹幕剧集 ID 无效")
	}
	item, err := a.danmakuItem(itemID)
	if err != nil {
		return DanmakuPayload{}, err
	}
	prefs := a.store.GetPreferences().Danmaku
	index := slices.IndexFunc(prefs.Sources, func(s store.DanmakuSource) bool { return sourceID == "" || s.ID == sourceID })
	if index < 0 {
		return DanmakuPayload{}, errors.New("弹幕源不存在")
	}
	source := prefs.Sources[index]
	id := strconv.FormatInt(episodeID, 10)
	comments, err := a.danmaku.LoadComments(ctx, source.Address, id, prefs.ZhConvert, prefs.BlockKeywords)
	if err != nil {
		return DanmakuPayload{}, err
	}
	if err := ctx.Err(); err != nil {
		return DanmakuPayload{}, err
	}
	saved, _ := a.store.GetDanmakuBinding(item.key)
	if saved.SourceID != source.ID || saved.EpisodeID != id || saved.Disabled {
		if err := a.store.SetDanmakuBinding(item.key, store.DanmakuBinding{SourceID: source.ID, EpisodeID: id}); err != nil {
			a.log("WARN", "danmaku", "无法保存弹幕匹配")
		}
	}
	return a.danmakuPayload(item, DanmakuMatchStatus{ItemID: itemID, EpisodeID: episodeID, SourceID: source.ID, Matched: true}, comments), nil
}

func (a *App) ImportDanmakuXML(itemID, xmlContent string) (DanmakuPayload, error) {
	item, err := a.danmakuItem(itemID)
	if err != nil {
		return DanmakuPayload{}, err
	}
	prefs := a.store.GetPreferences().Danmaku
	comments, err := danmaku.ParseBilibiliXML(xmlContent, prefs.ZhConvert, prefs.BlockKeywords)
	if err != nil {
		return DanmakuPayload{}, err
	}
	return a.danmakuPayload(item, DanmakuMatchStatus{ItemID: itemID, Matched: true}, comments), nil
}

func (a *App) danmakuPayload(item danmakuItem, status DanmakuMatchStatus, comments []danmaku.Comment) DanmakuPayload {
	if comments == nil {
		comments = []danmaku.Comment{}
	}
	status.Count = len(comments)
	duration := item.duration
	if duration <= 0 {
		for _, comment := range comments {
			duration = max(duration, comment.TimeSeconds+1)
		}
	}
	heat := danmaku.Heatmap(comments, duration, 120)
	a.danmakuMu.Lock()
	defer a.danmakuMu.Unlock()
	a.danmakuLoaded, a.danmakuStatus = item, status
	return DanmakuPayload{Comments: comments, Heatmap: heat, Status: status}
}

func (a *App) ListDanmakuSources() ([]store.DanmakuSource, error) {
	return a.store.DanmakuSources(), nil
}

func (a *App) SaveDanmakuSources(sources []store.DanmakuSource) ([]store.DanmakuSource, error) {
	a.settingsMu.Lock()
	defer a.settingsMu.Unlock()
	return a.store.SaveDanmakuSources(sources)
}

func numericEpisodeID(raw string) int64 {
	id, _ := strconv.ParseInt(raw, 10, 64)
	return id
}
