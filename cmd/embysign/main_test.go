package main

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"

	"emby/internal/appupdate"
)

func TestSignPackagedPortableRelease(t *testing.T) {
	artifact := os.Getenv("EMBY_TEST_PORTABLE_ZIP")
	if artifact == "" {
		t.Skip("set EMBY_TEST_PORTABLE_ZIP to a built portable archive")
	}
	public, private, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	defer clear(private)
	t.Setenv("EMBY_UPDATE_SIGNING_SEED", base64.StdEncoding.EncodeToString(private[:ed25519.SeedSize]))
	dir := t.TempDir()
	publicPath, manifestPath := filepath.Join(dir, "public.txt"), filepath.Join(dir, appupdate.PortableManifestAsset)
	if err := os.WriteFile(publicPath, []byte(base64.StdEncoding.EncodeToString(public)), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"sign-env", publicPath, "haoch1/Emby", "1.2.3", artifact, manifestPath}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	var m struct {
		Asset, Version, SHA256, ArtifactSignature string
		Size                                      int64
		Schema                                    int
	}
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(artifact)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	hash := sha256.New()
	size, err := io.Copy(hash, f)
	if err != nil {
		t.Fatal(err)
	}
	signature, _ := base64.StdEncoding.DecodeString(m.ArtifactSignature)
	if m.Schema != 2 || m.Asset != appupdate.PortableAsset || m.Version != "1.2.3" || m.Size != size ||
		m.SHA256 != hex.EncodeToString(hash.Sum(nil)) || !ed25519.Verify(public, hash.Sum(nil), signature) {
		t.Fatal("portable manifest was not signed for the exact artifact bytes")
	}
}
