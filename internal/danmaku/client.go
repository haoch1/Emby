// Package danmaku implements a DandanPlay v2 compatible danmaku client featuring
// 3-way episode recall, title normalization, keyword/regex filtering, and script conversion.
package danmaku

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"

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

// Search performs 3-way recall across /search/episodes and /search/anime -> /bangumi/{id}.
func (c *Client) Search(ctx context.Context, baseAddr, animeQuery, episodeQuery string) ([]Match, error) {
	base := strings.TrimRight(strings.TrimSpace(baseAddr), "/")
	if base == "" {
		return nil, errors.New("弹幕源地址为空")
	}
	cleaned := normalizeQueryTitle(animeQuery)
	if cleaned == "" {
		cleaned = strings.TrimSpace(animeQuery)
	}
	if cleaned == "" {
		return []Match{}, nil
	}

	var mu sync.Mutex
	seen := make(map[string]struct{})
	results := []Match{}
	appendMatches := func(list []Match) {
		mu.Lock()
		defer mu.Unlock()
		for _, m := range list {
			if m.EpisodeID == "" {
				continue
			}
			if _, ok := seen[m.EpisodeID]; ok {
				continue
			}
			seen[m.EpisodeID] = struct{}{}
			results = append(results, m)
		}
	}

	var wg sync.WaitGroup
	var episodeErr, animeErr error
	// Recall 1: /search/episodes
	wg.Add(1)
	go func() {
		defer wg.Done()
		q := url.Values{"anime": {cleaned}}
		if ep := strings.TrimSpace(episodeQuery); ep != "" {
			q.Set("episode", ep)
		}
		var dto struct {
			Animes []struct {
				AnimeTitle string `json:"animeTitle"`
				Episodes   []struct {
					EpisodeID    json.RawMessage `json:"episodeId"`
					EpisodeTitle string          `json:"episodeTitle"`
				} `json:"episodes"`
			} `json:"animes"`
		}
		if err := c.getJSON(ctx, base+"/search/episodes?"+q.Encode(), &dto); err == nil {
			var batch []Match
			for _, a := range dto.Animes {
				for _, e := range a.Episodes {
					batch = append(batch, Match{
						EpisodeID:    rawIDString(e.EpisodeID),
						AnimeTitle:   a.AnimeTitle,
						EpisodeTitle: e.EpisodeTitle,
					})
				}
			}
			appendMatches(batch)
		} else {
			episodeErr = err
		}
	}()

	// Recall 2 & 3: /search/anime -> /bangumi/{id}
	wg.Add(1)
	go func() {
		defer wg.Done()
		q := url.Values{"keyword": {cleaned}}
		var dto struct {
			Animes []struct {
				AnimeID    json.RawMessage `json:"animeId"`
				AnimeTitle string          `json:"animeTitle"`
			} `json:"animes"`
		}
		if err := c.getJSON(ctx, base+"/search/anime?"+q.Encode(), &dto); err != nil {
			animeErr = err
			return
		}
		limit := min(3, len(dto.Animes))
		var bwg sync.WaitGroup
		for _, a := range dto.Animes[:limit] {
			aid := rawIDString(a.AnimeID)
			if aid == "" {
				continue
			}
			bwg.Add(1)
			go func(animeID, title string) {
				defer bwg.Done()
				var bdto struct {
					Bangumi struct {
						AnimeTitle string `json:"animeTitle"`
						Episodes   []struct {
							EpisodeID    json.RawMessage `json:"episodeId"`
							EpisodeTitle string          `json:"episodeTitle"`
						} `json:"episodes"`
					} `json:"bangumi"`
				}
				if err := c.getJSON(ctx, base+"/bangumi/"+url.PathEscape(animeID), &bdto); err == nil {
					var batch []Match
					t := bdto.Bangumi.AnimeTitle
					if t == "" {
						t = title
					}
					for _, e := range bdto.Bangumi.Episodes {
						batch = append(batch, Match{
							EpisodeID:    rawIDString(e.EpisodeID),
							AnimeTitle:   t,
							EpisodeTitle: e.EpisodeTitle,
						})
					}
					appendMatches(batch)
				}
			}(aid, a.AnimeTitle)
		}
		bwg.Wait()
	}()

	wg.Wait()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if episodeErr != nil && animeErr != nil {
		return nil, errors.Join(episodeErr, animeErr)
	}
	epFilter := strings.ToLower(strings.TrimSpace(episodeQuery))
	sort.SliceStable(results, func(i, j int) bool {
		a, b := results[i], results[j]
		if epFilter != "" {
			ma := strings.Contains(strings.ToLower(a.EpisodeTitle), epFilter)
			mb := strings.Contains(strings.ToLower(b.EpisodeTitle), epFilter)
			if ma != mb {
				return ma
			}
		}
		exactA := strings.EqualFold(normalizeQueryTitle(a.AnimeTitle), cleaned)
		exactB := strings.EqualFold(normalizeQueryTitle(b.AnimeTitle), cleaned)
		if exactA != exactB {
			return exactA
		}
		idA, _ := strconv.ParseInt(a.EpisodeID, 10, 64)
		idB, _ := strconv.ParseInt(b.EpisodeID, 10, 64)
		return idA < idB
	})
	return results, nil
}

// AutoMatch queries /match first and falls back to title search when unmatched.
func (c *Client) AutoMatch(ctx context.Context, baseAddr, fileName string, durationSec float64, fallbackTitle, fallbackEpisode string) (*Match, error) {
	base := strings.TrimRight(strings.TrimSpace(baseAddr), "/")
	if base == "" {
		return nil, errors.New("弹幕源地址为空")
	}
	reqBody := map[string]any{
		"fileName":      fileName,
		"fileHash":      "",
		"fileSize":      0,
		"videoDuration": int(durationSec),
		"matchMode":     "fileNameOnly",
	}
	var matchDTO struct {
		IsMatched bool `json:"isMatched"`
		Matches   []struct {
			EpisodeID    json.RawMessage `json:"episodeId"`
			AnimeTitle   string          `json:"animeTitle"`
			EpisodeTitle string          `json:"episodeTitle"`
		} `json:"matches"`
	}
	if err := c.postJSON(ctx, base+"/match", reqBody, &matchDTO); err == nil && matchDTO.IsMatched && len(matchDTO.Matches) > 0 {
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
	picked := candidates[0]
	return &picked, nil
}

// LoadComments retrieves, filters, converts (S2T/T2S), and sorts danmaku comments.
func (c *Client) LoadComments(ctx context.Context, baseAddr, episodeID, tcMode, blockSpec string) ([]Comment, error) {
	base := strings.TrimRight(strings.TrimSpace(baseAddr), "/")
	if base == "" || episodeID == "" {
		return nil, errors.New("弹幕参数无效")
	}
	var dto struct {
		Comments []struct {
			P string `json:"p"`
			M string `json:"m"`
		} `json:"comments"`
	}
	u := fmt.Sprintf("%s/comment/%s?withRelated=true&chConvert=0", base, url.PathEscape(episodeID))
	if err := c.getJSON(ctx, u, &dto); err != nil {
		return nil, err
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
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].TimeSeconds < out[j].TimeSeconds
	})
	return out, nil
}

func (c *Client) getJSON(ctx context.Context, target string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := c.netMgr.ExternalClient().Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("danmaku status %d", resp.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 16<<20)).Decode(out)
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
	req.Header.Set("Accept", "application/json")
	resp, err := c.netMgr.ExternalClient().Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("danmaku status %d", resp.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(out)
}

func parsePField(p string) (timeSec float64, mode string, color int, valid bool) {
	parts := strings.SplitN(p, ",", 4)
	t, err := strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
	if err != nil || t < 0 || math.IsNaN(t) || math.IsInf(t, 0) {
		return 0, "", 0, false
	}
	mode = "scroll"
	color = 0xFFFFFF
	if len(parts) > 1 {
		switch strings.TrimSpace(parts[1]) {
		case "4":
			mode = "bottom"
		case "5":
			mode = "top"
		}
	}
	if len(parts) > 2 {
		if clr, err := strconv.ParseUint(strings.TrimSpace(parts[2]), 10, 24); err == nil {
			color = int(clr)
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
	low := strings.ToLower(msg)
	for _, kw := range f.literals {
		if strings.Contains(low, kw) {
			return true
		}
	}
	for _, re := range f.regexes {
		if re.MatchString(msg) {
			return true
		}
	}
	return false
}
