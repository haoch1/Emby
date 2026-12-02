package appupdate

import (
	"archive/zip"
	"bytes"
	"crypto/ed25519"
	"encoding/binary"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/updater"
)

type zipMember struct {
	path string
	data []byte
	mode os.FileMode
}

func fixturePortableZIP(t *testing.T, exe []byte, extra ...zipMember) []byte {
	t.Helper()
	dll := makePE()
	binary.LittleEndian.PutUint16(dll[64+22:], 0x2002)
	members := append([]zipMember{
		{"Emby/Emby.exe", exe, 0o600},
		{"Emby/runtime/libmpv-2.dll", dll, 0o600},
		{"Emby/runtime/LICENSES/LICENSE.LGPL", []byte("fixture license"), 0o600},
	}, extra...)
	var out bytes.Buffer
	z := zip.NewWriter(&out)
	for _, m := range members {
		h := &zip.FileHeader{Name: m.path, Method: zip.Deflate}
		h.SetMode(m.mode)
		w, err := z.CreateHeader(h)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(m.data); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func TestPortableManifestSignatureAndArchiveInventory(t *testing.T) {
	publicKey, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	zipBytes := fixturePortableZIP(t, makePE(), zipMember{"Emby/runtime/LICENSES/", nil, os.ModeDir | 0o755})
	size := int64(len(zipBytes))
	manifest, err := BuildPortableManifest("haoch1/Emby", "v0.3.0", key, bytes.NewReader(zipBytes), size)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := checkManifest(manifest, "haoch1/emby", "0.3.0", size, publicKey); err != nil {
		t.Fatal(err)
	}
	output := t.TempDir()
	if err := extractPortableArchive(bytes.NewReader(zipBytes), size, output); err != nil {
		t.Fatal(err)
	}
	actual, err := os.ReadFile(filepath.Join(output, "Emby", "runtime", "LICENSES", "LICENSE.LGPL"))
	if err != nil || string(actual) != "fixture license" {
		t.Fatalf("missing license: %q %v", actual, err)
	}

	for _, test := range []zipMember{
		{"Emby/data/config.json", nil, 0o600},
		{"Emby/runtime/shaders/README.md", nil, 0o600},
		{"Emby/runtime/../data/file", nil, 0o600},
		{"Emby/runtime/..\\file", nil, 0o600},
		{"Emby/runtime/libmpv-2.dll:stream", nil, 0o600},
		{"Emby/runtime/LICENSES/NUL.txt", nil, 0o600},
		{"Emby/runtime/LICENSES/license.lgpl", nil, 0o600},
		{"Emby/runtime/LICENSES/LICENSE.LGPL", []byte("duplicate"), 0o600},
		{"Emby/runtime/LICENSES/LICENSE.LGPL", []byte("../../data/secret"), os.ModeSymlink | 0o777},
		{"Emby/Emby.exe/", nil, os.ModeDir | 0o755},
	} {
		t.Run(test.path, func(t *testing.T) {
			bad := fixturePortableZIP(t, makePE(), test)
			if _, err := BuildPortableManifest("haoch1/Emby", "0.3.0", key, bytes.NewReader(bad), int64(len(bad))); err == nil {
				t.Fatal("signed a disallowed portable entry")
			}
		})
	}
}

func fixturePortableUpdater(t *testing.T, archive []byte) *updater.Updater {
	t.Helper()
	publicKey, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	sidecar, err := BuildPortableManifest("haoch1/Emby", "v0.3.0", key, bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		t.Fatal(err)
	}
	metadata, err := json.Marshal(githubRelease{Tag: "v0.3.0", Assets: []githubAsset{
		{Name: PortableAsset, State: "uploaded", Size: int64(len(archive))},
		{Name: PortableManifestAsset, State: "uploaded", Size: int64(len(sidecar))},
	}})
	if err != nil {
		t.Fatal(err)
	}
	provider := newGitHubProvider("haoch1/emby", publicKey, roundTrip(func(req *http.Request) (*http.Response, error) {
		switch filepath.Base(req.URL.Path) {
		case "latest":
			return reply(http.StatusOK, metadata), nil
		case PortableManifestAsset:
			return reply(http.StatusOK, sidecar), nil
		case PortableAsset:
			return reply(http.StatusOK, archive), nil
		default:
			return reply(http.StatusNotFound, nil), nil
		}
	}))
	u := updater.New(&silentHost{})
	err = u.Init(updater.Config{CurrentVersion: "0.2.0", Platform: "windows", Arch: "amd64",
		Window: updater.WindowNone, PublicKey: publicKey, Providers: []updater.Provider{provider}})
	if err != nil {
		t.Fatal(err)
	}
	release, err := u.Check(t.Context())
	if err != nil || release == nil || release.Artifact.Filetype != "zip" {
		t.Fatalf("portable release: %+v, %v", release, err)
	}
	return u
}

func TestWailsRetainsVerifiedPortableZIPForEmbyHelper(t *testing.T) {
	archive := fixturePortableZIP(t, makePE())
	u := fixturePortableUpdater(t, archive)
	if err := u.DownloadAndInstall(t.Context()); err != nil {
		t.Fatal(err)
	}
	staged := u.DownloadedPath()
	if filepath.Base(staged) != portableStagedAsset {
		t.Fatalf("unexpected staged path %q", staged)
	}
	t.Cleanup(func() { _ = os.RemoveAll(filepath.Dir(staged)) })
	f, err := os.Open(staged)
	if err != nil {
		t.Fatal(err)
	}
	got, err := io.ReadAll(f)
	_ = f.Close()
	if err != nil || !bytes.Equal(got, archive) {
		t.Fatal("Wails did not preserve the authenticated archive")
	}
}
