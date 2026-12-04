// Package danmaku implements a DandanPlay v2 compatible danmaku client featuring
// 3-way episode recall, title normalization, keyword/regex filtering, and script conversion.
package danmaku

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"emby/internal/netx"
	"emby/internal/textconv"
)

// Match represents one selectable danmaku episode result.
type Match struct {
	EpisodeID    string `json:"episodeId"`
	AnimeTitle   string `json:"animeTitle"`
	EpisodeTitle string `json:"episodeTitle"`
}

// Comment matches frontend DanmakuComment JSON tags.
type Comment struct {
	TimeSeconds float64 `json:"timeSeconds"`
	Mode        string  `json:"mode"` // "top" | "scroll" | "bottom"
	Color       int     `json:"color"`
	Text        string  `json:"text"`
}

// Client queries DandanPlay v2 API endpoints.
type Client struct {
	netMgr *netx.Manager
}

// NewClient constructs a danmaku Client.
func NewClient(mgr *netx.Manager) *Client {
	if mgr == nil {
		mgr = netx.NewManager(netx.Policy{})
	}
	return &Client{netMgr: mgr}
}

var releaseTagRe = regexp.MustCompile(`(?i)(\[[^\]]*\]|\([^)]*\)|\b(2160p|1080p|720p|4k|hdr|hevc|x265|x264|aac|flac|web-dl|bluray)\b)`)

type searchEpisode struct {
	EpisodeID    json.RawMessage
	EpisodeTitle string
}
type searchAnime struct {
	AnimeID    json.RawMessage
	AnimeTitle string
	Episodes   []searchEpisode
}

type responseStatus struct {
	Success   *bool
	ErrorCode int
}

func (s responseStatus) check() error {
	if s.Success != nil && !*s.Success || s.ErrorCode != 0 {
		return fmt.Errorf("弹幕源拒绝请求（错误码 %d）", s.ErrorCode)
	}
	return nil
}

func sourceBase(address string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(address))
	if err != nil || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.Hostname() == "" || (u.Scheme != "https" && u.Scheme != "http") {
		return "", errors.New("无效的弹幕源地址")
	}
	base := strings.TrimRight(u.String(), "/")
	if !strings.HasSuffix(strings.TrimRight(u.Path, "/"), "/api/v2") {
		base += "/api/v2"
	}
	return base, nil
}

type statusError int

func (e statusError) Error() string { return fmt.Sprintf("弹幕源返回 HTTP %d", int(e)) }

func missingEndpoint(err error) bool {
	return errors.Is(err, statusError(http.StatusNotFound)) || errors.Is(err, statusError(http.StatusMethodNotAllowed))
}

// Prefer the episode endpoint. Only request show details when the first response
// does not provide the requested episode or the provider lacks that endpoint.
func (c *Client) Search(ctx context.Context, baseAddr, animeQuery, episodeQuery string) ([]Match, error) {
	base, err := sourceBase(baseAddr)
	if err != nil {
		return nil, err
	}
	title := normalizeQueryTitle(animeQuery)
	if title == "" {
		title = strings.TrimSpace(animeQuery)
	}
	if title == "" {
		return []Match{}, nil
	}
	query := url.Values{"anime": {title}}
	episodeQuery = strings.TrimSpace(episodeQuery)
	if episodeQuery != "" {
		query.Set("episode", episodeQuery)
	}
	var page struct {
		responseStatus
		Animes []searchAnime
	}
	episodeErr := c.getJSON(ctx, base+"/search/episodes?"+query.Encode(), &page)
	if episodeErr != nil && !missingEndpoint(episodeErr) {
		return nil, episodeErr
	}
	if err := page.check(); err != nil {
		return nil, err
	}
	result := []Match{}
	seen := make(map[string]bool)
	satisfied := false
	add := func(anime searchAnime) {
		for _, episode := range anime.Episodes {
			id := rawIDString(episode.EpisodeID)
			if id == "" || seen[id] {
				continue
			}
			seen[id] = true
			result = append(result, Match{id, anime.AnimeTitle, episode.EpisodeTitle})
			if matchesEpisode(episode.EpisodeTitle, episodeQuery) {
				satisfied = true
			}
		}
	}
	for _, anime := range page.Animes {
		add(anime)
	}
	if !satisfied {
		var shows struct {
			responseStatus
			Animes []searchAnime
		}
		err := c.getJSON(ctx, base+"/search/anime?"+url.Values{"keyword": {title}}.Encode(), &shows)
		if err != nil {
			if episodeErr == nil && missingEndpoint(err) {
				return result, nil
			}
			return nil, err
		}
		if err := shows.check(); err != nil {
			return nil, err
		}
		for _, anime := range shows.Animes[:min(3, len(shows.Animes))] {
			if len(anime.Episodes) > 0 {
				add(anime)
				continue
			}
			id := rawIDString(anime.AnimeID)
			if id == "" {
				continue
			}
			var detail struct {
				responseStatus
				Bangumi searchAnime
			}
			if err := c.getJSON(ctx, base+"/bangumi/"+url.PathEscape(id), &detail); err != nil {
				if missingEndpoint(err) {
					continue
				}
				return nil, err
			}
			if err := detail.check(); err != nil {
				return nil, err
			}
			if detail.Bangumi.AnimeTitle == "" {
				detail.Bangumi.AnimeTitle = anime.AnimeTitle
			}
			add(detail.Bangumi)
		}
	}
	if len(result) > 1 {
		type rankedMatch struct {
			match      Match
			matchEp    bool
			matchTitle bool
			id         int64
		}
		ranked := make([]rankedMatch, len(result))
		for i, m := range result {
			id, _ := strconv.ParseInt(m.EpisodeID, 10, 64)
			ranked[i] = rankedMatch{
				match:      m,
				matchEp:    matchesEpisode(m.EpisodeTitle, episodeQuery),
				matchTitle: strings.EqualFold(normalizeQueryTitle(m.AnimeTitle), title),
				id:         id,
			}
		}
		slices.SortStableFunc(ranked, func(a, b rankedMatch) int {
			if a.matchEp != b.matchEp {
				if a.matchEp {
					return -1
				}
				return 1
			}
			if a.matchTitle != b.matchTitle {
				if a.matchTitle {
					return -1
				}
				return 1
			}
			return cmp.Compare(a.id, b.id)
		})
		for i, r := range ranked {
			result[i] = r.match
		}
	}
	return result, nil
}

var episodeNumberRE = regexp.MustCompile(`(?i)(?:第\s*|\b(?:ep(?:isode)?|e)\s*|^\s*|s\d+e)0*(\d+)(?:\s*[集话話回]|\b|$)`)

func matchesEpisode(title, query string) bool {
	if query == "" {
		return true
	}
	if n, err := strconv.Atoi(query); err == nil {
		match := episodeNumberRE.FindStringSubmatch(title)
		if len(match) < 2 {
			return false
		}
		got, err := strconv.Atoi(match[1])
		return err == nil && got == n
	}
	return strings.Contains(strings.ToLower(title), strings.ToLower(query))
}

// AutoMatch queries /match first and falls back to title search when unmatched.
func (c *Client) AutoMatch(ctx context.Context, baseAddr, fileName string, durationSec float64, fallbackTitle, fallbackEpisode string) (*Match, error) {
	base, err := sourceBase(baseAddr)
	if err != nil {
		return nil, err
	}
	reqBody := map[string]any{
		"fileName":      fileName,
		"fileHash":      "",
		"fileSize":      0,
		"videoDuration": int(durationSec),
		"matchMode":     "fileNameOnly",
	}
	var matchDTO struct {
		responseStatus
		IsMatched bool `json:"isMatched"`
		Matches   []struct {
			EpisodeID    json.RawMessage `json:"episodeId"`
			AnimeTitle   string          `json:"animeTitle"`
			EpisodeTitle string          `json:"episodeTitle"`
		} `json:"matches"`
	}
	err = c.postJSON(ctx, base+"/match", reqBody, &matchDTO)
	if err != nil && !missingEndpoint(err) {
		return nil, err
	}
	if err := matchDTO.check(); err != nil {
		return nil, err
	}
	if matchDTO.IsMatched && len(matchDTO.Matches) == 1 {
		first := matchDTO.Matches[0]
		if eid := rawIDString(first.EpisodeID); eid != "" {
			return &Match{
				EpisodeID:    eid,
				AnimeTitle:   first.AnimeTitle,
				EpisodeTitle: first.EpisodeTitle,
			}, nil
		}
	}

	candidates, err := c.Search(ctx, base, fallbackTitle, fallbackEpisode)
	if err != nil || len(candidates) == 0 {
		return nil, err
	}
	normFallback := normalizeQueryTitle(fallbackTitle)
	var picked *Match
	for _, candidate := range candidates {
		if !strings.EqualFold(normalizeQueryTitle(candidate.AnimeTitle), normFallback) || !matchesEpisode(candidate.EpisodeTitle, fallbackEpisode) {
			continue
		}
		if picked != nil {
			return nil, nil
		}
		picked = &candidate
	}
	return picked, nil
}

// LoadComments retrieves, filters, converts (S2T/T2S), and sorts danmaku comments.
func (c *Client) LoadComments(ctx context.Context, baseAddr, episodeID, tcMode, blockSpec string) ([]Comment, error) {
	base, err := sourceBase(baseAddr)
	if err != nil || episodeID == "" {
		return nil, errors.New("弹幕参数无效")
	}
	var dto struct {
		responseStatus
		Comments []struct {
			P string `json:"p"`
			M string `json:"m"`
		} `json:"comments"`
	}
	u := fmt.Sprintf("%s/comment/%s?withRelated=true&chConvert=0", base, url.PathEscape(episodeID))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	// Feature-length movies on compatible sources can contain over 100k comments.
	if err := c.readJSON(req, &dto, 64<<20); err != nil {
		return nil, err
	}
	if err := dto.check(); err != nil {
		return nil, err
	}
	if dto.Comments == nil {
		return nil, errors.New("弹幕源返回了无法识别的评论格式")
	}

	filter := compileBlockFilter(blockSpec)
	out := make([]Comment, 0, len(dto.Comments))
	for _, raw := range dto.Comments {
		orig := strings.TrimSpace(raw.M)
		if orig == "" {
			continue
		}
		if filter.blocked(orig) {
			continue
		}
		msg := orig
		if tcMode != "" && tcMode != "off" {
			msg = textconv.Convert(orig, tcMode)
			if msg != orig && filter.blocked(msg) {
				continue
			}
		}
		t, mode, color, ok := parsePField(raw.P)
		if !ok {
			continue
		}
		out = append(out, Comment{
			TimeSeconds: t,
			Mode:        mode,
			Color:       color,
			Text:        msg,
		})
	}
	slices.SortStableFunc(out, func(a, b Comment) int {
		return cmp.Compare(a.TimeSeconds, b.TimeSeconds)
	})
	return out, nil
}

func (c *Client) getJSON(ctx context.Context, target string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return err
	}
	return c.readJSON(req, out, 8<<20)
}

func (c *Client) postJSON(ctx context.Context, target string, body, out any) error {
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	return c.readJSON(req, out, 8<<20)
}

func (c *Client) readJSON(req *http.Request, out any, limit int64) error {
	req.Header.Set("Accept", "application/json")
	if strings.EqualFold(req.URL.Host, "api.dandanplay.net") && req.URL.Scheme == "https" {
		appID, secret := os.Getenv("DANDANPLAY_APP_ID"), os.Getenv("DANDANPLAY_APP_SECRET")
		if appID == "" || secret == "" {
			return errors.New("弹弹play 官方源需要已获批的应用凭据，请配置凭据或添加自己的兼容源")
		}
		timestamp := strconv.FormatInt(time.Now().Unix(), 10)
		sum := sha256.Sum256([]byte(appID + timestamp + strings.ToLower(req.URL.EscapedPath()) + secret))
		req.Header.Set("X-AppId", appID)
		req.Header.Set("X-Timestamp", timestamp)
		req.Header.Set("X-Signature", base64.StdEncoding.EncodeToString(sum[:]))
	}
	resp, err := c.netMgr.ExternalClient().Do(req)
	if err != nil {
		if req.Context().Err() != nil {
			return req.Context().Err()
		}
		return errors.New("弹幕源连接失败")
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 16<<10))
		return statusError(resp.StatusCode)
	}
	reader := &io.LimitedReader{R: resp.Body, N: limit + 1}
	decoder := json.NewDecoder(reader)
	err = decoder.Decode(out)
	if err == nil {
		if eof := decoder.Decode(new(json.RawMessage)); eof != io.EOF {
			err = errors.New("trailing content")
		}
	}
	if err != nil && req.Context().Err() != nil {
		return req.Context().Err()
	}
	if reader.N == 0 {
		return errors.New("弹幕源响应超过大小限制")
	}
	if err != nil {
		return errors.New("弹幕源返回了无效的 JSON")
	}
	return nil
}

func parsePField(p string) (timeSec float64, mode string, color int, valid bool) {
	first, rest, hasRest := strings.Cut(p, ",")
	t, err := strconv.ParseFloat(strings.TrimSpace(first), 64)
	if err != nil || t < 0 || math.IsNaN(t) || math.IsInf(t, 0) {
		return 0, "", 0, false
	}
	mode = "scroll"
	color = 0xFFFFFF
	if hasRest {
		second, rest2, hasThird := strings.Cut(rest, ",")
		switch strings.TrimSpace(second) {
		case "4":
			mode = "bottom"
		case "5":
			mode = "top"
		}
		if hasThird {
			third, _, _ := strings.Cut(rest2, ",")
			if clr, err := strconv.ParseUint(strings.TrimSpace(third), 10, 24); err == nil {
				color = int(clr)
			}
		}
	}
	return t, mode, color, true
}

func normalizeQueryTitle(raw string) string {
	s := releaseTagRe.ReplaceAllString(raw, " ")
	s = strings.Join(strings.Fields(s), " ")
	return strings.TrimSpace(s)
}

func rawIDString(raw json.RawMessage) string {
	s := strings.TrimSpace(string(raw))
	s = strings.Trim(s, `"`)
	if n, err := strconv.ParseInt(s, 10, 64); err != nil || n <= 0 {
		return ""
	}
	return s
}

type blockFilter struct {
	literals []string
	regexes  []*regexp.Regexp
}

func compileBlockFilter(spec string) blockFilter {
	var f blockFilter
	normalized := strings.ReplaceAll(spec, "\r\n", "\n")
	for _, line := range strings.Split(normalized, "\n") {
		for _, tok := range splitRespectingRegex(line) {
			kw := strings.TrimSpace(tok)
			if kw == "" {
				continue
			}
			if len(kw) >= 2 && strings.HasPrefix(kw, "/") && strings.HasSuffix(kw, "/") {
				if re, err := regexp.Compile("(?i)" + kw[1:len(kw)-1]); err == nil {
					f.regexes = append(f.regexes, re)
					continue
				}
			}
			f.literals = append(f.literals, strings.ToLower(kw))
		}
	}
	return f
}

func splitRespectingRegex(line string) []string {
	var tokens []string
	var cur strings.Builder
	inRegex := false
	escaped := false
	for i := 0; i < len(line); i++ {
		ch := line[i]
		if escaped {
			cur.WriteByte(ch)
			escaped = false
			continue
		}
		if ch == '\\' {
			cur.WriteByte(ch)
			escaped = true
			continue
		}
		if ch == '/' && (!inRegex && strings.TrimSpace(cur.String()) == "" || inRegex) {
			inRegex = !inRegex
			cur.WriteByte(ch)
			continue
		}
		if ch == ',' && !inRegex {
			tokens = append(tokens, cur.String())
			cur.Reset()
			continue
		}
		cur.WriteByte(ch)
	}
	if cur.Len() > 0 {
		tokens = append(tokens, cur.String())
	}
	return tokens
}

func (f blockFilter) blocked(msg string) bool {
	if len(f.literals) == 0 && len(f.regexes) == 0 {
		return false
	}
	if len(f.literals) > 0 {
		low := strings.ToLower(msg)
		for _, kw := range f.literals {
			if strings.Contains(low, kw) {
				return true
			}
		}
	}
	for _, re := range f.regexes {
		if re.MatchString(msg) {
			return true
		}
	}
	return false
}
