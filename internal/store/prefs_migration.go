package store

import (
	"encoding/json"
	"errors"
	"strings"
)

const configVersion = 3

func decodeConfig(raw []byte) (configData, bool, error) {
	data := configData{
		Version: configVersion, Preferences: DefaultPreferences(),
		DanmakuBindings: make(map[string]DanmakuBinding),
		SeriesPlayback:  make(map[string]map[string]SeriesPlaybackMemory),
	}
	if len(raw) == 0 {
		return data, true, nil
	}
	var fields struct {
		Version        int
		Preferences    json.RawMessage
		DanmakuSources []DanmakuSource
		Servers        []struct {
			Lines []struct {
				ID       string
				TokenEnc []byte
			}
		}
		WatchRecords []struct {
			SourceKind string
			Record     struct {
				ServerID   string
				EmbyItemID string
				Title      string
				PosterURL  string
			}
		}
	}
	var wire struct {
		*configData
		Preferences json.RawMessage `json:"preferences"`
	}
	wire.configData = &data
	if err := json.Unmarshal(raw, &wire); err != nil {
		return data, false, err
	}
	if err := json.Unmarshal(raw, &fields); err != nil {
		return data, false, err
	}
	if fields.Version > configVersion {
		return data, false, errors.New("配置文件版本较新")
	}
	if data.DanmakuBindings == nil {
		data.DanmakuBindings = make(map[string]DanmakuBinding)
	}
	if data.SeriesPlayback == nil {
		data.SeriesPlayback = make(map[string]map[string]SeriesPlaybackMemory)
	}
	if len(fields.Preferences) > 0 && string(fields.Preferences) != "null" {
		prefRaw := fields.Preferences
		if fields.Version < configVersion {
			var options map[string]json.RawMessage
			if err := json.Unmarshal(prefRaw, &options); err != nil {
				return data, false, err
			}
			if value := options["posterScale"]; len(value) > 0 && value[0] != '"' {
				delete(options, "posterScale")
			}
			prefRaw, _ = json.Marshal(options)
		}
		if err := json.Unmarshal(prefRaw, &data.Preferences); err != nil {
			return data, false, err
		}
	}
	data.Preferences = normalizePreferences(data.Preferences)
	if fields.Version >= configVersion {
		return data, false, nil
	}

	var old struct {
		Mode            string
		Theme           string
		ShowRatingBadge *bool
		HWDec           string
		HwDecode        string
		HDRToneMapping  string
		HdrMode         string
		SubtitleScale   float64
		SubtitleStyle   struct {
			Scale          float64
			SecondaryScale float64
			VerticalPos    float64
			ConvertTC      string
		}
		ProxyMode            string
		ProxyURL             string
		IgnoreTLS            *bool
		Enable302Cache       *bool
		TurboEnabled         *bool
		TurboConcurrency     int
		CacheLimitMB         int
		SeriesPlaybackMemory map[string]SeriesPlaybackMemory
	}
	if err := json.Unmarshal(fields.Preferences, &old); len(fields.Preferences) > 0 && err != nil {
		return data, false, err
	}
	p := &data.Preferences
	p.Theme = firstNonEmpty(old.Theme, old.Mode, p.Theme)
	if old.ShowRatingBadge != nil {
		p.ShowRatingBadges = *old.ShowRatingBadge
	}
	if hw := firstNonEmpty(old.HWDec, old.HwDecode); hw != "" {
		p.HardwareDecode = hw != "sw" && hw != "no"
	}
	switch hdr := firstNonEmpty(old.HDRToneMapping, old.HdrMode); hdr {
	case "tonemap":
		p.ColorPipeline.ToneMapping = "bt.2446a"
	case "passthrough":
		p.ColorPipeline.DynamicRange = "hdr"
	case "sdr":
		p.ColorPipeline.DynamicRange = "sdr"
	case "bt.2446a", "spline", "hable":
		p.ColorPipeline.ToneMapping = hdr
	}
	p.Subtitle.Scale = positive(old.SubtitleStyle.Scale, positive(old.SubtitleScale, p.Subtitle.Scale))
	p.Subtitle.SecondaryScale = positive(old.SubtitleStyle.SecondaryScale, p.Subtitle.SecondaryScale)
	if old.SubtitleStyle.VerticalPos > 0 && old.SubtitleStyle.VerticalPos <= 100 {
		p.Subtitle.BottomMarginPct = 100 - old.SubtitleStyle.VerticalPos
	}
	p.Subtitle.ZhConvert = firstNonEmpty(old.SubtitleStyle.ConvertTC, p.Subtitle.ZhConvert)
	p.Network.ProxyMode = firstNonEmpty(old.ProxyMode, p.Network.ProxyMode)
	p.Network.ProxyURL = firstNonEmpty(old.ProxyURL, p.Network.ProxyURL)
	if old.IgnoreTLS != nil {
		p.Network.AllowInsecureTLS = *old.IgnoreTLS
	}
	if old.Enable302Cache != nil {
		p.Network.RedirectCacheEnabled = *old.Enable302Cache
	}
	if old.TurboConcurrency > 0 {
		p.Network.PrefetchConcurrency = old.TurboConcurrency
	}
	if old.TurboEnabled != nil && !*old.TurboEnabled {
		p.Network.PrefetchConcurrency = 0
	}
	if old.CacheLimitMB > 0 {
		p.Network.ImageCacheLimitMB = old.CacheLimitMB
	}
	if fields.DanmakuSources != nil {
		p.Danmaku.Sources = fields.DanmakuSources
	}
	// Older clients stored a numeric poster size.
	var poster struct{ PosterScale float64 }
	_ = json.Unmarshal(fields.Preferences, &poster)
	switch {
	case poster.PosterScale > 0 && poster.PosterScale < 0.9:
		p.PosterScale = "compact"
	case poster.PosterScale > 1.1:
		p.PosterScale = "large"
	}
	data.Preferences = normalizePreferences(*p)
	for i := range data.Servers {
		entry := &data.Servers[i]
		entry.ServerType = choice(strings.ToLower(entry.ServerType), "emby", "jellyfin")
		entry.LineTokens = make(map[string][]byte)
		for _, line := range fields.Servers[i].Lines {
			if len(line.TokenEnc) > 0 {
				entry.LineTokens[line.ID] = line.TokenEnc
			}
		}
		if err := normalizeLines(&entry.ServerProfile); err != nil {
			return data, false, err
		}
	}
	migrated := make([]WatchRecord, 0, len(data.WatchRecords))
	for i, record := range data.WatchRecords {
		old := fields.WatchRecords[i]
		if old.SourceKind != "" && !strings.EqualFold(old.SourceKind, "emby") && !strings.EqualFold(old.SourceKind, "jellyfin") {
			continue
		}
		record.ServerID = firstNonEmpty(record.ServerID, old.Record.ServerID)
		record.ItemID = firstNonEmpty(record.ItemID, old.Record.EmbyItemID)
		record.Title = firstNonEmpty(record.Title, old.Record.Title)
		record.ImageURL = firstNonEmpty(record.ImageURL, old.Record.PosterURL)
		if record.ServerID != "" && record.ItemID != "" {
			migrated = append(migrated, record)
		}
	}
	data.WatchRecords = migrated
	if data.ActiveServerID != "" && len(old.SeriesPlaybackMemory) > 0 {
		data.SeriesPlayback[data.ActiveServerID] = old.SeriesPlaybackMemory
	}
	data.Version = configVersion
	return data, true, nil
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
