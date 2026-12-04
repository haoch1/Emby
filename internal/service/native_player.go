package service

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"emby/internal/media"
	"emby/internal/mpv"
	"emby/internal/store"
	"emby/internal/subsync"
)

type PlaybackSnapshot struct {
	SessionID         string                    `json:"sessionId"`
	PositionSeconds   float64                   `json:"positionSeconds"`
	DurationSeconds   float64                   `json:"durationSeconds"`
	BufferedSeconds   float64                   `json:"bufferedSeconds"`
	Paused            bool                      `json:"paused"`
	Seeking           bool                      `json:"seeking"`
	Buffering         bool                      `json:"buffering"`
	Volume            float64                   `json:"volume"`
	Muted             bool                      `json:"muted"`
	Speed             float64                   `json:"speed"`
	AudioTracks       []media.PlaybackTrackInfo `json:"audioTracks"`
	SubtitleTracks    []media.PlaybackTrackInfo `json:"subtitleTracks"`
	Chapters          []media.ChapterInfo       `json:"chapters"`
	ActiveAudioID     int                       `json:"activeAudioId"`
	PrimarySubID      int                       `json:"primarySubId"`
	SecondarySubID    int                       `json:"secondarySubId"`
	FirstFrameReady   bool                      `json:"firstFrameReady"`
	HardwareDecode    bool                      `json:"hardwareDecode"`
	ColorPipeline     mpv.ColorPipelineConfig   `json:"colorPipeline"`
	VideoAdjust       store.VideoAdjust         `json:"videoAdjust"`
	CurrentChapter    int                       `json:"currentChapter"`
	PrimarySubDelay   float64                   `json:"primarySubDelay"`
	SecondarySubDelay float64                   `json:"secondarySubDelay"`
	AudioDelay        float64                   `json:"audioDelay"`
	Ended             bool                      `json:"ended"`
	EndReason         mpv.EndReason             `json:"endReason,omitempty"`
}

type PlaybackTelemetry struct {
	SessionID        string  `json:"sessionId"`
	HWDecCurrent     string  `json:"hwdecCurrent,omitempty"`
	VideoCodec       string  `json:"videoCodec,omitempty"`
	Width            int     `json:"width,omitempty"`
	Height           int     `json:"height,omitempty"`
	FPS              float64 `json:"fps,omitempty"`
	DroppedFrames    int64   `json:"droppedFrames"`
	VideoBitrateKbps float64 `json:"videoBitrateKbps,omitempty"`
	AudioCodec       string  `json:"audioCodec,omitempty"`
	AudioChannels    int     `json:"audioChannels,omitempty"`
	HDRTransfer      string  `json:"hdrTransfer,omitempty"`
	ToneMapping      string  `json:"toneMapping,omitempty"`
	CacheSpeedBPS    int64   `json:"cacheSpeedBps"`
	BufferedSeconds  float64 `json:"bufferedSeconds"`
}

type playbackPosition struct {
	SessionID       string  `json:"sessionId"`
	PositionSeconds float64 `json:"positionSeconds"`
	DurationSeconds float64 `json:"durationSeconds"`
	BufferedSeconds float64 `json:"bufferedSeconds"`
	Paused          bool    `json:"paused"`
	Seeking         bool    `json:"seeking"`
	Buffering       bool    `json:"buffering"`
	CurrentChapter  int     `json:"currentChapter"`
}

type playbackTracks struct {
	SessionID         string                    `json:"sessionId"`
	AudioTracks       []media.PlaybackTrackInfo `json:"audioTracks"`
	SubtitleTracks    []media.PlaybackTrackInfo `json:"subtitleTracks"`
	Chapters          []media.ChapterInfo       `json:"chapters"`
	ActiveAudioID     int                       `json:"activeAudioId"`
	PrimarySubID      int                       `json:"primarySubId"`
	SecondarySubID    int                       `json:"secondarySubId"`
	PrimarySubDelay   float64                   `json:"primarySubDelay"`
	SecondarySubDelay float64                   `json:"secondarySubDelay"`
	AudioDelay        float64                   `json:"audioDelay"`
}

type playbackError struct {
	SessionID   string `json:"sessionId"`
	Code        string `json:"code"`
	Message     string `json:"message"`
	Recoverable bool   `json:"recoverable"`
}

func (a *App) GetPlaybackCapabilities() (media.PlaybackCapabilities, error) {
	probe := mpv.Probe()
	caps := media.PlaybackCapabilities{
		LibMPVAvailable: probe.Available(), LibMPVPath: probe.DLLPath, Error: probe.Error,
		FFmpegAvailable: subsync.DetectExternalTool() != "",
	}
	if probe.APIVersion != 0 {
		caps.LibMPVVersion = fmt.Sprintf("%d.%d", probe.APIVersion>>16, probe.APIVersion&0xffff)
	}
	if a.options.VideoTarget != nil {
		_, caps.CompositionReady = a.options.VideoTarget()
	}
	if caps.Error == "" && !caps.CompositionReady {
		caps.Error = "原生视频合成尚未就绪"
	}
	return caps, nil
}

func nativeSubtitleStyle(s store.SubtitleStyleConfig, initial bool) mpv.SubtitleStyleOptions {
	lift := s.HUDLiftPct * 7.2
	if initial {
		lift = 0
	}
	fontScale := s.FontSize / 36
	if fontScale <= 0 {
		fontScale = 1
	}
	return mpv.SubtitleStyleOptions{
		FontFamily: s.FontFamily, Scale: s.Scale * fontScale, SecondaryScale: s.SecondaryScale * fontScale,
		VerticalPos: max(1, 100-s.BottomMarginPct), DualGapPx: s.LineGapPx,
		BGOpacity:    s.BGOpacity,
		PrimaryColor: s.PrimaryColor, SecondaryColor: s.SecondaryColor, OutlineWidth: s.OutlineWidth,
		ShadowOffset: s.ShadowDepth, OverrideASS: s.OverrideAss, HUDOffsetPx: lift,
	}
}

func (a *App) onMPVEvent(id string, event mpv.Event) {
	a.playMu.Lock()
	defer a.playMu.Unlock()
	p, err := a.playbackByID(id)
	if err != nil || a.closing.Load() {
		return
	}
	n := p.controller.Snapshot()
	// The actor dispatches asynchronously, and may already have recreated its HWND renderer.
	if n.Generation != event.Snapshot.Generation || n.PlaylistEntryID != event.Snapshot.PlaylistEntryID {
		return
	}
	if event.Kind == mpv.EventFileLoaded && n.Active && !p.tracksInitialized {
		p.tracksInitialized = true
		p.selectEmbeddedTracks(n)
		n = p.controller.Snapshot()
	}
	if n.Active && (p.reload[0] != "" || p.reload[1] != "") {
		p.selectReloadedSubtitles(n)
		n = p.controller.Snapshot()
	}
	if n.Ended {
		if !p.finished {
			p.cancel()
			a.hideVideoLocked()
			p.lastReport = p.progress(n, "stop")
			a.finishReporting(p, n)
			a.gateway.Unregister(p.reg.Token)
		}
	} else {
		if event.Kind == mpv.EventPlaybackRestart && p.seekReport {
			p.seekReport = false
			p.lastProgress = time.Time{}
		}
		a.updateReporting(p, n)
	}
	switch event.Kind {
	case mpv.EventPosition:
		duration := n.DurationSeconds
		if duration <= 0 {
			duration = p.plan.DurationSeconds
		}
		a.emit("playback:position", playbackPosition{
			id, n.PositionSeconds, duration, n.BufferedSeconds, n.Paused, n.Seeking, n.Buffering, n.CurrentChapter,
		})
	case mpv.EventTracks, mpv.EventChapters:
		s := p.snapshot(n)
		a.emit("playback:tracks", playbackTracks{
			id, s.AudioTracks, s.SubtitleTracks, s.Chapters, s.ActiveAudioID, s.PrimarySubID, s.SecondarySubID,
			s.PrimarySubDelay, s.SecondarySubDelay, s.AudioDelay,
		})
	case mpv.EventTelemetry:
		a.emit("playback:telemetry", p.telemetry(n))
	case mpv.EventError:
		a.log("ERROR", "playback", "libmpv 播放失败")
		a.emit("playback:error", playbackError{id, "libmpv", "原生播放器无法继续播放", false})
	default:
		a.emit("playback:state", p.snapshot(n))
	}
	if p.style.AutoAlignEnabled && !p.autoAligned && n.Active && n.FirstFrameReady && n.PrimarySubID > 0 && n.SecondarySubID > 0 {
		p.autoAligned = true
		go func() {
			if _, err := a.SyncDualSubtitles(p.ctx, id); err != nil && p.ctx.Err() == nil {
				a.log("WARN", "subtitles", "无法自动对齐双字幕")
			}
		}()
	}
}

func (p *playback) snapshot(n mpv.Snapshot) PlaybackSnapshot {
	duration := n.DurationSeconds
	if duration <= 0 {
		duration = p.plan.DurationSeconds
	}
	chapters := p.plan.Chapters
	if chapters == nil {
		chapters = []media.ChapterInfo{}
	}
	if len(n.Chapters) > 0 {
		chapters = make([]media.ChapterInfo, 0, len(n.Chapters))
		for _, ch := range n.Chapters {
			ticks := playbackTicks(ch.Seconds)
			image := ""
			for _, upstream := range p.plan.Chapters {
				if diff := upstream.StartTicks - ticks; diff > -ticksPerSecond/2 && diff < ticksPerSecond/2 {
					image = upstream.ImageURL
					break
				}
			}
			chapters = append(chapters, media.ChapterInfo{Name: ch.Title, StartTicks: ticks, ImageURL: image})
		}
	}
	audio, subtitles := p.tracks(n)
	return PlaybackSnapshot{
		SessionID: p.session.SessionID, PositionSeconds: n.PositionSeconds, DurationSeconds: duration,
		BufferedSeconds: n.BufferedSeconds, Paused: n.Paused, Seeking: n.Seeking,
		Buffering: n.Buffering, Volume: n.Volume, Muted: n.Muted, Speed: n.Speed, AudioTracks: audio,
		SubtitleTracks: subtitles, Chapters: chapters, ActiveAudioID: n.AudioTrackID, PrimarySubID: n.PrimarySubID,
		SecondarySubID: n.SecondarySubID, FirstFrameReady: n.FirstFrameReady, HardwareDecode: n.HWDec != "no",
		ColorPipeline: n.ColorPipeline, VideoAdjust: p.adjust, CurrentChapter: n.CurrentChapter,
		PrimarySubDelay: n.PrimarySubDelay, SecondarySubDelay: n.SecondarySubDelay, AudioDelay: n.AudioDelay,
		Ended: n.Ended, EndReason: n.EndReason,
	}
}

func (p *playback) telemetry(n mpv.Snapshot) PlaybackTelemetry {
	t := n.Telemetry
	transfer := t.HDRFormat
	if transfer == "" {
		transfer = t.ColorTransfer
	}
	return PlaybackTelemetry{
		SessionID: p.session.SessionID, HWDecCurrent: t.HWDecCurrent, VideoCodec: t.VideoCodec,
		Width: t.Width, Height: t.Height, FPS: t.FPS, DroppedFrames: t.DroppedFrames,
		VideoBitrateKbps: t.Bitrate / 1000, AudioCodec: t.AudioCodec, AudioChannels: t.AudioChannels,
		HDRTransfer: transfer, ToneMapping: n.ColorPipeline.ToneMapping, CacheSpeedBPS: t.CacheSpeed,
		BufferedSeconds: max(0, n.BufferedSeconds-n.PositionSeconds),
	}
}

func (a *App) RefreshPlaybackStats(sessionID string) (PlaybackTelemetry, error) {
	a.playMu.Lock()
	defer a.playMu.Unlock()
	p, err := a.playbackByID(sessionID)
	if err != nil {
		return PlaybackTelemetry{}, err
	}
	t := p.telemetry(p.controller.Snapshot())
	a.emit("playback:telemetry", t)
	return t, nil
}

func (p *playback) initialTracks() (audio, primary, secondary int, external []mpv.ExternalSub) {
	for _, source := range p.plan.Subtitles {
		p.subtitles[source.Index] = subtitleTrack{source: source, url: p.reg.RawSubtitleURLs[source.Index]}
	}
	audio = initialMPVID(p.plan.MediaStreams, "Audio", p.plan.AudioIndex)
	primary = initialMPVID(p.plan.MediaStreams, "Subtitle", p.plan.PrimarySubIndex)
	secondary = initialMPVID(p.plan.MediaStreams, "Subtitle", p.plan.SecondarySubIndex)
	for _, source := range p.plan.Subtitles {
		sub := p.subtitles[source.Index]
		if !p.useGatewayTrack(sub) || sub.url == "" {
			continue
		}
		isPrimary, isSecondary := source.Index == p.plan.PrimarySubIndex, source.Index == p.plan.SecondarySubIndex
		if !isPrimary && !isSecondary {
			continue
		}
		if isPrimary {
			primary = 0
		}
		if isSecondary {
			secondary = 0
		}
		external = append(external, sub.mpvTrack(isPrimary, isSecondary))
	}
	return
}

func initialMPVID(streams []media.MediaStream, kind string, index int) int {
	if index == -2 || (index == -1 && kind == "Subtitle") {
		return 0
	}
	ordinal := 0
	for _, stream := range streams {
		if !strings.EqualFold(stream.Type, kind) || stream.IsExternal {
			continue
		}
		ordinal++
		if stream.Index == index {
			return ordinal
		}
	}
	return -1
}

func (p *playback) useGatewayTrack(sub subtitleTrack) bool {
	return sub.source.External || p.plan.PlayMethod == "Transcode" ||
		p.style.ZhConvert != "off" && textFormat(sub.source.Format)
}

func (p *playback) selectEmbeddedTracks(n mpv.Snapshot) {
	for _, selection := range []struct {
		kind  string
		index int
		set   func(int) error
	}{
		{"audio", p.plan.AudioIndex, p.controller.SetAudioTrack},
		{"sub", p.plan.PrimarySubIndex, p.controller.SetPrimarySub},
		{"sub", p.plan.SecondarySubIndex, p.controller.SetSecondarySub},
	} {
		if selection.index < 0 {
			continue
		}
		if sub, ok := p.subtitles[selection.index]; selection.kind == "sub" && ok && p.useGatewayTrack(sub) {
			continue
		}
		for _, track := range n.Tracks {
			if track.Type == selection.kind && !track.External && p.streamIndex(n, track.Type, track.ID) == selection.index {
				_ = selection.set(track.ID)
				break
			}
		}
	}
}

func (p *playback) tracks(n mpv.Snapshot) ([]media.PlaybackTrackInfo, []media.PlaybackTrackInfo) {
	audio, subtitles := []media.PlaybackTrackInfo{}, []media.PlaybackTrackInfo{}
	// A timing or conversion change adds a fresh native copy of the same subtitle URL.
	latest := make(map[int]int)
	for _, track := range n.Tracks {
		if index, ok := gatewayTrackIndex(track); ok {
			latest[index] = max(latest[index], track.ID)
		}
	}
	for _, track := range n.Tracks {
		if track.Type != "audio" && track.Type != "sub" {
			continue
		}
		item := media.PlaybackTrackInfo{ID: track.ID, Type: track.Type, Title: track.Title, Language: track.Language,
			Codec: track.Codec, Selected: track.Selected, SecondarySelected: track.SecondarySelected, External: track.External}
		index := p.streamIndex(n, track.Type, track.ID)
		// Converted embedded tracks are exposed through the same selectable
		// gateway track as external subtitles, so avoid a duplicate menu entry.
		if sub, ok := p.subtitles[index]; track.Type == "sub" && !track.External && ok && p.useGatewayTrack(sub) &&
			track.ID != n.PrimarySubID && track.ID != n.SecondarySubID {
			continue
		}
		if gatewayIndex, ok := gatewayTrackIndex(track); ok {
			if track.ID != latest[gatewayIndex] && track.ID != n.PrimarySubID && track.ID != n.SecondarySubID {
				continue
			}
			if sub, exists := p.subtitles[gatewayIndex]; exists {
				item.Title = sub.source.Title
			}
		}
		if index >= 0 {
			if sub, exists := p.subtitles[index]; track.Type != "sub" || !exists || !sub.local {
				item.EmbyIndex = &index
			}
		}
		if track.Type == "audio" {
			audio = append(audio, item)
		} else {
			subtitles = append(subtitles, item)
		}
	}
	for _, source := range p.plan.Subtitles {
		sub := p.subtitles[source.Index]
		if !p.useGatewayTrack(sub) || latest[source.Index] != 0 || sub.url == "" {
			continue
		}
		index := source.Index
		// Native track IDs are positive. Reserve negative menu IDs below auto (-1)
		// for tracks which will be added to libmpv only when selected.
		subtitles = append(subtitles, media.PlaybackTrackInfo{ID: -2 - index, EmbyIndex: &index, Type: "sub",
			Title: source.Title, Language: source.Language, Codec: source.Format, External: source.External})
	}
	return audio, subtitles
}

func (p *playback) streamIndex(n mpv.Snapshot, kind string, id int) int {
	if id <= 0 {
		return -1
	}
	serverKind := "Audio"
	if kind == "sub" {
		serverKind = "Subtitle"
	}
	ordinal := 0
	for _, track := range n.Tracks {
		if track.Type != kind {
			continue
		}
		if track.ID == id {
			if index, ok := gatewayTrackIndex(track); ok {
				return index
			}
			// An independent external file has its own ff-index namespace.
			if track.External {
				return -1
			}
			fallback := -1
			for _, stream := range p.plan.MediaStreams {
				if !stream.IsExternal && strings.EqualFold(stream.Type, serverKind) {
					if stream.Index == track.FFIndex && p.plan.PlayMethod == "DirectPlay" {
						return stream.Index
					}
					if ordinal == 0 {
						fallback = stream.Index
					}
					ordinal--
				}
			}
			return fallback
		}
		if !track.External {
			ordinal++
		}
	}
	return -1
}

const gatewayTrackTag = "emby-gateway-subtitle:"

func gatewayTrackIndex(t mpv.Track) (int, bool) {
	raw, ok := strings.CutPrefix(t.Title, gatewayTrackTag)
	if !ok || !t.External || t.Type != "sub" {
		return 0, false
	}
	raw, _, _ = strings.Cut(raw, "/")
	index, err := strconv.Atoi(raw)
	return index, err == nil && index >= 0
}
