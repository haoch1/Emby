package service

import (
	"errors"
	"strings"

	"emby/internal/store"
)

func (a *App) GetPreferences() (store.Preferences, error) {
	return a.store.GetPreferences(), nil
}

func (a *App) SavePreferences(prefs store.Preferences) (store.Preferences, error) {
	a.settingsMu.Lock()
	defer a.settingsMu.Unlock()
	return a.savePreferences(prefs)
}

func (a *App) ResetPreferences() (store.Preferences, error) {
	return a.SavePreferences(store.DefaultPreferences())
}

func (a *App) savePreferences(prefs store.Preferences) (store.Preferences, error) {
	previous := a.store.GetPreferences()
	saved, err := a.store.SavePreferences(prefs)
	if err != nil {
		return store.Preferences{}, err
	}
	if saved.Network != previous.Network {
		a.netMgr.Apply(saved.ToNetPolicy())
		a.cache.Configure(saved.Network.ImageCacheLimitMB)
	}
	if saved.Theme != previous.Theme && a.options.ThemeChanged != nil {
		a.options.ThemeChanged()
	}
	return saved, nil
}

func (a *App) GetCacheStats() (store.CacheStats, error) {
	stats := a.cache.Stats()
	stats.PlaybackBytes, stats.PlaybackFiles = a.netMgr.Prefetcher().Stats()
	return stats, nil
}

func (a *App) ClearCache(scope string) (store.CacheStats, error) {
	switch strings.ToLower(strings.TrimSpace(scope)) {
	case "", "all":
		a.cache.Clear("all")
		a.netMgr.Prefetcher().Clear()
		a.netMgr.Redirects().Clear()
	case "artwork", "images":
		a.cache.Clear("artwork")
	case "playback":
		a.netMgr.Prefetcher().Clear()
		a.netMgr.Redirects().Clear()
	default:
		return store.CacheStats{}, errors.New("未知的缓存范围")
	}
	return a.GetCacheStats()
}
