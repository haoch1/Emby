package records

import (
	"testing"

	"emby/internal/store"
)

func TestHistoryDeduplicatesBySourceAndPersistsTicks(t *testing.T) {
	dir := t.TempDir()
	config, err := store.OpenConfigStore(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	h := NewHistory(config)
	progress := store.WatchRecord{
		ServerID: "server", ItemID: "item", MediaSourceID: "version-a", Title: "Episode", SeriesName: "Series",
		SeasonNumber: 2, EpisodeNumber: 1, PositionTicks: 150_000_003, DurationTicks: 500_000_000, UpdatedAt: "2026-01-02T19:04:05Z",
	}
	if err := h.Upsert(progress); err != nil {
		t.Fatal(err)
	}
	progress.PositionTicks = 250_000_001
	progress.Played = true
	progress.UpdatedAt = "2026-01-02T19:04:05.1Z"
	if err := h.Upsert(progress); err != nil {
		t.Fatal(err)
	}
	progress.PositionTicks = 7
	progress.UpdatedAt = "2026-01-02T11:04:05-08:00"
	if err := h.Upsert(progress); err != nil {
		t.Fatal(err)
	}
	progress.MediaSourceID = "version-b"
	if err := h.Upsert(progress); err != nil {
		t.Fatal(err)
	}
	config, err = store.OpenConfigStore(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	h = NewHistory(config)
	got, ok := h.Progress("server", "item", "version-a")
	if !ok || got.PositionTicks != 250_000_001 || !got.Played || got.SeriesName != "Series" || got.SeasonNumber != 2 || got.EpisodeNumber != 1 {
		t.Fatalf("progress = %+v %v", got, ok)
	}
	recent := h.List("all")
	if len(recent) != 2 || recent[0].RecordID() != got.RecordID() || len(h.List("played")) != 2 {
		t.Fatalf("watch history = %+v", recent)
	}
	if err := h.Remove(recent[0].RecordID()); err != nil {
		t.Fatal(err)
	}
	if len(h.List("all")) != 1 {
		t.Fatal("watch record was not removed")
	}
	if err := h.Clear(); err != nil {
		t.Fatal(err)
	}
	if len(h.List("")) != 0 {
		t.Fatal("watch records were not cleared")
	}
}

func TestProgressWithUnknownDurationKeepsKnownRuntime(t *testing.T) {
	config, err := store.OpenConfigStore(t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	h := NewHistory(config)
	record := store.WatchRecord{ServerID: "s", ItemID: "item", DurationTicks: 500, PositionTicks: 100}
	if err := h.Upsert(record); err != nil {
		t.Fatal(err)
	}
	record.DurationTicks, record.PositionTicks = 0, 550
	if err := h.Upsert(record); err != nil {
		t.Fatal(err)
	}
	got, ok := h.Progress("s", "item", "")
	if !ok || got.DurationTicks != 500 || got.PositionTicks != 500 {
		t.Fatalf("lost runtime: %+v", got)
	}
}
