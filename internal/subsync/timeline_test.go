package subsync

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"testing"
)

func TestRewriteRetainsASSTagsAndVTTSettings(t *testing.T) {
	head := "\ufeff[Script Info]\r\nTitle: Title\r\n[Events]\r\nFormat: Marked, End, Start, Style, Text\r\n"
	ass := head + `Dialogue: Marked=0, 0:00:03.20, 0:00:02.00,Default,{\fn测试\i1}Test, here\Nmore` + "\r\n"
	want := head + `Dialogue: Marked=0, 0:00:04.70, 0:00:03.50,Default,{\fn测试\i1}Test, here\Nmore` + "\r\n"
	got, err := RewriteTimeline(ass, "ssa", 1.5, 1)
	if err != nil || got != want {
		t.Fatalf("rewrite SSA = %q, %v", got, err)
	}
	vtt := "WEBVTT\r\n\r\nNOTE hello\r\n00:01.000 --> 00:02.000\r\n\r\nid\r\n00:03.100 --> 00:04.100 line:25%\r\n<b>Hello</b>\r\n"
	rewritten, err := RewriteTimeline(vtt, "vtt", -.1, 1)
	if err != nil || !strings.Contains(rewritten, "00:01.000 --> 00:02.000\r\n\r\nid\r\n00:03.000 --> 00:04.000 line:25%\r\n<b>Hello</b>") {
		t.Fatalf("unexpected WebVTT: %q, %v", rewritten, err)
	}
	srt := "1\n00:01:00,000 --> 00:01:04,000\nHello\n"
	rebased, err := RewriteTimeline(srt, "srt", 0, CinemaFPSScale(25, 24))
	if err != nil || !strings.Contains(rebased, "00:01:02,500 --> 00:01:06,667") {
		t.Fatalf("unexpected SRT: %q, %v", rebased, err)
	}
}

func TestDualCorrelationRecoversShiftAndCinemaDrift(t *testing.T) {
	primary := sampleVTT([]float64{2, 4.15, 8.3, 11.4, 15.9, 20.65, 24.85, 32.3, 38.55, 45.1, 50.9, 53.7})
	run := func(t *testing.T, reference string, offset, scale float64) {
		t.Helper()
		secondary, err := RewriteTimeline(reference, "vtt", -offset/scale, 1/scale)
		if err != nil {
			t.Fatal(err)
		}
		got, err := AlignDual(context.Background(), reference, "vtt", secondary, "vtt")
		if err != nil || got.Confidence < .75 || math.Abs(got.SecondaryOffsetSeconds-offset) > .08 || math.Abs(got.SecondaryTimeScale-scale) > 1e-6 {
			t.Fatalf("alignment %+v, %v, want offset %.2f scale %.6f", got, err, offset, scale)
		}
	}
	t.Run("constant", func(t *testing.T) { run(t, primary, -1.65, 1) })
	t.Run("25 to 23.976", func(t *testing.T) { run(t, primary, -.7, CinemaFPSScale(25, 23.976)) })
	long := sampleVTT([]float64{3, 6.9, 10.3, 14.9, 19.8, 26.15, 2900.1, 2906.8, 2914.3, 2916.7, 2924.55, 2931.8})
	t.Run("24 to 23.976", func(t *testing.T) { run(t, long, 1.1, CinemaFPSScale(24, 23.976)) })
}

func TestDualCorrelationRejectsAmbiguousOrInconsistentCues(t *testing.T) {
	primary := sampleVTT([]float64{2, 4, 6, 8, 10, 12, 14, 16, 18, 20, 22, 24, 26, 28})
	secondary := sampleVTT([]float64{2, 2.9, 4.1, 8.1, 9.3, 11, 11.6, 15.7, 23.5, 27.3})
	got, err := AlignDual(context.Background(), primary, "vtt", secondary, "vtt")
	if err != nil || got.Confidence >= minConfidence || got.SecondaryOffsetSeconds != 0 || got.SecondaryTimeScale != 1 {
		t.Fatalf("unrelated tracks were aligned: %+v %v", got, err)
	}
	sparse := "WEBVTT\n\n00:01.000 --> 00:02.000\n[Music]\n"
	got, err = AlignDual(context.Background(), sparse, "vtt", sparse, "vtt")
	if err != nil || got.Confidence >= minConfidence {
		t.Fatalf("non-speech confidence: %+v %v", got, err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := AlignDual(ctx, primary, "vtt", secondary, "vtt"); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation = %v", err)
	}
}

type testSampler struct {
	pcm   []float32
	err   error
	index int
}

func (s *testSampler) SamplePCM(_ context.Context, _ string, index int, _, _ float64) ([]float32, error) {
	s.index = index
	return s.pcm, s.err
}

func TestAudioEnergyAlignmentAndMissingToolFallback(t *testing.T) {
	reference := sampleVTT([]float64{2, 5.15, 7.75, 10.4, 15.8, 22.2, 24.9, 29.85, 35, 37.2})
	cues, err := Parse(reference, "vtt")
	if err != nil {
		t.Fatal(err)
	}
	pcm := make([]float32, 40*PCMSampleRate)
	for _, cue := range cues {
		for i := int(cue.StartSeconds * PCMSampleRate); i < int(cue.EndSeconds*PCMSampleRate); i++ {
			pcm[i] = float32(math.Sin(float64(i)*.13) * .2)
		}
	}
	delayed, err := RewriteTimeline(reference, "vtt", 1.3, 1)
	if err != nil {
		t.Fatal(err)
	}
	sampler := &testSampler{pcm: pcm}
	got, err := AlignPlayback(context.Background(), AlignmentRequest{
		PrimaryText: delayed, PrimaryFormat: "vtt", EnableAudio: true, MediaSource: "test", AudioIndex: 3, Sampler: sampler,
	})
	if err != nil || got.Method != "audio-energy" || math.Abs(got.PrimaryOffsetSeconds+1.3) > .1 || got.Confidence < .8 || sampler.index != 3 {
		t.Fatalf("audio alignment: %+v, %v, stream %d", got, err, sampler.index)
	}

	sampler.err = errors.New("ffmpeg not installed")
	got, err = AlignPlayback(context.Background(), AlignmentRequest{
		PrimaryText: reference, PrimaryFormat: "vtt", SecondaryText: delayed, SecondaryFormat: "vtt",
		EnableAudio: true, MediaSource: "test", Sampler: sampler,
	})
	if err != nil || got.Method != "subtitle-envelope" || math.Abs(got.SecondaryOffsetSeconds+1.3) > .08 {
		t.Fatalf("subtitle fallback: %+v, %v", got, err)
	}
	got, err = AlignPlayback(context.Background(), AlignmentRequest{
		PrimaryText: delayed, PrimaryFormat: "vtt", IntroEndSeconds: 6, EnableAudio: true, MediaSource: "test", Sampler: sampler,
	})
	if err != nil || got.Method != "chapter-onset" || got.Confidence >= minConfidence {
		t.Fatalf("chapter fallback: %+v, %v", got, err)
	}
}

func sampleVTT(times []float64) string {
	var out strings.Builder
	out.WriteString("WEBVTT\n\n")
	durations := []float64{.9, 1.45, .55, 1.2, .75, 1.1, .65, 1.5}
	for i, at := range times {
		start := replaceTimestamp("00:00:00.000", int64(math.Round(at*1000)), 1000, ".", false)
		end := replaceTimestamp("00:00:00.000", int64(math.Round((at+durations[i%len(durations)])*1000)), 1000, ".", false)
		fmt.Fprintf(&out, "%s --> %s\nDialogue %d\n\n", start, end, i)
	}
	return out.String()
}
