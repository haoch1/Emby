package service

import (
	"context"
	"errors"
	"math"
	"strings"
	"sync"
	"time"

	"emby/internal/gateway"
	"emby/internal/media"
	"emby/internal/mpv"
	"emby/internal/store"
)

const ticksPerSecond = 10_000_000

var errPlaybackSession = errors.New("播放会话已失效")

type playback struct {
	session           media.PlaybackSession
	plan              media.PlaybackPlan
	endpoint          media.Endpoint
	reg               gateway.RegisteredSession
	controller        *mpv.Controller
	subtitles         map[int]subtitleTrack
	memory            store.SeriesPlaybackMemory
	remember          bool
	style             store.SubtitleStyleConfig
	adjust            store.VideoAdjust
	subtitleRevision  uint64
	undo              *subtitleUndo
	autoAligned       bool
	tracksInitialized bool
	reload            [2]string
	reloadID          uint64
	subtitleScales    map[int]float64

	ctx          context.Context
	cancel       context.CancelFunc
	report       *playbackReporter
	lastReport   progressEvent
	lastProgress time.Time
	finished     bool
	seekReport   bool
}

func (a *App) OpenPlayback(ctx context.Context, req media.PlaybackOpenRequest) (media.PlaybackSession, error) {
	if strings.TrimSpace(req.ItemID) == "" {
		return media.PlaybackSession{}, errors.New("缺少媒体 ID")
	}
	if a.options.VideoTarget == nil {
		return media.PlaybackSession{}, errors.New("原生视频窗口不可用")
	}
	a.openMu.Lock()
	defer a.openMu.Unlock()
	if a.closing.Load() {
		return media.PlaybackSession{}, errors.New("应用正在退出")
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	stop := context.AfterFunc(a.ctx, cancel)
	defer stop()

	resolved, err := a.store.ResolveEndpoint(req.ServerID)
	if err != nil {
		return media.PlaybackSession{}, err
	}
	ep := mediaEndpoint(resolved)
	wid, ready := a.options.VideoTarget()
	if wid == 0 || !ready {
		return media.PlaybackSession{}, errors.New("原生视频合成尚未就绪")
	}
	// A server may allow only one stream per account. End the old stream
	// and finish its stop check-in before negotiating another session.
	a.playMu.Lock()
	a.closePlaybackLocked(-1)
	done := a.reportDone
	a.playMu.Unlock()
	if done != nil {
		select {
		case <-done:
		case <-ctx.Done():
			return media.PlaybackSession{}, ctx.Err()
		}
	}
	prefs := a.store.GetPreferences()
	options := media.PlaybackOptions{
		ExplicitSourceID: req.MediaSourceID, FromBeginning: req.FromBeginning,
		AudioIndex: req.AudioStreamIndex, SubtitleIndex: req.SubtitleStreamIndex,
		PreferredSubLang: prefs.Subtitle.PrimaryLang, PreferredSecondarySubLang: prefs.Subtitle.SecondaryLang,
		DisableSecondarySubtitle: !prefs.Subtitle.DualEnabled,
	}
	// Series memory is keyed by Emby stream index so it survives libmpv IDs changing.
	var memory store.SeriesPlaybackMemory
	if prefs.Subtitle.RememberPerSeries {
		options.ApplySeriesDefaults = func(seriesID string, options *media.PlaybackOptions) {
			memory, _ = a.store.GetSeriesPlaybackMemory(ep.ServerID, seriesID)
			if options.AudioIndex == nil {
				options.AudioIndex = memory.AudioIndex
			}
			if options.SubtitleIndex == nil {
				options.SubtitleIndex = memory.SubtitleIndex
			}
			options.SecondarySubIndex = memory.SecondarySubIndex
			if memory.SkipIntroSec != nil {
				options.FallbackIntroSec = *memory.SkipIntroSec
			}
			if memory.SkipOutroSec != nil {
				options.FallbackCreditsSec = *memory.SkipOutroSec
			}
		}
	}
	plan, err := a.media.PlanPlayback(ctx, ep, req.ItemID, options)
	if err != nil {
		return media.PlaybackSession{}, err
	}
	if err := ctx.Err(); err != nil {
		return media.PlaybackSession{}, err
	}
	a.playMu.Lock()
	defer a.playMu.Unlock()
	if err := ctx.Err(); err != nil {
		return media.PlaybackSession{}, err
	}
	if a.closing.Load() {
		return media.PlaybackSession{}, errors.New("应用正在退出")
	}
	id := store.NewID("play")
	controller, err := mpv.NewController(func(event mpv.Event) { a.onMPVEvent(id, event) })
	if err != nil {
		a.log("ERROR", "playback", "无法加载 libmpv")
		return media.PlaybackSession{}, errors.New("无法加载 runtime/libmpv-2.dll")
	}
	reg := a.gateway.Register(plan, prefs.Subtitle.ZhConvert)
	if reg.Token == "" {
		_ = controller.Close()
		return media.PlaybackSession{}, errors.New("无法建立媒体流代理")
	}
	playCtx, playCancel := context.WithCancel(a.ctx)
	p := &playback{
		plan: plan, endpoint: ep, controller: controller, reg: reg, subtitles: make(map[int]subtitleTrack),
		memory: memory, remember: prefs.Subtitle.RememberPerSeries, style: prefs.Subtitle,
		subtitleScales: make(map[int]float64),
		ctx:            playCtx, cancel: playCancel,
	}
	p.session = media.PlaybackSession{
		SessionID: id, ServerID: ep.ServerID, ItemID: plan.ItemID, MediaSourceID: plan.MediaSourceID,
		Title: plan.ItemName, Subtitle: strings.TrimSpace(strings.Join([]string{plan.SeriesName, plan.EpisodeCode}, " ")),
		PosterURL: plan.PosterURL, ActiveLineName: resolved.LineName,
		StartSeconds: plan.StartSeconds, DurationSeconds: plan.DurationSeconds,
		VideoSpec: plan.Version, Chapters: plan.Chapters, SkipIntroStart: plan.SkipIntroStart,
		SkipIntroEnd: plan.SkipIntroEnd, SkipOutroStart: plan.SkipOutroStart,
	}
	audio, primary, secondary, external := p.initialTracks()
	hwdec := "no"
	if prefs.HardwareDecode {
		hwdec = "auto-safe"
	}
	err = controller.Open(mpv.OpenRequest{
		WID: wid, URL: reg.StreamURL, StartSeconds: plan.StartSeconds, Volume: 100,
		Speed: prefs.DefaultSpeed, HWDec: hwdec, ColorPipeline: mpv.ColorPipelineConfig(prefs.ColorPipeline),
		SubStyle: nativeSubtitleStyle(prefs.Subtitle, true), AudioTrackID: audio,
		PrimarySubID: primary, SecondarySubID: secondary, ExternalSubURLs: external,
	})
	if err != nil {
		p.cancel()
		_ = controller.Close()
		a.gateway.Unregister(reg.Token)
		a.log("ERROR", "playback", "libmpv 无法打开媒体流")
		a.emit("playback:error", playbackError{id, "open", "无法启动原生播放", false})
		return media.PlaybackSession{}, errors.New("无法启动原生播放")
	}
	s := p.snapshot(controller.Snapshot())
	p.session.AudioTracks, p.session.SubtitleTracks, p.session.Chapters = s.AudioTracks, s.SubtitleTracks, s.Chapters
	p.session.ActiveAudioID, p.session.PrimarySubID, p.session.SecondarySubID = s.ActiveAudioID, s.PrimarySubID, s.SecondarySubID
	a.play = p
	a.videoVisible.Store(true)
	a.emit("playback:state", s)
	return p.session, nil
}

func (a *App) GetPlaybackSnapshot(sessionID string) (PlaybackSnapshot, error) {
	a.playMu.Lock()
	defer a.playMu.Unlock()
	p, err := a.playbackByID(sessionID)
	if err != nil {
		return PlaybackSnapshot{}, err
	}
	return p.snapshot(p.controller.Snapshot()), nil
}

func (a *App) ClosePlayback(sessionID string, positionSeconds float64) error {
	a.playMu.Lock()
	var done <-chan struct{}
	if a.play != nil && a.play.session.SessionID == sessionID {
		a.closePlaybackLocked(positionSeconds)
		done = a.reportDone
	}
	a.playMu.Unlock()
	// The UI may immediately refresh "Continue Watching" from the server.
	if done != nil {
		select {
		case <-done:
		case <-a.ctx.Done():
		}
	}
	return nil
}

// playbackByID and closePlaybackLocked require playMu.
func (a *App) playbackByID(id string) (*playback, error) {
	if a.play == nil || id != a.play.session.SessionID {
		return nil, errPlaybackSession
	}
	return a.play, nil
}

func (a *App) closePlaybackLocked(positionSeconds float64) {
	p := a.play
	if p == nil {
		return
	}
	a.play = nil
	p.cancel()
	a.hideVideoLocked()
	n := p.controller.Snapshot()
	a.gateway.Unregister(p.reg.Token)
	_ = p.controller.Close()
	if !p.finished {
		if !n.FileLoaded && !n.Ended && positionSeconds >= 0 && !math.IsInf(positionSeconds, 0) {
			n.PositionSeconds = positionSeconds
		}
		p.lastReport = p.progress(n, "stop")
		a.finishReporting(p, n)
	}
}

func (a *App) hideVideoLocked() {
	a.videoVisible.Store(false)
	if a.options.HideVideo != nil {
		a.options.HideVideo()
	}
}

type progressEvent struct {
	action string
	media.PlaybackCheckIn
}

type playbackReporter struct {
	mu    sync.Mutex
	queue []progressEvent
	wake  chan struct{}
}

func (p *playback) progress(n mpv.Snapshot, action string) progressEvent {
	position := n.PositionSeconds
	if n.EndReason == mpv.EndEOF {
		position = max(position, n.DurationSeconds, p.plan.DurationSeconds)
	} else if n.DurationSeconds > 0 {
		position = min(position, n.DurationSeconds)
	}
	subtitleIndex := p.streamIndex(n, "sub", n.PrimarySubID)
	if p.subtitles[subtitleIndex].local {
		subtitleIndex = -1
	}
	return progressEvent{action: action, PlaybackCheckIn: media.PlaybackCheckIn{
		ItemID: p.plan.ItemID, MediaSourceID: p.plan.MediaSourceID, PlaySessionID: p.plan.PlaySessionID,
		PlayMethod: p.plan.PlayMethod, PositionTicks: playbackTicks(position), IsPaused: n.Paused,
		IsMuted: n.Muted, VolumeLevel: int(math.Round(n.Volume)), PlaybackRate: n.Speed,
		AudioStreamIndex: p.streamIndex(n, "audio", n.AudioTrackID), SubtitleStreamIndex: subtitleIndex,
		SubtitleOffset: n.PrimarySubDelay, CanSeek: n.Seekable, Failed: n.EndReason == mpv.EndError,
	}}
}

func progressEventName(previous, current progressEvent) string {
	switch {
	case current.IsPaused != previous.IsPaused:
		if current.IsPaused {
			return "Pause"
		}
		return "Unpause"
	case current.AudioStreamIndex != previous.AudioStreamIndex:
		return "AudioTrackChange"
	case current.SubtitleStreamIndex != previous.SubtitleStreamIndex:
		return "SubtitleTrackChange"
	case current.PlaybackRate != previous.PlaybackRate:
		return "PlaybackRateChange"
	case current.SubtitleOffset != previous.SubtitleOffset:
		return "SubtitleOffsetChange"
	case current.VolumeLevel != previous.VolumeLevel || current.IsMuted != previous.IsMuted:
		return "VolumeChange"
	default:
		return "TimeUpdate"
	}
}

func playbackTicks(seconds float64) int64 {
	if seconds <= 0 || math.IsNaN(seconds) || math.IsInf(seconds, 0) || seconds >= float64(math.MaxInt64)/ticksPerSecond {
		return 0
	}
	return int64(seconds * ticksPerSecond)
}

func (a *App) updateReporting(p *playback, n mpv.Snapshot) {
	if p.finished || !n.FileLoaded || !n.Active {
		return
	}
	now := time.Now()
	e := p.progress(n, "progress")
	if p.report == nil {
		a.startReporter(p)
		start := e
		start.action = "start"
		p.report.enqueue(start)
		watched := strings.TrimSpace(p.plan.SeriesName + " " + p.plan.EpisodeCode)
		if watched == "" {
			watched = p.plan.ItemName
		}
		if err := a.store.UpdateLastWatched(p.plan.ServerID, watched); err != nil {
			a.log("WARN", "records", "无法保存最近观看信息")
		}
	} else {
		e.EventName = progressEventName(p.lastReport, e)
		if e.EventName == "TimeUpdate" && now.Sub(p.lastProgress) < 10*time.Second {
			return
		}
		p.report.enqueue(e)
	}
	if p.lastProgress.IsZero() || e.PositionTicks != p.lastReport.PositionTicks {
		a.saveWatchProgress(p, n, e.PositionTicks)
	}
	p.lastProgress, p.lastReport = now, e
}

func (a *App) finishReporting(p *playback, n mpv.Snapshot) {
	p.finished = true
	if p.report == nil && !n.FileLoaded {
		return
	}
	if p.report == nil {
		a.startReporter(p)
		p.report.enqueue(p.progress(n, "start"))
	}
	p.report.enqueue(p.lastReport)
	a.saveWatchProgress(p, n, p.lastReport.PositionTicks)
}

func (a *App) saveWatchProgress(p *playback, n mpv.Snapshot, ticks int64) {
	duration := playbackTicks(n.DurationSeconds)
	if duration == 0 {
		duration = playbackTicks(p.plan.DurationSeconds)
	}
	if err := a.history.Upsert(store.WatchRecord{
		ServerID: p.plan.ServerID, ItemID: p.plan.ItemID, MediaSourceID: p.plan.MediaSourceID,
		Title: p.plan.ItemName, SeriesName: p.plan.SeriesName, SeasonNumber: p.plan.SeasonNumber,
		EpisodeNumber: p.plan.EpisodeNumber, ImageURL: p.plan.PosterURL, PositionTicks: ticks,
		DurationTicks: duration, Played: n.EndReason == mpv.EndEOF || (duration > 0 && float64(ticks)/float64(duration) >= .95),
	}); err != nil {
		a.log("WARN", "records", "无法保存观看进度")
	}
}

func (a *App) startReporter(p *playback) {
	r := &playbackReporter{wake: make(chan struct{}, 1)}
	p.report = r
	done := make(chan struct{})
	a.reportDone = done
	// A paused native player may stop emitting position events.
	go func() {
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-p.ctx.Done():
				return
			case <-ticker.C:
				a.playMu.Lock()
				if a.play == p && !p.finished {
					a.updateReporting(p, p.controller.Snapshot())
				}
				a.playMu.Unlock()
			}
		}
	}()
	a.reporters.Go(func() {
		defer close(done)
		refused := false
		for range r.wake {
			r.mu.Lock()
			queue := r.queue
			r.queue = nil
			r.mu.Unlock()
			for _, event := range queue {
				if !refused {
					ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
					err := a.media.ReportPlayback(ctx, p.endpoint, event.action, event.PlaybackCheckIn)
					cancel()
					if err != nil {
						refused = media.PlaybackReportingDenied(err)
						a.log("WARN", "playback", "服务器播放进度上报失败")
					}
				}
				if event.action == "stop" {
					return
				}
			}
		}
	})
}

func (r *playbackReporter) enqueue(e progressEvent) {
	r.mu.Lock()
	last := len(r.queue) - 1
	if e.action == "progress" && last >= 0 && r.queue[last].action == "progress" {
		r.queue[last] = e
	} else {
		r.queue = append(r.queue, e)
	}
	r.mu.Unlock()
	select {
	case r.wake <- struct{}{}:
	default:
	}
}
