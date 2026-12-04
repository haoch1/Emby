// Package subsync parses subtitle timelines and aligns dialogue with subtitles or audio.
package subsync

import (
	"context"
	"math"
	"os/exec"
)

// DetectExternalTool returns the FFmpeg executable used for audio alignment.
func DetectExternalTool() string {
	path, _ := exec.LookPath("ffmpeg")
	return path
}

func alignOnset(ctx context.Context, cues []Cue, introEndSeconds float64) (offset, confidence float64, ok bool) {
	if ctx.Err() != nil {
		return 0, 0, false
	}
	target := 2.0
	if introEndSeconds > 5 && introEndSeconds < 240 {
		target = introEndSeconds + 1.5
	}
	for _, cue := range cues {
		if cue.StartSeconds < .2 || !isSpeech(cue) {
			continue
		}
		delta := target - cue.StartSeconds
		if math.Abs(delta) < .35 {
			return 0, .92, true
		}
		delta = math.Round(max(-15, min(15, delta))*10) / 10
		confidence = .78
		if math.Abs(delta) <= 4 {
			confidence = .88
		}
		return delta, confidence, true
	}
	return 0, .35, false
}
