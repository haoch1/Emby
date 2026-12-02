package service

import (
	"testing"

	"emby/internal/store"
)

func TestNativeSubtitleStyleBGOpacity(t *testing.T) {
	for _, tt := range []struct {
		name    string
		opacity float64
	}{
		{name: "transparent", opacity: 0},
		{name: "half_opaque", opacity: 0.5},
		{name: "opaque", opacity: 1.0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			style := store.SubtitleStyleConfig{BGOpacity: tt.opacity}
			if got := nativeSubtitleStyle(style, true).BGOpacity; got != tt.opacity {
				t.Errorf("BGOpacity = %v, want %v", got, tt.opacity)
			}
		})
	}
}

func TestNativeSubtitleStyleScaleAndPosition(t *testing.T) {
	style := store.SubtitleStyleConfig{
		FontSize:        54,
		Scale:           1.5,
		SecondaryScale:  0.5,
		BottomMarginPct: 18,
	}
	got := nativeSubtitleStyle(style, true)
	if got.Scale != 2.25 || got.SecondaryScale != 0.75 {
		t.Errorf("Scale = %v, SecondaryScale = %v, want 2.25 and 0.75", got.Scale, got.SecondaryScale)
	}
	if got.VerticalPos != 82 {
		t.Errorf("VerticalPos = %v, want 82", got.VerticalPos)
	}
}

func TestNativeSubtitleStyleHUDOffset(t *testing.T) {
	style := store.SubtitleStyleConfig{HUDLiftPct: 5}
	if got := nativeSubtitleStyle(style, true).HUDOffsetPx; got != 0 {
		t.Errorf("initial HUDOffsetPx = %v, want 0", got)
	}
	if got, want := nativeSubtitleStyle(style, false).HUDOffsetPx, style.HUDLiftPct*7.2; got != want {
		t.Errorf("updated HUDOffsetPx = %v, want %v", got, want)
	}
}
