// Package gateway exposes token-gated playback and subtitle URLs on loopback.
package gateway

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"emby/internal/media"
	"emby/internal/netx"
)

type RegisteredSession struct {
	Token           string
	IsHLS           bool
	StreamURL       string
	RawSubtitleURLs map[int]string
}

type subtitleTiming struct{ offset, scale float64 }

type activeSession struct {
	token       string
	plan        media.PlaybackPlan
	tcMode      string
	origin      *url.URL
	ctx         context.Context
	cancel      context.CancelFunc
	mu          sync.Mutex
	rawCache    map[int][]byte
	localTracks map[int]media.UpstreamSubtitle
	localBytes  int
	timing      map[int]subtitleTiming
}

type Server struct {
	netMgr       *netx.Manager
	httpSrv      *http.Server
	baseURL      string
	targetCipher cipher.AEAD

	mu       sync.RWMutex
	sessions map[string]*activeSession
	closed   bool
}

// Start binds an ephemeral loopback port and begins serving registered sessions.
func Start(netMgr *netx.Manager) (*Server, error) {
	if netMgr == nil {
		netMgr = netx.NewManager(netx.Policy{})
	}
	var key [32]byte
	if _, err := rand.Read(key[:]); err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return nil, err
	}
	targetCipher, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("listen loopback gateway: %w", err)
	}
	s := &Server{
		netMgr: netMgr, baseURL: "http://" + ln.Addr().String(), targetCipher: targetCipher,
		sessions: make(map[string]*activeSession),
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/s/", s.handleSessionRoute)
	mux.HandleFunc("/sub/", s.handleSubtitleRoute)
	s.httpSrv = &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go func() { _ = s.httpSrv.Serve(ln) }()
	return s, nil
}

func (s *Server) Close() {
	if s == nil {
		return
	}
	s.mu.Lock()
	s.closed = true
	for _, sess := range s.sessions {
		sess.cancel()
	}
	clear(s.sessions)
	s.mu.Unlock()
	_ = s.httpSrv.Close()
}

func (s *Server) BaseURL() string { return s.baseURL }

// Register exposes an Emby/Jellyfin playback plan.
func (s *Server) Register(plan media.PlaybackPlan, tcMode string) RegisteredSession {
	if _, err := parseHTTPURL(plan.UpstreamURL); err != nil {
		return RegisteredSession{}
	}
	var raw [16]byte
	_, _ = rand.Read(raw[:])
	token := hex.EncodeToString(raw[:])
	plan.Headers = plan.Headers.Clone()
	plan.MediaStreams = slices.Clone(plan.MediaStreams)
	plan.Subtitles = slices.Clone(plan.Subtitles)
	for i := range plan.Subtitles {
		plan.Subtitles[i].Headers = plan.Subtitles[i].Headers.Clone()
	}
	origin := plan.HeaderOrigin
	if origin == "" {
		origin = plan.UpstreamURL
	}
	originURL, _ := url.Parse(origin)
	ctx, cancel := context.WithCancel(context.Background())
	sess := &activeSession{
		token: token, plan: plan, origin: originURL, tcMode: tcMode,
		ctx: ctx, cancel: cancel, rawCache: make(map[int][]byte),
		localTracks: make(map[int]media.UpstreamSubtitle), timing: make(map[int]subtitleTiming),
	}
	s.mu.Lock()
	if s.closed {
		cancel()
		s.mu.Unlock()
		return RegisteredSession{}
	}
	s.sessions[token] = sess
	s.mu.Unlock()

	root := s.baseURL + "/s/" + token
	reg := RegisteredSession{Token: token, IsHLS: plan.IsHLS, StreamURL: root + "/stream", RawSubtitleURLs: make(map[int]string)}
	if plan.IsHLS {
		reg.StreamURL = s.hlsURL(token, plan.UpstreamURL)
	}
	for _, sub := range plan.Subtitles {
		reg.RawSubtitleURLs[sub.Index] = s.rawSubtitleURL(token, sub.Index)
	}
	return reg
}

func (s *Server) Unregister(token string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if sess := s.sessions[token]; sess != nil {
		delete(s.sessions, token)
		sess.cancel()
	}
}

func (s *Server) getSession(token string) (*activeSession, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	sess, ok := s.sessions[token]
	return sess, ok
}

func (s *Server) handleSessionRoute(w http.ResponseWriter, r *http.Request) {
	if !allowRead(w, r) {
		return
	}
	token, action, ok := strings.Cut(strings.TrimPrefix(r.URL.Path, "/s/"), "/")
	sess, exists := s.getSession(token)
	if !ok || !exists {
		http.NotFound(w, r)
		return
	}
	ctx, cancel := requestContext(r.Context(), sess)
	defer cancel()
	r = r.WithContext(ctx)
	switch {
	case action == "stream":
		s.serveStream(w, r, sess)
	case action == "hls/proxy":
		target, err := s.hlsTarget(sess.token, r.URL.Query().Get("u"))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		s.serveProxy(w, r, sess, target)
	default:
		http.NotFound(w, r)
	}
}

func requestContext(ctx context.Context, sess *activeSession) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(ctx)
	if sess.ctx.Err() != nil {
		cancel()
		return ctx, cancel
	}
	stop := context.AfterFunc(sess.ctx, cancel)
	return ctx, func() { stop(); cancel() }
}

func (s *Server) serveStream(w http.ResponseWriter, r *http.Request, sess *activeSession) {
	client := s.netMgr.MediaClient()
	initialURL, err := parseHTTPURL(sess.plan.UpstreamURL)
	if err != nil {
		http.Error(w, "invalid upstream media URL", http.StatusBadGateway)
		return
	}
	initialHeaders := netx.CloneSameOriginHeaders(sess.plan.Headers, sess.origin, initialURL)
	resolved := netx.ResolvedTarget{FinalURL: sess.plan.UpstreamURL, ContentLength: -1}
	if s.netMgr.Redirects().Enabled() || s.netMgr.Prefetcher().Enabled() {
		var rerr error
		resolved, rerr = s.netMgr.Redirects().Resolve(r.Context(), client, sess.plan.UpstreamURL, initialHeaders)
		if rerr != nil {
			http.Error(w, "upstream unavailable", http.StatusBadGateway)
			return
		}
		if resolved.StatusCode < 200 || resolved.StatusCode >= 300 {
			if resolved.RetryAfter != "" {
				w.Header().Set("Retry-After", resolved.RetryAfter)
			}
			w.WriteHeader(resolved.StatusCode)
			return
		}
	}
	targetURL, _ := url.Parse(resolved.FinalURL)
	headers := netx.CloneSameOriginHeaders(initialHeaders, initialURL, targetURL)
	if resolved.CrossOrigin {
		netx.StripSensitiveHeaders(headers)
	}
	headers.Set("Accept-Encoding", "identity")
	isPlaylist := playlistPath(targetURL) || playlistContentType(resolved.ContentType)
	rangeHeader := r.Header.Get("Range")
	start, end, valid := parseByteRange(rangeHeader, resolved.ContentLength)
	if !isPlaylist && r.Method == http.MethodGet && r.Header.Get("If-Range") == "" && valid &&
		resolved.AcceptRanges && s.netMgr.Prefetcher().Enabled() {
		writer := &rangeWriter{ResponseWriter: w, start: start, end: end, total: resolved.ContentLength,
			contentType: mimeForContainer(sess.plan.Version.Container)}
		err := s.netMgr.Prefetcher().StreamSessionRange(r.Context(), client, sess.token, resolved.FinalURL, headers, start, end, resolved.ContentLength, writer)
		if err == nil && writer.started {
			return
		}
		// A seek or playback close cancels the local request context; keep the
		// cached 302 target valid so the replacement seek hits it immediately.
		if r.Context().Err() == nil {
			s.netMgr.Redirects().Invalidate(sess.plan.UpstreamURL)
		}
		if writer.started {
			panic(http.ErrAbortHandler)
		}
		if r.Context().Err() != nil {
			return
		}
		if !errors.Is(err, netx.ErrRangeNotSupported) {
			http.Error(w, "upstream range unavailable", http.StatusBadGateway)
			return
		}
	}
	req, err := http.NewRequestWithContext(r.Context(), r.Method, resolved.FinalURL, nil)
	if err != nil {
		http.Error(w, "invalid upstream request", http.StatusBadGateway)
		return
	}
	req.Header = headers
	if !isPlaylist {
		copyRequestRange(req.Header, r.Header)
	}
	resp, err := client.Do(req)
	if err != nil {
		if r.Context().Err() == nil {
			s.netMgr.Redirects().Invalidate(sess.plan.UpstreamURL)
			http.Error(w, "upstream unavailable", http.StatusBadGateway)
		}
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusGone {
		s.netMgr.Redirects().Invalidate(sess.plan.UpstreamURL)
	}
	s.serveMediaResponse(w, r, sess, targetURL, resp)
}

type rangeWriter struct {
	http.ResponseWriter
	start, end, total int64
	contentType       string
	started           bool
}

func (w *rangeWriter) Write(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	if !w.started {
		w.Header().Set("Content-Type", w.contentType)
		w.Header().Set("Accept-Ranges", "bytes")
		w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", w.start, w.end, w.total))
		w.Header().Set("Content-Length", strconv.FormatInt(w.end-w.start+1, 10))
		w.WriteHeader(http.StatusPartialContent)
		w.started = true
	}
	return w.ResponseWriter.Write(p)
}

func parseByteRange(header string, total int64) (int64, int64, bool) {
	spec, ok := strings.CutPrefix(header, "bytes=")
	if !ok || total <= 0 || strings.Contains(spec, ",") {
		return 0, 0, false
	}
	startText, endText, ok := strings.Cut(strings.TrimSpace(spec), "-")
	if !ok {
		return 0, 0, false
	}
	startText, endText = strings.TrimSpace(startText), strings.TrimSpace(endText)
	if startText == "" {
		suffix, err := strconv.ParseInt(endText, 10, 64)
		if err != nil || suffix <= 0 {
			return 0, 0, false
		}
		return max(0, total-suffix), total - 1, true
	}
	start, err := strconv.ParseInt(startText, 10, 64)
	if err != nil || start < 0 || start >= total {
		return 0, 0, false
	}
	end := total - 1
	if endText != "" {
		value, err := strconv.ParseInt(endText, 10, 64)
		if err != nil || value < start {
			return 0, 0, false
		}
		end = min(end, value)
	}
	return start, end, true
}

func mimeForContainer(c string) string {
	switch strings.ToLower(strings.TrimSpace(strings.Split(c, ",")[0])) {
	case "webm":
		return "video/webm"
	case "mkv", "matroska":
		return "video/x-matroska"
	case "ts", "mpegts", "m2ts":
		return "video/mp2t"
	case "mp4", "m4v":
		return "video/mp4"
	case "mov":
		return "video/quicktime"
	default:
		return "application/octet-stream"
	}
}

func copyRequestRange(dst, src http.Header) {
	for _, key := range []string{"Range", "If-Range"} {
		dst.Del(key)
		if value := src.Get(key); value != "" {
			dst.Set(key, value)
		}
	}
}

var copyBufPool = sync.Pool{
	New: func() any {
		buf := make([]byte, 64<<10)
		return &buf
	},
}

func forwardResponse(w http.ResponseWriter, r *http.Request, resp *http.Response, body io.Reader) {
	for _, key := range []string{"Content-Type", "Content-Length", "Content-Range", "Content-Encoding", "Accept-Ranges", "ETag", "Cache-Control", "Last-Modified", "Retry-After"} {
		if values := resp.Header.Values(key); len(values) > 0 {
			w.Header()[key] = slices.Clone(values)
		}
	}
	w.WriteHeader(resp.StatusCode)
	if r.Method != http.MethodHead {
		buf := copyBufPool.Get().(*[]byte)
		_, _ = io.CopyBuffer(w, body, *buf)
		copyBufPool.Put(buf)
	}
}

func allowRead(w http.ResponseWriter, r *http.Request) bool {
	if r.Method == http.MethodGet || r.Method == http.MethodHead {
		return true
	}
	w.Header().Set("Allow", "GET, HEAD")
	http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	return false
}
