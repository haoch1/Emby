package appupdate

import (
	"bytes"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
)

func TestPublicLatestFallbackPinsVerifiedRelease(t *testing.T) {
	public, private, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	archive := fixturePortableZIP(t, makePE())
	data, err := BuildPortableManifest("haoch1/Emby", "0.3.0", private, bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		t.Fatal(err)
	}
	for _, network := range []bool{false, true} {
		var requests []string
		provider := newGitHubProvider("haoch1/emby", public, roundTrip(func(r *http.Request) (*http.Response, error) {
			step := r.URL.Host + r.URL.Path
			requests = append(requests, step)
			switch step {
			case "api.github.com/repos/haoch1/emby/releases/latest":
				if network {
					return nil, errors.New("API connection unavailable")
				}
				return reply(http.StatusForbidden, nil), nil
			case "github.com/haoch1/emby/releases/latest/download/update-portable-v2.json":
				return redirectTo("https://github.com/haoch1/Emby/releases/download/v0.3.0/update-portable-v2.json"), nil
			case "github.com/haoch1/Emby/releases/download/v0.3.0/update-portable-v2.json":
				return redirectTo("https://release-assets.githubusercontent.com/file?sig=temporary"), nil
			case "release-assets.githubusercontent.com/file":
				return reply(http.StatusOK, data), nil
			case "github.com/haoch1/emby/releases/download/v0.3.0/Emby-windows-amd64-portable.zip":
				return reply(http.StatusOK, archive), nil
			default:
				t.Fatalf("unexpected request: %s", r.URL)
				return nil, nil
			}
		}))
		release, err := provider.Check(t.Context(), windowsRequest())
		if err != nil || release == nil || release.Version != "0.3.0" || release.Notes != "" || release.Metadata[assetTagMetadata] != "v0.3.0" {
			t.Fatalf("failed to verify public latest: %+v, %v", release, err)
		}
		if err := provider.Download(t.Context(), release, io.Discard, nil); err != nil {
			t.Fatal(err)
		}
		if want := []string{"api.github.com/repos/haoch1/emby/releases/latest", "github.com/haoch1/emby/releases/latest/download/update-portable-v2.json", "github.com/haoch1/Emby/releases/download/v0.3.0/update-portable-v2.json", "release-assets.githubusercontent.com/file", "github.com/haoch1/emby/releases/download/v0.3.0/Emby-windows-amd64-portable.zip"}; !slices.Equal(requests, want) {
			t.Fatalf("incorrect update chain: %v", requests)
		}
	}
}

func TestPublicFallbackRejectsInvalidChainAndManifest(t *testing.T) {
	public, private, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	archive := fixturePortableZIP(t, makePE())
	data, err := BuildPortableManifest("haoch1/Emby", "0.3.0", private, bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name, location string
		body           []byte
		status         int
		wantError      bool
	}{
		{name: "cross-repo", location: githubWeb + "/else/emby/releases/download/v0.3.0/update-portable-v2.json", wantError: true},
		{name: "prerelease", location: githubWeb + "/haoch1/emby/releases/download/v0.3.0-beta/update-portable-v2.json", wantError: true},
		{name: "cross-origin without pinned tag", location: "https://release-assets.githubusercontent.com/file", wantError: true},
		{name: "wrong asset", location: githubWeb + "/haoch1/emby/releases/download/v0.3.0/Emby-windows-amd64-portable.zip", wantError: true},
		{name: "missing tagged manifest", location: githubWeb + "/haoch1/emby/releases/download/v0.3.0/update-portable-v2.json", status: http.StatusNotFound, wantError: true},
		{name: "older tag", location: githubWeb + "/haoch1/emby/releases/download/v0.1.0/update-portable-v2.json", status: http.StatusOK},
		{name: "signed manifest from different tag", location: githubWeb + "/haoch1/emby/releases/download/v0.4.0/update-portable-v2.json", status: http.StatusOK, body: data, wantError: true},
		{name: "no public release", status: http.StatusNotFound, wantError: true},
		{name: "direct unpinned manifest", status: http.StatusOK, body: data, wantError: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			provider := newGitHubProvider("haoch1/emby", public, roundTrip(func(r *http.Request) (*http.Response, error) {
				switch r.URL.Host + r.URL.Path {
				case "api.github.com/repos/haoch1/emby/releases/latest":
					return reply(http.StatusTooManyRequests, nil), nil
				case "github.com/haoch1/emby/releases/latest/download/update-portable-v2.json":
					if test.location != "" {
						return redirectTo(test.location), nil
					}
					return reply(test.status, test.body), nil
				}
				if test.status == 0 || r.URL.String() != test.location {
					t.Fatalf("unexpected redirection: %s", r.URL)
				}
				return reply(test.status, test.body), nil
			}))
			if rel, err := provider.Check(t.Context(), windowsRequest()); rel != nil || (err != nil) != test.wantError {
				t.Fatalf("unexpected fallback check: %+v, %v", rel, err)
			}
		})
	}
}

func TestSuccessfulReleaseMetadataDoesNotFallBackOnSignatureFailure(t *testing.T) {
	var requests []string
	provider := newGitHubProvider("haoch1/emby", nil, roundTrip(func(r *http.Request) (*http.Response, error) {
		requests = append(requests, r.URL.Path)
		if r.URL.Host == "api.github.com" {
			data, err := json.Marshal(githubRelease{Tag: "v0.3.0", Assets: []githubAsset{
				{Name: PortableAsset, State: "uploaded", Size: 512},
				{Name: PortableManifestAsset, State: "uploaded", Size: 2},
			}})
			return reply(http.StatusOK, data), err
		}
		return reply(http.StatusOK, []byte("{}")), nil
	}))
	if rel, err := provider.Check(t.Context(), windowsRequest()); rel != nil || err == nil || len(requests) != 2 || strings.Contains(requests[1], "/latest/") {
		t.Fatalf("invalid regular release was masked by fallback: %+v, %v, %v", rel, err, requests)
	}
}

func TestAnonymous404DoesNotClaimUpToDate(t *testing.T) {
	provider := newGitHubProvider("haoch1/emby", nil, roundTrip(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host != "api.github.com" {
			t.Errorf("unexpected secondary lookup %s", r.URL)
		}
		return reply(http.StatusNotFound, nil), nil
	}))
	if release, err := provider.Check(t.Context(), windowsRequest()); release != nil || err == nil {
		t.Fatalf("private or unpublished release treated as current: %+v %v", release, err)
	}
}

func redirectTo(location string) *http.Response {
	response := reply(http.StatusFound, nil)
	response.Header.Set("Location", location)
	return response
}
