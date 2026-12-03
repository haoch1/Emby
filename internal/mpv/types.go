package mpv

import "errors"

var (
	ErrUnavailable = errors.New("native libmpv is unavailable")
	ErrClosed      = errors.New("libmpv controller is closed")
	ErrInactive    = errors.New("no active libmpv playback")
)

type Capabilities struct {
	DLLFound   bool
	DLLPath    string
	APIVersion uint32 // high 16 bits = major, low 16 bits = minor
	Error      string
}

func (c Capabilities) Available() bool { return c.DLLFound && c.Error == "" && c.APIVersion != 0 }
func Available() bool                  { return Probe().Available() }

type OpenRequest struct {
	WID             uintptr
	URL             string
	Headers         map[string]string
	StartSeconds    float64
	AudioTrackID    int
	PrimarySubID    int
	SecondarySubID  int
	ExternalSubURLs []ExternalSub
	HWDec           string
	ColorPipeline   ColorPipelineConfig
	SubStyle        SubtitleStyleOptions
	Volume          float64
	Speed           float64
	Paused          bool
}

// ExternalSub loads an original-format subtitle. Select and Secondary may be
// used to select a newly added track whose ID is not yet known to the caller.
type ExternalSub struct {
	URL       string
	Title     string
	Language  string
	Select    bool
	Secondary bool
}

type SubtitleStyleOptions struct {
	FontFamily           string
	Scale                float64
	SecondaryScale       float64
	VerticalPos          float64
	SecondaryVerticalPos float64 // positive values override the secondary layout position
	DualGapPx            float64
	DualLayoutMode       int
	PrimaryOnTop         bool
	PrimaryColor         string
	SecondaryColor       string
	BGOpacity            float64 // 0 is transparent and 1 is opaque
	OutlineWidth         float64
	ShadowOffset         float64
	Bold                 bool
	OverrideASS          string
	SecondaryOverrideASS string // empty inherits OverrideASS
	HUDOffsetPx          float64
}

// ColorPipelineConfig controls display mapping, color presets and deinterlacing.
// Empty strings select the default in each field.
type ColorPipelineConfig struct {
	DynamicRange string `json:"dynamicRange"` // auto, hdr, sdr
	ToneMapping  string `json:"toneMapping"`  // auto, bt.2446a, spline, hable
	RangeBoost   string `json:"rangeBoost"`   // off, low, medium, high
	ColorMode    string `json:"colorMode"`    // standard, vivid, cinema
	Deinterlace  bool   `json:"deinterlace"`
}

type VideoAdjust struct {
	Brightness int
	Contrast   int
	Saturation int
	Gamma      int
	Aspect     string  // auto, fill, or a ratio such as 16:9
	Zoom       float64 // linear magnification; 0 and 1 both mean normal size
}

type Track struct {
	ID                 int
	FFIndex            int // -1 when the demuxer does not provide a stream index
	Type               string
	Title              string
	Language           string
	Codec              string
	External           bool
	Selected           bool
	SecondarySelected  bool
	Default            bool
	Forced             bool
	Channels           int
	DolbyVisionProfile int
}

type Chapter struct {
	Index   int
	Title   string
	Seconds float64
}

type Telemetry struct {
	FPS                  float64
	EstimatedVFFPS       float64
	DroppedFrames        int64
	VideoCodec           string
	AudioCodec           string
	Width                int
	Height               int
	AudioChannels        int
	AudioSampleRate      int
	HWDecCurrent         string
	Bitrate              float64 // bits per second
	CacheDuration        float64 // seconds ahead of playback
	CacheSpeed           int64   // bytes per second
	HDRFormat            string
	ColorPrimaries       string
	ColorTransfer        string
	TargetColorPrimaries string
	TargetColorTransfer  string
}

type Snapshot struct {
	Generation        uint64
	PlaylistEntryID   int64
	Active            bool
	FileLoaded        bool
	FirstFrameReady   bool
	Ended             bool
	EndReason         EndReason
	Paused            bool
	Buffering         bool
	Seeking           bool
	Seekable          bool
	PositionSeconds   float64
	DurationSeconds   float64
	BufferedSeconds   float64
	CurrentChapter    int
	AudioTrackID      int
	PrimarySubID      int
	SecondarySubID    int
	PrimarySubDelay   float64
	SecondarySubDelay float64
	AudioDelay        float64
	Volume            float64
	Muted             bool
	Speed             float64
	HWDec             string
	ColorPipeline     ColorPipelineConfig
	VideoOutput       string
	Tracks            []Track
	Chapters          []Chapter
	Telemetry         Telemetry
}

type EventKind string

const (
	EventState           EventKind = "state"
	EventPosition        EventKind = "position"
	EventTracks          EventKind = "tracks"
	EventChapters        EventKind = "chapters"
	EventTelemetry       EventKind = "telemetry"
	EventFileLoaded      EventKind = "file-loaded"
	EventPlaybackRestart EventKind = "playback-restart"
	EventEndFile         EventKind = "end-file"
	EventError           EventKind = "error"
)

type EndReason string

const (
	EndEOF   EndReason = "eof"
	EndStop  EndReason = "stop"
	EndError EndReason = "error"
	EndQuit  EndReason = "quit"
)

type Event struct {
	Kind     EventKind
	Snapshot Snapshot
	Err      error // fatal playback errors are emitted with EventError
}
