package mpv

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
)

type option struct{ name, value string }

func yesNo(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

func number(f float64) string         { return strconv.FormatFloat(f, 'f', -1, 64) }
func finite(f float64) bool           { return !math.IsNaN(f) && !math.IsInf(f, 0) }
func clamp(f, lo, hi float64) float64 { return max(lo, min(hi, f)) }

func trackOption(id int) string {
	switch {
	case id < 0:
		return "auto"
	case id == 0:
		return "no"
	default:
		return strconv.Itoa(id)
	}
}

func headerFields(headers map[string]string) ([]string, error) {
	var fields []string
	seen := make(map[string]bool)
	for _, name := range slices.Sorted(maps.Keys(headers)) {
		key := strings.ToLower(name)
		value := headers[name]
		if name == "" || seen[key] || strings.IndexFunc(name, func(r rune) bool {
			return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' ||
				strings.ContainsRune("!#$%&'*+-.^_|~"+"\x60", r))
		}) >= 0 || strings.IndexFunc(value, func(r rune) bool { return r < 32 && r != '\t' || r == 127 }) >= 0 {
			return nil, errors.New("invalid playback HTTP header")
		}
		seen[key] = true
		fields = append(fields, name+": "+value)
	}
	return fields, nil
}

func hwdecMode(mode string) (string, error) {
	switch mode {
	case "":
		return "auto-safe", nil
	case "sw":
		return "no", nil
	case "no", "auto-safe", "auto", "d3d11va", "d3d11va-copy", "dxva2", "dxva2-copy":
		return mode, nil
	default:
		return "", errors.New("unsupported hardware decoding mode")
	}
}

func normalizeColorPipeline(cfg ColorPipelineConfig) (ColorPipelineConfig, error) {
	for _, field := range []struct {
		value   *string
		name    string
		choices []string
	}{
		{&cfg.DynamicRange, "dynamic range", []string{"auto", "hdr", "sdr"}},
		{&cfg.ToneMapping, "tone mapping", []string{"auto", "bt.2446a", "spline", "hable"}},
		{&cfg.RangeBoost, "range boost", []string{"off", "low", "medium", "high"}},
		{&cfg.ColorMode, "color mode", []string{"standard", "vivid", "cinema"}},
	} {
		if *field.value == "" {
			*field.value = field.choices[0]
		}
		if !slices.Contains(field.choices, *field.value) {
			return cfg, errors.New("unsupported " + field.name)
		}
	}
	return cfg, nil
}

func colorPipelineOptions(cfg ColorPipelineConfig, adjust VideoAdjust, vo string) []option {
	hint, primaries, transfer := "auto", "auto", "auto"
	switch cfg.DynamicRange {
	case "hdr":
		hint, primaries, transfer = "yes", "bt.2020", "pq"
	case "sdr":
		hint, primaries, transfer = "no", "bt.709", "srgb"
	}
	mapping := cfg.ToneMapping
	if vo == "gpu" && (mapping == "bt.2446a" || mapping == "spline") {
		mapping = "bt.2390"
	}
	// The presets raise the tone-mapping ceiling in cd/m². An SDR target
	// uses lower ceilings to keep reference white within SDR display levels.
	peak, sdrPeak := "auto", "auto"
	switch cfg.RangeBoost {
	case "low":
		peak, sdrPeak = "300", "120"
	case "medium":
		peak, sdrPeak = "600", "160"
	case "high":
		peak, sdrPeak = "1000", "200"
	}
	if cfg.DynamicRange == "sdr" {
		peak = sdrPeak
	}
	return append([]option{
		{"target-colorspace-hint", hint}, {"target-prim", primaries}, {"target-trc", transfer},
		{"tone-mapping", mapping}, {"target-peak", peak}, {"deinterlace", yesNo(cfg.Deinterlace)},
	}, colorAdjustOptions(cfg.ColorMode, adjust)...)
}

func colorAdjustOptions(mode string, adjust VideoAdjust) []option {
	var gamma, saturation, contrast int
	switch mode {
	case "vivid":
		gamma, saturation, contrast = 3, 12, 8
	case "cinema":
		gamma, saturation, contrast = -3, -6, 4
	}
	// Clamp both the caller's input and the result so arbitrary int input
	// cannot overflow when the preset offset is added.
	level := func(value, offset int) string {
		return strconv.Itoa(max(-100, min(100, max(-100, min(100, value))+offset)))
	}
	return []option{
		{"gamma", level(adjust.Gamma, gamma)}, {"saturation", level(adjust.Saturation, saturation)},
		{"contrast", level(adjust.Contrast, contrast)},
	}
}

func subtitleOptions(s SubtitleStyleOptions) ([]option, error) {
	for _, f := range []float64{s.Scale, s.SecondaryScale, s.VerticalPos, s.SecondaryVerticalPos, s.DualGapPx, s.BGOpacity, s.OutlineWidth, s.ShadowOffset, s.HUDOffsetPx} {
		if !finite(f) {
			return nil, errors.New("invalid subtitle style")
		}
	}
	if s.FontFamily == "" {
		s.FontFamily = "sans-serif"
	}
	if s.Scale <= 0 {
		s.Scale = 1
	}
	if s.SecondaryScale <= 0 {
		s.SecondaryScale = 0.68
	}
	if s.VerticalPos <= 0 {
		s.VerticalPos = 94
	}
	if s.DualGapPx <= 0 {
		s.DualGapPx = 8
	}
	if s.PrimaryColor == "" {
		s.PrimaryColor = "#FFFFFF"
	}
	if s.SecondaryColor == "" {
		s.SecondaryColor = "#F5A623"
	}
	if s.OverrideASS == "" {
		s.OverrideASS = "no"
	}
	if s.SecondaryOverrideASS == "" {
		s.SecondaryOverrideASS = s.OverrideASS
	}
	for _, mode := range []string{s.OverrideASS, s.SecondaryOverrideASS} {
		switch mode {
		case "no", "yes", "scale", "strip", "force":
		default:
			return nil, errors.New("unsupported ASS override mode")
		}
	}
	if strings.ContainsRune(s.FontFamily, 0) {
		return nil, errors.New("invalid subtitle font")
	}
	for _, color := range []string{s.PrimaryColor, s.SecondaryColor} {
		if len(color) != 7 && len(color) != 9 {
			return nil, errors.New("invalid subtitle color")
		}
		if _, err := strconv.ParseUint(strings.TrimPrefix(color, "#"), 16, 32); !strings.HasPrefix(color, "#") || err != nil {
			return nil, errors.New("invalid subtitle color")
		}
	}
	position := clamp(s.VerticalPos-s.HUDOffsetPx/7.2, 0, 100)
	gap := (30*s.SecondaryScale + s.DualGapPx) / 7.2 // libass uses a 720px reference height
	primary, secondary := position, position-gap
	if s.PrimaryOnTop {
		primary, secondary = position-gap, position
	}
	if s.DualLayoutMode == 1 {
		primary, secondary = position, 8
	}
	if s.SecondaryVerticalPos > 0 {
		secondary = s.SecondaryVerticalPos - s.HUDOffsetPx/7.2
	}
	backgroundAlpha := int(math.Round(clamp(s.BGOpacity, 0, 1) * 255))
	// mpv 0.42 exposes per-track scale, position and ASS override, with a
	// shared text style. Authored ASS colors survive when overrides are off.
	return []option{
		{"sub-font", s.FontFamily}, {"sub-scale", number(clamp(s.Scale, 0.1, 10))},
		{"secondary-sub-scale", number(clamp(s.SecondaryScale, 0.1, 10))},
		{"sub-pos", number(clamp(primary, 0, 100))}, {"secondary-sub-pos", number(clamp(secondary, 0, 100))},
		{"sub-color", s.PrimaryColor}, {"sub-outline-size", number(clamp(s.OutlineWidth, 0, 6))},
		{"sub-back-color", fmt.Sprintf("#%02X000000", backgroundAlpha)},
		{"sub-shadow-offset", number(clamp(s.ShadowOffset, 0, 6))}, {"sub-bold", yesNo(s.Bold)},
		{"sub-ass-override", s.OverrideASS}, {"secondary-sub-ass-override", s.SecondaryOverrideASS},
	}, nil
}

func adjustOptions(v VideoAdjust) ([]option, error) {
	aspect, keep := v.Aspect, "yes"
	switch aspect {
	case "", "auto":
		aspect = "-1"
	case "fill":
		aspect, keep = "-1", "no"
	default:
		left, right, ratio := strings.Cut(aspect, ":")
		n, nerr := strconv.ParseFloat(left, 64)
		d := 1.0
		var derr error
		if ratio {
			d, derr = strconv.ParseFloat(right, 64)
		}
		if nerr != nil || derr != nil || !finite(n/d) || n <= 0 || d <= 0 {
			return nil, errors.New("invalid video aspect ratio")
		}
	}
	if v.Zoom == 0 {
		v.Zoom = 1
	}
	if !finite(v.Zoom) || v.Zoom < 1 || v.Zoom > 2 {
		return nil, errors.New("video zoom must be from 1 to 2")
	}
	return []option{
		{"brightness", strconv.Itoa(int(clamp(float64(v.Brightness), -100, 100)))},
		{"video-aspect-override", aspect}, {"keepaspect", keep},
		{"video-zoom", number(math.Log2(v.Zoom))},
	}, nil
}

func prepare(req OpenRequest) (OpenRequest, map[string]string, error) {
	if uint32(req.WID) == 0 || req.URL == "" || strings.ContainsRune(req.URL, 0) {
		return req, nil, errors.New("native playback requires a video HWND and a valid source")
	}
	if !finite(req.StartSeconds) || req.StartSeconds < 0 || !finite(req.Speed) || req.Speed < 0 ||
		!finite(req.Volume) || req.Volume < 0 || req.Volume > 100 {
		return req, nil, errors.New("invalid playback position, speed or volume")
	}
	if req.Speed == 0 {
		req.Speed = 1
	}
	_, err := headerFields(req.Headers)
	if err != nil {
		return req, nil, err
	}
	req.HWDec, err = hwdecMode(req.HWDec)
	if err != nil {
		return req, nil, err
	}
	req.ColorPipeline, err = normalizeColorPipeline(req.ColorPipeline)
	if err != nil {
		return req, nil, err
	}
	if req.SubStyle == (SubtitleStyleOptions{}) {
		req.SubStyle.OutlineWidth, req.SubStyle.ShadowOffset, req.SubStyle.Bold = 2, 1, true
	}
	style, err := subtitleOptions(req.SubStyle)
	if err != nil {
		return req, nil, err
	}
	req.ExternalSubURLs = slices.Clone(req.ExternalSubURLs)
	for _, sub := range req.ExternalSubURLs {
		if err := validateSub(sub); err != nil {
			return req, nil, err
		}
	}
	settings := map[string]string{
		"volume": number(req.Volume), "speed": number(req.Speed), "pause": yesNo(req.Paused),
		"aid": trackOption(req.AudioTrackID), "sid": trackOption(req.PrimarySubID), "secondary-sid": trackOption(req.SecondarySubID),
	}
	for _, p := range style {
		settings[p.name] = p.value
	}
	return req, settings, nil
}

func validateSub(sub ExternalSub) error {
	if sub.URL == "" || strings.ContainsRune(sub.URL, 0) ||
		strings.ContainsRune(sub.Title, 0) || strings.ContainsRune(sub.Language, 0) {
		return errors.New("invalid external subtitle")
	}
	return nil
}
