// Package records persists playback progress for Emby and Jellyfin items.
package records

import (
	"cmp"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"

	"emby/internal/store"
)

type History struct{ config *store.ConfigStore }

func NewHistory(config *store.ConfigStore) *History { return &History{config: config} }

func (h *History) Upsert(record store.WatchRecord) error {
	if record.ServerID == "" || record.ItemID == "" {
		return errors.New("watch record requires a server and item")
	}
	updated := time.Now().UTC()
	if record.UpdatedAt != "" {
		parsed, err := time.Parse(time.RFC3339Nano, record.UpdatedAt)
		if err != nil {
			return errors.New("invalid watch timestamp")
		}
		updated = parsed.UTC()
	}
	record.UpdatedAt = updated.Format(time.RFC3339Nano)
	record.DurationTicks = max(0, record.DurationTicks)
	record.PositionTicks = max(0, record.PositionTicks)
	if record.DurationTicks > 0 {
		record.PositionTicks = min(record.PositionTicks, record.DurationTicks)
	}
	return h.config.UpdateWatchRecords(func(entries *[]store.WatchRecord) error {
		for i, old := range *entries {
			if !sameItem(old, record.ServerID, record.ItemID, record.MediaSourceID) {
				continue
			}
			oldTime, _ := time.Parse(time.RFC3339Nano, old.UpdatedAt)
			if updated.Before(oldTime) {
				return nil
			}
			if record.DurationTicks == 0 && old.DurationTicks > 0 {
				record.DurationTicks = old.DurationTicks
				record.PositionTicks = min(record.PositionTicks, old.DurationTicks)
			}
			if record.Title == "" {
				record.Title = old.Title
			}
			if record.ImageURL == "" {
				record.ImageURL = old.ImageURL
			}
			if record.SeriesName == "" {
				record.SeriesName = old.SeriesName
			}
			if record.SeasonNumber == 0 {
				record.SeasonNumber = old.SeasonNumber
			}
			if record.EpisodeNumber == 0 {
				record.EpisodeNumber = old.EpisodeNumber
			}
			(*entries)[i] = record
			return nil
		}
		*entries = append(*entries, record)
		return nil
	})
}

func (h *History) Progress(serverID, itemID, mediaSourceID string) (store.WatchRecord, bool) {
	for _, entry := range h.config.WatchRecords() {
		if sameItem(entry, serverID, itemID, mediaSourceID) {
			return entry, true
		}
	}
	return store.WatchRecord{}, false
}

// List accepts all, played, unplayed, in-progress, emby, jellyfin, or a server ID.
func (h *History) List(filter string) []store.WatchRecord {
	entries := h.config.WatchRecords()
	slices.SortFunc(entries, func(a, b store.WatchRecord) int {
		ta, _ := time.Parse(time.RFC3339Nano, a.UpdatedAt)
		tb, _ := time.Parse(time.RFC3339Nano, b.UpdatedAt)
		if order := tb.Compare(ta); order != 0 {
			return order
		}
		return cmp.Compare(a.RecordID(), b.RecordID())
	})
	out := make([]store.WatchRecord, 0, len(entries))
	filter = strings.TrimSpace(filter)
	servers, _ := h.config.Servers()
	types := make(map[string]string, len(servers))
	for _, server := range servers {
		types[server.ID] = server.ServerType
	}
	for _, entry := range entries {
		match := false
		switch strings.ToLower(filter) {
		case "", "all":
			match = true
		case "played":
			match = entry.Played
		case "unplayed":
			match = !entry.Played
		case "resume", "in-progress":
			match = !entry.Played && entry.PositionTicks > 0
		case "emby", "jellyfin":
			match = types[entry.ServerID] == strings.ToLower(filter)
		default:
			match = entry.ServerID == filter
		}
		if match {
			out = append(out, entry)
		}
	}
	return out
}

func (h *History) Remove(id string) error {
	var fields []string
	if err := json.Unmarshal([]byte(id), &fields); err != nil || len(fields) != 3 {
		return errors.New("invalid watch record ID")
	}
	return h.config.UpdateWatchRecords(func(entries *[]store.WatchRecord) error {
		*entries = slices.DeleteFunc(*entries, func(entry store.WatchRecord) bool { return sameItem(entry, fields[0], fields[1], fields[2]) })
		return nil
	})
}

func (h *History) Clear() error {
	return h.config.UpdateWatchRecords(func(entries *[]store.WatchRecord) error { *entries = nil; return nil })
}

func sameItem(r store.WatchRecord, serverID, itemID, mediaSourceID string) bool {
	return r.ServerID == serverID && r.ItemID == itemID && r.MediaSourceID == mediaSourceID
}
