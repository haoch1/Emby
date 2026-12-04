package subsync

import (
	"context"
	"math"
	"testing"
)

func TestAlignEstimatesBoundedOffset(t *testing.T) {
	vtt := "WEBVTT\n\n00:00:05.500 --> 00:00:08.000\nFirst dialogue line\n"
	cues, err := Parse(vtt, "vtt")
	if err != nil {
		t.Fatal(err)
	}
	offset, conf, ok := alignOnset(context.Background(), cues, 0)
	if !ok || offset >= 0 || math.Abs(offset-(-3.5)) > 0.01 {
		t.Fatalf("expected offset ~ -3.5s, got offset=%v conf=%v ok=%v", offset, conf, ok)
	}
	if conf <= 0.5 {
		t.Fatalf("unexpected low confidence: %v", conf)
	}

	// Test clamp inside [-15, 15].
	lateVTT := "WEBVTT\n\n00:01:40.000 --> 00:01:43.000\nLate line\n"
	lateCues, err := Parse(lateVTT, "vtt")
	if err != nil {
		t.Fatal(err)
	}
	clampedOffset, _, ok := alignOnset(context.Background(), lateCues, 0)
	if !ok || clampedOffset != -15 {
		t.Fatalf("expected clamped -15s, got offset=%v ok=%v", clampedOffset, ok)
	}
}
