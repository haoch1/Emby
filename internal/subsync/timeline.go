package subsync

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"emby/internal/textconv"
)

type Cue struct {
	StartSeconds float64
	EndSeconds   float64
	Text         string
}

var (
	arrowTiming      = regexp.MustCompile(`^[ \t]*((?:\d+:)?\d{2}:\d{2}[.,]\d{3})[ \t]+-->[ \t]+((?:\d+:)?\d{2}:\d{2}[.,]\d{3})(?:[ \t]|$)`)
	assOverride      = regexp.MustCompile(`\{[^}]*\}`)
	markupTag        = regexp.MustCompile(`<[^>]*>`)
	bracketedCue     = regexp.MustCompile(`^\s*(?:(?:\[[^\]]*\]|\([^)]*\)|【[^】]*】)[\s♪♫]*)+$`)
	assBreakReplacer = strings.NewReplacer(`\N`, " ", `\n`, " ", `\h`, " ")
)

func Parse(text, format string) ([]Cue, error) {
	cues, _ := editTimeline(text, format, 0, 1, false)
	if len(cues) == 0 {
		return nil, errors.New("subtitle contains no valid cues")
	}
	return cues, nil
}

// RewriteTimeline applies t' = t*scale + offset and preserves format-specific
// metadata, dialogue, cue settings, line endings and ASS formatting.
func RewriteTimeline(text, format string, offset, scale float64) (string, error) {
	if math.IsNaN(offset) || math.IsInf(offset, 0) || math.Abs(offset) > 1e9 ||
		math.IsNaN(scale) || math.IsInf(scale, 0) || scale <= 0 || scale > 100 {
		return "", errors.New("invalid subtitle timeline transform")
	}
	cues, rewritten := editTimeline(text, format, offset, scale, offset != 0 || scale != 1)
	if len(cues) == 0 {
		return "", errors.New("subtitle contains no valid cues")
	}
	return rewritten, nil
}

// CinemaFPSScale returns the timestamp multiplier for conforming one frame rate to another.
func CinemaFPSScale(sourceFPS, targetFPS float64) float64 {
	if sourceFPS <= 0 || targetFPS <= 0 || math.IsNaN(sourceFPS) || math.IsNaN(targetFPS) ||
		math.IsInf(sourceFPS, 0) || math.IsInf(targetFPS, 0) {
		return 1
	}
	if math.Abs(sourceFPS-23.976) < .0001 {
		sourceFPS = 24000.0 / 1001
	}
	if math.Abs(targetFPS-23.976) < .0001 {
		targetFPS = 24000.0 / 1001
	}
	return sourceFPS / targetFPS
}

func editTimeline(text, format string, offset, scale float64, rewrite bool) ([]Cue, string) {
	format = strings.ToLower(strings.TrimSpace(strings.TrimPrefix(format, ".")))
	if format == "ass" || format == "ssa" || (format == "" && strings.Contains(text, "[Events]") && strings.Contains(text, "Dialogue:")) {
		cues := []Cue{}
		visit := func(fields []string, columns textconv.ASSColumns) {
			if columns.Start < 0 || columns.End < 0 {
				return
			}
			start, end, ok := readInterval(fields[columns.Start], fields[columns.End])
			if !ok {
				return
			}
			cues = append(cues, Cue{StartSeconds: start, EndSeconds: end, Text: fields[columns.Text]})
			if rewrite {
				from, to := mappedTicks(start, end, offset, scale, 100)
				fields[columns.Start] = replaceTimestamp(fields[columns.Start], from, 100, ".", false)
				fields[columns.End] = replaceTimestamp(fields[columns.End], to, 100, ".", false)
			}
		}
		if !rewrite {
			textconv.WalkASSDialogue(text, visit)
			return cues, text
		}
		return cues, textconv.EditASSDialogue(text, visit)
	}

	var cues []Cue
	var result strings.Builder
	if rewrite {
		result.Grow(len(text))
	}
	var cue *Cue
	var cueText strings.Builder
	isVTT := format == "vtt" || format == "webvtt" || strings.HasPrefix(strings.TrimSpace(strings.TrimPrefix(text, "\ufeff")), "WEBVTT")
	skipBlock := false
	for rawLine := range strings.SplitAfterSeq(text, "\n") {
		line := strings.TrimRight(rawLine, "\r\n")
		ending := rawLine[len(line):]
		trimmed := strings.TrimSpace(strings.TrimPrefix(line, "\ufeff"))
		if trimmed == "" {
			if cue != nil {
				cue.Text = cueText.String()
				cueText.Reset()
			}
			cue = nil
			skipBlock = false
		}
		if isVTT && cue == nil && (trimmed == "NOTE" || strings.HasPrefix(trimmed, "NOTE ") ||
			strings.HasPrefix(trimmed, "NOTE\t") || trimmed == "STYLE" || trimmed == "REGION") {
			skipBlock = true
		}
		var match []int
		if !skipBlock && cue == nil && strings.Contains(line, "-->") {
			match = arrowTiming.FindStringSubmatchIndex(line)
		}
		if match != nil {
			startRaw, endRaw := line[match[2]:match[3]], line[match[4]:match[5]]
			start, end, ok := readInterval(startRaw, endRaw)
			if ok {
				cues = append(cues, Cue{StartSeconds: start, EndSeconds: end})
				cue = &cues[len(cues)-1]
				if rewrite {
					from, to := mappedTicks(start, end, offset, scale, 1000)
					line = line[:match[2]] + replaceTimestamp(startRaw, from, 1000, decimalMark(startRaw), isVTT) +
						line[match[3]:match[4]] + replaceTimestamp(endRaw, to, 1000, decimalMark(endRaw), isVTT) + line[match[5]:]
				}
			}
		} else if cue != nil && trimmed != "" {
			if cueText.Len() != 0 {
				cueText.WriteByte('\n')
			}
			cueText.WriteString(line)
		}
		if rewrite {
			result.WriteString(line)
			result.WriteString(ending)
		}
	}
	if cue != nil {
		cue.Text = cueText.String()
	}
	if !rewrite {
		return cues, text
	}
	return cues, result.String()
}

func readInterval(startRaw, endRaw string) (start, end float64, ok bool) {
	start, first := parseTimestamp(strings.TrimSpace(startRaw))
	end, last := parseTimestamp(strings.TrimSpace(endRaw))
	return start, end, first && last && end > start
}

func parseTimestamp(raw string) (float64, bool) {
	parts := strings.Split(strings.ReplaceAll(raw, ",", "."), ":")
	if len(parts) != 2 && len(parts) != 3 {
		return 0, false
	}
	seconds, err := strconv.ParseFloat(parts[len(parts)-1], 64)
	if err != nil || math.IsNaN(seconds) || seconds < 0 || seconds >= 60 {
		return 0, false
	}
	minutes, err := strconv.ParseInt(parts[len(parts)-2], 10, 32)
	if err != nil || minutes < 0 || (len(parts) == 3 && minutes >= 60) {
		return 0, false
	}
	hours := int64(0)
	if len(parts) == 3 {
		hours, err = strconv.ParseInt(parts[0], 10, 32)
		if err != nil || hours < 0 {
			return 0, false
		}
	}
	total := float64(hours*3600+minutes*60) + seconds
	return total, total < 1e9
}

func mappedTicks(start, end, offset, scale float64, rate int64) (int64, int64) {
	from := int64(math.Round(max(0, start*scale+offset) * float64(rate)))
	to := int64(math.Round(max(0, end*scale+offset) * float64(rate)))
	return from, max(from+1, to)
}

func decimalMark(raw string) string {
	if strings.Contains(raw, ",") {
		return ","
	}
	return "."
}

func replaceTimestamp(original string, ticks, rate int64, decimal string, shortAllowed bool) string {
	left := strings.TrimLeft(original, " \t")
	trimmed := strings.TrimRight(left, " \t")
	prefix, suffix := original[:len(original)-len(left)], left[len(trimmed):]
	hours := ticks / (rate * 3600)
	minutes := ticks / (rate * 60) % 60
	seconds := ticks / rate % 60
	fraction := ticks % rate
	var timestamp string
	switch {
	case rate == 100:
		width := strings.IndexByte(trimmed, ':')
		timestamp = fmt.Sprintf("%0*d:%02d:%02d.%02d", width, hours, minutes, seconds, fraction)
	case shortAllowed && strings.Count(trimmed, ":") == 1 && hours == 0:
		timestamp = fmt.Sprintf("%02d:%02d%s%03d", minutes, seconds, decimal, fraction)
	default:
		timestamp = fmt.Sprintf("%02d:%02d:%02d%s%03d", hours, minutes, seconds, decimal, fraction)
	}
	return prefix + timestamp + suffix
}

func isSpeech(cue Cue) bool {
	if strings.Contains(cue.Text, `{\p1`) || strings.Contains(cue.Text, `{\p2`) {
		return false
	}
	text := cue.Text
	if strings.IndexByte(text, '{') >= 0 {
		text = assOverride.ReplaceAllString(text, "")
	}
	if strings.IndexByte(text, '<') >= 0 {
		text = markupTag.ReplaceAllString(text, "")
	}
	if strings.IndexByte(text, '\\') >= 0 {
		text = assBreakReplacer.Replace(text)
	}
	text = strings.TrimSpace(text)
	if text == "" || strings.HasPrefix(text, "♪") || strings.HasPrefix(text, "♫") ||
		bracketedCue.MatchString(text) {
		return false
	}
	return strings.ContainsFunc(text, unicode.IsLetter)
}
