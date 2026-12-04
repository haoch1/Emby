package mpv

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
)

type backendEventKind int32

const (
	backendNone         backendEventKind = 0
	backendShutdown     backendEventKind = 1
	backendLog          backendEventKind = 2
	backendCommandReply backendEventKind = 5
	backendStart        backendEventKind = 6
	backendEnd          backendEventKind = 7
	backendLoaded       backendEventKind = 8
	backendReconfig     backendEventKind = 17
	backendRestart      backendEventKind = 21
	backendProperty     backendEventKind = 22
	backendOverflow     backendEventKind = 24
)

type failureKind int

const (
	noFailure failureKind = iota
	hardwareFailure
	videoOutputFailure
)

type backendEvent struct {
	kind          backendEventKind
	entry, insert int64
	reason, code  int32
	reply         uint64
	name          string
	value         any
	failure       failureKind
}

type nativeError struct {
	code    int32
	message string
}

func (e nativeError) Error() string { return e.message }

type backendConfig struct {
	req      OpenRequest
	settings map[string]string
	vo       string
	adjust   VideoAdjust
}

type backend interface {
	command(...string) error
	commandAsync(uint64, ...string) error
	set(string, string) error
	get(string) any
	wait(float64) backendEvent
	abort(uint64)
	close()
}

type request struct {
	run   func(*actor) error
	reply chan error
}

// Controller serializes all libmpv calls. Callbacks run separately and may
// call Controller methods. Close waits for the native handle to exit.
type Controller struct {
	mu        sync.Mutex
	snapshot  Snapshot
	pending   []Event
	notify    chan struct{}
	requests  chan request
	closing   chan struct{}
	done      chan struct{}
	closeOnce sync.Once
}

type actor struct {
	c                *Controller
	factory          func(backendConfig) (backend, error)
	cfg              backendConfig
	b                backend
	s                Snapshot
	props            map[string]any
	tracksDirty      bool
	chaptersDirty    bool
	telemetryDirty   bool
	settingsDirty    bool
	entry, expected  int64
	triedHW, triedVO bool
	failure          failureKind
	restarted        bool
	subQueue         []ExternalSub
	subBefore        int
	subReply         uint64
	nextReply        uint64
}

func newController(factory func(backendConfig) (backend, error), onEvent func(Event)) *Controller {
	c := &Controller{
		requests: make(chan request), closing: make(chan struct{}), done: make(chan struct{}),
	}
	if onEvent != nil {
		c.notify = make(chan struct{}, 1)
		go c.dispatch(onEvent)
	}
	go (&actor{c: c, factory: factory}).loop()
	return c
}

func (a *actor) loop() {
	defer close(a.c.done)
	defer func() {
		a.destroy()
		a.s.Active, a.s.Seeking, a.s.Buffering = false, false, false
		a.publish(nil)
	}()
	for {
		select {
		case <-a.c.closing:
			return
		default:
		}
		select {
		case <-a.c.closing:
			return
		case request := <-a.c.requests:
			request.reply <- request.run(a)
		default:
			if a.b == nil {
				select {
				case <-a.c.closing:
					return
				case request := <-a.c.requests:
					request.reply <- request.run(a)
				}
			} else {
				a.poll()
			}
		}
	}
}

func (c *Controller) send(run func(*actor) error) error {
	if c == nil || c.requests == nil {
		return ErrClosed
	}
	req := request{run: run, reply: make(chan error, 1)}
	select {
	case <-c.closing:
		return ErrClosed
	case c.requests <- req:
	}
	select {
	case err := <-req.reply:
		return err
	case <-c.done:
		return ErrClosed
	}
}

func (c *Controller) Snapshot() Snapshot {
	if c == nil {
		return Snapshot{}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return cloneSnapshot(c.snapshot)
}

// Close may be called repeatedly and from a playback callback. On Windows
// allow the host UI thread to keep pumping messages while Close is in flight.
func (c *Controller) Close() error {
	if c == nil || c.done == nil {
		return nil
	}
	c.closeOnce.Do(func() { close(c.closing) })
	<-c.done
	return nil
}

func (c *Controller) dispatch(callback func(Event)) {
	for {
		select {
		case <-c.closing:
			return
		case <-c.notify:
		}
		for {
			c.mu.Lock()
			if len(c.pending) == 0 {
				c.mu.Unlock()
				break
			}
			e := c.pending[0]
			copy(c.pending, c.pending[1:])
			c.pending[len(c.pending)-1] = Event{}
			c.pending = c.pending[:len(c.pending)-1]
			c.mu.Unlock()
			select {
			case <-c.closing:
				return
			default:
				e.Snapshot = cloneSnapshot(e.Snapshot)
				callback(e)
			}
		}
	}
}

func cloneSnapshot(s Snapshot) Snapshot {
	s.Tracks, s.Chapters = slices.Clone(s.Tracks), slices.Clone(s.Chapters)
	return s
}

func (a *actor) publish(err error, kinds ...EventKind) {
	c := a.c
	c.mu.Lock()
	if c.snapshot.Generation != a.s.Generation || c.snapshot.PlaylistEntryID != a.s.PlaylistEntryID {
		c.pending = nil
	}
	c.snapshot = a.s
	if c.notify != nil {
		for _, kind := range kinds {
			// Replace pending high-frequency samples without moving lifecycle
			// events out of order. Never block the mpv actor on application code.
			switch kind {
			case EventState, EventPosition, EventTracks, EventChapters, EventTelemetry, EventPlaybackRestart:
				c.pending = slices.DeleteFunc(c.pending, func(e Event) bool { return e.Kind == kind })
			}
			e := Event{Kind: kind, Snapshot: a.s}
			if kind == EventError {
				e.Err = err
			}
			c.pending = append(c.pending, e)
		}
		if len(c.pending) > 0 {
			select {
			case c.notify <- struct{}{}:
			default:
			}
		}
	}
	c.mu.Unlock()
}

func (c *Controller) Open(req OpenRequest) error {
	req.Headers = maps.Clone(req.Headers)
	req, settings, err := prepare(req)
	if err != nil {
		return err
	}
	return c.send(func(a *actor) error {
		a.destroy()
		a.cfg = backendConfig{req: req, settings: settings, vo: "gpu-next"}
		a.triedHW, a.triedVO = false, false
		a.s = Snapshot{
			Generation: a.s.Generation + 1, Active: true, Buffering: true, PositionSeconds: req.StartSeconds,
			Paused: req.Paused, Volume: req.Volume, Speed: req.Speed, CurrentChapter: -1,
			AudioTrackID: req.AudioTrackID, PrimarySubID: req.PrimarySubID, SecondarySubID: req.SecondarySubID,
			HWDec: req.HWDec, ColorPipeline: req.ColorPipeline,
		}
		a.publish(nil, EventState)
		if err := a.start(); err != nil {
			return a.recoverOrEnd(err, failureFor(err))
		}
		return nil
	})
}

func (a *actor) start() error {
	a.entry, a.expected = 0, 0
	a.failure, a.restarted = noFailure, false
	a.subQueue, a.subReply = nil, 0
	a.props = make(map[string]any, len(observedProperties))
	b, err := a.factory(a.cfg)
	if err != nil {
		return err
	}
	a.b = b
	return b.command("loadfile", a.cfg.req.URL, "replace")
}

func (a *actor) destroy() {
	if a.b != nil {
		if a.subReply != 0 {
			a.b.abort(a.subReply)
		}
		a.subQueue, a.subReply = nil, 0
		a.b.close()
		a.b = nil
	}
}

func (a *actor) poll() {
	before := a.s
	for i := 0; i < 64 && a.b != nil; i++ {
		timeout := 0.0
		if i == 0 {
			timeout = 0.025
		}
		e := a.b.wait(timeout)
		if e.kind == backendNone {
			if i == 0 {
				return
			}
			break
		}
		if a.handle(e) {
			return
		}
	}
	a.updateSnapshot(before)
}

func (a *actor) handle(e backendEvent) (reset bool) {
	switch e.kind {
	case backendStart:
		if a.entry == 0 && e.entry > 0 && (a.expected == 0 || a.expected == e.entry) {
			a.entry, a.s.PlaylistEntryID = e.entry, e.entry
		}
	case backendEnd:
		if a.entry == 0 || e.entry != a.entry {
			return false
		}
		switch e.reason {
		case 0:
			a.finish(EndEOF, nil)
		case 2:
			a.finish(EndStop, nil)
		case 3:
			a.finish(EndQuit, nil)
		case 4:
			err := nativeError{e.code, fmt.Sprintf("libmpv playback failed (error %d)", e.code)}
			failure := failureFor(err)
			if failure == noFailure {
				failure = a.failure
			}
			_ = a.recoverOrEnd(err, failure)
		case 5:
			if a.subReply != 0 {
				a.b.abort(a.subReply)
			}
			a.subQueue, a.subReply = nil, 0
			a.entry, a.expected, a.s.PlaylistEntryID = 0, e.insert, 0
			a.failure, a.restarted = noFailure, false
			a.s.FileLoaded, a.s.FirstFrameReady = false, false
			clear(a.props)
			a.tracksDirty, a.chaptersDirty, a.telemetryDirty, a.settingsDirty = true, true, true, true
			return false
		default:
			a.finish(EndError, errors.New("libmpv stopped with an unknown reason"))
		}
		return true
	case backendLoaded:
		if a.entry == 0 || a.s.FileLoaded {
			return false
		}
		a.refresh()
		a.s.FileLoaded = true
		a.subQueue = slices.Clone(a.cfg.req.ExternalSubURLs)
		a.nextSubtitle()
		a.publish(nil, EventFileLoaded)
	case backendRestart:
		if a.entry == 0 || !a.s.FileLoaded {
			return false
		}
		a.refresh()
		a.restarted = true
		a.updateReadiness()
		if a.videoSelected() && a.s.VideoOutput == "" && a.failure != noFailure {
			_ = a.recoverOrEnd(errors.New("libmpv did not initialize video output"), a.failure)
			return true
		}
		a.publish(nil, EventPlaybackRestart)
	case backendReconfig:
		if a.entry > 0 && a.s.FileLoaded {
			a.props["current-vo"] = a.b.get("current-vo")
			a.props["video-out-params"] = a.b.get("video-out-params")
		}
	case backendProperty:
		if a.entry > 0 && e.name != "" {
			a.cacheProperty(e.name, e.value)
		}
	case backendCommandReply:
		if a.subReply != 0 && e.reply == a.subReply {
			a.subtitleAdded(e.code)
		}
	case backendLog:
		switch e.failure {
		case hardwareFailure, videoOutputFailure:
			if a.entry > 0 && (a.failure == noFailure || e.failure == videoOutputFailure) {
				a.failure = e.failure
			}
			if e.failure == videoOutputFailure && a.s.FirstFrameReady && a.videoSelected() {
				_ = a.recoverOrEnd(errors.New("libmpv lost video output"), videoOutputFailure)
				return true
			}
		}
	case backendOverflow:
		a.resync()
	case backendShutdown:
		a.finish(EndError, errors.New("libmpv shut down unexpectedly"))
		return true
	}
	return false
}

func (a *actor) updateReadiness() {
	if !a.restarted || a.s.FirstFrameReady {
		return
	}
	video := object(a.props["video-out-params"])
	a.s.FirstFrameReady = !a.videoSelected() || a.s.VideoOutput != "" && asInt(video["w"]) > 0
}

func (a *actor) videoSelected() bool {
	for _, track := range a.s.Tracks {
		if track.Type == "video" && track.Selected {
			return true
		}
	}
	return false
}

func (a *actor) finish(reason EndReason, err error) {
	a.readProperties()
	a.destroy()
	a.s.Active, a.s.Ended, a.s.EndReason = false, true, reason
	a.s.Buffering, a.s.Seeking = false, false
	var kinds []EventKind
	if err != nil {
		kinds = append(kinds, EventError)
	}
	a.publish(err, append(kinds, EventState, EventEndFile)...)
}

func (a *actor) recoverOrEnd(err error, failure failureKind) error {
	for {
		switch {
		case failure == videoOutputFailure && !a.triedVO && a.cfg.vo == "gpu-next":
			a.triedVO, a.cfg.vo = true, "gpu"
		case failure == hardwareFailure && !a.triedHW && a.cfg.req.HWDec != "no":
			a.triedHW, a.cfg.req.HWDec = true, "no"
		default:
			a.finish(EndError, err)
			return err
		}
		a.readProperties()
		a.destroy()
		a.cfg.req.StartSeconds = max(0, a.s.PositionSeconds)
		for _, p := range []struct {
			name string
			id   int
		}{
			{"aid", a.s.AudioTrackID}, {"sid", a.s.PrimarySubID}, {"secondary-sid", a.s.SecondarySubID},
		} {
			if a.s.FileLoaded && a.props[p.name] != nil {
				a.cfg.settings[p.name] = trackOption(p.id)
			}
		}
		a.s.PlaylistEntryID, a.s.VideoOutput = 0, ""
		a.s.HWDec, a.s.FileLoaded, a.s.FirstFrameReady = a.cfg.req.HWDec, false, false
		a.s.Buffering, a.s.Seeking = true, false
		a.publish(nil, EventState)
		err = a.start()
		if err == nil {
			return nil
		}
		failure = failureFor(err)
	}
}

func failureFor(err error) failureKind {
	var native nativeError
	if errors.As(err, &native) && native.code == -15 {
		return videoOutputFailure
	}
	return noFailure
}

func classifyLog(prefix, message string) failureKind {
	message = strings.ToLower(message)
	if (strings.HasPrefix(prefix, "vo") || prefix == "cplayer") &&
		(strings.Contains(message, "error opening/initializing the selected video_out") ||
			strings.Contains(message, "swapchain creation failed") || strings.Contains(message, "device removed") ||
			strings.Contains(message, "device lost") || strings.Contains(message, "failed to initialize a video")) {
		return videoOutputFailure
	}
	if (strings.HasPrefix(prefix, "vd") || strings.HasPrefix(prefix, "ffmpeg/video")) &&
		(strings.Contains(message, "hardware") || strings.Contains(message, "d3d11") || strings.Contains(message, "dxva2")) &&
		(strings.Contains(message, "failed") || strings.Contains(message, "error") || strings.Contains(message, "could not")) {
		return hardwareFailure
	}
	return noFailure
}

func probePaths(paths []string, load func(string, *Capabilities) error) Capabilities {
	caps := Capabilities{Error: "runtime/libmpv-2.dll was not found"}
	for _, path := range paths {
		info, err := os.Stat(path)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return Capabilities{DLLPath: path, Error: err.Error()}
		}
		caps = Capabilities{DLLFound: true, DLLPath: path}
		if !info.Mode().IsRegular() {
			caps.Error = "libmpv path is not a regular file"
			return caps
		}
		if err := load(path, &caps); err != nil {
			caps.Error = err.Error()
		}
		return caps
	}
	return caps
}

func (a *actor) nextSubtitle() {
	for a.subReply == 0 && len(a.subQueue) > 0 {
		sub := a.subQueue[0]
		a.nextReply++
		a.subBefore = highestSubtitleID(parseTracks(a.b.get("track-list"), 0))
		if err := a.b.commandAsync(a.nextReply, "sub-add", sub.URL, "auto", sub.Title, sub.Language); err == nil {
			a.subReply = a.nextReply
			return
		}
		a.subQueue = a.subQueue[1:]
	}
}

func (a *actor) subtitleAdded(code int32) {
	sub := a.subQueue[0]
	index := len(a.cfg.req.ExternalSubURLs) - len(a.subQueue)
	a.subReply, a.subQueue = 0, a.subQueue[1:]
	if code >= 0 {
		a.cacheProperty("track-list", a.b.get("track-list"))
		tracks := parseTracks(a.props["track-list"], 0)
		var id int
		for _, track := range tracks {
			if track.Type == "sub" && track.ID > a.subBefore && (id == 0 || track.ID < id) {
				id = track.ID
			}
		}
		if id != 0 {
			switch {
			case sub.Secondary:
				if err := a.set("secondary-sid", strconv.Itoa(id)); err == nil {
					a.cfg.req.ExternalSubURLs[index].Secondary = false
					a.cfg.req.ExternalSubURLs[index].Select = false
				}
			case sub.Select:
				if err := a.set("sid", strconv.Itoa(id)); err == nil {
					a.cfg.req.ExternalSubURLs[index].Select = false
				}
			default:
				// Restore explicit selections once external tracks exist. A
				// single external subtitle file can also add multiple tracks.
				highest := highestSubtitleID(tracks)
				for _, name := range []string{"sid", "secondary-sid"} {
					desired, _ := strconv.Atoi(a.cfg.settings[name])
					if desired >= id && desired <= highest {
						_ = a.set(name, a.cfg.settings[name])
					}
				}
			}
		}
	}
	a.nextSubtitle()
}

func highestSubtitleID(tracks []Track) int {
	var id int
	for _, track := range tracks {
		if track.Type == "sub" {
			id = max(id, track.ID)
		}
	}
	return id
}
