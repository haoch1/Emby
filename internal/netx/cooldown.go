package netx

import (
	"crypto/sha256"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

type originCooldown struct {
	status int
	until  time.Time
}

// All clients of a Manager share server-imposed waiting periods, even after a
// settings change. Pending requests fail immediately so a queue cannot pile up.
type cooldowns struct {
	mu       sync.Mutex
	origins  map[string]originCooldown
	rejected sync.Map // tokenScope -> struct{} for tokens refused by the JSON API
}

type tokenScope struct {
	origin string
	digest [32]byte
}

func originKey(u *url.URL) string {
	return strings.ToLower(u.Scheme) + "://" + net.JoinHostPort(strings.ToLower(u.Hostname()), effectivePort(u))
}

// AllowLoginToken permits a user-initiated login, including when the server
// issues the same token again. Other accounts and origin cooldowns are independent.
func (m *Manager) AllowLoginToken(address, token string) {
	if u, err := url.Parse(address); err == nil && token != "" {
		m.cooldowns.rejected.Delete(tokenScope{originKey(u), sha256.Sum256([]byte(token))})
	}
}

type cooldownTransport struct {
	base    http.RoundTripper
	state   *cooldowns
	authAPI bool
}

func (t cooldownTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	key := originKey(req.URL)
	state := t.state
	token := req.Header.Get("X-Emby-Token")
	var scope tokenScope
	if token != "" {
		scope = tokenScope{key, sha256.Sum256([]byte(token))}
		if _, refused := state.rejected.Load(scope); refused {
			return localStatus(req, http.StatusUnauthorized, nil), nil
		}
	}
	state.mu.Lock()
	entry := state.origins[key]
	if remaining := time.Until(entry.until); remaining > 0 {
		state.mu.Unlock()
		seconds := (remaining-1)/time.Second + 1
		return localStatus(req, entry.status, http.Header{"Retry-After": {strconv.FormatInt(int64(seconds), 10)}}), nil
	}
	delete(state.origins, key)
	state.mu.Unlock()
	resp, err := t.base.RoundTrip(req)
	if err == nil && t.authAPI && token != "" && resp.StatusCode == http.StatusUnauthorized {
		state.rejected.Store(scope, struct{}{})
	}
	if err != nil || (resp.StatusCode != http.StatusTooManyRequests && resp.StatusCode != http.StatusServiceUnavailable) {
		return resp, err
	}
	now := time.Now()
	value := strings.TrimSpace(resp.Header.Get("Retry-After"))
	until, dateErr := http.ParseTime(value)
	if seconds, err := strconv.ParseUint(value, 10, 63); err == nil {
		until = now.Add(time.Duration(min(seconds, uint64((1<<63-1)/time.Second))) * time.Second)
	} else if dateErr != nil && resp.StatusCode == http.StatusTooManyRequests {
		until = now.Add(30 * time.Second)
	}
	if until.After(now) {
		state.mu.Lock()
		if state.origins == nil {
			state.origins = make(map[string]originCooldown)
		}
		for origin, old := range state.origins {
			if !old.until.After(now) {
				delete(state.origins, origin)
			}
		}
		if until.After(state.origins[key].until) {
			state.origins[key] = originCooldown{resp.StatusCode, until}
		}
		state.mu.Unlock()
	}
	return resp, nil
}

func localStatus(req *http.Request, code int, headers http.Header) *http.Response {
	if req.Body != nil {
		_ = req.Body.Close()
	}
	return &http.Response{Request: req, StatusCode: code, Status: fmt.Sprintf("%d %s", code, http.StatusText(code)), Header: headers, Body: http.NoBody}
}
