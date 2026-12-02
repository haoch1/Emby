package subsync

import (
	"context"
	"math"
	"testing"
)

func TestAlignEstimatesBoundedOffset(t *testing.T) {
	vtt := "WEBVTT\n\n00:00:05.500 --> 00:00:08.000\nFirst dialogue line\n"
	res := Align(context.Background(), vtt, 0)
	if res.OffsetSeconds >= 0 || math.Abs(res.OffsetSeconds-(-3.5)) > 0.01 {
		t.Fatalf("expected offset ~ -3.5s, got %+v", res)
	}
	if res.Confidence <= 0.5 {
		t.Fatalf("unexpected low confidence: %+v", res)
	}

	// Test clamp inside [-15, 15].
	lateVTT := "WEBVTT\n\n00:01:40.000 --> 00:01:43.000\nLate line\n"
	clamped := Align(context.Background(), lateVTT, 0)
	if clamped.OffsetSeconds != -15 {
		t.Fatalf("expected clamped -15s, got %+v", clamped)
	}
}
