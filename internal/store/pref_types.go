package store

import (
	"math"
	"slices"
	"strings"

	"emby/internal/netx"
)

type Preferences struct {
	Theme              string              `json:"theme"`
	SidebarCollapsed   bool                `json:"sidebarCollapsed"`
	ShowCarousel       bool                `json:"showCarousel"`
	ShowRatingBadges   bool                `json:"showRatingBadges"`
	ShowUnplayedBadges bool                `json:"showUnplayedBadges"`
	PosterScale        string              `json:"posterScale"`
	HiddenLibraryIDs   []string            `json:"hiddenLibraryIds"`
	HardwareDecode     bool                `json:"hardwareDecode"`
	ColorPipeline      ColorPipeline       `json:"colorPipeline"`
	DefaultSpeed       float64             `json:"defaultSpeed"`
	SeekStepSeconds    float64             `json:"seekStepSeconds"`
	AutoPlayNext       bool                `json:"autoPlayNext"`
	SkipIntroOutro     bool                `json:"skipIntroOutro"`
	Subtitle           SubtitleStyleConfig `json:"subtitle"`
	Danmaku            DanmakuPreferences  `json:"danmaku"`
	Network            NetworkPreferences  `json:"network"`
	UpdateChannel      string              `json:"updateChannel"`
}

type ColorPipeline struct {
	DynamicRange string `json:"dynamicRange"`
	ToneMapping  string `json:"toneMapping"`
	RangeBoost   string `json:"rangeBoost"`
	ColorMode    string `json:"colorMode"`
	Deinterlace  bool   `json:"deinterlace"`
}

type SubtitleStyleConfig struct {
	PrimaryLang       string  `json:"primaryLang"`
	SecondaryLang     string  `json:"secondaryLang"`
	DualEnabled       bool    `json:"dualEnabled"`
	RememberPerSeries bool    `json:"rememberPerSeries"`
	FontFamily        string  `json:"fontFamily"`
	FontSize          float64 `json:"fontSize"`
	Scale             float64 `json:"scale"`
	SecondaryScale    float64 `json:"secondaryScale"`
	PrimaryColor      string  `json:"primaryColor"`
	SecondaryColor    string  `json:"secondaryColor"`
	OutlineWidth      float64 `json:"outlineWidth"`
	ShadowDepth       float64 `json:"shadowDepth"`
	BGOpacity         float64 `json:"bgOpacity"`
	BottomMarginPct   float64 `json:"bottomMarginPct"`
	LineGapPx         float64 `json:"lineGapPx"`
	HUDLiftPct        float64 `json:"hudLiftPct"`
	OverrideAss       string  `json:"overrideAss"`
	ZhConvert         string  `json:"zhConvert"`
	AutoAlignEnabled  bool    `json:"autoAlignEnabled"`
}

type DanmakuPreferences struct {
	Enabled       bool            `json:"enabled"`
	AutoMatch     bool            `json:"autoMatch"`
	ZhConvert     string          `json:"zhConvert"`
	Opacity       float64         `json:"opacity"`
	FontSize      float64         `json:"fontSize"`
	Speed         float64         `json:"speed"`
	DisplayArea   float64         `json:"displayArea"`
	MaxLines      int             `json:"maxLines"`
	Bold          bool            `json:"bold"`
	ShowHeatmap   bool            `json:"showHeatmap"`
	OffsetSeconds float64         `json:"offsetSeconds"`
	BlockKeywords string          `json:"blockKeywords"`
	Sources       []DanmakuSource `json:"sources"`
}

type NetworkPreferences struct {
	ProxyMode            string `json:"proxyMode"`
	ProxyURL             string `json:"proxyUrl"`
	AllowInsecureTLS     bool   `json:"allowInsecureTls"`
	RedirectCacheEnabled bool   `json:"redirectCacheEnabled"`
	PrefetchConcurrency  int    `json:"prefetchConcurrency"`
	ImageCacheLimitMB    int    `json:"imageCacheLimitMB"`
}

type VideoAdjust struct {
	Brightness float64 `json:"brightness"`
	Contrast   float64 `json:"contrast"`
	Saturation float64 `json:"saturation"`
	Gamma      float64 `json:"gamma"`
}

type SeriesPlaybackMemory struct {
	AudioIndex        *int `json:"audioIndex,omitempty"`
	SubtitleIndex     *int `json:"subtitleIndex,omitempty"`
	SecondarySubIndex *int `json:"secondarySubIndex,omitempty"`
	SkipIntroSec      *int `json:"skipIntroSec,omitempty"`
	SkipOutroSec      *int `json:"skipOutroSec,omitempty"`
}

func DefaultSubtitleStyle() SubtitleStyleConfig {
	return SubtitleStyleConfig{
		PrimaryLang: "zh-Hans", SecondaryLang: "en", RememberPerSeries: true,
		FontFamily: "Segoe UI Variable Display", FontSize: 36, Scale: 1, SecondaryScale: 0.68,
		PrimaryColor: "#FFFFFF", SecondaryColor: "#F5A623", OutlineWidth: 3, ShadowDepth: 2,
		BottomMarginPct: 8, LineGapPx: 6, HUDLiftPct: 8, OverrideAss: "no", ZhConvert: "off",
	}
}

func DefaultPreferences() Preferences {
	return Preferences{
		Theme: "system", ShowCarousel: false, ShowRatingBadges: true, ShowUnplayedBadges: true,
		PosterScale: "standard", HiddenLibraryIDs: []string{}, HardwareDecode: true,
		ColorPipeline: ColorPipeline{DynamicRange: "auto", ToneMapping: "auto", RangeBoost: "off", ColorMode: "standard"},
		DefaultSpeed:  1, SeekStepSeconds: 10, AutoPlayNext: true, Subtitle: DefaultSubtitleStyle(),
		Danmaku: DanmakuPreferences{AutoMatch: true, ZhConvert: "off", Opacity: 0.8, FontSize: 24, Speed: 1, DisplayArea: 0.5, MaxLines: 10, ShowHeatmap: true,
			Sources: []DanmakuSource{{ID: "dandan-official", Name: "弹弹Play 官方源", Address: "https://api.dandanplay.net/api/v2"}}},
		Network:       NetworkPreferences{ProxyMode: "system", RedirectCacheEnabled: true, PrefetchConcurrency: 0, ImageCacheLimitMB: 512},
		UpdateChannel: "stable",
	}
}

func (p Preferences) ToNetPolicy() netx.Policy {
	n := p.Network
	return netx.Policy{
		ProxyMode: n.ProxyMode, ProxyURL: n.ProxyURL, IgnoreTLS: n.AllowInsecureTLS,
		Enable302Cache: n.RedirectCacheEnabled, TurboEnabled: n.PrefetchConcurrency > 0, TurboConcurrency: n.PrefetchConcurrency,
	}.Normalize()
}

func normalizePreferences(p Preferences) Preferences {
	fallback := DefaultPreferences()
	p.Theme = choice(p.Theme, "system", "light", "dark")
	p.PosterScale = choice(p.PosterScale, "standard", "compact", "large")
	p.UpdateChannel = choice(p.UpdateChannel, "stable", "prerelease")
	p.HiddenLibraryIDs = slices.Clone(p.HiddenLibraryIDs)
	if p.HiddenLibraryIDs == nil {
		p.HiddenLibraryIDs = []string{}
	}
	p.ColorPipeline.DynamicRange = choice(p.ColorPipeline.DynamicRange, "auto", "hdr", "sdr")
	p.ColorPipeline.ToneMapping = choice(p.ColorPipeline.ToneMapping, "auto", "bt.2446a", "spline", "hable")
	p.ColorPipeline.RangeBoost = choice(p.ColorPipeline.RangeBoost, "off", "low", "medium", "high")
	p.ColorPipeline.ColorMode = choice(p.ColorPipeline.ColorMode, "standard", "vivid", "cinema")
	p.Subtitle.ZhConvert = choice(p.Subtitle.ZhConvert, "off", "s2t", "t2s")
	p.Subtitle.OverrideAss = choice(p.Subtitle.OverrideAss, "no", "scale", "strip", "force", "yes")
	p.Danmaku.ZhConvert = choice(p.Danmaku.ZhConvert, "off", "s2t", "t2s")
	p.Danmaku.Sources = slices.Clone(p.Danmaku.Sources)
	if p.Danmaku.Sources == nil {
		p.Danmaku.Sources = []DanmakuSource{}
	}
	p.Network.ProxyMode = choice(p.Network.ProxyMode, "system", "direct", "custom")
	p.Network.ProxyURL = strings.TrimSpace(p.Network.ProxyURL)
	if p.Network.PrefetchConcurrency < 0 {
		p.Network.PrefetchConcurrency = fallback.Network.PrefetchConcurrency
	}
	p.Network.PrefetchConcurrency = min(p.Network.PrefetchConcurrency, 2)
	if p.Network.ImageCacheLimitMB <= 0 {
		p.Network.ImageCacheLimitMB = fallback.Network.ImageCacheLimitMB
	}
	p.DefaultSpeed = positive(p.DefaultSpeed, fallback.DefaultSpeed)
	p.SeekStepSeconds = positive(p.SeekStepSeconds, fallback.SeekStepSeconds)
	p.Subtitle.FontSize = positive(p.Subtitle.FontSize, fallback.Subtitle.FontSize)
	p.Subtitle.Scale = positive(p.Subtitle.Scale, fallback.Subtitle.Scale)
	p.Subtitle.SecondaryScale = positive(p.Subtitle.SecondaryScale, fallback.Subtitle.SecondaryScale)
	return p
}

func positive(value, fallback float64) float64 {
	if value <= 0 || math.IsNaN(value) || math.IsInf(value, 0) {
		return fallback
	}
	return value
}

func choice(value string, fallback string, others ...string) string {
	if slices.Contains(others, value) {
		return value
	}
	return fallback
}
