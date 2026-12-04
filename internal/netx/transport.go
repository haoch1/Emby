// Package netx manages outbound HTTP, scoped redirect caching, and range prefetching.
package netx

import (
	"crypto/sha256"
	"crypto/tls"
	"errors"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/mattn/go-ieproxy"
)

// DefaultUserAgent identifies outbound HTTP requests cleanly without Go-http-client fingerprints.
var DefaultUserAgent = "EmbyDesktop/1.0.0 (Windows NT 10.0; Win64; x64)"

// Policy configures outbound HTTP transport and streaming behavior.
type Policy struct {
	ProxyMode        string // "system", "direct", "custom"
	ProxyURL         string
	IgnoreTLS        bool
	Enable302Cache   bool
	TurboEnabled     bool
	TurboConcurrency int // 0 when disabled, clamped to [1, 8] when enabled
}

// Normalize returns a bounded Policy with sensible defaults.
func (p Policy) Normalize() Policy {
	mode := strings.ToLower(strings.TrimSpace(p.ProxyMode))
	switch mode {
	case "direct", "custom", "system":
	default:
		mode = "system"
	}
	p.ProxyMode = mode
	p.ProxyURL = strings.TrimSpace(p.ProxyURL)
	if !p.TurboEnabled {
		p.TurboConcurrency = 0
	} else {
		if p.TurboConcurrency <= 0 {
			p.TurboConcurrency = 1
		}
		if p.TurboConcurrency > 8 {
			p.TurboConcurrency = 8
		}
	}
	return p
}

type userAgentTransport struct {
	base http.RoundTripper
}

func (t userAgentTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Header.Get("User-Agent") == "" {
		clone := req.Clone(req.Context())
		clone.Header.Set("User-Agent", DefaultUserAgent)
		req = clone
	}
	return t.base.RoundTrip(req)
}

// Manager owns hot-swappable HTTP clients, 302 redirect cache, and range prefetcher.
type Manager struct {
	cooldowns         cooldowns
	mu                sync.RWMutex
	policy            Policy
	transport         *http.Transport
	externalTransport *http.Transport
	apiClient         *http.Client
	mediaClient       *http.Client
	externalClient    *http.Client
	redirects         *RedirectCache
	prefetch          *RangePrefetcher
}

// NewManager initializes a Manager with the provided policy.
func NewManager(p Policy) *Manager {
	m := &Manager{
		redirects: NewRedirectCache(true),
		prefetch:  NewRangePrefetcher(false, 1),
	}
	m.Apply(p)
	return m
}

// Apply hot-swaps the transport policy across all shared HTTP clients.
func (m *Manager) Apply(raw Policy) {
	p := raw.Normalize()
	m.mu.Lock()
	defer m.mu.Unlock()
	previous := m.policy
	transportChanged := m.transport == nil || previous.ProxyMode != p.ProxyMode ||
		(p.ProxyMode == "custom" && previous.ProxyURL != p.ProxyURL) || previous.IgnoreTLS != p.IgnoreTLS
	if m.transport == nil || previous.Enable302Cache != p.Enable302Cache {
		m.redirects.SetEnabled(p.Enable302Cache)
	}
	if m.transport == nil || previous.TurboEnabled != p.TurboEnabled || previous.TurboConcurrency != p.TurboConcurrency {
		m.prefetch.Configure(p.TurboEnabled, p.TurboConcurrency)
	}
	m.policy = p
	if !transportChanged {
		return
	}
	if m.transport != nil {
		m.redirects.Clear()
		m.prefetch.Clear()
	}
	tr := buildTransport(p)
	wrapped := cooldownTransport{base: userAgentTransport{base: tr}, state: &m.cooldowns}
	externalTr := tr
	if p.IgnoreTLS {
		publicPolicy := p
		publicPolicy.IgnoreTLS = false
		externalTr = buildTransport(publicPolicy)
	}

	api := &http.Client{
		Transport:     cooldownTransport{base: userAgentTransport{base: tr}, state: &m.cooldowns, authAPI: true},
		Timeout:       25 * time.Second,
		CheckRedirect: sameOriginRedirect,
	}
	media := &http.Client{
		Transport:     wrapped,
		Timeout:       0, // streaming connections remain open across seeks
		CheckRedirect: stripCrossOriginRedirect,
	}
	ext := &http.Client{
		Transport:     cooldownTransport{base: userAgentTransport{base: externalTr}, state: &m.cooldowns},
		Timeout:       25 * time.Second,
		CheckRedirect: stripCrossOriginRedirect,
	}

	oldTr := m.transport
	oldExternal := m.externalTransport
	m.externalTransport = externalTr
	m.transport = tr
	m.apiClient = api
	m.mediaClient = media
	m.externalClient = ext

	if oldTr != nil && oldTr != tr {
		oldTr.CloseIdleConnections()
	}
	if oldExternal != nil && oldExternal != oldTr {
		oldExternal.CloseIdleConnections()
	}
}

// Policy returns the active normalized network policy.
func (m *Manager) Policy() Policy {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.policy
}

// APIClient returns an HTTP client for Emby/Jellyfin JSON API calls (never leaks auth cross-origin).
func (m *Manager) APIClient() *http.Client {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.apiClient
}

// MediaClient returns a zero-timeout HTTP client for media range streaming.
func (m *Manager) MediaClient() *http.Client {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.mediaClient
}

// ExternalClient returns an HTTP client for danmaku providers.
func (m *Manager) ExternalClient() *http.Client {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.externalClient
}

// Redirects returns the shared 302 CDN redirect cache.
func (m *Manager) Redirects() *RedirectCache { return m.redirects }

// Prefetcher returns the shared concurrent multi-range prefetcher.
func (m *Manager) Prefetcher() *RangePrefetcher { return m.prefetch }

// CloseIdle closes idle keep-alive connections across the active transport.
func (m *Manager) CloseIdle() {
	m.mu.RLock()
	tr := m.transport
	ext := m.externalTransport
	m.mu.RUnlock()
	if tr != nil {
		tr.CloseIdleConnections()
	}
	if ext != nil && ext != tr {
		ext.CloseIdleConnections()
	}
}

func buildTransport(p Policy) *http.Transport {
	dialer := &net.Dialer{
		Timeout:   10 * time.Second,
		KeepAlive: 30 * time.Second,
	}
	var proxyFn func(*http.Request) (*url.URL, error)
	switch p.ProxyMode {
	case "direct":
		proxyFn = nil
	case "custom":
		if u, err := url.Parse(p.ProxyURL); err == nil && (u.Scheme == "http" || u.Scheme == "https" || u.Scheme == "socks5" || u.Scheme == "socks5h") && u.Host != "" {
			proxyFn = http.ProxyURL(u)
		} else {
			proxyFn = func(*http.Request) (*url.URL, error) {
				return nil, errors.New("自定义代理地址无效，请检查网络设置")
			}
		}
	default:
		systemProxy := ieproxy.GetProxyFunc()
		proxyFn = func(req *http.Request) (*url.URL, error) {
			host := req.URL.Hostname()
			if strings.EqualFold(host, "localhost") || net.ParseIP(host).IsLoopback() {
				return nil, nil
			}
			proxy, err := systemProxy(req)
			if proxy != nil && proxy.Scheme == "" {
				copyURL := *proxy
				copyURL.Scheme = "http"
				return &copyURL, err
			}
			return proxy, err
		}
	}

	return &http.Transport{
		Proxy:                 proxyFn,
		DialContext:           dialer.DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          128,
		MaxIdleConnsPerHost:   32,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
		ResponseHeaderTimeout: 15 * time.Second,
		TLSClientConfig: &tls.Config{
			MinVersion:         tls.VersionTLS12,
			InsecureSkipVerify: p.IgnoreTLS, //nolint:gosec // user-controlled self-signed NAS option
		},
	}
}

// SameOrigin reports whether two URLs share scheme, hostname, and effective port.
func SameOrigin(a, b *url.URL) bool {
	if a == nil || b == nil {
		return false
	}
	if !strings.EqualFold(a.Scheme, b.Scheme) {
		return false
	}
	if !strings.EqualFold(a.Hostname(), b.Hostname()) {
		return false
	}
	return effectivePort(a) == effectivePort(b)
}

func effectivePort(u *url.URL) string {
	if port := u.Port(); port != "" {
		return port
	}
	switch strings.ToLower(u.Scheme) {
	case "https":
		return "443"
	case "http":
		return "80"
	default:
		return ""
	}
}

// StripSensitiveHeaders removes auth, cookie, and referer headers when crossing origins.
func StripSensitiveHeaders(h http.Header) {
	if h == nil {
		return
	}
	for key := range h {
		if isSensitiveHeader(key) {
			delete(h, key)
		}
	}
}

// CloneSameOriginHeaders copies headers only if initial and current URLs share origin.
func CloneSameOriginHeaders(src http.Header, initial, current *url.URL) http.Header {
	out := make(http.Header)
	same := SameOrigin(initial, current)
	for k, vals := range src {
		if !same && isSensitiveHeader(k) {
			continue
		}
		cp := make([]string, len(vals))
		copy(cp, vals)
		out[k] = cp
	}
	return out
}

func isSensitiveHeader(name string) bool {
	switch strings.ToLower(http.CanonicalHeaderKey(name)) {
	case "x-emby-token", "x-emby-authorization", "x-mediabrowser-token", "x-jellyfin-token", "x-api-key",
		"x-appid", "x-timestamp", "x-signature", "authorization", "proxy-authorization", "cookie", "referer":
		return true
	default:
		return false
	}
}

func sameOriginRedirect(req *http.Request, via []*http.Request) error {
	if len(via) >= 8 || req.URL.User != nil {
		return http.ErrUseLastResponse
	}
	if len(via) > 0 && !SameOrigin(via[0].URL, req.URL) {
		return http.ErrUseLastResponse
	}
	return nil
}

func stripCrossOriginRedirect(req *http.Request, via []*http.Request) error {
	if len(via) >= 8 || req.URL.User != nil {
		return http.ErrUseLastResponse
	}
	for _, previous := range via {
		if !SameOrigin(previous.URL, req.URL) {
			StripSensitiveHeaders(req.Header)
			break
		}
	}
	return nil
}
func headerScope(headers http.Header) [32]byte {
	if len(headers) == 0 {
		return [32]byte{}
	}
	hash := sha256.New()
	_ = headers.Write(hash)
	var scope [32]byte
	copy(scope[:], hash.Sum(nil))
	return scope
}
