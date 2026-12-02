// Package subsync parses subtitle timelines and aligns dialogue with subtitles or audio.
package subsync

import (
	"context"
	"math"
	"os/exec"
)

// Result matches frontend SubtitleSyncResult JSON contract.
type Result struct {
	OffsetSeconds float64 `json:"offsetSeconds"`
	Confidence    float64 `json:"confidence"`
	Method        string  `json:"method"`
}

// DetectExternalTool returns the FFmpeg executable used for audio alignment.
func DetectExternalTool() string {
	path, _ := exec.LookPath("ffmpeg")
	return path
}

// Align estimates an offset from the first spoken cue and the end of the intro.
func Align(ctx context.Context, text string, introEndSeconds float64) Result {
	cues, _ := Parse(text, "")
	return alignOnset(ctx, cues, introEndSeconds)
}

func alignOnset(ctx context.Context, cues []Cue, introEndSeconds float64) Result {
	if ctx.Err() != nil {
		return Result{Method: "cancelled"}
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
			return Result{Confidence: .92, Method: "chapter-onset"}
		}
		delta = math.Round(max(-15, min(15, delta))*10) / 10
		confidence := .78
		if math.Abs(delta) <= 4 {
			confidence = .88
		}
		return Result{OffsetSeconds: delta, Confidence: confidence, Method: "chapter-onset"}
	}
	return Result{Confidence: .35, Method: "none"}
}
