package subsync

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"os/exec"
	"slices"
	"strconv"
	"time"
)

const (
	PCMSampleRate         = 16000
	pcmFrame              = 512
	pcmContext            = 64
	maxAudioSampleSeconds = 120
)

type PCMSampler interface {
	SamplePCM(ctx context.Context, source string, audioIndex int, startSeconds, durationSeconds float64) ([]float32, error)
}

type FFmpegSampler struct{ Executable string }

// SamplePCM extracts a bounded 16 kHz mono float PCM window for the selected audio stream.
func (s FFmpegSampler) SamplePCM(ctx context.Context, source string, audioIndex int, startSeconds, durationSeconds float64) ([]float32, error) {
	if source == "" || startSeconds < 0 || durationSeconds <= 0 || math.IsNaN(startSeconds) ||
		math.IsNaN(durationSeconds) || math.IsInf(startSeconds, 0) || math.IsInf(durationSeconds, 0) {
		return nil, errors.New("invalid audio sampling window")
	}
	path := s.Executable
	if path == "" {
		var err error
		path, err = exec.LookPath("ffmpeg")
		if err != nil {
			return nil, errors.New("ffmpeg is unavailable")
		}
	}
	ctx, cancel := context.WithTimeout(ctx, 35*time.Second)
	defer cancel()
	track := "0:a:0"
	if audioIndex >= 0 {
		track = "0:" + strconv.Itoa(audioIndex)
	}
	durationSeconds = min(durationSeconds, maxAudioSampleSeconds)
	cmd := exec.CommandContext(ctx, path, "-hide_banner", "-loglevel", "error", "-nostdin",
		"-ss", secondsArg(startSeconds), "-i", source, "-map", track, "-t", secondsArg(durationSeconds),
		"-ac", "1", "-ar", strconv.Itoa(PCMSampleRate), "-f", "f32le", "pipe:1")
	cmd.WaitDelay = time.Second
	limit := int(math.Ceil(durationSeconds*PCMSampleRate))*4 + pcmFrame*4
	buffer := cappedPCM{remaining: limit}
	cmd.Stdout = &buffer
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, errors.New("ffmpeg could not sample the selected audio stream")
	}
	raw := buffer.Bytes()
	pcm := make([]float32, len(raw)/4)
	for i := range pcm {
		pcm[i] = math.Float32frombits(binary.LittleEndian.Uint32(raw[4*i:]))
	}
	if len(pcm) < pcmFrame {
		return nil, errors.New("audio sample is too short")
	}
	return pcm, nil
}

type cappedPCM struct {
	bytes.Buffer
	remaining int
}

func (b *cappedPCM) Write(p []byte) (int, error) {
	if len(p) > b.remaining {
		return 0, errors.New("audio sample exceeded its limit")
	}
	n, err := b.Buffer.Write(p)
	b.remaining -= n
	return n, err
}

func secondsArg(value float64) string { return strconv.FormatFloat(value, 'f', 3, 64) }

type AlignmentRequest struct {
	PrimaryText           string
	PrimaryFormat         string
	SecondaryText         string
	SecondaryFormat       string
	MediaSource           string
	AudioIndex            int // -1 selects the first audio stream.
	SampleStartSeconds    float64
	SampleDurationSeconds float64
	IntroEndSeconds       float64
	EnableAudio           bool
	Sampler               PCMSampler // Defaults to FFmpegSampler when audio alignment is enabled.
}

// AlignPlayback anchors the primary track to audio when possible and verifies the
// secondary track against the primary. Missing audio falls back to subtitle and chapter cues.
func AlignPlayback(ctx context.Context, req AlignmentRequest) (DualSubtitleSyncResult, error) {
	primary, err := Parse(req.PrimaryText, req.PrimaryFormat)
	if err != nil {
		return DualSubtitleSyncResult{}, err
	}
	result := DualSubtitleSyncResult{SecondaryTimeScale: 1, Method: "none", Summary: "No reliable alignment found"}
	if req.SecondaryText != "" {
		secondary, err := Parse(req.SecondaryText, req.SecondaryFormat)
		if err != nil {
			return DualSubtitleSyncResult{}, err
		}
		result, err = alignDualCues(ctx, primary, secondary)
		if err != nil {
			return DualSubtitleSyncResult{}, err
		}
	}
	primaryFit := fit{scale: 1}
	primaryMethod := ""
	if req.EnableAudio && req.MediaSource != "" {
		sampler := req.Sampler
		if sampler == nil {
			sampler = FFmpegSampler{}
		}
		duration := req.SampleDurationSeconds
		if duration <= 0 {
			duration = maxAudioSampleSeconds
		}
		duration = min(duration, maxAudioSampleSeconds)
		pcm, sampleErr := sampler.SamplePCM(ctx, req.MediaSource, req.AudioIndex, req.SampleStartSeconds, duration)
		if ctx.Err() != nil {
			return DualSubtitleSyncResult{}, ctx.Err()
		}
		if sampleErr == nil {
			shifted := make([]Cue, 0, len(primary))
			for _, cue := range primary {
				cue.StartSeconds -= req.SampleStartSeconds
				cue.EndSeconds -= req.SampleStartSeconds
				if cue.EndSeconds >= -maxOffsetSeconds && cue.StartSeconds < duration+maxOffsetSeconds {
					shifted = append(shifted, cue)
				}
			}
			primaryFit, err = estimate(ctx, energyEnvelope(pcm), shifted, []float64{1})
			if err != nil {
				return DualSubtitleSyncResult{}, err
			}
			if primaryFit.confidence >= minConfidence {
				primaryMethod = "audio-energy"
			}
		}
	}
	if primaryMethod == "" && (req.IntroEndSeconds > 0 || req.SecondaryText == "") {
		onset := alignOnset(ctx, primary, req.IntroEndSeconds)
		if onset.Method == "chapter-onset" {
			primaryFit.offset, primaryFit.confidence, primaryMethod = onset.OffsetSeconds, min(.50, onset.Confidence), onset.Method
		}
	}
	if err := ctx.Err(); err != nil {
		return DualSubtitleSyncResult{}, err
	}
	if primaryMethod == "" {
		return result, nil
	}
	result.PrimaryOffsetSeconds = primaryFit.offset
	if req.SecondaryText == "" {
		result.Method, result.Confidence = primaryMethod, primaryFit.confidence
		result.Summary = fmt.Sprintf("Primary offset %+.2f s", primaryFit.offset)
		return result, nil
	}
	result.Method = primaryMethod + "+" + result.Method
	result.Summary = fmt.Sprintf("Primary offset %+.2f s. %s", primaryFit.offset, result.Summary)
	if result.Confidence >= minConfidence {
		result.SecondaryOffsetSeconds += primaryFit.offset
	}
	return result, nil
}

func energyEnvelope(pcm []float32) []float64 {
	pcm = pcm[:min(len(pcm), maxAudioSampleSeconds*PCMSampleRate)]
	frames := len(pcm) / pcmFrame
	if frames == 0 {
		return nil
	}
	energy := make([]float64, frames)
	for i := range energy {
		start, end := max(0, i*pcmFrame-pcmContext), min(len(pcm), (i+1)*pcmFrame+pcmContext)
		var squares float64
		for _, sample := range pcm[start:end] {
			value := float64(sample)
			if !math.IsNaN(value) && !math.IsInf(value, 0) {
				squares += value * value
			}
		}
		energy[i] = math.Sqrt(squares / float64(end-start))
	}
	quantiles := slices.Clone(energy)
	slices.Sort(quantiles)
	floor, high := quantiles[len(quantiles)/5], quantiles[9*len(quantiles)/10]
	if high <= floor*1.15 || high < .0001 {
		return nil
	}
	threshold := max(.0005, floor*2.5, floor+(high-floor)*.16)

	active := make([]float64, frames)
	for i := 0; i < frames; {
		if energy[i] < threshold {
			i++
			continue
		}
		end := i + 1
		for end < frames && energy[end] >= threshold {
			end++
		}
		if end-i >= 3 {
			for frame := i; frame < end; frame++ {
				active[frame] = 1
			}
		}
		i = end
	}
	envelope := make([]float64, len(pcm)*frameRate/PCMSampleRate)
	for i := range envelope {
		source := min(frames-1, (i*PCMSampleRate+PCMSampleRate/2)/(frameRate*pcmFrame))
		envelope[i] = active[source]
	}
	return envelope
}
