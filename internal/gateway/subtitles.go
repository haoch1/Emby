package gateway

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"emby/internal/media"
	"emby/internal/netx"
	"emby/internal/subsync"
	"emby/internal/textconv"
)

const maxSubtitleBytes = 8 << 20

func (s *Server) rawSubtitleURL(token string, index int) string {
	return fmt.Sprintf("%s/sub/%s/%d.raw", s.baseURL, token, index)
}

func (s *Server) handleSubtitleRoute(w http.ResponseWriter, r *http.Request) {
	if !allowRead(w, r) {
		return
	}
	token, action, found := strings.Cut(strings.TrimPrefix(r.URL.Path, "/sub/"), "/")
	number, raw := strings.CutSuffix(action, ".raw")
	index, err := strconv.Atoi(number)
	sess, exists := s.getSession(token)
	if !found || !raw || err != nil || !exists {
		http.NotFound(w, r)
		return
	}
	track, ok := findSubtitle(sess, index)
	if !ok {
		http.NotFound(w, r)
		return
	}
	ctx, cancel := requestContext(r.Context(), sess)
	defer cancel()
	if !textSubtitle(track.Format) {
		headers := make(http.Header)
		copyRequestRange(headers, r.Header)
		headers.Set("Accept-Encoding", "identity")
		resp, err := s.openUpstreamSubtitle(ctx, sess, track, r.Method, headers)
		if err != nil {
			http.Error(w, "unable to load subtitle track", http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()
		forwardResponse(w, r, resp, resp.Body)
		return
	}
	data, err := s.renderSubtitle(ctx, sess, track)
	if err != nil {
		http.Error(w, "unable to load subtitle track", http.StatusBadGateway)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", rawSubtitleContentType(track.Format))
	http.ServeContent(w, r, action, time.Time{}, bytes.NewReader(data))
}

// RegisterLocalSubtitle reads a user-picked text subtitle and attaches it to an active session.
func (s *Server) RegisterLocalSubtitle(token, path string) (media.UpstreamSubtitle, string, error) {
	sess, ok := s.getSession(token)
	if !ok {
		return media.UpstreamSubtitle{}, "", errors.New("playback session ended")
	}
	format := strings.ToLower(strings.TrimPrefix(filepath.Ext(path), "."))
	if !textSubtitle(format) {
		return media.UpstreamSubtitle{}, "", errors.New("unsupported local subtitle extension")
	}
	info, err := os.Stat(path)
	if err != nil {
		return media.UpstreamSubtitle{}, "", err
	}
	if !info.Mode().IsRegular() {
		return media.UpstreamSubtitle{}, "", errors.New("invalid local subtitle")
	}
	file, err := os.Open(path)
	if err != nil {
		return media.UpstreamSubtitle{}, "", err
	}
	defer file.Close()
	info, err = file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return media.UpstreamSubtitle{}, "", errors.New("invalid local subtitle")
	}
	data, err := readSubtitle(file)
	if err != nil {
		return media.UpstreamSubtitle{}, "", err
	}
	return s.registerSessionSubtitle(sess, filepath.Base(path), format, "", data)
}

// RegisterProviderSubtitle keeps a selected provider's text in memory for this session.
func (s *Server) RegisterProviderSubtitle(token string, option media.RemoteSubtitleOption, data []byte) (media.UpstreamSubtitle, string, error) {
	sess, ok := s.getSession(token)
	if !ok || !textSubtitle(option.Format) || len(data) == 0 || len(data) > maxSubtitleBytes {
		return media.UpstreamSubtitle{}, "", errors.New("无效的在线字幕")
	}
	text, err := media.DecodeSubtitleText(data, option.Language, option.Title)
	if err != nil {
		return media.UpstreamSubtitle{}, "", err
	}
	if _, err := subsync.Parse(text, option.Format); err != nil {
		return media.UpstreamSubtitle{}, "", errors.New("在线字幕缺少有效时间轴")
	}
	return s.registerSessionSubtitle(sess, option.Title, option.Format, option.Language, []byte(text))
}

func (s *Server) registerSessionSubtitle(sess *activeSession, title, format, language string, data []byte) (media.UpstreamSubtitle, string, error) {
	sess.mu.Lock()
	defer sess.mu.Unlock()
	if sess.ctx.Err() != nil {
		return media.UpstreamSubtitle{}, "", errors.New("playback session ended")
	}
	if len(sess.localTracks) >= 64 || sess.localBytes+len(data) > 64<<20 {
		return media.UpstreamSubtitle{}, "", errors.New("local subtitle session limit reached")
	}
	index := 0
	for _, sub := range sess.plan.MediaStreams {
		index = max(index, sub.Index+1)
	}
	for _, sub := range sess.plan.Subtitles {
		index = max(index, sub.Index+1)
	}
	for id := range sess.localTracks {
		index = max(index, id+1)
	}
	track := media.UpstreamSubtitle{Index: index, Title: title, Format: format, Language: language, External: true}
	sess.localTracks[index] = track
	sess.rawCache[index] = data
	sess.localBytes += len(data)
	return track, s.rawSubtitleURL(sess.token, index), nil
}

// SubtitleRaw returns source bytes for alignment, independent of the served timing and script conversion.
func (s *Server) SubtitleRaw(ctx context.Context, token string, index int) ([]byte, error) {
	sess, ok := s.getSession(token)
	if !ok {
		return nil, errors.New("playback session ended")
	}
	track, ok := findSubtitle(sess, index)
	if !ok {
		return nil, errors.New("subtitle track does not exist")
	}
	ctx, cancel := requestContext(ctx, sess)
	defer cancel()
	data, err := s.fetchRawSubtitle(ctx, sess, track)
	return bytes.Clone(data), err
}

// SetSubtitleTiming applies offset and drift to the served text track.
func (s *Server) SetSubtitleTiming(token string, index int, offset, scale float64) error {
	sess, ok := s.getSession(token)
	if !ok {
		return errors.New("playback session ended")
	}
	track, ok := findSubtitle(sess, index)
	if !ok || !textSubtitle(track.Format) {
		return errors.New("subtitle timing requires a text track")
	}
	if math.IsNaN(offset) || math.IsInf(offset, 0) || math.Abs(offset) > 1e9 ||
		math.IsNaN(scale) || math.IsInf(scale, 0) || scale <= 0 || scale > 100 {
		return errors.New("invalid subtitle timing")
	}
	sess.mu.Lock()
	defer sess.mu.Unlock()
	sess.timing[index] = subtitleTiming{offset: offset, scale: scale}
	return nil
}

// SetSubtitleConversion updates script conversion for subsequent subtitle loads.
func (s *Server) SetSubtitleConversion(token, mode string) error {
	sess, ok := s.getSession(token)
	if !ok {
		return errors.New("playback session ended")
	}
	if mode != "off" && mode != "s2t" && mode != "t2s" {
		return errors.New("invalid subtitle conversion")
	}
	sess.mu.Lock()
	defer sess.mu.Unlock()
	sess.tcMode = mode
	return nil
}

func findSubtitle(sess *activeSession, index int) (media.UpstreamSubtitle, bool) {
	sess.mu.Lock()
	local, ok := sess.localTracks[index]
	sess.mu.Unlock()
	if ok {
		return local, true
	}
	for _, sub := range sess.plan.Subtitles {
		if sub.Index == index {
			return sub, true
		}
	}
	return media.UpstreamSubtitle{}, false
}

func (s *Server) fetchRawSubtitle(ctx context.Context, sess *activeSession, track media.UpstreamSubtitle) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	sess.mu.Lock()
	data, ok := sess.rawCache[track.Index]
	sess.mu.Unlock()
	if ok {
		return data, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	resp, err := s.openUpstreamSubtitle(ctx, sess, track, http.MethodGet, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("subtitle upstream refused the request")
	}
	data, err = readSubtitle(resp.Body)
	if err != nil {
		return nil, err
	}
	sess.mu.Lock()
	if len(sess.rawCache) < 64 && len(data) <= 1<<20 {
		sess.rawCache[track.Index] = data
	}
	sess.mu.Unlock()
	return data, nil
}

func (s *Server) openUpstreamSubtitle(ctx context.Context, sess *activeSession, track media.UpstreamSubtitle, method string, requestHeaders http.Header) (*http.Response, error) {
	target, err := parseHTTPURL(track.UpstreamURL)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, method, target.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header = netx.CloneSameOriginHeaders(sess.plan.Headers, sess.origin, target)
	for key, values := range netx.CloneSameOriginHeaders(track.Headers, sess.origin, target) {
		req.Header[key] = values
	}
	req.Header.Del("Range")
	for key, values := range requestHeaders {
		req.Header[key] = values
	}
	resp, err := s.netMgr.MediaClient().Do(req)
	if err != nil {
		return nil, errors.New("subtitle upstream unavailable")
	}

	return resp, nil
}

func readSubtitle(source io.Reader) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(source, maxSubtitleBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) == 0 || len(data) > maxSubtitleBytes {
		return nil, errors.New("invalid subtitle size")
	}
	return data, nil
}

func (s *Server) renderSubtitle(ctx context.Context, sess *activeSession, track media.UpstreamSubtitle) ([]byte, error) {
	data, err := s.fetchRawSubtitle(ctx, sess, track)
	if err != nil || !textSubtitle(track.Format) {
		return data, err
	}
	sess.mu.Lock()
	timing, ok := sess.timing[track.Index]
	conversion := sess.tcMode
	sess.mu.Unlock()
	convert := conversion == "s2t" || conversion == "t2s"
	rewrite := ok && (timing.offset != 0 || timing.scale != 1)
	if !convert && !rewrite && utf8.Valid(data) && bytes.IndexByte(data, 0) < 0 {
		return data, nil
	}
	text, err := media.DecodeSubtitleText(data, track.Language, track.Title)
	if err != nil {
		return nil, err
	}
	if convert {
		switch strings.ToLower(track.Format) {
		case "ass", "ssa":
			text = textconv.ConvertASS(text, conversion)
		default:
			text = textconv.Convert(text, conversion)
		}
	}
	if rewrite {
		text, err = subsync.RewriteTimeline(text, track.Format, timing.offset, timing.scale)
	}
	return []byte(text), err
}

func textSubtitle(format string) bool {
	switch strings.ToLower(format) {
	case "ass", "ssa", "srt", "subrip", "vtt", "webvtt":
		return true
	default:
		return false
	}
}

func rawSubtitleContentType(format string) string {
	switch strings.ToLower(format) {
	case "ass", "ssa":
		return "text/x-ssa"
	case "vtt", "webvtt":
		return "text/vtt"
	case "srt", "subrip":
		return "application/x-subrip"
	default:
		return "application/octet-stream"
	}
}
