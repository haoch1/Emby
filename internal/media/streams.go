package media

import (
	"fmt"
	"net/url"
	"slices"
	"strings"
	"unicode"
)

func normalizeRating(value float64) float64 {
	if value > 10 && value <= 100 {
		return value / 10
	}
	if value < 0 || value > 100 {
		return 0
	}
	return value
}

func mapChapters(serverID, itemID string, raw []rawChapterDTO) []ChapterInfo {
	chapters := make([]ChapterInfo, 0, len(raw))
	for i, ch := range raw {
		chapter := ChapterInfo{Name: ch.Name, StartTicks: ch.StartPositionTicks}
		if ch.ImageTag != "" {
			index := i
			if ch.ChapterIndex != nil && *ch.ChapterIndex >= 0 {
				index = *ch.ChapterIndex
			}
			chapter.ImageURL = artworkURL(serverID, itemID, fmt.Sprintf("chapter-%d", index), ch.ImageTag, 320)
		}
		if chapter.Name == "" && ch.MarkerType != "" {
			chapter.Name = ch.MarkerType
		}
		chapters = append(chapters, chapter)
	}
	return chapters
}

func mapMediaStreams(raw []rawStreamDTO) []MediaStream {
	streams := make([]MediaStream, 0, len(raw))
	for _, st := range raw {
		fps := st.RealFrameRate
		if fps <= 0 {
			fps = st.AvgFrameRate
		}
		streams = append(streams, MediaStream{
			Index: st.Index, Type: st.Type, Codec: st.Codec, Language: st.Language, Title: st.Title,
			DisplayTitle: streamTitle(st), IsDefault: st.IsDefault, IsForced: st.IsForced,
			IsExternal: st.IsExternal, Channels: st.Channels, ChannelLayout: st.ChannelLayout,
			Width: st.Width, Height: st.Height, VideoRange: st.VideoRange, FPS: fps,
			Profile: st.Profile, BitDepth: st.BitDepth, Bitrate: st.BitRate,
			VideoRangeType: streamRangeType(st), ColorTransfer: st.ColorTransfer,
			ColorPrimaries: st.ColorPrimaries, ColorSpace: st.ColorSpace, SampleRate: st.SampleRate,
			DeliveryURL: publicDeliveryURL(st.DeliveryURL), IsHearingImpaired: st.IsHearingImpaired,
		})
	}
	return streams
}

func streamRangeType(st rawStreamDTO) string {
	for _, value := range []string{st.ExtendedVideoType, st.ExtendedVideoSubType, st.VideoRangeType} {
		if value != "" && !strings.EqualFold(value, "None") {
			return value
		}
	}
	return ""
}

func publicDeliveryURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "" && u.Scheme != "http" && u.Scheme != "https") {
		return ""
	}
	u.User = nil
	q := u.Query()
	for key := range q {
		switch strings.ToLower(key) {
		case "api_key", "apikey", "access_token", "token", "x-emby-token", "x-mediabrowser-token":
			q.Del(key)
		}
	}
	u.RawQuery = q.Encode()
	u.Fragment = ""
	return u.String()
}

func streamTitle(st rawStreamDTO) string {
	for _, value := range []string{st.DisplayTitle, st.Title, strings.ToUpper(st.Language), strings.ToUpper(st.Codec)} {
		if value != "" {
			return value
		}
	}
	return fmt.Sprintf("%s %d", st.Type, st.Index)
}

func mapAudioTracks(streams []rawStreamDTO) []PlaybackAudioTrack {
	audio := make([]PlaybackAudioTrack, 0)
	for _, st := range streams {
		if !strings.EqualFold(st.Type, "Audio") {
			continue
		}
		audio = append(audio, PlaybackAudioTrack{Index: st.Index, Title: streamTitle(st), Language: st.Language,
			Codec: st.Codec, Channels: st.Channels, Default: st.IsDefault})
	}
	return audio
}

// SelectDualSubtitles returns server stream indices, using -1 for an unselected slot.
// The default language pair is Simplified Chinese and English.
func SelectDualSubtitles(tracks []MediaStream, primaryLang, secondaryLang string) (primary, secondary int) {
	if primaryLang == "" {
		primaryLang = "zh-Hans"
	}
	if secondaryLang == "" {
		secondaryLang = "en"
	}
	primary, secondary = -1, -1
	best := -10_000
	for _, st := range tracks {
		if !strings.EqualFold(st.Type, "Subtitle") || st.Index < 0 {
			continue
		}
		score := subtitleLanguageScore(st, primaryLang) + subtitleQualityScore(st)
		if score > best {
			best, primary = score, st.Index
		}
	}
	return primary, selectSecondarySubtitle(tracks, primary, secondaryLang)
}

func selectSecondarySubtitle(tracks []MediaStream, primary int, language string) int {
	if language == "" {
		language = "en"
	}
	if primary < 0 {
		return -1
	}
	var primaryTrack MediaStream
	for _, st := range tracks {
		if st.Index == primary && strings.EqualFold(st.Type, "Subtitle") {
			primaryTrack = st
			break
		}
	}
	if subtitleLanguageScore(primaryTrack, language) > 0 || bilingual(primaryTrack) {
		return -1
	}
	best, secondary := -10_000, -1
	for _, st := range tracks {
		if st.Index == primary || !strings.EqualFold(st.Type, "Subtitle") || bilingual(st) {
			continue
		}
		lang := subtitleLanguageScore(st, language)
		if lang == 0 {
			continue
		}
		score := lang + subtitleQualityScore(st)
		if score > best {
			best, secondary = score, st.Index
		}
	}
	return secondary
}

func subtitleQualityScore(track MediaStream) int {
	title := subtitleLabel(track)
	score := 0
	if track.IsDefault {
		score += 4
	}
	switch mapTextSubtitleFormat(track.Codec) {
	case "ass", "ssa":
		score += 6
	case "srt", "vtt":
		score += 5
	}
	if track.IsForced || containsAny(title, "forced", "强制", "強制") {
		score -= 140
	}
	if track.IsHearingImpaired || containsAny(title, "hearing impaired", "听障", "聽障") ||
		slices.Contains(labelTokens(title), "sdh") || slices.Contains(labelTokens(title), "cc") ||
		slices.Contains(labelTokens(title), "hi") {
		score -= 32
	}
	if containsAny(title, "commentary", "评论", "評論", "评述", "評述", "signs & songs", "signs/songs", "signs and songs", "lyrics") {
		score -= 160
	}
	return score
}

func subtitleLanguageScore(track MediaStream, preferred string) int {
	want := languageBucket(preferred, "")
	have := languageBucket(track.Language, subtitleLabel(track))
	if want == "" || have == "" {
		return 0
	}
	if strings.HasPrefix(want, "zh") && strings.HasPrefix(have, "zh") {
		switch {
		case want == have && want != "zh":
			return 100
		case want == "zh" && have == "zh-hans":
			return 100
		case have == "zh":
			return 87
		default:
			return 76
		}
	}
	if want == have {
		return 100
	}
	return 0
}

func subtitleLabel(st MediaStream) string { return strings.ToLower(st.Title + " " + st.DisplayTitle) }

func languageBucket(lang, title string) string {
	lang = strings.ReplaceAll(strings.ToLower(strings.TrimSpace(lang)), "_", "-")
	switch {
	case containsAny(lang, "hans", "-cn", "-sg", "chs") || containsAny(title, "简体", "簡體", "简中", "簡中", "simplified") ||
		slices.Contains(labelTokens(title), "chs"):
		return "zh-hans"
	case containsAny(lang, "hant", "-tw", "-hk", "cht") || containsAny(title, "繁體", "繁体", "繁中", "traditional") ||
		slices.Contains(labelTokens(title), "cht"):
		return "zh-hant"
	case lang == "chi" || lang == "zho" || lang == "cmn" || lang == "zh" || containsAny(title, "中文", "chinese", "中英"):
		return "zh"
	case lang == "en" || lang == "eng" || strings.HasPrefix(lang, "en-") || containsAny(title, "english", "英语", "英語") ||
		slices.Contains(labelTokens(title), "eng"):
		return "en"
	case lang == "fra" || lang == "fre":
		return "fr"
	case lang == "jpn":
		return "ja"
	case lang == "deu" || lang == "ger":
		return "de"
	case lang == "spa":
		return "es"
	case lang == "kor":
		return "ko"
	case lang == "und":
		return ""
	default:
		return lang
	}
}

func bilingual(st MediaStream) bool {
	title := subtitleLabel(st)
	if containsAny(title, "bilingual", "双语", "雙語", "中英", "英中") {
		return true
	}
	return strings.HasPrefix(languageBucket(st.Language, title), "zh") &&
		(containsAny(title, "english", "英语", "英語") || slices.Contains(labelTokens(title), "eng"))
}

func labelTokens(title string) []string {
	return strings.FieldsFunc(title, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) })
}

func containsAny(s string, values ...string) bool {
	for _, value := range values {
		if strings.Contains(s, value) {
			return true
		}
	}
	return false
}
