package store

import (
	"encoding/json"
	"slices"
)

type WatchRecord struct {
	ServerID      string `json:"serverId"`
	ItemID        string `json:"itemId"`
	MediaSourceID string `json:"mediaSourceId"`
	Title         string `json:"title"`
	SeriesName    string `json:"seriesName"`
	SeasonNumber  int    `json:"seasonNumber"`
	EpisodeNumber int    `json:"episodeNumber"`
	ImageURL      string `json:"imageUrl"`
	PositionTicks int64  `json:"positionTicks"`
	DurationTicks int64  `json:"durationTicks"`
	Played        bool   `json:"played"`
	UpdatedAt     string `json:"updatedAt"`
}

// RecordID derives the stable removal key from the media identity.
func (r WatchRecord) RecordID() string {
	key, _ := json.Marshal([3]string{r.ServerID, r.ItemID, r.MediaSourceID})
	return string(key)
}

func (s *ConfigStore) DataDir() string { return s.dir }

func (s *ConfigStore) WatchRecords() []WatchRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return slices.Clone(s.data.WatchRecords)
}

func (s *ConfigStore) UpdateWatchRecords(update func(*[]WatchRecord) error) error {
	return s.change(func(next *configData) error { return update(&next.WatchRecords) })
}

func (s *ConfigStore) GetSeriesPlaybackMemory(serverID, seriesID string) (SeriesPlaybackMemory, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	memory, ok := s.data.SeriesPlayback[serverID][seriesID]
	return cloneMemory(memory), ok
}

func (s *ConfigStore) SetSeriesPlaybackMemory(serverID, seriesID string, memory SeriesPlaybackMemory) error {
	if serverID == "" || seriesID == "" {
		return nil
	}
	return s.change(func(next *configData) error {
		if next.SeriesPlayback[serverID] == nil {
			next.SeriesPlayback[serverID] = make(map[string]SeriesPlaybackMemory)
		}
		next.SeriesPlayback[serverID][seriesID] = cloneMemory(memory)
		return nil
	})
}

func cloneMemory(m SeriesPlaybackMemory) SeriesPlaybackMemory {
	for _, field := range []**int{&m.AudioIndex, &m.SubtitleIndex, &m.SecondarySubIndex, &m.SkipIntroSec, &m.SkipOutroSec} {
		if *field != nil {
			value := **field
			*field = &value
		}
	}
	return m
}
