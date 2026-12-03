package store

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

type xorTestBox struct{}

func (xorTestBox) Protect(in []byte) ([]byte, error) {
	out := make([]byte, len(in))
	for i, b := range in {
		out[i] = b ^ 0x5A
	}
	return out, nil
}

func (xorTestBox) Unprotect(in []byte) ([]byte, error) {
	return xorTestBox{}.Protect(in)
}

func TestConfigStoreAtomicPersistenceAndNoPlaintextSecrets(t *testing.T) {
	dir := t.TempDir()
	cs, err := OpenConfigStore(dir, xorTestBox{})
	if err != nil {
		t.Fatalf("OpenConfigStore: %v", err)
	}

	const rawToken = "emby-super-secret-token-9988"
	password := "emby-secret-password"
	srv, err := cs.SaveServer(ServerProfile{
		Name:           "极光主服",
		Address:        "https://nas.example.com:8920",
		Username:       "alice",
		UserID:         "u-1",
		RemoteServerID: "emby-srv-1",
		ServerName:     "Aurora",
	}, rawToken, &password, true)
	if err != nil {
		t.Fatalf("UpsertServer: %v", err)
	}

	rawDisk, err := os.ReadFile(filepath.Join(dir, "config.json"))
	if err != nil {
		t.Fatalf("read config.json: %v", err)
	}
	if strings.Contains(string(rawDisk), rawToken) || strings.Contains(string(rawDisk), password) {
		t.Fatal("plaintext access token leaked into config.json")
	}

	profile, err := cs.SaveServerLine(srv.ID, ServerLine{Name: "直连线路", Address: "http://192.168.1.50:8096"}, "local-token-77")
	if err != nil {
		t.Fatalf("AddServerLine: %v", err)
	}
	if _, err := cs.SwitchServerLine(srv.ID, profile.Lines[1].ID); err != nil {
		t.Fatalf("SwitchServerLine: %v", err)
	}

	// Re-open store from disk and verify full hydration + token decryption.
	reopened, err := OpenConfigStore(dir, xorTestBox{})
	if err != nil {
		t.Fatalf("reopen ConfigStore: %v", err)
	}
	if got, err := reopened.ServerPassword(srv.ID); err != nil || got != password {
		t.Fatalf("password round trip: %v", err)
	}
	ep, err := reopened.ResolveEndpoint("")
	if err != nil {
		t.Fatalf("ResolveEndpoint: %v", err)
	}
	if ep.Address != "http://192.168.1.50:8096" || ep.AccessToken != "local-token-77" {
		t.Fatalf("unexpected resolved endpoint: %+v", ep)
	}

	// Save preferences and verify ParsedPrefs updates.
	prefs := reopened.GetPreferences()
	if prefs.Network.PrefetchConcurrency != 0 {
		t.Fatalf("expected default PrefetchConcurrency 0, got %d", prefs.Network.PrefetchConcurrency)
	}
	prefs.Network.ProxyMode = "custom"
	prefs.Network.ProxyURL = "http://127.0.0.1:7890"
	prefs.Network.PrefetchConcurrency = 7
	prefs.Network.RedirectCacheEnabled = false
	snap, err := reopened.SavePreferences(prefs)
	if err != nil {
		t.Fatalf("SavePreferences: %v", err)
	}
	if snap.ToNetPolicy().TurboConcurrency != 2 || snap.ToNetPolicy().Enable302Cache {
		t.Fatalf("unexpected net policy: %+v", snap.ToNetPolicy())
	}
}

func TestConfigStorePersistsStableDeviceID(t *testing.T) {
	dir := t.TempDir()
	first, err := OpenConfigStore(dir, xorTestBox{})
	if err != nil {
		t.Fatalf("OpenConfigStore first: %v", err)
	}
	deviceID := first.DeviceID()
	if !strings.HasPrefix(deviceID, "win_") || len(deviceID) < 16 {
		t.Fatalf("unexpected generated DeviceID %q", deviceID)
	}
	second, err := OpenConfigStore(dir, xorTestBox{})
	if err != nil {
		t.Fatalf("OpenConfigStore second: %v", err)
	}
	if second.DeviceID() != deviceID {
		t.Fatalf("DeviceID drifted across reopen: %q vs %q", deviceID, second.DeviceID())
	}
}

func TestConfigStoreDPAPIWindowsRoundtrip(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows DPAPI is required")
	}
	dir := t.TempDir()
	cs, err := OpenConfigStore(dir, DefaultSecretBox())
	if err != nil {
		t.Fatalf("OpenConfigStore DPAPI: %v", err)
	}
	const secret = "dpapi-roundtrip-token"
	_, err = cs.UpsertServer(ServerProfile{
		Name:    "DPAPI Test",
		Address: "http://127.0.0.1:8096",
		UserID:  "u-dpapi",
	}, secret, true)
	if err != nil {
		t.Fatalf("UpsertServer DPAPI: %v", err)
	}
	ep, err := cs.ResolveEndpoint("")
	if err != nil {
		t.Fatalf("ResolveEndpoint DPAPI: %v", err)
	}
	if ep.AccessToken != secret {
		t.Fatalf("expected decrypted token %q, got %q", secret, ep.AccessToken)
	}
}

func TestDiskCachePutGetEvictAndClear(t *testing.T) {
	root := t.TempDir()
	dc := NewDiskCache(root, 32)
	dc.artworkLimit = 100 // small test limit to exercise eviction cleanly

	payload1 := bytes.Repeat([]byte("A"), 60)
	payload2 := bytes.Repeat([]byte("B"), 60)
	if err := dc.Put("item-1-primary", "image/jpeg", payload1); err != nil {
		t.Fatalf("Put 1: %v", err)
	}
	time.Sleep(25 * time.Millisecond)
	if err := dc.Put("item-2-primary", "image/webp", payload2); err != nil {
		t.Fatalf("Put 2: %v", err)
	}

	stats := dc.Stats()
	if stats.ArtworkFiles != 1 || stats.ArtworkBytes < 60 || stats.ArtworkBytes > 100 {
		t.Fatalf("expected LRU eviction to one file within the configured quota, got %+v", stats)
	}
	if _, _, ok := dc.Get("item-1-primary"); ok {
		t.Fatal("expected oldest entry item-1-primary to be evicted")
	}
	got, ct, ok := dc.Get("item-2-primary")
	if !ok || ct != "image/webp" || !bytes.Equal(got, payload2) {
		t.Fatalf("unexpected hit for item-2: ok=%v ct=%q len=%d", ok, ct, len(got))
	}

	afterClear := dc.Clear("all")
	if afterClear.ArtworkFiles != 0 || afterClear.ArtworkBytes != 0 || afterClear.PlaybackFiles != 0 {
		t.Fatalf("expected empty cache after clear, got %+v", afterClear)
	}
}

func TestDefaultPreferencesShowCarouselDisabled(t *testing.T) {
	if DefaultPreferences().ShowCarousel {
		t.Fatal("expected DefaultPreferences().ShowCarousel to be false")
	}
}
