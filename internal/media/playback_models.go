package media

type PlaybackCheckIn struct {
	ItemID              string  `json:"ItemId"`
	MediaSourceID       string  `json:"MediaSourceId"`
	PlaySessionID       string  `json:"PlaySessionId,omitempty"`
	PlayMethod          string  `json:"PlayMethod"`
	EventName           string  `json:"EventName,omitempty"`
	PositionTicks       int64   `json:"PositionTicks"`
	IsPaused            bool    `json:"IsPaused"`
	IsMuted             bool    `json:"IsMuted"`
	VolumeLevel         int     `json:"VolumeLevel"`
	PlaybackRate        float64 `json:"PlaybackRate"`
	AudioStreamIndex    int     `json:"AudioStreamIndex"`
	SubtitleStreamIndex int     `json:"SubtitleStreamIndex"`
	SubtitleOffset      float64 `json:"SubtitleOffset"`
	CanSeek             bool    `json:"CanSeek"`
	Failed              bool    `json:"Failed,omitempty"`
}

type PlaybackCapabilities struct {
	LibMPVAvailable  bool   `json:"libmpvAvailable"`
	LibMPVVersion    string `json:"libmpvVersion"`
	LibMPVPath       string `json:"libmpvPath"`
	CompositionReady bool   `json:"compositionReady"`
	FFmpegAvailable  bool   `json:"ffmpegAvailable"`
	Error            string `json:"error,omitempty"`
}

type PlaybackOpenRequest struct {
	ServerID            string `json:"serverId"`
	ItemID              string `json:"itemId"`
	MediaSourceID       string `json:"mediaSourceId,omitempty"`
	FromBeginning       bool   `json:"fromBeginning,omitempty"`
	AudioStreamIndex    *int   `json:"audioStreamIndex,omitempty"`
	SubtitleStreamIndex *int   `json:"subtitleStreamIndex,omitempty"`
}

type PlaybackSession struct {
	SessionID       string              `json:"sessionId"`
	ServerID        string              `json:"serverId"`
	ItemID          string              `json:"itemId"`
	MediaSourceID   string              `json:"mediaSourceId"`
	Title           string              `json:"title"`
	Subtitle        string              `json:"subtitle"`
	DurationSeconds float64             `json:"durationSeconds"`
	StartSeconds    float64             `json:"startSeconds"`
	PosterURL       string              `json:"posterUrl"`
	ActiveLineName  string              `json:"activeLineName"`
	AudioTracks     []PlaybackTrackInfo `json:"audioTracks"`
	SubtitleTracks  []PlaybackTrackInfo `json:"subtitleTracks"`
	Chapters        []ChapterInfo       `json:"chapters"`
	ActiveAudioID   int                 `json:"activeAudioId"`
	PrimarySubID    int                 `json:"primarySubId"`
	SecondarySubID  int                 `json:"secondarySubId"`
	SkipIntroStart  *float64            `json:"skipIntroStart"`
	SkipIntroEnd    *float64            `json:"skipIntroEnd"`
	SkipOutroStart  *float64            `json:"skipOutroStart"`
	VideoSpec       MediaSourceInfo     `json:"videoSpec"`
}

type PlaybackTrackInfo struct {
	ID                int    `json:"id"`
	EmbyIndex         *int   `json:"embyIndex,omitempty"`
	Type              string `json:"type"`
	Title             string `json:"title"`
	Language          string `json:"language,omitempty"`
	Codec             string `json:"codec,omitempty"`
	External          bool   `json:"external,omitempty"`
	Selected          bool   `json:"selected"`
	SecondarySelected bool   `json:"secondarySelected,omitempty"`
}
