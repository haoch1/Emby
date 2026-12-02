package appupdate

import (
	"bytes"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/updater"
)

func TestConfigRequiresPinnedPublicKey(t *testing.T) {
	public, _, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"", "garbage", base64.StdEncoding.EncodeToString(public[:15])} {
		if _, err := PortableConfig("haoch1/Emby", "0.2.0", bad); err == nil {
			t.Error("accepted a missing or malformed trust root")
		}
	}
	cfg, err := PortableConfig("haoch1/Emby", "v0.2.0", base64.StdEncoding.EncodeToString(public))
	if err != nil || cfg.CurrentVersion != "0.2.0" || cfg.Window != updater.WindowNone || len(cfg.Providers) != 1 || !bytes.Equal(cfg.PublicKey, public) {
		t.Fatalf("unexpected updater configuration: %+v, %v", cfg, err)
	}
}

func TestReleaseManifestBindsVersionRepositoryAndPortableZIP(t *testing.T) {
	public, private, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	archive := fixturePortableZIP(t, makePE())
	data, err := BuildPortableManifest("haoch1/Emby", "v0.2.0", private, bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := BuildPortableManifest("haoch1/Emby", "vv0.2.0", private, bytes.NewReader(archive), int64(len(archive))); err == nil {
		t.Error("accepted an invalid version")
	}
	if _, err := BuildPortableManifest("haoch1/Emby", "0.2.0", private, bytes.NewReader(makePE()), int64(len(makePE()))); err == nil {
		t.Error("signed an executable as a portable archive")
	}
	if _, err := checkManifest(data, "haoch1/emby", "0.2.0", int64(len(archive)), public); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name    string
		repo    string
		version string
		size    int64
	}{
		{"relabel to a new version", "haoch1/emby", "0.3.0", int64(len(archive))},
		{"cross-project transplant", "another/emby", "0.2.0", int64(len(archive))},
		{"different asset size", "haoch1/emby", "0.2.0", int64(len(archive)) + 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, err := checkManifest(data, test.repo, test.version, test.size, public); err == nil {
				t.Fatal("accepted an out-of-scope manifest")
			}
		})
	}
	for _, mutate := range []func(*manifest){
		func(m *manifest) { m.Signature = "" },
		func(m *manifest) { m.SHA256 = strings.Repeat("a", 64) },
		func(m *manifest) { m.ArtifactSignature = "" },
	} {
		var changed manifest
		if err := json.Unmarshal(data, &changed); err != nil {
			t.Fatal(err)
		}
		mutate(&changed)
		modified, err := json.Marshal(changed)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := checkManifest(modified, "haoch1/emby", "0.2.0", int64(len(archive)), public); err == nil {
			t.Error("accepted a modified manifest")
		}
	}
	other, _, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := checkManifest(data, "haoch1/emby", "0.2.0", int64(len(archive)), other); err == nil {
		t.Error("accepted a different signing key")
	}
}

func TestOnlyPublishedStableReleaseAndExactAssets(t *testing.T) {
	for _, test := range []struct {
		name              string
		tag               string
		draft, prerelease bool
		assets            []githubAsset
		wantError         bool
	}{
		{name: "draft", tag: "v0.3.0", draft: true},
		{name: "prerelease", tag: "v0.3.0", prerelease: true},
		{name: "pre-release without flag", tag: "v0.3.0-beta.1"},
		{name: "same version", tag: "v0.2.0"},
		{name: "downgrade", tag: "v0.1.99"},
		{name: "legacy executable only", tag: "v0.3.0", assets: []githubAsset{{"emby.exe", "uploaded", 512}}, wantError: true},
		{name: "missing manifest", tag: "v0.3.0", assets: []githubAsset{{PortableAsset, "uploaded", 512}}, wantError: true},
		{name: "unuploaded asset", tag: "v0.3.0", assets: []githubAsset{{PortableAsset, "new", 512}}, wantError: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			body := githubRelease{Tag: test.tag, Draft: test.draft, Prerelease: test.prerelease, Assets: test.assets}
			data, err := json.Marshal(body)
			if err != nil {
				t.Fatal(err)
			}
			provider := newGitHubProvider("haoch1/emby", nil, roundTrip(func(request *http.Request) (*http.Response, error) {
				if request.URL.String() != githubAPI+"/repos/haoch1/emby/releases/latest" || request.Header.Get("Authorization") != "" {
					t.Fatalf("misdirected request: %s", request.URL)
				}
				return reply(http.StatusOK, data), nil
			}))
			release, err := provider.Check(t.Context(), windowsRequest())
			if release != nil || (err != nil) != test.wantError {
				t.Fatalf("unexpected release or error: %v, %v", release, err)
			}
		})
	}
}

func TestGitHubAssetRedirectZone(t *testing.T) {
	for _, target := range []string{
		"https://outside.test/file?secret=credential",
		"https://release-assets.githubusercontent.com.outside.test/file",
		"http://release-assets.githubusercontent.com/file",
		"https://release-assets.githubusercontent.com:8443/file",
		"https://user@release-assets.githubusercontent.com/file",
	} {
		t.Run(target, func(t *testing.T) {
			var requests int
			provider := newGitHubProvider("haoch1/emby", nil, roundTrip(func(request *http.Request) (*http.Response, error) {
				requests++
				response := reply(http.StatusFound, nil)
				response.Header.Set("Location", target)
				return response, nil
			}))
			_, err := provider.readManifest(t.Context(), "v0.3.0", 10)
			if err == nil || strings.Contains(err.Error(), "secret=credential") || requests != 1 {
				t.Fatalf("unsafe redirect accepted: %v after %d requests", err, requests)
			}
		})
	}
}

func TestWailsStagesOnlyVerifiedPortableZIP(t *testing.T) {
	for _, corrupt := range []bool{false, true} {
		t.Run(fmt.Sprintf("corrupt=%t", corrupt), func(t *testing.T) {
			public, private, err := ed25519.GenerateKey(nil)
			if err != nil {
				t.Fatal(err)
			}
			archive := fixturePortableZIP(t, makePE())
			manifestBytes, err := BuildPortableManifest("haoch1/Emby", "v0.3.0", private, bytes.NewReader(archive), int64(len(archive)))
			if err != nil {
				t.Fatal(err)
			}
			if corrupt {
				archive[len(archive)-1] ^= 1
			}
			releaseData, err := json.Marshal(githubRelease{
				Tag: "v0.3.0", Name: "测试更新", Assets: []githubAsset{
					{Name: PortableAsset, State: "uploaded", Size: int64(len(archive))},
					{Name: PortableManifestAsset, State: "uploaded", Size: int64(len(manifestBytes))},
				},
			})
			if err != nil {
				t.Fatal(err)
			}
			provider := newGitHubProvider("haoch1/emby", public, roundTrip(func(request *http.Request) (*http.Response, error) {
				switch request.URL.Host + request.URL.Path {
				case "api.github.com/repos/haoch1/emby/releases/latest":
					return reply(http.StatusOK, releaseData), nil
				case "github.com/haoch1/emby/releases/download/v0.3.0/update-portable-v2.json":
					return reply(http.StatusOK, manifestBytes), nil
				case "github.com/haoch1/emby/releases/download/v0.3.0/Emby-windows-amd64-portable.zip":
					response := reply(http.StatusFound, nil)
					response.Header.Set("Location", "https://release-assets.githubusercontent.com/download?sig=temporary")
					return response, nil
				case "release-assets.githubusercontent.com/download":
					if request.Header.Get("Referer") != "" || request.Header.Get("Authorization") != "" || request.URL.Query().Get("sig") != "temporary" {
						t.Fatal("redirected asset request included unexpected details")
					}
					return reply(http.StatusOK, archive), nil
				default:
					return nil, fmt.Errorf("unexpected test URL %s", request.URL)
				}
			}))
			u := updater.New(&silentHost{})
			if err := u.Init(updater.Config{CurrentVersion: "0.2.0", Platform: "windows", Arch: "amd64", Window: updater.WindowNone,
				PublicKey: public, Providers: []updater.Provider{provider}}); err != nil {
				t.Fatal(err)
			}
			release, err := u.Check(t.Context())
			if err != nil || release == nil || release.Version != "0.3.0" || u.State() != updater.StateAvailable {
				t.Fatalf("release did not pass pre-download checks: %+v, %v", release, err)
			}
			err = u.DownloadAndInstall(t.Context())
			path := u.DownloadedPath()
			if path != "" && filepath.Base(path) == portableStagedAsset && strings.HasPrefix(filepath.Base(filepath.Dir(path)), "wails-update-") {
				t.Cleanup(func() { _ = os.RemoveAll(filepath.Dir(path)) })
			}
			if corrupt {
				if err == nil || path != "" || u.State() != updater.StateError {
					t.Fatalf("corrupt media reached staging: %v, %q, %s", err, path, u.State())
				}
				return
			}
			if err != nil || u.State() != updater.StateReady || path == "" {
				t.Fatalf("verified archive not staged: %v, %q, %s", err, path, u.State())
			}
			actual, err := os.ReadFile(path)
			if err != nil || !bytes.Equal(actual, archive) {
				t.Fatalf("staged archive differs: %v", err)
			}
		})
	}
}

func windowsRequest() updater.CheckRequest {
	return updater.CheckRequest{CurrentVersion: "0.2.0", Platform: "windows", Arch: "amd64"}
}

func makePE() []byte {
	data := make([]byte, 512)
	copy(data, "MZ")
	binary.LittleEndian.PutUint32(data[60:64], 64)
	pe := data[64:]
	copy(pe, "PE\x00\x00")
	binary.LittleEndian.PutUint16(pe[4:6], 0x8664)
	binary.LittleEndian.PutUint16(pe[6:8], 1)
	binary.LittleEndian.PutUint16(pe[20:22], 0xf0)
	binary.LittleEndian.PutUint16(pe[22:24], 2)
	binary.LittleEndian.PutUint16(pe[24:26], 0x020b)
	return data
}

type roundTrip func(*http.Request) (*http.Response, error)

func (rt roundTrip) RoundTrip(request *http.Request) (*http.Response, error) { return rt(request) }

func reply(code int, body []byte) *http.Response {
	return &http.Response{StatusCode: code, Header: make(http.Header), ContentLength: int64(len(body)), Body: io.NopCloser(bytes.NewReader(body))}
}

type silentHost struct{}

func (*silentHost) Emit(string, ...any) bool                              { return false }
func (*silentHost) OnEvent(string, func(any)) func()                      { return func() {} }
func (*silentHost) OpenWindow(updater.WindowOptions) updater.WindowHandle { return nil }
func (*silentHost) Quit()                                                 {}
