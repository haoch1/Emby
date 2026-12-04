// Package media implements the Emby and Jellyfin API and native playback planning.
package media

import (
	"net/http"

	"emby/internal/store"
)

var ClientVersion = "1.0.0"

// ServerLineTest reports endpoint reachability latency.
type ServerLineTest struct {
	Error     string `json:"error,omitempty"`
	ID        string `json:"id"`
	LatencyMs int64  `json:"latencyMs"`
}

type MediaSourceInfo struct {
	ID              string        `json:"id"`
	Name            string        `json:"name"`
	Container       string        `json:"container"`
	VideoCodec      string        `json:"videoCodec"`
	AudioCodec      string        `json:"audioCodec"`
	Width           int           `json:"width"`
	Height          int           `json:"height"`
	Bitrate         int           `json:"bitrate"`
	VideoRange      string        `json:"videoRange"`
	VideoRangeType  string        `json:"videoRangeType"`
	ResolutionLabel string        `json:"resolutionLabel"`
	HDRLabel        string        `json:"hdrLabel"`
	BitDepth        int           `json:"bitDepth"`
	Profile         string        `json:"profile"`
	Channels        int           `json:"channels"`
	ChannelLayout   string        `json:"channelLayout"`
	FPS             float64       `json:"fps"`
	SizeBytes       int64         `json:"sizeBytes"`
	RuntimeTicks    int64         `json:"runtimeTicks"`
	MediaStreams    []MediaStream `json:"mediaStreams"`
}

// MediaStream describes a server stream without playback credentials.
type MediaStream struct {
	Index             int     `json:"index"`
	Type              string  `json:"type"`
	Codec             string  `json:"codec"`
	Language          string  `json:"language,omitempty"`
	Title             string  `json:"title,omitempty"`
	DisplayTitle      string  `json:"displayTitle"`
	IsDefault         bool    `json:"isDefault,omitempty"`
	IsForced          bool    `json:"isForced,omitempty"`
	IsExternal        bool    `json:"isExternal,omitempty"`
	Channels          int     `json:"channels,omitempty"`
	ChannelLayout     string  `json:"channelLayout,omitempty"`
	Width             int     `json:"width,omitempty"`
	Height            int     `json:"height,omitempty"`
	VideoRange        string  `json:"videoRange,omitempty"`
	FPS               float64 `json:"fps,omitempty"`
	BitDepth          int     `json:"bitDepth,omitempty"`
	Profile           string  `json:"profile,omitempty"`
	Bitrate           int     `json:"bitrate,omitempty"`
	DeliveryURL       string  `json:"deliveryUrl,omitempty"`
	IsHearingImpaired bool    `json:"isHearingImpaired,omitempty"`
	VideoRangeType    string  `json:"videoRangeType,omitempty"`
	ColorTransfer     string  `json:"colorTransfer,omitempty"`
	ColorPrimaries    string  `json:"colorPrimaries,omitempty"`
	ColorSpace        string  `json:"colorSpace,omitempty"`
	SampleRate        int     `json:"sampleRate,omitempty"`
}

type PlaybackAudioTrack struct {
	Index    int    `json:"index"`
	Title    string `json:"title"`
	Language string `json:"language,omitempty"`
	Codec    string `json:"codec,omitempty"`
	Channels int    `json:"channels,omitempty"`
	Default  bool   `json:"default,omitempty"`
}

// PersonInfo describes cast and crew metadata on a detail page.
type PersonInfo struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Role            string `json:"role,omitempty"`
	Type            string `json:"type,omitempty"`
	PrimaryImageURL string `json:"primaryImageUrl,omitempty"`
}

// ChapterInfo describes a media chapter marker.
type ChapterInfo struct {
	Name       string `json:"name"`
	StartTicks int64  `json:"startTicks"`
	ImageURL   string `json:"imageUrl,omitempty"`
}

type MediaItem struct {
	ID               string   `json:"id"`
	ServerID         string   `json:"serverId"`
	Name             string   `json:"name"`
	OriginalTitle    string   `json:"originalTitle"`
	Type             string   `json:"type"`
	Overview         string   `json:"overview"`
	Year             int      `json:"year"`
	PremiereDate     string   `json:"premiereDate"`
	RuntimeTicks     int64    `json:"runtimeTicks"`
	PositionTicks    int64    `json:"positionTicks"`
	Played           bool     `json:"played"`
	IsFavorite       bool     `json:"isFavorite"`
	CommunityRating  float64  `json:"communityRating"`
	CriticRating     float64  `json:"criticRating"`
	TMDBRating       float64  `json:"tmdbRating"`
	IMDbRating       float64  `json:"imdbRating"`
	Genres           []string `json:"genres"`
	Taglines         []string `json:"taglines"`
	SeriesID         string   `json:"seriesId"`
	SeriesName       string   `json:"seriesName"`
	SeasonID         string   `json:"seasonId"`
	SeasonNumber     int      `json:"seasonNumber"`
	EpisodeNumber    int      `json:"episodeNumber"`
	UnplayedCount    int      `json:"unplayedCount"`
	PrimaryImageURL  string   `json:"primaryImageUrl"`
	BackdropImageURL string   `json:"backdropImageUrl"`
	ThumbImageURL    string   `json:"thumbImageUrl"`
	LogoImageURL     string   `json:"logoImageUrl"`
	MediaBadges      []string `json:"mediaBadges"`
	ResolutionLabel  string   `json:"resolutionLabel"`
	HDRLabel         string   `json:"hdrLabel"`
	FileSizeBytes    int64    `json:"fileSizeBytes"`
	Container        string   `json:"container"`
	VideoCodec       string   `json:"videoCodec"`
	AudioCodec       string   `json:"audioCodec"`
	FrameRate        float64  `json:"frameRate"`
}

type MediaDetail struct {
	Item         MediaItem         `json:"item"`
	Gallery      []GalleryImage    `json:"gallery"`
	Studios      []StudioInfo      `json:"studios"`
	ExternalURLs []ExternalURL     `json:"externalUrls"`
	MediaSources []MediaSourceInfo `json:"mediaSources"`
	Chapters     []ChapterInfo     `json:"chapters"`
	People       []PersonInfo      `json:"people"`
	PeopleError  string            `json:"peopleError,omitempty"`
	Similar      []MediaItem       `json:"similar"`
	SimilarError string            `json:"similarError,omitempty"`
	Seasons      []MediaItem       `json:"seasons"`
	SeasonsError string            `json:"seasonsError,omitempty"`
	ExternalIDs  map[string]string `json:"externalIds"`
}

type GalleryImage struct {
	URL  string `json:"url"`
	Type string `json:"type"`
}

type StudioInfo struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type ExternalURL struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type LibraryView struct {
	ID               string `json:"id"`
	ServerID         string `json:"serverId"`
	Name             string `json:"name"`
	CollectionType   string `json:"collectionType"`
	OriginalTitle    string `json:"originalTitle"`
	ItemCount        int    `json:"itemCount"`
	PrimaryImageURL  string `json:"primaryImageUrl"`
	BackdropImageURL string `json:"backdropImageUrl"`
}

type LibraryQuery struct {
	LibraryID     string `json:"libraryId"`
	Start         int    `json:"start"`
	StartIndex    int    `json:"startIndex"`
	Limit         int    `json:"limit"`
	Query         string `json:"query"`
	SearchTerm    string `json:"searchTerm"`
	SortBy        string `json:"sortBy"`
	SortOrder     string `json:"sortOrder"`
	Genre         string `json:"genre"`
	Year          int    `json:"year"`
	Played        *bool  `json:"played"`
	Favorite      bool   `json:"favorite"`
	FavoritesOnly bool   `json:"favoritesOnly"`
	UnplayedOnly  bool   `json:"unplayedOnly"`
	MediaType     string `json:"mediaType"`
	Order         string `json:"order"`
	Search        string `json:"search"`
	Filters       struct {
		Genre    string `json:"genre"`
		Year     int    `json:"year"`
		Watched  string `json:"watched"`
		Favorite bool   `json:"favorite"`
	} `json:"filters"`
}

type LibraryFilterOptions struct {
	Genres []string `json:"genres"`
	Years  []int    `json:"years"`
	Types  []string `json:"types"`
}

type MediaPage struct {
	Items []MediaItem `json:"items"`
	Total int         `json:"total"`
}

type SearchGroup struct {
	ServerID   string      `json:"serverId"`
	ServerName string      `json:"serverName"`
	Items      []MediaItem `json:"items"`
	Total      int         `json:"total"`
	Error      string      `json:"error,omitempty"`
}

// AggregatedServerGroup holds one server's slice of a multi-server aggregated view.
type AggregatedServerGroup struct {
	ServerID   string        `json:"serverId"`
	ServerName string        `json:"serverName"`
	ServerType string        `json:"serverType"`
	Items      []MediaItem   `json:"items"`
	Libraries  []LibraryView `json:"libraries"`
	Error      string        `json:"error,omitempty"`
}

type HomeShelf struct {
	LibraryID string      `json:"libraryId"`
	Title     string      `json:"title"`
	Items     []MediaItem `json:"items"`
}

type HomeData struct {
	Server           store.ServerProfile `json:"server"`
	HeroItems        []MediaItem         `json:"heroItems"`
	Libraries        []LibraryView       `json:"libraries"`
	ContinueWatching []MediaItem         `json:"continueWatching"`
	LatestShelves    []HomeShelf         `json:"latestShelves"`
	ShelfError       string              `json:"shelfError,omitempty"`
}

// RemoteSubtitleOption matches frontend remote subtitle search results.
type RemoteSubtitleOption struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Language string `json:"language"`
	Provider string `json:"provider"`
	Format   string `json:"format"`
}

type UpstreamSubtitle struct {
	External    bool
	Index       int
	Title       string
	Language    string
	Default     bool
	Format      string
	UpstreamURL string
	Headers     http.Header
}

type PlaybackPlan struct {
	ItemID            string
	ServerID          string
	ItemName          string
	SeriesID          string
	SeriesName        string
	SeasonNumber      int
	EpisodeNumber     int
	EpisodeCode       string
	PosterURL         string
	MediaSourceID     string
	PlaySessionID     string
	PlayMethod        string
	UpstreamURL       string
	IsHLS             bool
	HeaderOrigin      string
	Headers           http.Header
	DurationSeconds   float64
	StartSeconds      float64
	Version           MediaSourceInfo
	Chapters          []ChapterInfo
	MediaStreams      []MediaStream
	AudioTracks       []PlaybackAudioTrack
	AudioIndex        int
	PrimarySubIndex   int
	SecondarySubIndex int
	SkipIntroStart    *float64
	SkipIntroEnd      *float64
	SkipOutroStart    *float64
	Subtitles         []UpstreamSubtitle
}
