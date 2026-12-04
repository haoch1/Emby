package gateway

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strings"

	"emby/internal/netx"
)

const maxHLSTargetBytes = 24 << 10
const maxHLSPlaylistBytes = 4 << 20

func (s *Server) hlsURL(token, target string) string {
	nonceSize := s.targetCipher.NonceSize()
	buf := make([]byte, nonceSize, nonceSize+len(target)+s.targetCipher.Overhead())
	_, _ = rand.Read(buf)
	sealed := s.targetCipher.Seal(buf, buf, []byte(target), []byte(token))
	return s.baseURL + "/s/" + token + "/hls/proxy?u=" + base64.RawURLEncoding.EncodeToString(sealed)
}

func (s *Server) hlsTarget(token, encoded string) (string, error) {
	if len(encoded) > maxHLSTargetBytes {
		return "", errors.New("HLS target is too long")
	}
	payload, err := base64.RawURLEncoding.DecodeString(encoded)
	size := s.targetCipher.NonceSize()
	if err != nil || len(payload) < size {
		return "", errors.New("invalid HLS target")
	}
	raw, err := s.targetCipher.Open(nil, payload[:size], payload[size:], []byte(token))
	if err != nil {
		return "", errors.New("invalid HLS target")
	}
	u, err := parseHTTPURL(string(raw))
	if err != nil {
		return "", err
	}
	return u.String(), nil
}

func parseHTTPURL(target string) (*url.URL, error) {
	u, err := url.Parse(strings.TrimSpace(target))
	if err != nil || u.Hostname() == "" || u.User != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return nil, errors.New("expected an HTTP or HTTPS stream URL")
	}
	return u, nil
}

func (s *Server) serveProxy(w http.ResponseWriter, r *http.Request, sess *activeSession, target string) {
	targetURL, err := parseHTTPURL(target)
	if err != nil {
		http.Error(w, "invalid stream URL", http.StatusBadGateway)
		return
	}
	req, err := http.NewRequestWithContext(r.Context(), r.Method, targetURL.String(), nil)
	if err != nil {
		http.Error(w, "invalid stream request", http.StatusBadGateway)
		return
	}
	req.Header = proxyHeaders(sess, targetURL)
	if target != sess.plan.UpstreamURL && !playlistPath(targetURL) {
		copyRequestRange(req.Header, r.Header)
	}
	client := s.netMgr.MediaClient()
	resp, err := client.Do(req)
	if err != nil {
		http.Error(w, "stream upstream unavailable", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	s.serveMediaResponse(w, r, sess, targetURL, resp)
}

// A static Emby route can redirect to an HLS URL, including extensionless
// CDN paths. Handle the final upstream representation on both gateway routes.
func (s *Server) serveMediaResponse(w http.ResponseWriter, r *http.Request, sess *activeSession, targetURL *url.URL, resp *http.Response) {
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusPartialContent {
		forwardResponse(w, r, resp, resp.Body)
		return
	}
	finalURL := targetURL
	if resp.Request != nil && resp.Request.URL != nil {
		finalURL = resp.Request.URL
	}
	isPlaylist := playlistPath(finalURL) || playlistContentType(resp.Header.Get("Content-Type")) ||
		(sess.plan.IsHLS && targetURL.String() == sess.plan.UpstreamURL)
	if r.Method == http.MethodHead {
		if isPlaylist {
			w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
			w.WriteHeader(http.StatusOK)
		} else {
			forwardResponse(w, r, resp, resp.Body)
		}
		return
	}
	if !isPlaylist {
		forwardResponse(w, r, resp, resp.Body)
		return
	}
	payload, err := io.ReadAll(io.LimitReader(resp.Body, maxHLSPlaylistBytes+1))
	if err != nil || len(payload) > maxHLSPlaylistBytes {
		http.Error(w, "invalid HLS playlist", http.StatusBadGateway)
		return
	}
	if resp.StatusCode == http.StatusPartialContent && resp.Header.Get("Content-Range") != fmt.Sprintf("bytes 0-%d/%d", len(payload)-1, len(payload)) {
		// A static Emby URL may first reveal that it is a playlist in a
		// ranged response. Only a complete manifest can be safely rewritten.
		if resp.Request == nil || resp.Request.Header.Get("Range") == "" {
			http.Error(w, "incomplete HLS playlist", http.StatusBadGateway)
			return
		}
		resp.Body.Close()
		full := resp.Request.Clone(r.Context())
		full.Header.Del("Range")
		full.Header.Del("If-Range")
		retry, err := s.netMgr.MediaClient().Do(full)
		if err != nil {
			http.Error(w, "upstream playlist unavailable", http.StatusBadGateway)
			return
		}
		defer retry.Body.Close()
		s.serveMediaResponse(w, r, sess, full.URL, retry)
		return
	}
	source := strings.TrimPrefix(string(payload), "\ufeff")
	if !strings.HasPrefix(source, "#EXTM3U") {
		http.Error(w, "invalid HLS playlist", http.StatusBadGateway)
		return
	}
	playlist := s.rewritePlaylist(source, finalURL, sess.token)
	w.Header().Set("Content-Type", "application/vnd.apple.mpegurl; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = io.WriteString(w, playlist)
}

func proxyHeaders(sess *activeSession, target *url.URL) http.Header {
	if netx.SameOrigin(sess.origin, target) {
		return netx.CloneSameOriginHeaders(sess.plan.Headers, sess.origin, target)
	}
	headers := make(http.Header)
	// User-Agent is also needed by CDN hosts. Credentials and arbitrary headers are origin-bound.
	if value := sess.plan.Headers.Get("User-Agent"); value != "" {
		headers.Set("User-Agent", value)
	}
	return headers
}

func playlistPath(u *url.URL) bool {
	extension := strings.ToLower(path.Ext(u.Path))
	return extension == ".m3u8" || extension == ".m3u"
}

func playlistContentType(contentType string) bool {
	return strings.Contains(strings.ToLower(contentType), "mpegurl")
}

var uriAttribute = regexp.MustCompile(`\bURI="[^"]+"`)

func (s *Server) rewritePlaylist(playlist string, base *url.URL, token string) string {
	toProxy := func(raw string) string {
		u, err := url.Parse(raw)
		if err != nil {
			return s.baseURL + "/s/" + token + "/invalid"
		}
		target := base.ResolveReference(u)
		if _, err := parseHTTPURL(target.String()); err != nil {
			return s.baseURL + "/s/" + token + "/invalid"
		}
		return s.hlsURL(token, target.String())
	}
	lines := strings.Split(strings.ReplaceAll(playlist, "\r\n", "\n"), "\n")
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if !strings.HasPrefix(trimmed, "#") {
			lines[i] = toProxy(trimmed)
			continue
		}
		if !strings.HasPrefix(trimmed, "#EXT-X-") || !strings.Contains(line, `URI="`) {
			continue
		}
		lines[i] = uriAttribute.ReplaceAllStringFunc(line, func(attribute string) string {
			return `URI="` + toProxy(attribute[5:len(attribute)-1]) + `"`
		})
	}
	return strings.Join(lines, "\n")
}
