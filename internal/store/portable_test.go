package store

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPortableResolutionMigratesOnceAndFallsBack(t *testing.T) {
	root := t.TempDir()
	legacy := filepath.Join(root, "Roaming", "Emby")
	cs, err := OpenConfigStore(legacy, xorTestBox{})
	if err != nil {
		t.Fatal(err)
	}
	prefs := cs.GetPreferences()
	prefs.Theme = "dark"
	if _, err := cs.SavePreferences(prefs); err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(root, "installation", "Emby.exe")
	dir, portable, err := resolveDataDirectory(exe, filepath.Join(root, "Temp"), legacy)
	if err != nil || !portable || dir != filepath.Join(root, "installation", "data") {
		t.Fatalf("portable %s %v %v", dir, portable, err)
	}
	installed, err := OpenConfigStore(dir, xorTestBox{})
	if err != nil || installed.GetPreferences().Theme != "dark" {
		t.Fatalf("migrated config: %v", err)
	}
	prefs.Theme = "light"
	if _, err := cs.SavePreferences(prefs); err != nil {
		t.Fatal(err)
	}
	if _, _, err := resolveDataDirectory(exe, filepath.Join(root, "Temp"), legacy); err != nil {
		t.Fatal(err)
	}
	installed, err = OpenConfigStore(dir, xorTestBox{})
	if err != nil || installed.GetPreferences().Theme != "dark" {
		t.Fatalf("migration overwrote config: %v", err)
	}

	build := filepath.Join(root, "Temp", "go-build981", "b001", "exe", "Emby.exe")
	dir, portable, err = resolveDataDirectory(build, filepath.Join(root, "Temp"), legacy)
	if err != nil || portable || dir != legacy {
		t.Fatalf("go run path was not excluded: %s %v %v", dir, portable, err)
	}
	blocked := filepath.Join(root, "blocked")
	if err := os.MkdirAll(blocked, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(blocked, "data"), []byte{}, 0o600); err != nil {
		t.Fatal(err)
	}
	dir, portable, err = resolveDataDirectory(filepath.Join(blocked, "Emby.exe"), filepath.Join(root, "Temp"), legacy)
	if err != nil || portable || dir != legacy {
		t.Fatalf("unwritable portable path: %s %v %v", dir, portable, err)
	}
}

func TestLegacyConfigRetainsEmbyDataAndDropsRemovedFields(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	before := `{"version":2,"activeServerId":"srv","servers":[{"id":"srv","address":"https://emby.example.test","tokenEnc":"QQ==","lines":[{"id":"primary","address":"https://emby.example.test","primary":true},{"id":"backup","address":"https://backup.example.test","tokenEnc":"Qg=="}]}],"preferences":{"mode":"dark","posterScale":1.2,"playbackEngine":"mpv","accent":"blue","webdavPass":"dav-secret","hwDecode":"sw","hdrMode":"tonemap","subtitleScale":1.2,"seriesPlaybackMemory":{"series":{"audioIndex":3}}},"watchRecords":[{"itemId":"episode","serverId":"srv","sourceKind":"emby","record":{"title":"Episode","posterUrl":"/image"},"positionTicks":123},{"itemId":"obsolete","sourceKind":"local"}],"localMedia":{"folders":[{"id":"obsolete"}]},"iptv":{"sources":[{"id":"obsolete"}]}}`
	if err := os.WriteFile(path, []byte(before), 0o600); err != nil {
		t.Fatal(err)
	}
	cs, err := OpenConfigStore(dir, xorTestBox{})
	if err != nil {
		t.Fatal(err)
	}
	p := cs.GetPreferences()
	if p.Theme != "dark" || p.PosterScale != "large" || p.HardwareDecode || p.ColorPipeline.ToneMapping != "bt.2446a" || p.Subtitle.Scale != 1.2 {
		t.Fatalf("preferences: %+v", p)
	}
	endpoint, err := cs.ResolveLineEndpoint("srv", "backup")
	if err != nil || endpoint.AccessToken != "\x18" {
		t.Fatalf("line credentials: %v", err)
	}
	memory, ok := cs.GetSeriesPlaybackMemory("srv", "series")
	if !ok || memory.AudioIndex == nil || *memory.AudioIndex != 3 {
		t.Fatalf("memory: %+v", memory)
	}
	records := cs.WatchRecords()
	if len(records) != 1 || records[0].Title != "Episode" || records[0].ImageURL != "/image" || records[0].PositionTicks != 123 {
		t.Fatalf("records: %+v", records)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"playbackEngine", "accent", "dav-secret", "localMedia", "iptv", "sourceKind"} {
		if strings.Contains(string(after), key) {
			t.Fatalf("removed value persisted: %q", key)
		}
	}
}
