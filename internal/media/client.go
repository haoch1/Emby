package media

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"emby/internal/netx"
)

const defaultItemFields = "Overview,Taglines,Genres,MediaSources,ProviderIds,MediaStreams,OriginalTitle,ChildCount"
const detailItemFields = defaultItemFields + ",People,Chapters"

// Endpoint identifies a server URL and decrypted user credentials for API calls.
type Endpoint struct {
	ServerType   string
	ServerID     string
	ServerName   string
	Address      string
	Username     string
	UserID       string
	AccessToken  string
	ImageQuality string // "high" | "medium" | "original"
}

// AuthResult carries server metadata returned on login.
type AuthResult struct {
	ServerType     string
	ServerName     string
	RemoteServerID string
	UserID         string
	Username       string
	AccessToken    string
}

// Client communicates with Emby and Jellyfin HTTP APIs.
type Client struct {
	netMgr   *netx.Manager
	deviceID string
	prefixes sync.Map // normalized base address -> "" or "/emby"
}

// NewClient creates a media Client backed by a shared netx.Manager.
func NewClient(mgr *netx.Manager) *Client {
	if mgr == nil {
		mgr = netx.NewManager(netx.Policy{})
	}
	return &Client{netMgr: mgr, deviceID: "emby-desktop"}
}

// SetDeviceID configures the persistent Emby/Jellyfin DeviceId sent in auth headers.
func (c *Client) SetDeviceID(id string) {
	cleaned := strings.Map(func(r rune) rune {
		if r == '"' || r == '\r' || r == '\n' {
			return -1
		}
		return r
	}, strings.TrimSpace(id))
	if cleaned != "" {
		c.deviceID = cleaned
	}
}

// Authenticate logs into an Emby or Jellyfin server and retrieves System/Info metadata.
func (c *Client) Authenticate(ctx context.Context, serverURL, username, password string) (AuthResult, error) {
	base, err := normalizeBaseURL(serverURL)
	if err != nil {
		return AuthResult{}, err
	}
	username = strings.TrimSpace(username)
	if username == "" {
		return AuthResult{}, errors.New("请输入用户名")
	}

	bodyPayload := map[string]string{
		"Username": username,
		"Pw":       password,
	}

	type authDTO struct {
		AccessToken string `json:"AccessToken"`
		ServerID    string `json:"ServerId"`
		User        struct {
			ID   string `json:"Id"`
			Name string `json:"Name"`
		} `json:"User"`
	}

	var auth authDTO
	usedPrefix := ""
	var lastErr error
	for _, prefix := range prefixCandidates(c.cachedPrefix(base)) {
		auth = authDTO{}
		reqURL := base + prefix + "/Users/AuthenticateByName"
		if err := c.doJSON(ctx, http.MethodPost, reqURL, "", bodyPayload, &auth); err != nil {
			lastErr = err
			var apiErr *httpStatusError
			if errors.As(err, &apiErr) && (apiErr.Status == http.StatusUnauthorized || apiErr.Status == http.StatusForbidden) {
				return AuthResult{}, errors.New("用户名或密码错误")
			}
			continue
		}
		if auth.AccessToken != "" && auth.User.ID != "" {
			usedPrefix = prefix
			break
		}
	}
	if auth.AccessToken == "" || auth.User.ID == "" {
		if lastErr != nil {
			return AuthResult{}, lastErr
		}
		return AuthResult{}, errors.New("无法连接或认证到媒体服务器")
	}
	c.prefixes.Store(base, usedPrefix)

	var sysInfo struct {
		ServerName  string `json:"ServerName"`
		ProductName string `json:"ProductName"`
		ID          string `json:"Id"`
	}
	_ = c.doJSON(ctx, http.MethodGet, base+usedPrefix+"/System/Info", auth.AccessToken, nil, &sysInfo)
	if sysInfo.ServerName == "" {
		_ = c.doJSON(ctx, http.MethodGet, base+usedPrefix+"/System/Info/Public", "", nil, &sysInfo)
	}

	serverID := sysInfo.ID
	if serverID == "" {
		serverID = auth.ServerID
	}
	name := auth.User.Name
	if name == "" {
		name = username
	}
	serverType := "emby"
	product := strings.ToLower(sysInfo.ProductName)
	switch {
	case strings.Contains(product, "jellyfin"):
		serverType = "jellyfin"
	case strings.Contains(product, "emby") || usedPrefix == "/emby":
		serverType = "emby"
	}
	return AuthResult{
		ServerType:     serverType,
		ServerName:     sysInfo.ServerName,
		RemoteServerID: serverID,
		UserID:         auth.User.ID,
		Username:       name,
		AccessToken:    auth.AccessToken,
	}, nil
}

// Ping tests connectivity and latency against a server or line endpoint.
func (c *Client) AuthenticateToken(ctx context.Context, serverURL, token, userID string) (AuthResult, error) {
	if strings.TrimSpace(token) == "" {
		return AuthResult{}, errors.New("需要服务器访问令牌")
	}
	base, err := normalizeBaseURL(serverURL)
	if err != nil {
		return AuthResult{}, err
	}
	path := "/Users/Me"
	if userID != "" {
		path = "/Users/" + url.PathEscape(userID)
	}
	for _, prefix := range prefixCandidates(c.cachedPrefix(base)) {
		var user struct{ ID, Name string }
		if err := c.doJSON(ctx, http.MethodGet, base+prefix+path, token, nil, &user); err != nil || user.ID == "" {
			continue
		}
		var info struct{ ID, ServerName, ProductName string }
		if err := c.doJSON(ctx, http.MethodGet, base+prefix+"/System/Info", token, nil, &info); err != nil {
			_ = c.doJSON(ctx, http.MethodGet, base+prefix+"/System/Info/Public", "", nil, &info)
		}
		c.prefixes.Store(base, prefix)
		return AuthResult{ServerType: serverType(info.ProductName), ServerName: info.ServerName, RemoteServerID: info.ID,
			UserID: user.ID, Username: user.Name, AccessToken: token}, nil
	}
	if ctx.Err() != nil {
		return AuthResult{}, ctx.Err()
	}
	return AuthResult{}, errors.New("无法使用令牌登录媒体服务器")
}

func (c *Client) Ping(ctx context.Context, serverURL, token string) (int64, error) {
	base, err := normalizeBaseURL(serverURL)
	if err != nil {
		return 0, err
	}
	prefix := c.cachedPrefix(base)
	for _, p := range prefixCandidates(prefix) {
		start := time.Now()
		var out map[string]any
		path := "/System/Info/Public"
		useToken := ""
		if token != "" {
			path = "/System/Info"
			useToken = token
		}
		if err := c.doJSON(ctx, http.MethodGet, base+p+path, useToken, nil, &out); err == nil {
			c.prefixes.Store(base, p)
			return max(1, time.Since(start).Milliseconds()), nil
		} else if token != "" {
			// Fallback to public ping if token check fails on backup line before login.
			start = time.Now()
			if errPub := c.doJSON(ctx, http.MethodGet, base+p+"/System/Info/Public", "", nil, &out); errPub == nil {
				c.prefixes.Store(base, p)
				return max(1, time.Since(start).Milliseconds()), nil
			}
		}
		if ctx.Err() != nil {
			return 0, ctx.Err()
		}
	}
	return 0, errors.New("线路连接超时或服务器无响应")
}

// GetViews lists root media libraries for the authenticated user.
func (c *Client) GetViews(ctx context.Context, ep Endpoint) ([]LibraryView, error) {
	var dto itemsDTO
	if err := c.apiGet(ctx, ep, fmt.Sprintf("/Users/%s/Views", url.PathEscape(ep.UserID)), nil, &dto); err != nil {
		return nil, err
	}
	views := make([]LibraryView, 0, len(dto.Items))
	for _, raw := range dto.Items {
		item := c.mapRawItem(ep, raw)
		views = append(views, LibraryView{ID: item.ID, ServerID: item.ServerID, Name: item.Name, CollectionType: raw.CollectionType, OriginalTitle: item.OriginalTitle, ItemCount: max(raw.ChildCount, raw.RecursiveItemCount),
			PrimaryImageURL: item.PrimaryImageURL, BackdropImageURL: item.BackdropImageURL})
	}
	return views, nil
}

// GetResumeItems fetches continue watching items cleanly.
func (c *Client) GetResumeItems(ctx context.Context, ep Endpoint, limit int) ([]MediaItem, error) {
	if limit <= 0 {
		limit = 24
	}
	q := url.Values{
		"Limit":            {strconv.Itoa(limit)},
		"Recursive":        {"true"},
		"Fields":           {defaultItemFields},
		"MediaTypes":       {"Video"},
		"EnableImageTypes": {"Primary,Backdrop,Thumb,Logo"},
	}
	var dto itemsDTO
	if err := c.apiGet(ctx, ep, fmt.Sprintf("/Users/%s/Items/Resume", url.PathEscape(ep.UserID)), q, &dto); err != nil {
		return nil, err
	}
	return c.mapItems(ep, dto.Items), nil
}

// GetFavorites returns favorited Movies, Series, Episodes, and BoxSets.
func (c *Client) GetFavorites(ctx context.Context, ep Endpoint, mediaType string, limit int) ([]MediaItem, error) {
	if limit <= 0 {
		limit = 48
	}
	q := url.Values{
		"Recursive":        {"true"},
		"Filters":          {"IsFavorite"},
		"IncludeItemTypes": {"Movie,Series,Episode,BoxSet,Video"},
		"Limit":            {strconv.Itoa(limit)},
		"Fields":           {defaultItemFields},
		"SortBy":           {"SortName"},
		"SortOrder":        {"Ascending"},
	}
	if mediaType = normalizeMediaType(mediaType); mediaType != "" {
		q.Set("IncludeItemTypes", mediaType)
	}
	var dto itemsDTO
	if err := c.apiGet(ctx, ep, fmt.Sprintf("/Users/%s/Items", url.PathEscape(ep.UserID)), q, &dto); err != nil {
		return nil, err
	}
	return c.mapItems(ep, dto.Items), nil
}

// SetFavorite toggles favorite state for an item.
func (c *Client) SetFavorite(ctx context.Context, ep Endpoint, itemID string, favorite bool) error {
	method := http.MethodDelete
	if favorite {
		method = http.MethodPost
	}
	path := fmt.Sprintf("/Users/%s/FavoriteItems/%s", url.PathEscape(ep.UserID), url.PathEscape(itemID))
	return c.apiCall(ctx, ep, method, path, nil, nil, nil)
}

// SetPlayed toggles watched/played state for an item.
func (c *Client) SetPlayed(ctx context.Context, ep Endpoint, itemID string, watched bool) error {
	method := http.MethodDelete
	if watched {
		method = http.MethodPost
	}
	path := fmt.Sprintf("/Users/%s/PlayedItems/%s", url.PathEscape(ep.UserID), url.PathEscape(itemID))
	return c.apiCall(ctx, ep, method, path, nil, nil, nil)
}

// GetLatestItems fetches recently added movies or series.
func (c *Client) GetLatestItems(ctx context.Context, ep Endpoint, parentID string, limit int) ([]MediaItem, error) {
	if limit <= 0 {
		limit = 20
	}
	q := url.Values{"Limit": {strconv.Itoa(limit)}, "Fields": {defaultItemFields}, "IncludeItemTypes": {"Movie,Series"}, "GroupItems": {"true"}}
	if parentID != "" {
		q.Set("ParentId", parentID)
	}
	var items []rawItemDTO
	if err := c.apiGet(ctx, ep, "/Users/"+url.PathEscape(ep.UserID)+"/Items/Latest", q, &items); err != nil {
		return nil, err
	}
	return c.mapItems(ep, items), nil
}

func (c *Client) GetLibraryFilters(ctx context.Context, ep Endpoint, libraryID string) (LibraryFilterOptions, error) {
	q := url.Values{"UserId": {ep.UserID}, "Recursive": {"true"}}
	if libraryID != "" {
		q.Set("ParentId", libraryID)
	}
	var filters struct {
		Genres    []string
		Years     []int
		ItemTypes []string
	}
	if err := c.apiGet(ctx, ep, "/Items/Filters2", q, &filters); err != nil {
		if err := c.apiGet(ctx, ep, "/Items/Filters", q, &filters); err != nil {
			return LibraryFilterOptions{}, err
		}
	}
	sort.Sort(sort.Reverse(sort.IntSlice(filters.Years)))
	return LibraryFilterOptions{Genres: nonNilStrings(filters.Genres), Years: nonNilInts(filters.Years), Types: nonNilStrings(filters.ItemTypes)}, nil
}

func (c *Client) GetLibraryItems(ctx context.Context, ep Endpoint, query LibraryQuery) (MediaPage, error) {
	start, limit := max(query.Start, query.StartIndex, 0), query.Limit
	if limit <= 0 {
		limit = 60
	}
	sortBy := query.SortBy
	if sortBy == "" {
		sortBy = query.Order
	}
	by, order := mapSortOrder(sortBy)
	switch strings.ToLower(query.SortOrder) {
	case "ascending", "asc":
		order = "Ascending"
	case "descending", "desc":
		order = "Descending"
	}
	q := url.Values{"Recursive": {"true"}, "StartIndex": {strconv.Itoa(start)}, "Limit": {strconv.Itoa(limit)},
		"Fields": {defaultItemFields}, "SortBy": {by}, "SortOrder": {order}, "ExcludeItemTypes": {"Folder,CollectionFolder,UserView,Person"}}
	if query.LibraryID != "" {
		q.Set("ParentId", query.LibraryID)
	}
	term := strings.TrimSpace(query.SearchTerm)
	if term == "" {
		term = strings.TrimSpace(query.Query)
		if term == "" {
			term = strings.TrimSpace(query.Search)
		}
	}
	if term != "" {
		q.Set("SearchTerm", term)
	}
	genre := query.Genre
	if genre == "" {
		genre = query.Filters.Genre
	}
	if genre != "" {
		q.Set("Genres", genre)
	}
	year := query.Year
	if year <= 0 {
		year = query.Filters.Year
	}
	if year > 0 {
		q.Set("Years", strconv.Itoa(year))
	}
	if query.UnplayedOnly || query.Filters.Watched == "unplayed" {
		q.Set("IsPlayed", "false")
	} else if query.Played != nil {
		q.Set("IsPlayed", strconv.FormatBool(*query.Played))
	} else if query.Filters.Watched == "played" {
		q.Set("IsPlayed", "true")
	}
	var filters []string
	if query.Favorite || query.FavoritesOnly || query.Filters.Favorite {
		filters = append(filters, "IsFavorite")
	}
	if query.Filters.Watched == "resume" {
		filters = append(filters, "IsResumable")
	}
	if len(filters) > 0 {
		q.Set("Filters", strings.Join(filters, ","))
	}
	if mediaType := normalizeMediaType(query.MediaType); mediaType != "" {
		q.Set("IncludeItemTypes", mediaType)
	}
	var dto itemsDTO
	if err := c.apiGet(ctx, ep, "/Users/"+url.PathEscape(ep.UserID)+"/Items", q, &dto); err != nil {
		return MediaPage{}, err
	}
	return MediaPage{Items: c.mapItems(ep, dto.Items), Total: dto.TotalRecordCount}, nil
}

// Search finds media and people matching the query on the endpoint.
func (c *Client) Search(ctx context.Context, ep Endpoint, query string, start, limit int) (MediaPage, error) {
	trimmed := strings.TrimSpace(query)
	if trimmed == "" {
		return MediaPage{Items: []MediaItem{}, Total: 0}, nil
	}
	if limit <= 0 {
		limit = 40
	}
	q := url.Values{
		"SearchTerm":       {trimmed},
		"Recursive":        {"true"},
		"StartIndex":       {strconv.Itoa(max(0, start))},
		"Limit":            {strconv.Itoa(limit)},
		"IncludeItemTypes": {"Movie,Series,Episode,BoxSet,Video,Person"},
		"Fields":           {defaultItemFields},
	}
	var dto itemsDTO
	if err := c.apiGet(ctx, ep, fmt.Sprintf("/Users/%s/Items", url.PathEscape(ep.UserID)), q, &dto); err != nil {
		return MediaPage{}, err
	}
	return MediaPage{Items: c.mapItems(ep, dto.Items), Total: dto.TotalRecordCount}, nil
}

// GetItem retrieves full item detail metadata (cast, chapters, media versions).
func (c *Client) GetItem(ctx context.Context, ep Endpoint, itemID string) (MediaItem, error) {
	raw, err := c.getRawItem(ctx, ep, itemID)
	if err != nil {
		return MediaItem{}, err
	}
	return c.mapRawItem(ep, raw), nil
}

// getRawItem fetches raw Emby DTO item metadata (used by playback planner too).
func (c *Client) getRawItem(ctx context.Context, ep Endpoint, itemID string) (rawItemDTO, error) {
	q := url.Values{"Fields": {detailItemFields}}
	var raw rawItemDTO
	err := c.apiGet(ctx, ep, fmt.Sprintf("/Users/%s/Items/%s", url.PathEscape(ep.UserID), url.PathEscape(itemID)), q, &raw)
	return raw, err
}

// GetSeasons returns seasons belonging to seriesID.
func (c *Client) GetSeasons(ctx context.Context, ep Endpoint, seriesID string) ([]MediaItem, error) {
	q := url.Values{
		"UserId": {ep.UserID},
		"Fields": {defaultItemFields},
	}
	var dto itemsDTO
	if err := c.apiGet(ctx, ep, fmt.Sprintf("/Shows/%s/Seasons", url.PathEscape(seriesID)), q, &dto); err != nil {
		return nil, err
	}
	return c.mapItems(ep, dto.Items), nil
}

// GetEpisodes returns episodes belonging to seriesID (optionally filtered by seasonID).
func (c *Client) GetEpisodes(ctx context.Context, ep Endpoint, seriesID, seasonID string) ([]MediaItem, error) {
	q := url.Values{
		"UserId": {ep.UserID},
		"Fields": {defaultItemFields},
	}
	if seasonID != "" {
		q.Set("SeasonId", seasonID)
	}
	var dto itemsDTO
	if err := c.apiGet(ctx, ep, fmt.Sprintf("/Shows/%s/Episodes", url.PathEscape(seriesID)), q, &dto); err != nil {
		return nil, err
	}
	return c.mapItems(ep, dto.Items), nil
}

// GetSimilarItems returns related Movies/Series for itemID.
func (c *Client) GetSimilarItems(ctx context.Context, ep Endpoint, itemID string, limit int) ([]MediaItem, error) {
	if limit <= 0 {
		limit = 16
	}
	q := url.Values{
		"UserId": {ep.UserID},
		"Limit":  {strconv.Itoa(limit)},
		"Fields": {defaultItemFields},
	}
	var dto itemsDTO
	if err := c.apiGet(ctx, ep, fmt.Sprintf("/Items/%s/Similar", url.PathEscape(itemID)), q, &dto); err != nil {
		return nil, err
	}
	return c.mapItems(ep, dto.Items), nil
}

// PlaybackInfo requests server playback session & media source stream metadata.
func (c *Client) playbackInfo(ctx context.Context, ep Endpoint, itemID string, options PlaybackOptions) (playbackInfoDTO, string, error) {
	mediaSourceID := options.ExplicitSourceID
	q := url.Values{"UserId": {ep.UserID}}
	if mediaSourceID != "" {
		q.Set("MediaSourceId", mediaSourceID)
	}
	payload := map[string]any{
		"UserId":               ep.UserID,
		"EnableDirectPlay":     true,
		"EnableDirectStream":   true,
		"EnableTranscoding":    false,
		"MaxStreamingBitrate":  1_000_000_000,
		"AllowVideoStreamCopy": true,
		"AllowAudioStreamCopy": true,
	}
	if mediaSourceID != "" {
		payload["MediaSourceId"] = mediaSourceID
	}
	if options.AudioIndex != nil && *options.AudioIndex >= 0 {
		payload["AudioStreamIndex"] = *options.AudioIndex
		q.Set("AudioStreamIndex", strconv.Itoa(*options.AudioIndex))
	}
	var dto playbackInfoDTO
	base, err := c.resolvedBase(ctx, ep)
	if err != nil {
		return dto, "", err
	}
	if err := c.apiCall(ctx, ep, http.MethodPost, fmt.Sprintf("/Items/%s/PlaybackInfo", url.PathEscape(itemID)), q, payload, &dto); err != nil {
		return dto, "", err
	}
	return dto, base, nil
}

// ReportPlayback notifies the Emby/Jellyfin server of playback start, progress, or stop.
func (c *Client) ReportPlayback(
	ctx context.Context,
	ep Endpoint,
	action string, // "start" | "progress" | "stop"
	itemID, mediaSourceID, playSessionID string,
	positionTicks int64,
	paused bool,
	subtitleIndex int,
) error {
	path := "/Sessions/Playing/Progress"
	switch action {
	case "start":
		path = "/Sessions/Playing"
	case "stop":
		path = "/Sessions/Playing/Stopped"
	}
	payload := map[string]any{
		"ItemId":        itemID,
		"MediaSourceId": mediaSourceID,
		"PlaySessionId": playSessionID,
		"PositionTicks": positionTicks,
		"IsPaused":      paused,
	}
	if subtitleIndex >= 0 {
		payload["SubtitleStreamIndex"] = subtitleIndex
	}
	return c.apiCall(ctx, ep, http.MethodPost, path, nil, payload, nil)
}

// SearchRemoteSubtitles queries provider subtitles for itemID via Emby RemoteSearch.
func (c *Client) SearchRemoteSubtitles(ctx context.Context, ep Endpoint, itemID, language string) ([]RemoteSubtitleOption, error) {
	if language == "" {
		language = "chi"
	}
	var dtos []struct {
		ID                 string `json:"Id"`
		Name               string `json:"Name"`
		ProviderName       string `json:"ProviderName"`
		ThreeLetterISOName string `json:"ThreeLetterISOLanguageName"`
		Format             string `json:"Format"`
	}
	path := fmt.Sprintf("/Items/%s/RemoteSearch/Subtitles/%s", url.PathEscape(itemID), url.PathEscape(language))
	if err := c.apiGet(ctx, ep, path, nil, &dtos); err != nil {
		return nil, err
	}
	out := make([]RemoteSubtitleOption, 0, len(dtos))
	for _, d := range dtos {
		if d.ID == "" {
			continue
		}
		fmtExt := strings.ToLower(strings.TrimSpace(d.Format))
		if fmtExt == "" {
			fmtExt = "srt"
		}
		out = append(out, RemoteSubtitleOption{
			ID:       d.ID,
			Title:    d.Name,
			Language: d.ThreeLetterISOName,
			Provider: d.ProviderName,
			Format:   fmtExt,
		})
	}
	return out, nil
}

// DownloadRemoteSubtitle asks the server to download and associate an online subtitle with the item.
func (c *Client) DownloadRemoteSubtitle(ctx context.Context, ep Endpoint, itemID, subtitleID string) error {
	path := fmt.Sprintf("/Items/%s/RemoteSearch/Subtitles/%s", url.PathEscape(itemID), url.PathEscape(subtitleID))
	return c.apiCall(ctx, ep, http.MethodPost, path, nil, nil, nil)
}

// FetchArtwork fetches image bytes for an Emby item/person directly from upstream.
func (c *Client) FetchArtwork(ctx context.Context, ep Endpoint, itemID, kind, tag string, maxWidth, quality int) ([]byte, string, error) {
	base, err := c.resolvedBase(ctx, ep)
	if err != nil {
		return nil, "", err
	}
	imageType := "Primary"
	switch strings.ToLower(kind) {
	case "backdrop":
		imageType = "Backdrop"
	case "logo":
		imageType = "Logo"
	case "thumb":
		imageType = "Thumb"
	default:
		if idx, ok := strings.CutPrefix(kind, "chapter-"); ok {
			if n, err := strconv.Atoi(idx); err == nil && n >= 0 {
				imageType = "Chapter/" + strconv.Itoa(n)
			}
		}
	}

	u := fmt.Sprintf("%s/Items/%s/Images/%s", base, url.PathEscape(itemID), imageType)
	q := url.Values{}
	if tag != "" {
		q.Set("tag", tag)
	}
	if maxWidth > 0 {
		q.Set("maxWidth", strconv.Itoa(maxWidth))
	}
	if quality > 0 {
		q.Set("quality", strconv.Itoa(quality))
	}
	if len(q) > 0 {
		u += "?" + q.Encode()
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, "", err
	}
	c.setAuthHeaders(req.Header, ep.AccessToken)
	resp, err := c.netMgr.MediaClient().Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("artwork status %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, (16<<20)+1))
	if err != nil {
		return nil, "", err
	}
	if len(data) == 0 || len(data) > 16<<20 {
		return nil, "", errors.New("invalid artwork size")
	}
	ct := resp.Header.Get("Content-Type")
	if ct == "" {
		ct = http.DetectContentType(data)
	}
	return data, ct, nil
}

// ── Internal HTTP & DTO helpers ────────────────────────────────────────

type httpStatusError struct {
	Status int
}

func (e *httpStatusError) Error() string {
	return fmt.Sprintf("媒体服务器返回错误 (%d)", e.Status)
}

func (c *Client) apiGet(ctx context.Context, ep Endpoint, path string, query url.Values, out any) error {
	return c.apiCall(ctx, ep, http.MethodGet, path, query, nil, out)
}

func (c *Client) apiCall(ctx context.Context, ep Endpoint, method, path string, query url.Values, body any, out any) error {
	base, err := c.resolvedBase(ctx, ep)
	if err != nil {
		return err
	}
	target := base + path
	if len(query) > 0 {
		target += "?" + query.Encode()
	}
	return c.doJSON(ctx, method, target, ep.AccessToken, body, out)
}

func (c *Client) resolvedBase(ctx context.Context, ep Endpoint) (string, error) {
	base, err := normalizeBaseURL(ep.Address)
	if err != nil {
		return "", err
	}
	if p, ok := c.prefixes.Load(base); ok {
		return base + p.(string), nil
	}
	// Auto-detect root vs /emby cleanly on first call.
	for _, p := range []string{"", "/emby"} {
		var out map[string]any
		if err := c.doJSON(ctx, http.MethodGet, base+p+"/System/Info/Public", "", nil, &out); err == nil {
			c.prefixes.Store(base, p)
			return base + p, nil
		}
	}
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	return base, nil
}

func (c *Client) cachedPrefix(base string) string {
	if v, ok := c.prefixes.Load(base); ok {
		return v.(string)
	}
	return ""
}

func prefixCandidates(preferred string) []string {
	if preferred == "/emby" {
		return []string{"/emby", ""}
	}
	return []string{"", "/emby"}
}

func (c *Client) doJSON(ctx context.Context, method, fullURL, token string, reqBody any, out any) error {
	var bodyBytes []byte
	if reqBody != nil {
		var err error
		bodyBytes, err = json.Marshal(reqBody)
		if err != nil {
			return err
		}
	}

	const maxAttempts = 3
	for attempt := 0; attempt < maxAttempts; attempt++ {
		var reader io.Reader
		if bodyBytes != nil {
			reader = bytes.NewReader(bodyBytes)
		}
		req, err := http.NewRequestWithContext(ctx, method, fullURL, reader)
		if err != nil {
			return err
		}
		c.setAuthHeaders(req.Header, token)
		if reqBody != nil {
			req.Header.Set("Content-Type", "application/json")
		}

		resp, err := c.netMgr.APIClient().Do(req)
		if err != nil {
			return err
		}

		if resp.StatusCode == http.StatusTooManyRequests && method == http.MethodGet && attempt+1 < maxAttempts {
			wait := retryAfterDelay(resp.Header.Get("Retry-After"))
			resp.Body.Close()
			select {
			case <-time.After(wait):
				continue
			case <-ctx.Done():
				return ctx.Err()
			}
		}

		raw, readErr := io.ReadAll(io.LimitReader(resp.Body, (16<<20)+1))
		resp.Body.Close()
		if readErr != nil {
			return readErr
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return &httpStatusError{Status: resp.StatusCode}
		}
		if out == nil {
			return nil
		}
		if len(raw) > 16<<20 {
			return errors.New("server response too large")
		}
		if len(bytes.TrimSpace(raw)) == 0 {
			return errors.New("empty server response")
		}
		if err := json.Unmarshal(raw, out); err != nil {
			return fmt.Errorf("invalid server response: %w", err)
		}
		return nil
	}
	return errors.New("服务器限流，请稍后重试")
}

func (c *Client) setAuthHeaders(h http.Header, token string) {
	deviceID := c.deviceID
	if deviceID == "" {
		deviceID = "emby-desktop"
	}
	authVal := fmt.Sprintf(`MediaBrowser Client="Emby Desktop", Device="Windows", DeviceId="%s", Version="%s"`, deviceID, ClientVersion)
	h.Set("X-Emby-Authorization", authVal)
	authorization := authVal
	if token != "" {
		authorization += fmt.Sprintf(`, Token="%s"`, url.QueryEscape(token))
	}
	h.Set("Authorization", authorization)
	h.Set("Accept", "application/json")
	if h.Get("User-Agent") == "" {
		h.Set("User-Agent", netx.DefaultUserAgent)
	}
	if token != "" {
		h.Set("X-Emby-Token", token)
	}
}

// AuthHeaders returns a header map suitable for upstream requests scoped to ep's origin.
func (c *Client) AuthHeaders(ep Endpoint) http.Header {
	h := make(http.Header)
	c.setAuthHeaders(h, ep.AccessToken)
	return h
}

func retryAfterDelay(val string) time.Duration {
	if n, err := strconv.Atoi(strings.TrimSpace(val)); err == nil && n > 0 {
		d := time.Duration(n) * time.Second
		if d > 10*time.Second {
			return 10 * time.Second
		}
		return d
	}
	return 600 * time.Millisecond
}

func normalizeBaseURL(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", errors.New("请输入服务器地址")
	}
	if !strings.Contains(trimmed, "://") {
		trimmed = "https://" + trimmed
	}
	u, err := url.Parse(trimmed)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil {
		return "", errors.New("服务器地址格式无效")
	}
	u.Path = strings.TrimRight(u.Path, "/")
	u.Path = strings.TrimSuffix(u.Path, "/emby")
	u.RawQuery = ""
	u.ForceQuery = false
	u.Fragment = ""
	return strings.TrimRight(u.String(), "/"), nil
}

func normalizeMediaType(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "movie", "movies":
		return "Movie"
	case "series", "shows", "tvshows":
		return "Series"
	case "episode", "episodes":
		return "Episode"
	case "boxset", "boxsets":
		return "BoxSet"
	case "video", "videos":
		return "Video"
	default:
		return ""
	}
}

func mapSortOrder(order string) (string, string) {
	switch strings.ToLower(strings.TrimSpace(order)) {
	case "name", "sortname":
		return "SortName", "Ascending"
	case "latest", "datecreated":
		return "DateLastContentAdded,DateCreated,SortName", "Descending"
	case "dateadded":
		return "DateCreated,SortName", "Descending"
	case "premiere", "premieredate":
		return "PremiereDate,ProductionYear,SortName", "Descending"
	case "rating", "communityrating":
		return "CommunityRating,SortName", "Descending"
	case "officialrating":
		return "OfficialRating,SortName", "Ascending"
	case "played":
		return "DatePlayed,SortName", "Descending"
	case "runtime":
		return "Runtime,SortName", "Descending"
	case "random":
		return "Random", "Ascending"
	default:
		return "SortName", "Ascending"
	}
}

// ── Wire DTO definitions & mapping ──────────────────────────────────────

type itemsDTO struct {
	Items            []rawItemDTO `json:"Items"`
	TotalRecordCount int          `json:"TotalRecordCount"`
}

type playbackInfoDTO struct {
	MediaSources  []rawMediaSourceDTO `json:"MediaSources"`
	PlaySessionID string              `json:"PlaySessionId"`
}

type rawItemDTO struct {
	OriginalTitle         string            `json:"OriginalTitle"`
	CriticRating          float64           `json:"CriticRating"`
	TMDBRating            float64           `json:"TmdbRating"`
	IMDbRating            float64           `json:"ImdbRating"`
	ProviderIDs           providerIDs       `json:"ProviderIds"`
	RecursiveItemCount    int               `json:"RecursiveItemCount"`
	ChildCount            int               `json:"ChildCount"`
	PremiereDate          string            `json:"PremiereDate"`
	ParentThumbItemID     string            `json:"ParentThumbItemId"`
	ParentThumbImageTag   string            `json:"ParentThumbImageTag"`
	SeriesThumbImageTag   string            `json:"SeriesThumbImageTag"`
	MediaStreams          []rawStreamDTO    `json:"MediaStreams"`
	Similar               []rawItemDTO      `json:"Similar"`
	ID                    string            `json:"Id"`
	Name                  string            `json:"Name"`
	Type                  string            `json:"Type"`
	CollectionType        string            `json:"CollectionType"`
	IsFolder              bool              `json:"IsFolder"`
	Overview              string            `json:"Overview"`
	Taglines              []string          `json:"Taglines"`
	ProductionYear        int               `json:"ProductionYear"`
	Container             string            `json:"Container"`
	CommunityRating       float64           `json:"CommunityRating"`
	OfficialRating        string            `json:"OfficialRating"`
	Genres                []string          `json:"Genres"`
	RunTimeTicks          int64             `json:"RunTimeTicks"`
	IndexNumber           int               `json:"IndexNumber"`
	ParentIndexNumber     int               `json:"ParentIndexNumber"`
	SeriesName            string            `json:"SeriesName"`
	SeriesID              string            `json:"SeriesId"`
	SeasonID              string            `json:"SeasonId"`
	ImageTags             map[string]string `json:"ImageTags"`
	BackdropImageTags     []string          `json:"BackdropImageTags"`
	ParentBackdropItemID  string            `json:"ParentBackdropItemId"`
	ParentBackdropTags    []string          `json:"ParentBackdropImageTags"`
	SeriesLogoImageTag    string            `json:"SeriesLogoImageTag"`
	ParentLogoItemID      string            `json:"ParentLogoItemId"`
	ParentLogoImageTag    string            `json:"ParentLogoImageTag"`
	SeriesPrimaryImageTag string            `json:"SeriesPrimaryImageTag"`
	Studios               []struct {
		Name string `json:"Name"`
	} `json:"Studios"`
	People       []rawPersonDTO      `json:"People"`
	Chapters     []rawChapterDTO     `json:"Chapters"`
	MediaSources []rawMediaSourceDTO `json:"MediaSources"`
	UserData     *rawUserDataDTO     `json:"UserData"`
}

type rawPersonDTO struct {
	ID              string `json:"Id"`
	Name            string `json:"Name"`
	Role            string `json:"Role"`
	Type            string `json:"Type"`
	PrimaryImageTag string `json:"PrimaryImageTag"`
}

type rawChapterDTO struct {
	MarkerType         string `json:"MarkerType"`
	Name               string `json:"Name"`
	StartPositionTicks int64  `json:"StartPositionTicks"`
	ImageTag           string `json:"ImageTag"`
}

type rawUserDataDTO struct {
	PlaybackPositionTicks int64    `json:"PlaybackPositionTicks"`
	PlayedPercentage      float64  `json:"PlayedPercentage"`
	UnplayedItemCount     int      `json:"UnplayedItemCount"`
	Played                bool     `json:"Played"`
	IsFavorite            bool     `json:"IsFavorite"`
	LastPlayedDate        string   `json:"LastPlayedDate,omitempty"`
	PlayCount             int      `json:"PlayCount"`
	Rating                *float64 `json:"Rating,omitempty"`
	Key                   string   `json:"Key,omitempty"`
}

type rawMediaSourceDTO struct {
	ID                   string          `json:"Id"`
	Name                 string          `json:"Name"`
	Path                 string          `json:"Path"`
	Container            string          `json:"Container"`
	Bitrate              int             `json:"Bitrate"`
	Size                 int64           `json:"Size"`
	RunTimeTicks         int64           `json:"RunTimeTicks"`
	SupportsDirectPlay   bool            `json:"SupportsDirectPlay"`
	SupportsDirectStream bool            `json:"SupportsDirectStream"`
	SupportsTranscoding  bool            `json:"SupportsTranscoding"`
	DirectStreamURL      string          `json:"DirectStreamUrl"`
	TranscodingURL       string          `json:"TranscodingUrl"`
	MediaStreams         []rawStreamDTO  `json:"MediaStreams"`
	Chapters             []rawChapterDTO `json:"Chapters"`
}

type rawStreamDTO struct {
	IsForced          bool    `json:"IsForced"`
	IsHearingImpaired bool    `json:"IsHearingImpaired"`
	DeliveryURL       string  `json:"DeliveryUrl"`
	VideoRangeType    string  `json:"VideoRangeType"`
	ColorTransfer     string  `json:"ColorTransfer"`
	ColorPrimaries    string  `json:"ColorPrimaries"`
	ColorSpace        string  `json:"ColorSpace"`
	SampleRate        int     `json:"SampleRate"`
	Index             int     `json:"Index"`
	Type              string  `json:"Type"` // Video, Audio, Subtitle
	Codec             string  `json:"Codec"`
	Language          string  `json:"Language"`
	DisplayTitle      string  `json:"DisplayTitle"`
	Title             string  `json:"Title"`
	IsDefault         bool    `json:"IsDefault"`
	IsExternal        bool    `json:"IsExternal"`
	Width             int     `json:"Width"`
	Height            int     `json:"Height"`
	BitRate           int     `json:"BitRate"`
	VideoRange        string  `json:"VideoRange"`
	BitDepth          int     `json:"BitDepth"`
	Profile           string  `json:"Profile"`
	Channels          int     `json:"Channels"`
	ChannelLayout     string  `json:"ChannelLayout"`
	RealFrameRate     float64 `json:"RealFrameRate"`
	AvgFrameRate      float64 `json:"AverageFrameRate"`
}

func (c *Client) mapItems(ep Endpoint, dtos []rawItemDTO) []MediaItem {
	out := make([]MediaItem, 0, len(dtos))
	for _, d := range dtos {
		out = append(out, c.mapRawItem(ep, d))
	}
	return out
}

func (c *Client) mapRawItem(ep Endpoint, d rawItemDTO) MediaItem {
	item := MediaItem{ID: d.ID, ServerID: ep.ServerID, Name: d.Name, OriginalTitle: d.OriginalTitle, Type: d.Type,
		Overview: d.Overview, Year: d.ProductionYear, PremiereDate: d.PremiereDate, RuntimeTicks: d.RunTimeTicks,
		CommunityRating: normalizeRating(d.CommunityRating), CriticRating: d.CriticRating, TMDBRating: normalizeRating(d.TMDBRating),
		IMDbRating: normalizeRating(d.IMDbRating), Genres: nonNilStrings(d.Genres), Taglines: nonNilStrings(d.Taglines),
		SeriesID: d.SeriesID, SeriesName: d.SeriesName, SeasonID: d.SeasonID, MediaBadges: []string{},
	}
	if item.TMDBRating == 0 && d.ProviderIDs.lookup("tmdb") != "" {
		item.TMDBRating = item.CommunityRating
	}
	switch d.Type {
	case "Season":
		item.SeasonNumber = d.IndexNumber
	case "Episode":
		item.SeasonNumber, item.EpisodeNumber = d.ParentIndexNumber, d.IndexNumber
	}
	if d.UserData != nil {
		item.PositionTicks = d.UserData.PlaybackPositionTicks
		item.UnplayedCount = d.UserData.UnplayedItemCount
		item.Played = d.UserData.Played
		item.IsFavorite = d.UserData.IsFavorite
	}
	// Artwork paths routed through local Wails asset middleware (token-free in DOM).
	if tag := d.ImageTags["Primary"]; tag != "" {
		item.PrimaryImageURL = artworkURL(ep.ServerID, d.ID, "primary", tag, widthForQuality(480, ep.ImageQuality))
	} else if d.Type == "Episode" && d.SeriesID != "" && d.SeriesPrimaryImageTag != "" {
		item.PrimaryImageURL = artworkURL(ep.ServerID, d.SeriesID, "primary", d.SeriesPrimaryImageTag, widthForQuality(480, ep.ImageQuality))
	}
	if len(d.BackdropImageTags) > 0 {
		item.BackdropImageURL = artworkURL(ep.ServerID, d.ID, "backdrop", d.BackdropImageTags[0], widthForQuality(1280, ep.ImageQuality))
	} else if d.ParentBackdropItemID != "" && len(d.ParentBackdropTags) > 0 {
		item.BackdropImageURL = artworkURL(ep.ServerID, d.ParentBackdropItemID, "backdrop", d.ParentBackdropTags[0], widthForQuality(1280, ep.ImageQuality))
	}
	if tag := d.ImageTags["Logo"]; tag != "" {
		item.LogoImageURL = artworkURL(ep.ServerID, d.ID, "logo", tag, widthForQuality(560, ep.ImageQuality))
	} else if d.ParentLogoItemID != "" && d.ParentLogoImageTag != "" {
		item.LogoImageURL = artworkURL(ep.ServerID, d.ParentLogoItemID, "logo", d.ParentLogoImageTag, widthForQuality(560, ep.ImageQuality))
	} else if d.SeriesID != "" && d.SeriesLogoImageTag != "" {
		item.LogoImageURL = artworkURL(ep.ServerID, d.SeriesID, "logo", d.SeriesLogoImageTag, widthForQuality(560, ep.ImageQuality))
	}

	if tag := d.ImageTags["Thumb"]; tag != "" {
		item.ThumbImageURL = artworkURL(ep.ServerID, d.ID, "thumb", tag, widthForQuality(720, ep.ImageQuality))
	} else if d.ParentThumbItemID != "" && d.ParentThumbImageTag != "" {
		item.ThumbImageURL = artworkURL(ep.ServerID, d.ParentThumbItemID, "thumb", d.ParentThumbImageTag, widthForQuality(720, ep.ImageQuality))
	} else if d.SeriesID != "" && d.SeriesThumbImageTag != "" {
		item.ThumbImageURL = artworkURL(ep.ServerID, d.SeriesID, "thumb", d.SeriesThumbImageTag, widthForQuality(720, ep.ImageQuality))
	}

	source := rawMediaSourceDTO{Container: d.Container, MediaStreams: d.MediaStreams}
	if len(d.MediaSources) > 0 {
		source = mergeMediaSource(d.MediaSources[0], d)
	}
	version := mapMediaSource(source)
	item.Container, item.VideoCodec, item.AudioCodec, item.FrameRate = version.Container, version.VideoCodec, version.AudioCodec, version.FPS
	item.ResolutionLabel, item.HDRLabel, item.FileSizeBytes = version.ResolutionLabel, version.HDRLabel, version.SizeBytes
	for _, badge := range []string{version.ResolutionLabel, version.HDRLabel} {
		if badge != "" {
			item.MediaBadges = append(item.MediaBadges, badge)
		}
	}
	return item
}

func mapMediaSource(ms rawMediaSourceDTO) MediaSourceInfo {
	v := MediaSourceInfo{
		ID:           ms.ID,
		Name:         ms.Name,
		Container:    ms.Container,
		Bitrate:      ms.Bitrate,
		SizeBytes:    ms.Size,
		RuntimeTicks: ms.RunTimeTicks, MediaStreams: mapMediaStreams(ms.MediaStreams),
	}
	if v.Name == "" {
		v.Name = "默认版本"
	}
	for _, st := range ms.MediaStreams {
		switch st.Type {
		case "Video":
			if v.VideoCodec == "" {
				v.VideoCodec = st.Codec
				v.Width = st.Width
				v.Height = st.Height
				v.VideoRange = st.VideoRange
				v.VideoRangeType = st.VideoRangeType
				v.HDRLabel = hdrLabel(st)
				v.BitDepth = st.BitDepth
				v.Profile = st.Profile
				v.FPS = st.RealFrameRate
				if v.FPS <= 0 {
					v.FPS = st.AvgFrameRate
				}
				if v.Bitrate == 0 {
					v.Bitrate = st.BitRate
				}
			}
		case "Audio":
			if v.AudioCodec == "" {
				v.AudioCodec = st.Codec
				v.Channels = st.Channels
				v.ChannelLayout = st.ChannelLayout
			}
		}
	}
	v.ResolutionLabel = resolutionLabel(v.Width, v.Height)
	return v
}

func artworkURL(serverID, itemID, kind, tag string, maxWidth int) string {
	q := url.Values{}
	if tag != "" {
		q.Set("tag", tag)
	}
	if maxWidth > 0 {
		q.Set("maxWidth", strconv.Itoa(maxWidth))
	}
	base := fmt.Sprintf("/artwork/%s/%s/%s", url.PathEscape(serverID), url.PathEscape(itemID), kind)
	if len(q) > 0 {
		return base + "?" + q.Encode()
	}
	return base
}

func widthForQuality(base int, quality string) int {
	switch strings.ToLower(strings.TrimSpace(quality)) {
	case "original":
		return 0
	case "medium":
		return (base * 2) / 3
	default:
		return base
	}
}

func nonNilStrings(in []string) []string {
	if in == nil {
		return []string{}
	}
	return in
}

func nonNilInts(in []int) []int {
	if in == nil {
		return []int{}
	}
	return in
}
