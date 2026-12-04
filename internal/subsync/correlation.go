package subsync

import (
	"context"
	"fmt"
	"math"
	"slices"
)

const (
	frameRate          = 20
	maxOffsetSeconds   = 15
	maxTimelineSeconds = 8 * 60 * 60
	minConfidence      = .60
)

type DualSubtitleSyncResult struct {
	PrimaryOffsetSeconds   float64 `json:"primaryOffsetSeconds"`
	SecondaryOffsetSeconds float64 `json:"secondaryOffsetSeconds"`
	SecondaryTimeScale     float64 `json:"secondaryTimeScale"`
	Confidence             float64 `json:"confidence"`
	Method                 string  `json:"method"`
	Summary                string  `json:"summary"`
}

type fit struct {
	offset, scale, confidence float64
}

// AlignDual anchors a secondary subtitle to the primary track and detects cinema FPS drift.
func AlignDual(ctx context.Context, primaryText, primaryFormat, secondaryText, secondaryFormat string) (DualSubtitleSyncResult, error) {
	primary, err := Parse(primaryText, primaryFormat)
	if err != nil {
		return DualSubtitleSyncResult{}, err
	}
	secondary, err := Parse(secondaryText, secondaryFormat)
	if err != nil {
		return DualSubtitleSyncResult{}, err
	}
	return alignDualCues(ctx, primary, secondary)
}

func alignDualCues(ctx context.Context, primary, secondary []Cue) (DualSubtitleSyncResult, error) {
	primarySpeech := filterSpeech(primary)
	frames := subtitleFrames(primarySpeech)
	reference := make([]float64, frames)
	fillCueEnvelope(reference, primarySpeech, 1, 0)
	fit, err := estimate(ctx, reference, secondary, cinemaScalesList)
	if err != nil {
		return DualSubtitleSyncResult{}, err
	}
	result := DualSubtitleSyncResult{
		SecondaryTimeScale: 1, Confidence: fit.confidence, Method: "subtitle-envelope",
		Summary: "Insufficient agreement between subtitle tracks",
	}
	if fit.confidence >= minConfidence {
		result.SecondaryOffsetSeconds, result.SecondaryTimeScale = fit.offset, fit.scale
		result.Summary = fmt.Sprintf("Secondary offset %+.2f s", fit.offset)
		if fit.scale != 1 {
			result.Summary += fmt.Sprintf(", timeline ×%.6f", fit.scale)
		}
	}
	return result, nil
}

var cinemaScalesList = buildCinemaScales()

func buildCinemaScales() []float64 {
	scales := []float64{1}
	fps := []float64{24000.0 / 1001, 24, 25}
	for _, from := range fps {
		for _, to := range fps {
			if from != to {
				scales = append(scales, CinemaFPSScale(from, to))
			}
		}
	}
	return scales
}

func filterSpeech(cues []Cue) []Cue {
	speech := make([]Cue, 0, len(cues))
	for _, cue := range cues {
		if isSpeech(cue) {
			speech = append(speech, cue)
		}
	}
	return speech
}

func subtitleFrames(speechCues []Cue) int {
	duration := 0.0
	for _, cue := range speechCues {
		duration = max(duration, cue.EndSeconds)
	}
	return int(math.Ceil(min(maxTimelineSeconds, duration+2) * frameRate))
}

func fillCueEnvelope(envelope []float64, speechCues []Cue, scale float64, padding int) {
	clear(envelope)
	frames := len(envelope)
	for _, cue := range speechCues {
		from := max(0, int(math.Round(cue.StartSeconds*scale*frameRate))+padding)
		to := min(frames, int(math.Round(cue.EndSeconds*scale*frameRate))+padding)
		for i := from; i < to; i++ {
			envelope[i] = 1
		}
	}
}

type analysisWindow struct {
	start, end int
	n, x, varX float64
}

func makeWindow(reference []float64, start, end int) analysisWindow {
	var x, xx float64
	for i := start; i < end; i++ {
		a := reference[i]
		x += a
		xx += a * a
	}
	n := float64(end - start)
	return analysisWindow{start: start, end: end, n: n, x: x, varX: n*xx - x*x}
}

func speechWindows(reference []float64) ([2]analysisWindow, bool) {
	first := slices.IndexFunc(reference, func(v float64) bool { return v > .1 })
	last := len(reference) - 1
	for last >= 0 && reference[last] <= .1 {
		last--
	}
	if first < 0 || last-first < 3*frameRate {
		return [2]analysisWindow{}, false
	}
	start, end := max(0, first-frameRate), min(len(reference), last+1+frameRate)
	mid := (start + end) / 2
	// Compare distant windows so small frame-rate differences have time to accumulate.
	return [2]analysisWindow{
		makeWindow(reference, start, min(mid, start+45*frameRate)),
		makeWindow(reference, max(mid, end-45*frameRate), end),
	}, true
}

type correlation struct {
	shift                int
	first, second, score float64
}

func estimate(ctx context.Context, reference []float64, cues []Cue, scales []float64) (fit, error) {
	if err := ctx.Err(); err != nil {
		return fit{}, err
	}
	windows, ok := speechWindows(reference)
	if !ok || len(cues) == 0 {
		return fit{scale: 1}, nil
	}
	speechCues := filterSpeech(cues)
	if len(speechCues) == 0 {
		return fit{scale: 1}, nil
	}
	const maxShift = maxOffsetSeconds * frameRate
	best := correlation{score: -2}
	bestScale := 1.0
	baseScore := -2.0
	confidence := 0.0

	candidate := make([]float64, len(reference)+2*maxShift)
	prefix := make([]float64, len(candidate)+1)
	const stride = 4
	peaks := make([]correlation, 0, 2*maxShift/stride+1)

	for _, scale := range scales {
		if err := ctx.Err(); err != nil {
			return fit{}, err
		}
		fillCueEnvelope(candidate, speechCues, scale, maxShift)
		var acc float64
		prefix[0] = 0
		for i, v := range candidate {
			acc += v
			prefix[i+1] = acc
		}
		evaluate := func(shift int) correlation {
			first := pearsonBinaryCandidate(reference, candidate, prefix, windows[0], maxShift-shift)
			second := pearsonBinaryCandidate(reference, candidate, prefix, windows[1], maxShift-shift)
			return correlation{shift: shift, first: first, second: second, score: .35*(first+second) + .30*min(first, second)}
		}
		peaks = peaks[:0]
		pick := correlation{score: -2}
		for shift := -maxShift; shift <= maxShift; shift += stride {
			peak := evaluate(shift)
			peaks = append(peaks, peak)
			if betterPeak(peak, pick) {
				pick = peak
			}
		}
		coarseShift := pick.shift
		for shift := max(-maxShift, coarseShift-stride+1); shift <= min(maxShift, coarseShift+stride-1); shift++ {
			if peak := evaluate(shift); betterPeak(peak, pick) {
				pick = peak
			}
		}
		if scale == 1 {
			baseScore = pick.score
		}
		if scale != 1 && (pick.score < baseScore+.045 || min(pick.first, pick.second) < .45) {
			continue
		}
		if !betterPeak(pick, best) {
			continue
		}
		best, bestScale = pick, scale
		confidence = max(0, pick.score)
		for _, other := range peaks {
			if math.Abs(float64(other.shift-pick.shift)) > .65*frameRate && other.score >= pick.score-.035 {
				confidence = min(confidence, .45)
			}
			// A peak supported by only one half is unreliable even if the average is high.
			if math.Abs(float64(other.shift-pick.shift)) > .65*frameRate &&
				(other.first > pick.first+.22 || other.second > pick.second+.22) {
				confidence = min(confidence, .55)
			}
		}
	}
	return fit{offset: float64(best.shift) / frameRate, scale: bestScale, confidence: confidence}, nil
}

func betterPeak(a, b correlation) bool {
	return a.score > b.score+1e-10 || (math.Abs(a.score-b.score) <= 1e-10 && math.Abs(float64(a.shift)) < math.Abs(float64(b.shift)))
}

func pearsonBinaryCandidate(reference, candidate, prefix []float64, window analysisWindow, delta int) float64 {
	if window.varX <= 0 {
		return -1
	}
	y := prefix[window.end+delta] - prefix[window.start+delta]
	// candidate entries are strictly 0 or 1, so sum(y^2) == sum(y).
	variance := window.varX * (window.n*y - y*y)
	if variance <= 1e-9 {
		return -1
	}
	var xy float64
	for i := window.start; i < window.end; i++ {
		xy += reference[i] * candidate[i+delta]
	}
	return max(-1, min(1, (window.n*xy-window.x*y)/math.Sqrt(variance)))
}
