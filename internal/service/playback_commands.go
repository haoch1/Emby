package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"

	"emby/internal/mpv"
	"emby/internal/store"
)

func (a *App) PlaybackCommand(ctx context.Context, sessionID, cmd, valueJSON string) (PlaybackSnapshot, error) {
	if cmd == "set-sub-primary" || cmd == "set-sub-secondary" {
		var id int
		if json.Unmarshal([]byte(valueJSON), &id) == nil && id < -1 {
			return a.selectLibrarySubtitle(ctx, sessionID, cmd, -(id + 2))
		}
	}
	a.playMu.Lock()
	defer a.playMu.Unlock()
	p, err := a.playbackByID(sessionID)
	if err != nil {
		return PlaybackSnapshot{}, err
	}
	c := p.controller
	before := c.Snapshot()
	switch cmd {
	case "play":
		err = c.SetPaused(false)
	case "pause":
		err = c.SetPaused(true)
	case "toggle-pause":
		err = c.TogglePause()
	case "seek":
		err = commandValue(valueJSON, c.SeekAbsolute)
	case "seek-rel":
		err = commandValue(valueJSON, c.SeekRelative)
	case "set-volume":
		err = commandValue(valueJSON, c.SetVolume)
	case "set-mute":
		err = commandValue(valueJSON, c.SetMuted)
	case "set-speed":
		err = commandValue(valueJSON, c.SetSpeed)
	case "set-audio", "set-sub-primary", "set-sub-secondary":
		err = commandValue(valueJSON, func(id int) error { return a.selectTrack(p, before, cmd, id) })
	case "set-sub-delay":
		err = commandValue(valueJSON, c.SetSubDelay)
	case "set-sub-secondary-delay":
		err = commandValue(valueJSON, c.SetSecondarySubDelay)
	case "set-audio-delay":
		err = commandValue(valueJSON, c.SetAudioDelay)
	case "set-hwdec":
		err = commandValue(valueJSON, func(on bool) error {
			if on {
				return c.SetHWDec("auto-safe")
			}
			return c.SetHWDec("no")
		})
	case "set-color-pipeline":
		err = commandValue(valueJSON, c.SetColorPipeline)
	case "set-video-adjust":
		err = commandValue(valueJSON, func(v store.VideoAdjust) error {
			native := mpv.VideoAdjust{
				Brightness: adjustValue(v.Brightness), Contrast: adjustValue(v.Contrast),
				Saturation: adjustValue(v.Saturation), Gamma: adjustValue(v.Gamma),
			}
			if err := c.SetVideoAdjust(native); err != nil {
				return err
			}
			p.adjust = store.VideoAdjust{Brightness: float64(native.Brightness), Contrast: float64(native.Contrast),
				Saturation: float64(native.Saturation), Gamma: float64(native.Gamma)}
			return nil
		})
	case "set-chapter":
		err = commandValue(valueJSON, c.SetChapter)
	case "undo-subtitle-sync":
		err = a.undoSubtitleSync(p)
	case "stop":
		a.hideVideoLocked()
		err = c.Stop()
	default:
		return PlaybackSnapshot{}, errors.New("未知的播放命令")
	}
	if err != nil {
		return PlaybackSnapshot{}, fmt.Errorf("播放命令 %s 失败: %w", cmd, err)
	}
	if cmd == "seek" || cmd == "seek-rel" || cmd == "set-chapter" {
		p.seekReport = true
	}
	if cmd == "set-sub-delay" || cmd == "set-sub-secondary-delay" {
		p.subtitleRevision++
	}
	after := c.Snapshot()
	a.updateReporting(p, after)
	return p.snapshot(after), nil
}

func commandValue[T any](raw string, apply func(T) error) error {
	var value *T
	if json.Unmarshal([]byte(raw), &value) != nil || value == nil {
		return errors.New("播放命令参数无效")
	}
	return apply(*value)
}

func adjustValue(value float64) int { return int(math.Round(max(-100, min(value, 100)))) }

func (a *App) selectTrack(p *playback, n mpv.Snapshot, cmd string, id int) error {
	audio := cmd == "set-audio"
	kind := "sub"
	set := p.controller.SetPrimarySub
	index := &p.memory.SubtitleIndex
	slot := 0
	if audio {
		kind, set, index = "audio", p.controller.SetAudioTrack, &p.memory.AudioIndex
	} else if cmd == "set-sub-secondary" {
		set, index, slot = p.controller.SetSecondarySub, &p.memory.SecondarySubIndex, 1
	}
	if !n.FileLoaded {
		return errors.New("轨道尚未加载")
	}
	if id > 0 && p.track(n, kind, id) == nil {
		return errors.New("轨道不存在")
	}
	if id < -1 {
		return errors.New("轨道 ID 无效")
	}
	if err := set(id); err != nil {
		return err
	}
	if !audio {
		p.subtitleRevision++
		p.reload[slot] = ""
	}
	streamIndex := p.streamIndex(n, kind, id)
	if id == 0 {
		streamIndex = -2 // media.PlaybackOptions reserves -2 for disabled.
	} else if kind == "sub" && streamIndex >= 0 && p.subtitles[streamIndex].local {
		return nil
	}
	a.rememberTrack(p, index, streamIndex)
	return nil
}

func (a *App) rememberTrack(p *playback, index **int, streamIndex int) {
	if !p.remember || p.plan.SeriesID == "" || (*index != nil && **index == streamIndex) {
		return
	}
	*index = &streamIndex
	if err := a.store.SetSeriesPlaybackMemory(p.plan.ServerID, p.plan.SeriesID, p.memory); err != nil {
		a.log("WARN", "playback", "无法保存剧集轨道设置")
	}
}

func (p *playback) track(n mpv.Snapshot, kind string, id int) *mpv.Track {
	for i := range n.Tracks {
		if n.Tracks[i].Type == kind && n.Tracks[i].ID == id {
			return &n.Tracks[i]
		}
	}
	return nil
}

func (a *App) ApplySubtitleStyle(sessionID string, style store.SubtitleStyleConfig) error {
	a.playMu.Lock()
	defer a.playMu.Unlock()
	p, err := a.playbackByID(sessionID)
	if err != nil {
		return err
	}
	style.ZhConvert = strings.TrimSpace(style.ZhConvert)
	switch style.ZhConvert {
	case "":
		style.ZhConvert = "off"
	case "off", "s2t", "t2s":
	default:
		return errors.New("字幕简繁转换设置无效")
	}
	if err := p.controller.SetSubtitleStyle(nativeSubtitleStyle(style, false)); err != nil {
		return err
	}
	if style.ZhConvert != p.style.ZhConvert {
		if err := a.gateway.SetSubtitleConversion(p.reg.Token, style.ZhConvert); err != nil {
			return err
		}
		n := p.controller.Snapshot()
		for slot, id := range [2]int{n.PrimarySubID, n.SecondarySubID} {
			index := p.streamIndex(n, "sub", id)
			if sub, ok := p.subtitles[index]; ok && textFormat(sub.source.Format) {
				if err := p.reloadSubtitle(sub, slot); err != nil {
					return err
				}
			}
		}
	}
	p.style = style
	return nil
}
