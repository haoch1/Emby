package service

import "emby/internal/store"

type WatchRecord struct {
	store.WatchRecord
	ID              string  `json:"id"`
	PositionSeconds float64 `json:"positionSeconds"`
	DurationSeconds float64 `json:"durationSeconds"`
	LastWatchedAt   string  `json:"lastWatchedAt"`
	PosterURL       string  `json:"posterUrl,omitempty"`
}

func (a *App) ListWatchRecords(filter string) ([]WatchRecord, error) {
	entries := a.history.List(filter)
	result := make([]WatchRecord, 0, len(entries))
	for _, r := range entries {
		result = append(result, WatchRecord{
			WatchRecord: r, ID: r.RecordID(), LastWatchedAt: r.UpdatedAt, PosterURL: r.ImageURL,
			PositionSeconds: float64(r.PositionTicks) / ticksPerSecond,
			DurationSeconds: float64(r.DurationTicks) / ticksPerSecond,
		})
	}
	return result, nil
}

func (a *App) RemoveWatchRecord(id string) error { return a.history.Remove(id) }
func (a *App) ClearWatchRecords() error          { return a.history.Clear() }
