package mpv

import (
	"slices"
	"strconv"
	"strings"
)

var observedProperties = []string{
	"time-pos", "duration", "pause", "seeking", "seekable", "paused-for-cache", "demuxer-cache-duration", "cache-speed",
	"chapter", "chapter-list", "track-list", "aid", "sid", "secondary-sid", "sub-delay", "secondary-sub-delay",
	"audio-delay", "volume", "mute", "speed", "container-fps", "estimated-vf-fps", "frame-drop-count",
	"video-format", "audio-codec-name", "audio-params", "video-bitrate", "video-params", "video-out-params",
	"video-target-params", "hwdec-current", "current-vo",
}

var observedPropertySet = func() map[string]struct{} {
	set := make(map[string]struct{}, len(observedProperties))
	for _, name := range observedProperties {
		set[name] = struct{}{}
	}
	return set
}()

func isObservedProperty(name string) bool {
	_, ok := observedPropertySet[name]
	return ok
}

func object(value any) map[string]any { m, _ := value.(map[string]any); return m }
func asString(value any) string       { s, _ := value.(string); return s }
func asBool(value any) bool           { b, _ := value.(bool); return b }
func asInt(value any) int64 {
	if n, ok := value.(int64); ok {
		return n
	}
	n, _ := strconv.ParseInt(asString(value), 10, 64)
	return n
}
func asFloat(value any) float64 {
	switch n := value.(type) {
	case float64:
		return n
	case int64:
		return float64(n)
	default:
		f, _ := strconv.ParseFloat(asString(value), 64)
		if finite(f) {
			return f
		}
		return 0
	}
}

func parseTracks(value any, secondary int) []Track {
	items, _ := value.([]any)
	tracks := make([]Track, 0, len(items))
	for _, item := range items {
		m := object(item)
		id, kind := int(asInt(m["id"])), asString(m["type"])
		if id <= 0 || kind != "video" && kind != "audio" && kind != "sub" {
			continue
		}
		ffIndex := -1
		if m["ff-index"] != nil {
			ffIndex = int(asInt(m["ff-index"]))
		}
		tracks = append(tracks, Track{
			ID: id, Type: kind, FFIndex: ffIndex,
			Title: asString(m["title"]), Language: asString(m["lang"]), Codec: asString(m["codec"]),
			External: asBool(m["external"]), Selected: asBool(m["selected"]),
			SecondarySelected: kind == "sub" && id == secondary,
			Default:           asBool(m["default"]), Forced: asBool(m["forced"]), Channels: int(asInt(m["demux-channel-count"])),
			DolbyVisionProfile: int(asInt(m["dolby-vision-profile"])),
		})
	}
	return tracks
}

func parseChapters(value any) []Chapter {
	items, _ := value.([]any)
	chapters := make([]Chapter, 0, len(items))
	for i, item := range items {
		m := object(item)
		if m["time"] != nil {
			chapters = append(chapters, Chapter{Index: i, Title: asString(m["title"]), Seconds: asFloat(m["time"])})
		}
	}
	return chapters
}

func (a *actor) refresh() {
	for _, name := range observedProperties {
		a.cacheProperty(name, a.b.get(name))
	}
	a.readProperties()
}

func (a *actor) cacheProperty(name string, value any) {
	a.props[name] = value
	switch name {
	case "track-list":
		a.tracksDirty = true
		a.telemetryDirty = true
	case "chapter-list":
		a.chaptersDirty = true
	case "volume", "speed", "pause", "mute":
		a.settingsDirty = true
	case "container-fps", "estimated-vf-fps", "frame-drop-count", "video-format",
		"audio-codec-name", "audio-params", "video-bitrate", "video-params",
		"video-target-params", "hwdec-current", "demuxer-cache-duration", "cache-speed":
		a.telemetryDirty = true
	}
}

func (a *actor) resync() {
	position := a.b.get("playlist-playing-pos")
	if position != nil && asInt(position) >= 0 {
		id := asInt(a.b.get("playlist/" + strconv.FormatInt(asInt(position), 10) + "/id"))
		if id > 0 && (id == a.entry || a.entry == 0 && (a.expected == 0 || id == a.expected)) {
			a.entry, a.s.PlaylistEntryID = id, id
		}
	}
	a.refresh()
	if a.entry > 0 && !a.s.FileLoaded && len(a.s.Tracks) > 0 {
		a.handle(backendEvent{kind: backendLoaded})
	}
	if a.s.FileLoaded && asBool(a.b.get("eof-reached")) {
		a.finish(EndEOF, nil)
	}
}

func (a *actor) readProperties() {
	s, p := &a.s, a.props
	if p == nil {
		return
	}
	if p["time-pos"] != nil {
		s.PositionSeconds = max(0, asFloat(p["time-pos"]))
	}
	if p["duration"] != nil {
		s.DurationSeconds = asFloat(p["duration"])
	}
	if p["pause"] != nil {
		s.Paused = asBool(p["pause"])
	}
	if p["volume"] != nil {
		s.Volume = asFloat(p["volume"])
	}
	if p["speed"] != nil {
		s.Speed = asFloat(p["speed"])
	}
	if p["mute"] != nil {
		s.Muted = asBool(p["mute"])
	}
	s.Buffering, s.Seeking = !s.FileLoaded || asBool(p["paused-for-cache"]), asBool(p["seeking"])
	s.Seekable = asBool(p["seekable"])
	s.BufferedSeconds = s.PositionSeconds + max(0, asFloat(p["demuxer-cache-duration"]))
	if s.DurationSeconds > 0 {
		s.BufferedSeconds = min(s.DurationSeconds, s.BufferedSeconds)
	}
	if p["chapter"] != nil {
		s.CurrentChapter = int(asInt(p["chapter"]))
	}
	if p["aid"] != nil {
		s.AudioTrackID = int(asInt(p["aid"]))
	}
	if p["sid"] != nil {
		s.PrimarySubID = int(asInt(p["sid"]))
	}
	if p["secondary-sid"] != nil {
		secondary := int(asInt(p["secondary-sid"]))
		a.tracksDirty = a.tracksDirty || secondary != s.SecondarySubID
		s.SecondarySubID = secondary
	}
	s.PrimarySubDelay = asFloat(p["sub-delay"])
	s.SecondarySubDelay = asFloat(p["secondary-sub-delay"])
	s.AudioDelay = asFloat(p["audio-delay"])
	if a.cfg.settings != nil && a.settingsDirty {
		// Observations keep pause/volume/rate current even when mpv itself changes them.
		for _, name := range []string{"volume", "speed", "pause", "mute"} {
			if p[name] == nil {
				continue
			}
			if flag, ok := p[name].(bool); ok {
				a.cfg.settings[name] = yesNo(flag)
			} else {
				a.cfg.settings[name] = number(asFloat(p[name]))
			}
		}
		a.settingsDirty = false
	}
	if a.tracksDirty {
		s.Tracks = parseTracks(p["track-list"], s.SecondarySubID)
		a.tracksDirty = false
		a.telemetryDirty = true
	}
	if a.chaptersDirty {
		s.Chapters = parseChapters(p["chapter-list"])
		a.chaptersDirty = false
	}
	s.VideoOutput = asString(p["current-vo"])
	if a.telemetryDirty {
		s.Telemetry = parseTelemetry(p, s.Tracks)
		a.telemetryDirty = false
	}
}

func parseTelemetry(p map[string]any, tracks []Track) Telemetry {
	video, target, audio := object(p["video-params"]), object(p["video-target-params"]), object(p["audio-params"])
	t := Telemetry{
		FPS: asFloat(p["container-fps"]), EstimatedVFFPS: asFloat(p["estimated-vf-fps"]),
		DroppedFrames: asInt(p["frame-drop-count"]), VideoCodec: asString(p["video-format"]),
		AudioCodec: asString(p["audio-codec-name"]), HWDecCurrent: asString(p["hwdec-current"]),
		Width: int(asInt(video["w"])), Height: int(asInt(video["h"])),
		AudioChannels: int(asInt(audio["channel-count"])), AudioSampleRate: int(asInt(audio["samplerate"])),
		Bitrate: asFloat(p["video-bitrate"]), CacheDuration: asFloat(p["demuxer-cache-duration"]), CacheSpeed: asInt(p["cache-speed"]),
		ColorPrimaries: asString(video["primaries"]), ColorTransfer: asString(video["gamma"]),
		TargetColorPrimaries: asString(target["primaries"]), TargetColorTransfer: asString(target["gamma"]),
	}
	if t.Width <= 0 {
		return t
	}
	switch strings.ToLower(t.ColorTransfer) {
	case "pq", "st2084", "smpte2084":
		t.HDRFormat = "HDR10"
	case "hlg", "arib-std-b67":
		t.HDRFormat = "HLG"
	default:
		t.HDRFormat = "SDR"
	}
	for _, track := range tracks {
		if track.Type == "video" && track.Selected && track.DolbyVisionProfile > 0 {
			t.HDRFormat = "Dolby Vision"
			break
		}
	}
	return t
}

func (a *actor) updateSnapshot(before Snapshot) {
	s := &a.s
	if !s.Active {
		return
	}
	a.readProperties()
	a.updateReadiness()
	var kinds []EventKind
	if before.PlaylistEntryID != s.PlaylistEntryID || before.Paused != s.Paused || before.FirstFrameReady != s.FirstFrameReady ||
		before.FileLoaded != s.FileLoaded || before.Buffering != s.Buffering || before.Muted != s.Muted ||
		before.Volume != s.Volume || before.Speed != s.Speed || before.HWDec != s.HWDec ||
		before.ColorPipeline != s.ColorPipeline || before.VideoOutput != s.VideoOutput {
		kinds = append(kinds, EventState)
	}
	if before.PositionSeconds != s.PositionSeconds || before.DurationSeconds != s.DurationSeconds ||
		before.BufferedSeconds != s.BufferedSeconds || before.Seeking != s.Seeking || before.CurrentChapter != s.CurrentChapter {
		kinds = append(kinds, EventPosition)
	}
	if before.AudioTrackID != s.AudioTrackID || before.PrimarySubID != s.PrimarySubID || before.SecondarySubID != s.SecondarySubID ||
		before.AudioDelay != s.AudioDelay || before.PrimarySubDelay != s.PrimarySubDelay || before.SecondarySubDelay != s.SecondarySubDelay ||
		!slices.Equal(before.Tracks, s.Tracks) {
		kinds = append(kinds, EventTracks)
	}
	if !slices.Equal(before.Chapters, s.Chapters) {
		kinds = append(kinds, EventChapters)
	}
	if before.Telemetry != s.Telemetry {
		kinds = append(kinds, EventTelemetry)
	}
	a.publish(nil, kinds...)
}
