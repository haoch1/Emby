package media

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/url"
	"path"
	"slices"
	"strings"
	"time"
)

const ticksPerSecond = float64(10_000_000)

type PlaybackOptions struct {
	ExplicitSourceID          string
	AudioIndex                *int
	SubtitleIndex             *int
	SecondarySubIndex         *int
	PreferredSubLang          string
	PreferredSecondarySubLang string
	DisableSecondarySubtitle  bool
	FromBeginning             bool
	FallbackIntroSec          int
	FallbackCreditsSec        int
}

// PlanPlayback selects original media for libmpv, with a server-provided transcode as a fallback.
func (c *Client) PlanPlayback(ctx context.Context, ep Endpoint, itemID string, opts PlaybackOptions) (PlaybackPlan, error) {
	item, err := c.getRawItem(ctx, ep, itemID)
	if err != nil {
		return PlaybackPlan{}, err
	}
	if len(item.MediaSources) == 0 && len(item.MediaStreams) > 0 {
		item.MediaSources = []rawMediaSourceDTO{{ID: item.ID, Container: item.Container, RunTimeTicks: item.RunTimeTicks, MediaStreams: item.MediaStreams}}
	}
	info, base, err := c.playbackInfo(ctx, ep, itemID, opts)
	if err != nil {
		if ctx.Err() != nil {
			return PlaybackPlan{}, ctx.Err()
		}
		if len(item.MediaSources) == 0 {
			return PlaybackPlan{}, err
		}
		base, err = c.resolvedBase(ctx, ep)
		if err != nil {
			return PlaybackPlan{}, err
		}
	}
	if len(info.MediaSources) == 0 {
		info.MediaSources = item.MediaSources
	}
	picked, err := pickMediaSource(info.MediaSources, opts.ExplicitSourceID)
	if err != nil {
		return PlaybackPlan{}, err
	}
	picked = mergeMediaSource(picked, item)

	method := "DirectPlay"
	var upstream string
	switch {
	case picked.SupportsDirectPlay || (!picked.SupportsDirectStream && picked.DirectStreamURL == "" && picked.TranscodingURL == ""):
		original := picked
		original.DirectStreamURL = ""
		upstream = buildDirectStreamURL(base, itemID, original)
	case picked.SupportsDirectStream || picked.DirectStreamURL != "":
		method = "DirectStream"
		upstream = buildDirectStreamURL(base, itemID, picked)
	default:
		method = "Transcode"
		upstream = resolveRelativeUpstream(base, picked.TranscodingURL)
	}
	target, err := url.Parse(upstream)
	if err != nil || (target.Scheme != "http" && target.Scheme != "https") || target.Hostname() == "" || target.User != nil {
		return PlaybackPlan{}, errors.New("无效的媒体流地址")
	}
	duration := float64(max(0, picked.RunTimeTicks)) / ticksPerSecond
	start := 0.0
	if !opts.FromBeginning && item.UserData != nil {
		start = float64(max(0, item.UserData.PlaybackPositionTicks)) / ticksPerSecond
		if duration > 0 && start >= duration {
			start = 0
		}
	}
	chapters := picked.Chapters
	if len(chapters) == 0 {
		chapters = item.Chapters
	}
	markers := c.playbackMarkers(ctx, ep, itemID, item.Type, chapters, duration, opts)
	if ctx.Err() != nil {
		return PlaybackPlan{}, ctx.Err()
	}
	streams := mapMediaStreams(picked.MediaStreams)
	primary, secondary := SelectDualSubtitles(streams, opts.PreferredSubLang, opts.PreferredSecondarySubLang)
	if opts.SubtitleIndex != nil && *opts.SubtitleIndex != -1 {
		primary = selectTrackIndex(streams, "Subtitle", opts.SubtitleIndex, primary)
		secondary = selectSecondarySubtitle(streams, primary, opts.PreferredSecondarySubLang)
	}
	if opts.DisableSecondarySubtitle {
		secondary = -2
	} else if opts.SecondarySubIndex != nil && *opts.SecondarySubIndex != -1 {
		secondary = selectTrackIndex(streams, "Subtitle", opts.SecondarySubIndex, secondary)
	}
	if primary == secondary && secondary >= 0 {
		secondary = -1
	}
	audio := mapAudioTracks(picked.MediaStreams)
	audioIndex := -1
	if len(audio) > 0 {
		audioIndex = audio[0].Index
		for _, track := range audio {
			if track.Default {
				audioIndex = track.Index
				break
			}
		}
	}
	audioIndex = selectTrackIndex(streams, "Audio", opts.AudioIndex, audioIndex)
	mapped := c.mapRawItem(ep, item)
	episodeCode := ""
	if item.Type == "Episode" {
		episodeCode = fmt.Sprintf("S%02dE%02d", mapped.SeasonNumber, mapped.EpisodeNumber)
	}
	return PlaybackPlan{
		ItemID: itemID, ServerID: ep.ServerID, ItemName: item.Name, SeriesID: item.SeriesID, SeriesName: item.SeriesName,
		SeasonNumber: mapped.SeasonNumber, EpisodeNumber: mapped.EpisodeNumber, EpisodeCode: episodeCode, PosterURL: mapped.PrimaryImageURL,
		MediaSourceID: picked.ID, PlaySessionID: info.PlaySessionID, PlayMethod: method,
		UpstreamURL: target.String(), IsHLS: strings.EqualFold(path.Ext(target.Path), ".m3u8"), HeaderOrigin: base, Headers: c.AuthHeaders(ep),
		DurationSeconds: duration, StartSeconds: start, Version: mapMediaSource(picked), Chapters: mapChapters(ep.ServerID, itemID, chapters),
		MediaStreams: streams, AudioTracks: audio, AudioIndex: audioIndex, PrimarySubIndex: primary, SecondarySubIndex: secondary,
		SkipIntroStart: markers.introStart, SkipIntroEnd: markers.introEnd, SkipOutroStart: markers.outroStart,
		Subtitles: extractUpstreamSubtitles(base, itemID, picked, primary),
	}, nil
}

func selectTrackIndex(streams []MediaStream, kind string, requested *int, fallback int) int {
	if requested == nil || *requested == -1 {
		return fallback
	}
	if *requested == -2 {
		return -2
	}
	if slices.ContainsFunc(streams, func(st MediaStream) bool { return strings.EqualFold(st.Type, kind) && st.Index == *requested }) {
		return *requested
	}
	return fallback
}

func pickMediaSource(sources []rawMediaSourceDTO, explicitID string) (rawMediaSourceDTO, error) {
	if len(sources) == 0 {
		return rawMediaSourceDTO{}, errors.New("未找到可播放的视频流")
	}
	if explicitID != "" {
		for _, source := range sources {
			if source.ID == explicitID {
				return source, nil
			}
		}
		return rawMediaSourceDTO{}, errors.New("指定的媒体版本不可播放")
	}
	// Preserve the server's ordering among versions of the same playback class.
	for _, source := range sources {
		if source.SupportsDirectPlay {
			return source, nil
		}
	}
	for _, source := range sources {
		if source.SupportsDirectStream || source.DirectStreamURL != "" || source.TranscodingURL == "" {
			return source, nil
		}
	}
	return sources[0], nil
}

func mergeMediaSource(source rawMediaSourceDTO, item rawItemDTO) rawMediaSourceDTO {
	for _, prior := range item.MediaSources {
		if prior.ID != source.ID {
			continue
		}
		if len(source.MediaStreams) == 0 {
			source.MediaStreams = prior.MediaStreams
		}
		if len(source.Chapters) == 0 {
			source.Chapters = prior.Chapters
		}
		if source.Container == "" {
			source.Container = prior.Container
		}
		if source.Name == "" {
			source.Name = prior.Name
		}
		if source.Size == 0 {
			source.Size = prior.Size
		}
		if source.Bitrate == 0 {
			source.Bitrate = prior.Bitrate
		}
		if source.RunTimeTicks == 0 {
			source.RunTimeTicks = prior.RunTimeTicks
		}
		break
	}
	if len(source.MediaStreams) == 0 && len(item.MediaSources) <= 1 {
		source.MediaStreams = item.MediaStreams
	}
	if source.Container == "" {
		source.Container = item.Container
	}
	if source.RunTimeTicks == 0 {
		source.RunTimeTicks = item.RunTimeTicks
	}
	return source
}

func buildDirectStreamURL(base, itemID string, source rawMediaSourceDTO) string {
	if source.DirectStreamURL != "" {
		return resolveRelativeUpstream(base, source.DirectStreamURL)
	}
	ext := strings.TrimSpace(strings.Split(source.Container, ",")[0])
	if ext != "" {
		ext = "." + url.PathEscape(ext)
	}
	q := url.Values{"Static": {"true"}}
	if source.ID != "" {
		q.Set("MediaSourceId", source.ID)
	}
	return fmt.Sprintf("%s/Videos/%s/stream%s?%s", base, url.PathEscape(itemID), ext, q.Encode())
}

func resolveRelativeUpstream(base, raw string) string {
	target, err := url.Parse(raw)
	if err != nil || target.IsAbs() {
		return raw
	}
	origin, err := url.Parse(base)
	if err != nil {
		return raw
	}
	if target.Host != "" {
		return origin.ResolveReference(target).String()
	}
	prefix := strings.TrimRight(origin.Path, "/")
	if prefix != "" && (target.Path == prefix || strings.HasPrefix(target.Path, prefix+"/")) {
		return origin.ResolveReference(target).String()
	}
	return strings.TrimRight(base, "/") + "/" + strings.TrimLeft(raw, "/")
}

type playbackMarkers struct {
	introStart *float64
	introEnd   *float64
	outroStart *float64
}

func (c *Client) playbackMarkers(ctx context.Context, ep Endpoint, itemID, itemType string, chapters []rawChapterDTO, duration float64, opts PlaybackOptions) playbackMarkers {
	var m playbackMarkers
	for _, ch := range chapters {
		sec := float64(ch.StartPositionTicks) / ticksPerSecond
		if !validMarker(sec, duration) {
			continue
		}
		switch strings.ToLower(ch.MarkerType) {
		case "introstart":
			m.introStart = &sec
		case "introend":
			m.introEnd = &sec
		case "creditsstart", "outrostart":
			m.outroStart = &sec
		}
	}
	if ep.ServerType == "jellyfin" && (m.introStart == nil || m.introEnd == nil || m.outroStart == nil) {
		markerCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		var segments struct {
			Items []struct {
				Type       string
				StartTicks int64
				EndTicks   int64
			}
		}
		if err := c.apiGet(markerCtx, ep, "/MediaSegments/"+url.PathEscape(itemID), nil, &segments); err == nil {
			for _, seg := range segments.Items {
				start, end := float64(seg.StartTicks)/ticksPerSecond, float64(seg.EndTicks)/ticksPerSecond
				if !validMarker(start, duration) || end <= start {
					continue
				}
				switch strings.ToLower(seg.Type) {
				case "intro":
					if m.introStart == nil || m.introEnd == nil {
						m.introStart, m.introEnd = &start, &end
					}
				case "outro":
					if m.outroStart == nil {
						m.outroStart = &start
					}
				}
			}
		} else if itemType == "Episode" && (m.introStart == nil || m.introEnd == nil) {
			var intro struct {
				IntroStart *float64
				IntroEnd   *float64
			}
			if err := c.apiGet(markerCtx, ep, "/Episode/"+url.PathEscape(itemID)+"/IntroTimestamps", nil, &intro); err == nil {
				m.introStart, m.introEnd = intro.IntroStart, intro.IntroEnd
			}
		}
	}
	for i, ch := range chapters {
		sec := float64(ch.StartPositionTicks) / ticksPerSecond
		if ch.MarkerType != "" && !strings.EqualFold(ch.MarkerType, "Chapter") || !validMarker(sec, duration) {
			continue
		}
		name := strings.ToLower(strings.TrimSpace(ch.Name))
		if m.introStart == nil && containsAny(name, "片头", "片頭", "intro", "opening") && !strings.Contains(name, "end") {
			m.introStart = &sec
			if m.introEnd == nil && i+1 < len(chapters) {
				next := float64(chapters[i+1].StartPositionTicks) / ticksPerSecond
				if next > sec && next-sec <= 300 {
					m.introEnd = &next
				}
			}
		}
		if m.outroStart == nil && containsAny(name, "片尾", "credit", "outro", "ending") && !containsAny(name, "post-credit", "after credit", "credits end") {
			m.outroStart = &sec
		}
	}
	if m.introStart == nil || m.introEnd == nil || !validMarker(*m.introStart, duration) ||
		!validMarker(*m.introEnd, duration) || *m.introEnd <= *m.introStart {
		m.introStart, m.introEnd = nil, nil
		if opts.FallbackIntroSec > 0 && duration > float64(opts.FallbackIntroSec)+30 {
			start, end := 0.0, float64(opts.FallbackIntroSec)
			m.introStart, m.introEnd = &start, &end
		}
	}
	if m.outroStart == nil && opts.FallbackCreditsSec > 0 && duration > float64(opts.FallbackCreditsSec)+60 {
		start := duration - float64(opts.FallbackCreditsSec)
		m.outroStart = &start
	}
	return m
}

func validMarker(seconds, duration float64) bool {
	return !math.IsInf(seconds, 0) && seconds >= 0 && (duration <= 0 || seconds <= duration)
}

func extractUpstreamSubtitles(base, itemID string, ms rawMediaSourceDTO, primary int) []UpstreamSubtitle {
	var out []UpstreamSubtitle
	for _, st := range ms.MediaStreams {
		if !strings.EqualFold(st.Type, "Subtitle") || st.Index < 0 {
			continue
		}
		fmtExt := mapTextSubtitleFormat(st.Codec)
		if fmtExt == "" {
			switch strings.ToLower(st.Codec) {
			case "pgs", "pgssub", "hdmv_pgs_subtitle", "sup":
				fmtExt = "sup"
			}
		}
		if fmtExt == "" {
			continue
		}
		subURL := st.DeliveryURL
		if subURL != "" {
			subURL = resolveRelativeUpstream(base, subURL)
		} else {
			subURL = fmt.Sprintf("%s/Videos/%s/%s/Subtitles/%d/Stream.%s",
				base, url.PathEscape(itemID), url.PathEscape(ms.ID), st.Index, fmtExt)
		}
		out = append(out, UpstreamSubtitle{
			Index:       st.Index,
			Title:       streamTitle(st),
			Language:    st.Language,
			Default:     st.Index == primary,
			External:    st.IsExternal,
			Format:      fmtExt,
			UpstreamURL: subURL,
		})
	}
	return out
}

func mapTextSubtitleFormat(codec string) string {
	switch strings.ToLower(strings.TrimSpace(codec)) {
	case "srt", "subrip":
		return "srt"
	case "vtt", "webvtt":
		return "vtt"
	case "ass":
		return "ass"
	case "ssa":
		return "ssa"
	default:
		return ""
	}
}
