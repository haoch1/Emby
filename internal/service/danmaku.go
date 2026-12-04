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
	lifetime                 context.Context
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
	var serverID string
	item := danmakuItem{lifetime: a.ctx}
	if p := a.play; p != nil && !p.finished && p.plan.ItemID == itemID {
		serverID = p.plan.ServerID
		item.playbackID, item.lifetime = p.session.SessionID, p.ctx
		item.duration = p.controller.Snapshot().DurationSeconds
		if item.duration <= 0 {
			item.duration = p.plan.DurationSeconds
		}
		item.title, item.episode = p.plan.SeriesName, p.plan.EpisodeCode
		if item.title == "" {
			item.title = p.plan.ItemName
		}
		if p.plan.EpisodeNumber > 0 {
			item.episode = strconv.Itoa(p.plan.EpisodeNumber)
		}
		name, _, _ := strings.Cut(p.plan.Version.Name, "?")
		name, _, _ = strings.Cut(name, "#")
		item.filename = path.Base(strings.ReplaceAll(name, "\\", "/"))
		if item.filename == "." || path.Ext(item.filename) == "" {
			item.filename = strings.TrimSpace(p.plan.SeriesName + " " + p.plan.EpisodeCode + " " + p.plan.ItemName)
		}
	} else {
		_, serverID = a.store.Servers()
	}
	if serverID == "" {
		return danmakuItem{}, errors.New("服务器不存在")
	}
	key, _ := json.Marshal([2]string{serverID, itemID})
	item.key = string(key)
	return item, nil
}

func (a *App) GetDanmakuStatus(ctx context.Context, itemID string) (DanmakuMatchStatus, error) {
	return a.matchDanmaku(ctx, itemID, false)
}

func (a *App) RematchDanmaku(ctx context.Context, itemID string) (DanmakuMatchStatus, error) {
	return a.matchDanmaku(ctx, itemID, true)
}

func (a *App) matchDanmaku(ctx context.Context, itemID string, manual bool) (DanmakuMatchStatus, error) {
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
	if !manual && ok && binding.Disabled {
		return status, nil
	}
	a.danmakuMu.Lock()
	if !manual && a.danmakuLoaded.samePlayback(item) && a.danmakuStatus.SourceID == "" && a.danmakuStatus.Matched {
		status = a.danmakuStatus
		a.danmakuMu.Unlock()
		return status, nil
	}
	a.danmakuMu.Unlock()
	if episodeID := numericEpisodeID(binding.EpisodeID); !manual && episodeID > 0 {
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
	if !manual && (!prefs.Enabled || !prefs.AutoMatch) || item.title == "" {
		return status, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	stop := context.AfterFunc(item.lifetime, cancel)
	defer stop()
	var failures []error
	for _, source := range prefs.Sources {
		attempt, stop := context.WithTimeout(ctx, 25*time.Second)
		match, err := a.danmaku.AutoMatch(attempt, source.Address, item.filename, item.duration, item.title, item.episode)
		stop()
		if ctx.Err() != nil {
			return status, ctx.Err()
		}
		if err != nil {
			failures = append(failures, err)
			continue
		}
		if match == nil {
			continue
		}
		if id := numericEpisodeID(match.EpisodeID); id > 0 {
			return DanmakuMatchStatus{ItemID: itemID, EpisodeID: id, SourceID: source.ID, Matched: true}, nil
		}
	}
	if len(failures) > 0 && len(failures) == len(prefs.Sources) {
		return status, errors.Join(failures...)
	}
	return status, nil
}

func (a *App) SearchDanmaku(ctx context.Context, keyword, sourceID string) ([]DanmakuAnimeMatch, error) {
	keyword = strings.TrimSpace(keyword)
	sources := a.store.DanmakuSources()
	if sourceID != "" {
		index := slices.IndexFunc(sources, func(s store.DanmakuSource) bool { return s.ID == sourceID })
		if index < 0 {
			return nil, errors.New("弹幕源不存在")
		}
		sources = sources[index : index+1]
	}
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
		return nil, errors.Join(errs...)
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
	ctx, finish := a.beginDanmakuLoad(ctx, item)
	defer finish()
	id := strconv.FormatInt(episodeID, 10)
	comments, err := a.danmaku.LoadComments(ctx, source.Address, id, prefs.ZhConvert, prefs.BlockKeywords)
	if err != nil {
		return DanmakuPayload{}, err
	}
	return a.danmakuPayload(ctx, item, DanmakuMatchStatus{ItemID: itemID, EpisodeID: episodeID, SourceID: source.ID, Matched: true}, comments)
}

func (a *App) ImportDanmakuXML(itemID, xmlContent string) (DanmakuPayload, error) {
	item, err := a.danmakuItem(itemID)
	if err != nil {
		return DanmakuPayload{}, err
	}
	ctx, finish := a.beginDanmakuLoad(item.lifetime, item)
	defer finish()
	prefs := a.store.GetPreferences().Danmaku
	comments, err := danmaku.ParseBilibiliXML(xmlContent, prefs.ZhConvert, prefs.BlockKeywords)
	if err != nil {
		return DanmakuPayload{}, err
	}
	return a.danmakuPayload(ctx, item, DanmakuMatchStatus{ItemID: itemID, Matched: true}, comments)
}

type danmakuLoad struct {
	ctx    context.Context
	cancel context.CancelFunc
}

// Per item, the most recent source selection owns the saved binding, even when
// an older provider responds last. Independent items can load concurrently.
func (a *App) beginDanmakuLoad(parent context.Context, item danmakuItem) (context.Context, func()) {
	ctx, cancel := context.WithCancel(parent)
	stop := context.AfterFunc(item.lifetime, cancel)
	a.danmakuMu.Lock()
	if a.danmakuLoads == nil {
		a.danmakuLoads = make(map[string]danmakuLoad)
	}
	if previous, ok := a.danmakuLoads[item.key]; ok {
		previous.cancel()
	}
	a.danmakuLoads[item.key] = danmakuLoad{ctx, cancel}
	a.danmakuMu.Unlock()
	return ctx, func() {
		stop()
		cancel()
		a.danmakuMu.Lock()
		if a.danmakuLoads[item.key].ctx == ctx {
			delete(a.danmakuLoads, item.key)
		}
		a.danmakuMu.Unlock()
	}
}

func (a *App) danmakuPayload(ctx context.Context, item danmakuItem, status DanmakuMatchStatus, comments []danmaku.Comment) (DanmakuPayload, error) {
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
	if err := ctx.Err(); err != nil {
		return DanmakuPayload{}, err
	}
	if err := item.lifetime.Err(); err != nil {
		return DanmakuPayload{}, err
	}
	if status.SourceID != "" {
		id := strconv.FormatInt(status.EpisodeID, 10)
		saved, _ := a.store.GetDanmakuBinding(item.key)
		if saved.SourceID != status.SourceID || saved.EpisodeID != id || saved.Disabled {
			if err := a.store.SetDanmakuBinding(item.key, store.DanmakuBinding{SourceID: status.SourceID, EpisodeID: id}); err != nil {
				a.log("WARN", "danmaku", "无法保存弹幕匹配")
			}
		}
	}
	item.lifetime = nil
	a.danmakuLoaded, a.danmakuStatus = item, status
	return DanmakuPayload{Comments: comments, Heatmap: heat, Status: status}, nil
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
