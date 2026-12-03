package service

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"emby/internal/media"
	"emby/internal/mpv"
	"emby/internal/subsync"
)

type LocalSubtitleSelection struct {
	FilePath  string `json:"filePath"`
	Cancelled bool   `json:"cancelled,omitempty"`
}

type SubtitleSyncResult struct {
	subsync.DualSubtitleSyncResult
	OffsetSeconds float64 `json:"offsetSeconds"`
}

type subtitleTrack struct {
	source media.UpstreamSubtitle
	url    string
	local  bool
}

type subtitleUndo struct {
	secondaryID                  int
	primaryDelay, secondaryDelay float64
	timedIndex                   int
	oldScale                     float64
}

func (s subtitleTrack) mpvTrack(primary, secondary bool) mpv.ExternalSub {
	return mpv.ExternalSub{
		URL: s.url, Title: gatewayTrackTag + strconv.Itoa(s.source.Index),
		Language: strings.ReplaceAll(s.source.Language, "\x00", ""), Select: primary, Secondary: secondary,
	}
}

func textFormat(format string) bool {
	switch strings.ToLower(format) {
	case "srt", "ass", "ssa", "vtt":
		return true
	default:
		return false
	}
}

func (a *App) subtitlePlayback(sessionID string) (*playback, error) {
	a.playMu.Lock()
	defer a.playMu.Unlock()
	p, err := a.playbackByID(sessionID)
	if err != nil || p.finished {
		return nil, errPlaybackSession
	}
	return p, nil
}

func (a *App) SearchRemoteSubtitles(ctx context.Context, sessionID, language string) ([]media.RemoteSubtitleOption, error) {
	p, err := a.subtitlePlayback(sessionID)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	stop := context.AfterFunc(p.ctx, cancel)
	defer stop()
	return a.media.SearchRemoteSubtitles(ctx, p.endpoint, p.plan.ItemID, p.plan.MediaSourceID, language)
}

func (a *App) LoadRemoteSubtitle(ctx context.Context, sessionID string, subtitle media.RemoteSubtitleOption, asSecondary bool) (PlaybackSnapshot, error) {
	p, err := a.subtitlePlayback(sessionID)
	if err != nil {
		return PlaybackSnapshot{}, err
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	stop := context.AfterFunc(p.ctx, cancel)
	defer stop()
	data, err := a.media.ReadProviderSubtitle(ctx, p.endpoint, subtitle.ID)
	if err != nil {
		return PlaybackSnapshot{}, err
	}
	return a.addSessionSubtitle(ctx, sessionID, asSecondary, func(token string) (media.UpstreamSubtitle, string, error) {
		return a.gateway.RegisterProviderSubtitle(token, subtitle, data)
	})
}

func (a *App) PickLocalSubtitleFile() (LocalSubtitleSelection, error) {
	if a.options.PickSubtitle == nil {
		return LocalSubtitleSelection{}, errors.New("字幕文件对话框不可用")
	}
	path, err := a.options.PickSubtitle()
	return LocalSubtitleSelection{FilePath: path, Cancelled: path == "" && err == nil}, err
}

func (a *App) AddExternalSubtitle(ctx context.Context, sessionID, path string, asSecondary bool) (PlaybackSnapshot, error) {
	if !filepath.IsAbs(path) {
		return PlaybackSnapshot{}, errors.New("请选择有效的字幕文件")
	}
	return a.addSessionSubtitle(ctx, sessionID, asSecondary, func(token string) (media.UpstreamSubtitle, string, error) {
		return a.gateway.RegisterLocalSubtitle(token, filepath.Clean(path))
	})
}

func (a *App) addSessionSubtitle(ctx context.Context, sessionID string, asSecondary bool, register func(string) (media.UpstreamSubtitle, string, error)) (PlaybackSnapshot, error) {
	slot := 0
	if asSecondary {
		slot = 1
	}
	a.playMu.Lock()
	p, err := a.playbackByID(sessionID)
	if err != nil {
		a.playMu.Unlock()
		return PlaybackSnapshot{}, err
	}
	if !p.controller.Snapshot().Active {
		a.playMu.Unlock()
		return PlaybackSnapshot{}, mpv.ErrInactive
	}
	a.playMu.Unlock()
	source, url, err := register(p.reg.Token)
	if err != nil {
		return PlaybackSnapshot{}, err
	}
	a.playMu.Lock()
	if a.play != p || !p.controller.Snapshot().Active {
		a.playMu.Unlock()
		return PlaybackSnapshot{}, errPlaybackSession
	}
	sub := subtitleTrack{source: source, url: url, local: true}
	if err := p.reloadSubtitle(sub, slot); err != nil {
		a.playMu.Unlock()
		return PlaybackSnapshot{}, err
	}
	p.subtitles[source.Index] = sub
	p.subtitleRevision++
	pending := p.reload[slot]
	a.playMu.Unlock()

	return a.waitForSubtitle(ctx, p, slot, pending)
}

func (a *App) selectLibrarySubtitle(ctx context.Context, sessionID, cmd string, index int) (PlaybackSnapshot, error) {
	slot := 0
	if cmd == "set-sub-secondary" {
		slot = 1
	}
	a.playMu.Lock()
	p, err := a.playbackByID(sessionID)
	if err != nil {
		a.playMu.Unlock()
		return PlaybackSnapshot{}, err
	}
	sub, ok := p.subtitles[index]
	n := p.controller.Snapshot()
	if !n.FileLoaded || !n.Active || !ok || !p.useGatewayTrack(sub) || sub.local || sub.url == "" {
		a.playMu.Unlock()
		return PlaybackSnapshot{}, errors.New("字幕轨道不可用")
	}
	// A menu drawn just before libmpv registered the track may still use its
	// deferred ID. Select the native copy without issuing another request.
	for i := len(n.Tracks) - 1; i >= 0; i-- {
		track := n.Tracks[i]
		if loaded, ok := gatewayTrackIndex(track); ok && loaded == index {
			err := a.selectTrack(p, n, cmd, track.ID)
			snapshot := p.snapshot(p.controller.Snapshot())
			a.playMu.Unlock()
			return snapshot, err
		}
	}
	prefix := gatewayTrackTag + strconv.Itoa(index) + "/"
	if !strings.HasPrefix(p.reload[slot], prefix) {
		if err := p.reloadSubtitle(sub, slot); err != nil {
			a.playMu.Unlock()
			return PlaybackSnapshot{}, err
		}
		p.subtitleRevision++
	}
	pending := p.reload[slot]
	a.playMu.Unlock()
	snapshot, err := a.waitForSubtitle(ctx, p, slot, pending)
	if err == nil {
		a.playMu.Lock()
		if a.play == p {
			current := p.controller.Snapshot()
			id, remembered := current.PrimarySubID, &p.memory.SubtitleIndex
			if slot == 1 {
				id, remembered = current.SecondarySubID, &p.memory.SecondarySubIndex
			}
			if p.streamIndex(current, "sub", id) == index {
				a.rememberTrack(p, remembered, index)
			}
		}
		a.playMu.Unlock()
	}
	return snapshot, err
}

// AddExternalSub queues a native load. Return only after the requested subtitle is selected.
func (a *App) waitForSubtitle(ctx context.Context, p *playback, slot int, pending string) (PlaybackSnapshot, error) {
	deadline, cancel := context.WithTimeout(ctx, 22*time.Second)
	defer cancel()
	ticker := time.NewTicker(25 * time.Millisecond)
	defer ticker.Stop()
	for {
		a.playMu.Lock()
		n := p.controller.Snapshot()
		current := a.play == p && n.Active
		if !current {
			a.playMu.Unlock()
			return PlaybackSnapshot{}, errPlaybackSession
		}
		if p.reload[slot] != pending {
			id := n.PrimarySubID
			if slot == 1 {
				id = n.SecondarySubID
			}
			track := p.track(n, "sub", id)
			if track != nil && track.Title == pending {
				snapshot := p.snapshot(n)
				a.playMu.Unlock()
				return snapshot, nil
			}
			a.playMu.Unlock()
			return PlaybackSnapshot{}, errors.New("字幕选择已更改")
		}
		a.playMu.Unlock()
		select {
		case <-deadline.Done():
			a.playMu.Lock()
			if p.reload[slot] == pending {
				p.reload[slot] = ""
			}
			a.playMu.Unlock()
			if ctx.Err() != nil {
				return PlaybackSnapshot{}, ctx.Err()
			}
			return PlaybackSnapshot{}, errors.New("libmpv 未能加载字幕")
		case <-ticker.C:
		}
	}
}

func (p *playback) reloadSubtitle(sub subtitleTrack, slot int) error {
	p.reloadID++
	native := sub.mpvTrack(false, false)
	suffix := strconv.FormatUint(p.reloadID, 10)
	native.URL += "?rev=" + suffix
	native.Title += "/" + suffix
	if err := p.controller.AddExternalSub(native); err != nil {
		return err
	}
	p.reload[slot] = native.Title
	return nil
}

func (p *playback) selectReloadedSubtitles(n mpv.Snapshot) {
	for slot, title := range p.reload {
		if title == "" {
			continue
		}
		for _, track := range n.Tracks {
			if !track.External || track.Type != "sub" || track.Title != title {
				continue
			}
			set := p.controller.SetPrimarySub
			if slot == 1 {
				set = p.controller.SetSecondarySub
			}
			if set(track.ID) == nil {
				p.reload[slot] = ""
			}
			break
		}
	}
}

func (a *App) SyncDualSubtitles(ctx context.Context, sessionID string) (SubtitleSyncResult, error) {
	return a.syncSubtitles(ctx, sessionID, false)
}
func (a *App) SyncAudioSubtitle(ctx context.Context, sessionID string) (SubtitleSyncResult, error) {
	return a.syncSubtitles(ctx, sessionID, true)
}

func (a *App) syncSubtitles(ctx context.Context, id string, audio bool) (SubtitleSyncResult, error) {
	a.playMu.Lock()
	p, err := a.playbackByID(id)
	if err != nil {
		a.playMu.Unlock()
		return SubtitleSyncResult{}, err
	}
	n := p.controller.Snapshot()
	primary, hasPrimary := p.subtitles[p.streamIndex(n, "sub", n.PrimarySubID)]
	secondary, hasSecondary := p.subtitles[p.streamIndex(n, "sub", n.SecondarySubID)]
	hasSecondary = hasSecondary && textFormat(secondary.source.Format) && secondary.source.Index != primary.source.Index
	if !n.Active || !hasPrimary || !textFormat(primary.source.Format) || !audio && !hasSecondary {
		a.playMu.Unlock()
		return SubtitleSyncResult{}, errors.New("请选择可读取时间轴的文本字幕")
	}
	revision := p.subtitleRevision
	intro := 0.0
	if p.plan.SkipIntroEnd != nil {
		intro = *p.plan.SkipIntroEnd
	}
	audioIndex := p.streamIndex(n, "audio", n.AudioTrackID)
	if p.plan.PlayMethod != "DirectPlay" {
		// The remuxed stream may use different indexes. Prefer libmpv's demuxer index.
		audioIndex = -1
		if track := p.track(n, "audio", n.AudioTrackID); track != nil {
			audioIndex = track.FFIndex
		}
	}
	a.playMu.Unlock()

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	stop := context.AfterFunc(p.ctx, cancel)
	defer stop()
	before, err := a.readSubtitle(ctx, p, primary)
	if err != nil {
		return SubtitleSyncResult{}, err
	}
	var after string
	if hasSecondary {
		after, err = a.readSubtitle(ctx, p, secondary)
		if err != nil && !audio {
			return SubtitleSyncResult{}, err
		}
	}
	var result subsync.DualSubtitleSyncResult
	if audio {
		ffmpeg := subsync.DetectExternalTool()
		result, err = subsync.AlignPlayback(ctx, subsync.AlignmentRequest{
			PrimaryText: before, PrimaryFormat: primary.source.Format, SecondaryText: after, SecondaryFormat: secondary.source.Format,
			MediaSource: p.reg.StreamURL, AudioIndex: audioIndex, SampleStartSeconds: max(0, n.PositionSeconds-10),
			IntroEndSeconds: intro, EnableAudio: ffmpeg != "", Sampler: subsync.FFmpegSampler{Executable: ffmpeg},
		})
	} else {
		result, err = subsync.AlignDual(ctx, before, primary.source.Format, after, secondary.source.Format)
	}
	if err != nil {
		return SubtitleSyncResult{}, err
	}
	if ctx.Err() != nil {
		return SubtitleSyncResult{}, ctx.Err()
	}
	offset := result.SecondaryOffsetSeconds
	if audio {
		offset = result.PrimaryOffsetSeconds
	}
	response := SubtitleSyncResult{DualSubtitleSyncResult: result, OffsetSeconds: offset}
	if result.Method == "none" {
		return response, nil
	}

	a.playMu.Lock()
	defer a.playMu.Unlock()
	current := p.controller.Snapshot()
	if a.play != p || p.finished || !current.Active {
		return SubtitleSyncResult{}, errPlaybackSession
	}
	if revision != p.subtitleRevision || current.PrimarySubID != n.PrimarySubID || current.SecondarySubID != n.SecondarySubID ||
		p.reload[0] != "" || p.reload[1] != "" {
		return SubtitleSyncResult{}, errors.New("字幕轨道已变化，请重新对齐")
	}
	undo := subtitleUndo{secondaryID: n.SecondarySubID,
		primaryDelay: n.PrimarySubDelay, secondaryDelay: n.SecondarySubDelay, timedIndex: -1}
	targetPrimary := n.PrimarySubDelay
	if audio {
		targetPrimary = result.PrimaryOffsetSeconds
	}
	if err := p.controller.SetSubDelay(targetPrimary); err != nil {
		return SubtitleSyncResult{}, err
	}
	if hasSecondary && strings.Contains(result.Method, "subtitle-envelope") {
		// AlignDual measures raw secondary cues relative to raw primary cues.
		// AlignPlayback includes the new primary offset in its secondary result.
		targetSecondary := result.SecondaryOffsetSeconds
		if !audio {
			targetSecondary += targetPrimary
		}
		if err := p.controller.SetSecondarySubDelay(targetSecondary); err != nil {
			_ = p.controller.SetSubDelay(n.PrimarySubDelay)
			return SubtitleSyncResult{}, err
		}
		oldScale := p.subtitleScales[secondary.source.Index]
		if oldScale == 0 {
			oldScale = 1
		}
		if scale := result.SecondaryTimeScale; scale > 0 && scale != oldScale {
			index := secondary.source.Index
			if err := a.gateway.SetSubtitleTiming(p.reg.Token, index, 0, scale); err != nil {
				_ = p.controller.SetSubDelay(n.PrimarySubDelay)
				_ = p.controller.SetSecondarySubDelay(n.SecondarySubDelay)
				return SubtitleSyncResult{}, err
			}
			if err := p.reloadSubtitle(secondary, 1); err != nil {
				_ = a.gateway.SetSubtitleTiming(p.reg.Token, index, 0, oldScale)
				_ = p.controller.SetSubDelay(n.PrimarySubDelay)
				_ = p.controller.SetSecondarySubDelay(n.SecondarySubDelay)
				return SubtitleSyncResult{}, err
			}
			undo.timedIndex, undo.oldScale = index, oldScale
			p.subtitleScales[index] = scale
		}
	}
	p.undo = &undo
	p.subtitleRevision++
	a.emit("playback:state", p.snapshot(p.controller.Snapshot()))
	return response, nil
}

func (a *App) readSubtitle(ctx context.Context, p *playback, sub subtitleTrack) (string, error) {
	raw, err := a.gateway.SubtitleRaw(ctx, p.reg.Token, sub.source.Index)
	if err != nil {
		return "", errors.New("无法读取字幕时间轴")
	}
	return media.DecodeSubtitleText(raw, sub.source.Language, sub.source.Title)
}

func (a *App) undoSubtitleSync(p *playback) error {
	undo := p.undo
	if undo == nil {
		return nil
	}
	if undo.timedIndex >= 0 {
		if err := a.gateway.SetSubtitleTiming(p.reg.Token, undo.timedIndex, 0, undo.oldScale); err != nil {
			return err
		}
		p.subtitleScales[undo.timedIndex] = undo.oldScale
		p.reload[1] = ""
	}
	err := errors.Join(p.controller.SetSubDelay(undo.primaryDelay), p.controller.SetSecondarySubDelay(undo.secondaryDelay))
	if undo.timedIndex >= 0 {
		err = errors.Join(err, p.controller.SetSecondarySub(undo.secondaryID))
	}
	if err != nil {
		return fmt.Errorf("无法恢复字幕时间轴: %w", err)
	}
	p.undo = nil
	p.subtitleRevision++
	return nil
}
