// Package appupdate supplies signed GitHub Releases to the Wails Windows updater.
package appupdate

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/updater"
)

const (
	githubAPI           = "https://api.github.com"
	githubWeb           = "https://github.com"
	maxReleaseSize      = 1 << 20
	assetTagMetadata    = "github.release.tag"
	assetURLMetadata    = "github.release.url"
	portableStagedAsset = "Emby-portable.update"
)

// PortableConfig configures headless updates from signed portable releases.
// Use Restart with an updater initialized using this config.
func PortableConfig(repository, version, publicKeyBase64 string) (updater.Config, error) {
	repo, err := canonicalRepository(repository)
	if err != nil {
		return updater.Config{}, err
	}
	if _, ok := stableVersion(version); !ok {
		return updater.Config{}, errors.New("当前应用版本无法用于检查更新")
	}
	raw, err := decodeBase64(publicKeyBase64, ed25519.PublicKeySize)
	if err != nil {
		return updater.Config{}, errors.New("此构建缺少有效的更新签名公钥")
	}
	provider := newGitHubProvider(repo, ed25519.PublicKey(raw), nil)
	return updater.Config{
		CurrentVersion: strings.TrimPrefix(version, "v"),
		Providers:      []updater.Provider{provider},
		PublicKey:      slices.Clone(raw), Window: updater.WindowNone,
	}, nil
}

type githubProvider struct {
	repository string
	key        ed25519.PublicKey
	metadata   *http.Client
	assets     *http.Client
}

func newGitHubProvider(repository string, key ed25519.PublicKey, transport http.RoundTripper) *githubProvider {
	return &githubProvider{
		repository: repository,
		key:        slices.Clone(key),
		metadata: &http.Client{Transport: transport, Timeout: 20 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		}},
		assets: &http.Client{Transport: transport, Timeout: 5 * time.Minute, CheckRedirect: githubAssetRedirect},
	}
}

func githubAssetRedirect(next *http.Request, via []*http.Request) error {
	address := next.URL
	if len(via) >= 4 || address.Scheme != "https" || address.User != nil || address.Opaque != "" ||
		address.Fragment != "" || (address.Port() != "" && address.Port() != "443") {
		return http.ErrUseLastResponse
	}
	switch strings.ToLower(address.Hostname()) {
	case "release-assets.githubusercontent.com", "objects.githubusercontent.com":
		next.Header.Del("Referer")
		return nil
	default:
		return http.ErrUseLastResponse
	}
}

type githubRelease struct {
	Tag         string        `json:"tag_name"`
	Notes       string        `json:"body"`
	Name        string        `json:"name"`
	Draft       bool          `json:"draft"`
	Prerelease  bool          `json:"prerelease"`
	PublishedAt time.Time     `json:"published_at"`
	Assets      []githubAsset `json:"assets"`
}

type githubAsset struct {
	Name  string `json:"name"`
	State string `json:"state"`
	Size  int64  `json:"size"`
}

func (p *githubProvider) Name() string { return "github" }

func (p *githubProvider) Check(ctx context.Context, req updater.CheckRequest) (*updater.Release, error) {
	if req.Platform != "windows" || req.Arch != "amd64" {
		return nil, errors.New("自动更新仅适用于 Windows x64 版")
	}
	current, ok := stableVersion(req.CurrentVersion)
	if !ok {
		return nil, errors.New("当前应用版本无法用于检查更新")
	}
	address := githubAPI + "/repos/" + p.repository + "/releases/latest"
	metadata, err := p.request(ctx, p.metadata, address, "application/vnd.github+json")
	if err != nil {
		if ctx.Err() == nil {
			return p.checkPublicLatest(ctx, current)
		}
		return nil, err
	}
	defer metadata.Body.Close()
	if metadata.StatusCode == http.StatusNotFound {
		return nil, errors.New("GitHub 没有可匿名访问的稳定版发布")
	}
	if metadata.StatusCode != http.StatusOK {
		// Anonymous GitHub API denials are sometimes stripped of rate-limit
		// headers by intermediaries. The public path still requires signatures.
		if metadata.StatusCode == http.StatusForbidden || metadata.StatusCode == http.StatusTooManyRequests {
			return p.checkPublicLatest(ctx, current)
		}
		return nil, statusError(metadata)
	}
	data, err := readBounded(metadata, maxReleaseSize)
	if err != nil {
		return nil, err
	}
	var release githubRelease
	if err := json.Unmarshal(data, &release); err != nil {
		return nil, errors.New("GitHub 返回了无法读取的版本信息")
	}
	latest, ok := stableVersion(release.Tag)
	if release.Draft || release.Prerelease || !ok || slices.Compare(latest[:], current[:]) <= 0 {
		return nil, nil
	}
	asset, err := findAsset(release.Assets, PortableAsset, maxArtifactSize)
	if err != nil {
		return nil, err
	}
	sidecar, err := findAsset(release.Assets, PortableManifestAsset, maxManifestSize)
	if err != nil {
		return nil, err
	}
	signedData, err := p.readManifest(ctx, release.Tag, sidecar.Size)
	if err != nil {
		return nil, err
	}
	version := strings.TrimPrefix(release.Tag, "v")
	verification, err := checkManifest(signedData, p.repository, version, asset.Size, p.key)
	if err != nil {
		return nil, err
	}
	result := p.newRelease(release.Tag, asset.Size, verification)
	result.Name, result.Notes, result.PublishedAt = boundedText(release.Name, 160), boundedText(release.Notes, 4096), release.PublishedAt
	return result, nil
}

// The anonymous API quota can be shared by many installations behind one
// network. Public release assets have a separate download path. Require the
// first redirect to identify the precise stable tag in this repository before
// allowing the GitHub CDN hop or trusting the signed sidecar.
func (p *githubProvider) checkPublicLatest(ctx context.Context, current [3]uint64) (*updater.Release, error) {
	client := *p.assets
	var tag string
	client.CheckRedirect = func(next *http.Request, via []*http.Request) error {
		if len(via) == 1 {
			candidate := p.publicLatestTag(next.URL)
			if candidate == "" {
				return http.ErrUseLastResponse
			}
			tag = candidate
			next.Header.Del("Referer")
			return nil
		}
		if tag == "" {
			return http.ErrUseLastResponse
		}
		return githubAssetRedirect(next, via)
	}
	address := githubWeb + "/" + p.repository + "/releases/latest/download/" + PortableManifestAsset
	response, err := p.request(ctx, &client, address, "application/octet-stream")
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusNotFound && tag == "" {
		return nil, errors.New("GitHub 没有可匿名访问的稳定版发布")
	}
	if response.StatusCode != http.StatusOK {
		return nil, statusError(response)
	}
	if tag == "" {
		return nil, errors.New("GitHub 未返回可确认的稳定版标签")
	}
	latest, _ := stableVersion(tag)
	if slices.Compare(latest[:], current[:]) <= 0 {
		return nil, nil
	}
	data, err := readBounded(response, maxManifestSize)
	if err != nil {
		return nil, err
	}
	var sidecar manifest
	if err := json.Unmarshal(data, &sidecar); err != nil {
		return nil, errors.New("GitHub 返回了无法读取的更新描述")
	}
	verification, err := checkManifest(data, p.repository, strings.TrimPrefix(tag, "v"), sidecar.Size, p.key)
	if err != nil {
		return nil, err
	}
	return p.newRelease(tag, sidecar.Size, verification), nil
}

func (p *githubProvider) publicLatestTag(address *url.URL) string {
	if address.Scheme != "https" || !strings.EqualFold(address.Hostname(), "github.com") ||
		(address.Port() != "" && address.Port() != "443") || address.User != nil || address.Opaque != "" ||
		address.RawQuery != "" || address.ForceQuery || address.Fragment != "" || address.EscapedPath() != address.Path {
		return ""
	}
	parts := strings.Split(strings.TrimPrefix(address.Path, "/"), "/")
	if len(parts) != 6 || !strings.EqualFold(parts[0]+"/"+parts[1], p.repository) ||
		parts[2] != "releases" || parts[3] != "download" || parts[5] != PortableManifestAsset || !strings.HasPrefix(parts[4], "v") {
		return ""
	}
	if _, ok := stableVersion(parts[4]); !ok {
		return ""
	}
	return parts[4]
}

func (p *githubProvider) newRelease(tag string, size int64, verification *updater.Verification) *updater.Release {
	return &updater.Release{
		Version: strings.TrimPrefix(tag, "v"), Channel: "stable",
		// Wails keeps the verified ZIP staged for the portable helper.
		Artifact:     updater.Artifact{Filename: portableStagedAsset, Filetype: "zip", Size: size, Platform: "windows", Arch: "amd64"},
		Verification: verification,
		Metadata:     map[string]any{assetTagMetadata: tag, assetURLMetadata: githubWeb + "/" + p.repository + "/releases/tag/" + url.PathEscape(tag)},
	}
}

func findAsset(assets []githubAsset, name string, maxSize int64) (githubAsset, error) {
	var found githubAsset
	for _, asset := range assets {
		if asset.Name != name {
			continue
		}
		if found.Name != "" || asset.State != "uploaded" || asset.Size <= 0 || asset.Size > maxSize {
			return githubAsset{}, fmt.Errorf("GitHub 发布文件 %s 无效", name)
		}
		found = asset
	}
	if found.Name == "" {
		return githubAsset{}, fmt.Errorf("GitHub 发布缺少 %s", name)
	}
	return found, nil
}

func (p *githubProvider) readManifest(ctx context.Context, tag string, size int64) ([]byte, error) {
	response, err := p.request(ctx, p.assets, p.assetURL(tag, PortableManifestAsset), "application/octet-stream")
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, statusError(response)
	}
	data, err := readBounded(response, maxManifestSize)
	if err != nil {
		return nil, err
	}
	if int64(len(data)) != size {
		return nil, errors.New("更新描述文件的大小与发布不匹配")
	}
	return data, nil
}

func (p *githubProvider) Download(ctx context.Context, release *updater.Release, dst io.Writer, progress func(written, total int64)) error {
	if release == nil || release.Artifact.Filename != portableStagedAsset || release.Artifact.Filetype != "zip" ||
		release.Artifact.Platform != "windows" || release.Artifact.Arch != "amd64" || release.Verification == nil {
		return errors.New("更新文件未通过发布信息检查")
	}
	tag, _ := release.Metadata[assetTagMetadata].(string)
	size := release.Artifact.Size
	if _, ok := stableVersion(tag); !ok || strings.TrimPrefix(tag, "v") != release.Version || size <= 0 || size > maxArtifactSize {
		return errors.New("更新文件的发布信息无效")
	}
	response, err := p.request(ctx, p.assets, p.assetURL(tag, PortableAsset), "application/octet-stream")
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return statusError(response)
	}
	if response.ContentLength >= 0 && response.ContentLength != size {
		return errors.New("更新文件大小与签名描述不符")
	}
	writer := progressWriter{out: dst, total: size, progress: progress}
	written, err := io.Copy(&writer, io.LimitReader(response.Body, size+1))
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return errors.New("下载更新时连接中断或无法写入文件")
	}
	if written != size {
		return errors.New("更新文件大小与签名描述不符")
	}
	return nil
}

func (p *githubProvider) assetURL(tag, asset string) string {
	return githubWeb + "/" + p.repository + "/releases/download/" + url.PathEscape(tag) + "/" + asset
}

func (p *githubProvider) request(ctx context.Context, client *http.Client, address, accept string) (*http.Response, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, errors.New("无法建立 GitHub 更新请求")
	}
	request.Header.Set("Accept", accept)
	request.Header.Set("Accept-Encoding", "identity")
	request.Header.Set("User-Agent", "EmbyDesktop-Updater")
	if client == p.metadata {
		request.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	}
	response, err := client.Do(request)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, errors.New("无法连接 GitHub 更新服务")
	}
	return response, nil
}

func readBounded(response *http.Response, limit int64) ([]byte, error) {
	if response.ContentLength > limit {
		return nil, errors.New("GitHub 更新描述超过大小限制")
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, limit+1))
	if err != nil {
		return nil, errors.New("读取 GitHub 更新描述失败")
	}
	if int64(len(data)) > limit {
		return nil, errors.New("GitHub 更新描述超过大小限制")
	}
	return data, nil
}

func statusError(response *http.Response) error {
	if githubRateLimited(response) {
		return errors.New("GitHub 暂时限制了更新请求，请稍后再试")
	}
	return fmt.Errorf("GitHub 更新请求失败（HTTP %d）", response.StatusCode)
}

func githubRateLimited(response *http.Response) bool {
	return response.StatusCode == http.StatusTooManyRequests || (response.StatusCode == http.StatusForbidden &&
		(response.Header.Get("X-RateLimit-Remaining") == "0" || response.Header.Get("Retry-After") != ""))
}

func boundedText(value string, limit int) string {
	for index := range value {
		if index >= limit {
			return value[:index]
		}
	}
	return value
}

type progressWriter struct {
	out      io.Writer
	total    int64
	written  int64
	progress func(written, total int64)
}

func (w *progressWriter) Write(chunk []byte) (int, error) {
	n, err := w.out.Write(chunk)
	w.written += int64(n)
	if w.progress != nil {
		w.progress(w.written, w.total)
	}
	return n, err
}

var _ updater.Provider = (*githubProvider)(nil)
