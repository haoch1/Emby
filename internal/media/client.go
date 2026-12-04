package media

import (
	"bytes"
	"cmp"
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

// Poster walls and shelves don't need every file version and audio/subtitle track.
const defaultItemFields = "Overview,Taglines,Genres,OriginalTitle,ChildCount,CommunityRating,CriticRating,Width,Height,VideoCodec,AudioCodec,Container,Size,RealFrameRate,AverageFrameRate"
const detailItemFields = defaultItemFields + ",ProviderIds,MediaSources,MediaStreams,People,Chapters,Studios,ExternalUrls"

// Endpoint identifies a server URL and decrypted user credentials for API calls.
type Endpoint struct {
	APIPrefix      *string // prefix learned during login on this primary route
	BackupLine     bool
	RemoteServerID string
	ServerType     string
	ServerID       string
	ServerName     string
	Address        string
	Username       string
	UserID         string
	AccessToken    string
	ImageQuality   string // "high" | "medium" | "original"
}

// AuthResult carries server metadata returned on login.
type AuthResult struct {
	APIPrefix      string
	ServerType     string
	ServerName     string
	RemoteServerID string
	UserID         string
	Username       string
	AccessToken    string
}

// Client communicates with Emby and Jellyfin HTTP APIs.
type Client struct {
	netMgr    *netx.Manager
	deviceID  string
	publicIDs sync.Map // normalized address -> server ID observed without credentials
	discovery sync.Map // address -> *prefixDiscovery while public info is in flight
	prefixes  sync.Map // normalized base address -> "" or "/emby"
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
	for _, prefix := range c.prefixCandidates(base) {
		auth = authDTO{}
		reqURL := base + prefix + "/Users/AuthenticateByName"
		if err := c.doJSON(ctx, http.MethodPost, reqURL, "", bodyPayload, &auth); err != nil {
			lastErr = err
			if missingRoute(err) {
				continue
			}
			return AuthResult{}, err
		}
		if auth.AccessToken != "" && auth.User.ID != "" {
			usedPrefix = prefix
			break
		}
		return AuthResult{}, errors.New("服务器返回了不完整的登录信息")
	}
	if auth.AccessToken == "" || auth.User.ID == "" {
		if lastErr != nil {
			return AuthResult{}, lastErr
		}
		return AuthResult{}, errors.New("无法连接或认证到媒体服务器")
	}
	c.prefixes.Store(base, usedPrefix)
	c.netMgr.AllowLoginToken(base, auth.AccessToken)

	var sysInfo publicInfo
	_ = c.doJSON(ctx, http.MethodGet, base+usedPrefix+"/System/Info/Public", "", nil, &sysInfo)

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
		APIPrefix:      usedPrefix,
		ServerType:     serverType,
		ServerName:     sysInfo.ServerName,
		RemoteServerID: serverID,
		UserID:         auth.User.ID,
		Username:       name,
		AccessToken:    auth.AccessToken,
	}, nil
}

// AuthenticateToken validates an existing user token.
func (c *Client) AuthenticateToken(ctx context.Context, serverURL, token, userID string) (AuthResult, error) {
	if strings.TrimSpace(token) == "" {
		return AuthResult{}, errors.New("需要服务器访问令牌")
	}
	base, err := normalizeBaseURL(serverURL)
	if err != nil {
		return AuthResult{}, err
	}
	path := "/Users/Me"
	c.netMgr.AllowLoginToken(base, token)
	if userID != "" {
		path = "/Users/" + url.PathEscape(userID)
	}
	for _, prefix := range c.prefixCandidates(base) {
		var user struct{ ID, Name, ServerID, ServerName string }
		if err := c.doJSON(ctx, http.MethodGet, base+prefix+path, token, nil, &user); err != nil {
			if missingRoute(err) {
				continue
			}
			return AuthResult{}, err
		}
		if user.ID == "" {
			return AuthResult{}, errors.New("服务器返回了不完整的用户信息")
		}
		c.prefixes.Store(base, prefix)
		var info publicInfo
		_ = c.doJSON(ctx, http.MethodGet, base+prefix+"/System/Info/Public", "", nil, &info)
		if info.ID == "" {
			info.ID = user.ServerID
		}
		if info.ServerName == "" {
			info.ServerName = user.ServerName
		}
		return AuthResult{APIPrefix: prefix, ServerType: serverType(info.ProductName), ServerName: info.ServerName, RemoteServerID: info.ID,
			UserID: user.ID, Username: user.Name, AccessToken: token}, nil
	}
	return AuthResult{}, errors.New("找不到服务器的用户接口")
}

type publicInfo struct{ ID, ServerName, ProductName string }

func serverType(raw string) string {
	if strings.Contains(strings.ToLower(raw), "jellyfin") {
		return "jellyfin"
	}
	return "emby"
}

func (c *Client) publicServerInfo(ctx context.Context, address string) (publicInfo, string, error) {
	base, err := normalizeBaseURL(address)
	if err != nil {
		return publicInfo{}, "", err
	}
	for _, prefix := range c.prefixCandidates(base) {
		var info publicInfo
		err = c.doJSON(ctx, http.MethodGet, base+prefix+"/System/Info/Public", "", nil, &info)
		if err == nil {
			c.publicIDs.Store(base, info.ID)
			c.prefixes.Store(base, prefix)
			return info, prefix, nil
		}
		if !missingRoute(err) {
			break
		}
	}
	return publicInfo{}, "", err
}

func (c *Client) VerifyServerIdentity(ctx context.Context, address, expected string) error {
	if expected == "" {
		return errors.New("主线路缺少服务器 ID，请先在主线路重新登录")
	}
	info, _, err := c.publicServerInfo(ctx, address)
	if err != nil {
		return err
	}
	if info.ID == "" || info.ID != expected {
		return errors.New("线路的服务器 ID 与主线路不一致或无法验证")
	}
	return nil
}

func (c *Client) Ping(ctx context.Context, serverURL string) (int64, error) {
	start := time.Now()
	_, _, err := c.publicServerInfo(ctx, serverURL)
	if err != nil {
		return 0, err
	}
	return max(1, time.Since(start).Milliseconds()), nil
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
	q := url.Values{"Limit": {strconv.Itoa(limit)}, "Fields": {defaultItemFields}, "MediaTypes": {"Video"}, "GroupItems": {"true"}}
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
		Genres    []json.RawMessage
		Years     []int
		ItemTypes []string
	}
	if err := c.apiGet(ctx, ep, "/Items/Filters", q, &filters); err != nil {
		var status *httpStatusError
		if !errors.As(err, &status) || (status.Status != http.StatusNotFound && status.Status != http.StatusMethodNotAllowed) {
			return LibraryFilterOptions{}, err
		}
		if err := c.apiGet(ctx, ep, "/Items/Filters2", q, &filters); err != nil {
			return LibraryFilterOptions{}, err
		}
	}
	genres := make([]string, 0, len(filters.Genres))
	for _, raw := range filters.Genres {
		var name string
		if err := json.Unmarshal(raw, &name); err != nil {
			var genre struct{ Name string }
			if err := json.Unmarshal(raw, &genre); err != nil {
				return LibraryFilterOptions{}, err
			}
			name = genre.Name
		}
		if name = strings.TrimSpace(name); name != "" {
			genres = append(genres, name)
		}
	}
	sort.Sort(sort.Reverse(sort.IntSlice(filters.Years)))
	return LibraryFilterOptions{Genres: genres, Years: nonNilInts(filters.Years), Types: nonNilStrings(filters.ItemTypes)}, nil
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

// SearchPeople queries the user-scoped people index without enumerating the library.
func (c *Client) SearchPeople(ctx context.Context, ep Endpoint, query string, start, limit int) (MediaPage, error) {
	if strings.TrimSpace(query) == "" {
		return MediaPage{Items: []MediaItem{}}, nil
	}
	if limit <= 0 {
		limit = 40
	}
	q := url.Values{"UserId": {ep.UserID}, "SearchTerm": {strings.TrimSpace(query)}, "StartIndex": {strconv.Itoa(max(start, 0))},
		"Limit": {strconv.Itoa(min(100, limit))}, "EnableImageTypes": {"Primary"}, "ImageTypeLimit": {"1"}}
	var dto itemsDTO
	if err := c.apiGet(ctx, ep, "/Persons", q, &dto); err != nil {
		if !missingRoute(err) {
			return MediaPage{}, err
		}
		q.Set("IncludeItemTypes", "Person")
		q.Set("Recursive", "true")
		if err := c.userItemsQuery(ctx, ep, q, &dto); err != nil {
			return MediaPage{}, err
		}
	}
	// Some people index implementations omit Type on person-only responses.
	for i := range dto.Items {
		if dto.Items[i].Type == "" {
			dto.Items[i].Type = "Person"
		}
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
	if strings.TrimSpace(itemID) == "" {
		return rawItemDTO{}, errors.New("请选择媒体条目")
	}
	var raw rawItemDTO
	err := c.apiGet(ctx, ep, fmt.Sprintf("/Users/%s/Items/%s", url.PathEscape(ep.UserID), url.PathEscape(itemID)), nil, &raw)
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
	if strings.TrimSpace(itemID) == "" {
		return nil, errors.New("请选择媒体条目")
	}
	if limit <= 0 {
		limit = 16
	}
	q := url.Values{
		"UserId": {ep.UserID},
		"Limit":  {strconv.Itoa(min(limit, 100))},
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
		"UserId":             ep.UserID,
		"EnableDirectPlay":   true,
		"EnableDirectStream": true,
		"EnableTranscoding":  false,
		"IsPlayback":         true,
		"DeviceProfile": map[string]any{
			"Name": "Emby Desktop libmpv",
			"DirectPlayProfiles": []map[string]string{
				{"Type": "Video", "Container": "mkv,matroska,mp4,m4v,mov,webm,avi,ts,mpegts,m2ts,mts,hls,m3u8,asf,wmv,mpg,mpeg,flv,ogv"},
			},
			"SubtitleProfiles": nativeSubtitleProfiles(),
		},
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
	if options.SubtitleIndex != nil && *options.SubtitleIndex != -1 {
		payload["SubtitleStreamIndex"] = max(-1, *options.SubtitleIndex)
	}
	var dto playbackInfoDTO
	base, err := c.resolvedBase(ctx, ep)
	if err != nil {
		return dto, "", err
	}
	target := base + "/Items/" + url.PathEscape(itemID) + "/PlaybackInfo?" + q.Encode()
	if err := c.doJSON(ctx, http.MethodPost, target, ep.AccessToken, payload, &dto); err != nil {
		return dto, "", err
	}
	return dto, base, nil
}

func (c *Client) ReportPlayback(ctx context.Context, ep Endpoint, action string, event PlaybackCheckIn) error {
	path := "/Sessions/Playing/Progress"
	switch action {
	case "start":
		path = "/Sessions/Playing"
	case "stop":
		path = "/Sessions/Playing/Stopped"
	case "progress":
	default:
		return errors.New("无效的播放会话事件")
	}
	return c.apiCall(ctx, ep, http.MethodPost, path, nil, event, nil)
}

func PlaybackReportingDenied(err error) bool {
	var status *httpStatusError
	return errors.As(err, &status) && (status.Status == http.StatusUnauthorized || status.Status == http.StatusForbidden)
}

// SearchRemoteSubtitles queries provider subtitles for itemID via Emby RemoteSearch.
func (c *Client) SearchRemoteSubtitles(ctx context.Context, ep Endpoint, itemID, sourceID, language string) ([]RemoteSubtitleOption, error) {
	if itemID == "" || sourceID == "" {
		return nil, errors.New("当前片源的信息不完整")
	}
	if language == "" {
		language = "chi"
	}
	var dtos []struct {
		ID                 string `json:"Id"`
		Name               string `json:"Name"`
		ProviderName       string `json:"ProviderName"`
		Language           string `json:"Language"`
		ThreeLetterISOName string `json:"ThreeLetterISOLanguageName"`
		Format             string `json:"Format"`
	}
	path := fmt.Sprintf("/Items/%s/RemoteSearch/Subtitles/%s", url.PathEscape(itemID), url.PathEscape(language))
	if err := c.apiGet(ctx, ep, path, url.Values{"MediaSourceId": {sourceID}}, &dtos); err != nil {
		return nil, err
	}
	out := make([]RemoteSubtitleOption, 0, len(dtos))
	seen := make(map[string]bool)
	for _, d := range dtos {
		if !validSubtitleID(d.ID) || seen[d.ID] {
			continue
		}
		fmtExt := strings.ToLower(strings.TrimSpace(d.Format))
		switch fmtExt {
		case "subrip":
			fmtExt = "srt"
		case "webvtt":
			fmtExt = "vtt"
		case "srt", "vtt", "ass", "ssa":
		default:
			continue
		}
		seen[d.ID] = true
		if d.Language == "" {
			d.Language = d.ThreeLetterISOName
		}
		if d.Name == "" {
			d.Name = strings.ToUpper(fmtExt) + " 字幕"
		}
		out = append(out, RemoteSubtitleOption{
			ID:       d.ID,
			Title:    d.Name,
			Language: d.Language,
			Provider: d.ProviderName,
			Format:   fmtExt,
		})
	}
	return out, nil
}

// FetchArtwork fetches image bytes for an Emby item/person directly from upstream.
func (c *Client) FetchArtwork(ctx context.Context, ep Endpoint, itemID, kind, tag string, maxWidth, quality int) ([]byte, string, error) {
	imageType, valid := ArtworkImageType(kind)
	if !valid {
		return nil, "", errors.New("图片类型无效")
	}
	base, err := c.resolvedBase(ctx, ep)
	if err != nil {
		return nil, "", err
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
		return nil, "", &httpStatusError{Status: resp.StatusCode}
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, (16<<20)+1))
	if err != nil {
		return nil, "", err
	}
	if len(data) == 0 || len(data) > 16<<20 {
		return nil, "", errors.New("invalid artwork size")
	}
	ct := resp.Header.Get("Content-Type")
	if ct == "" || strings.HasPrefix(ct, "application/octet-stream") {
		ct = http.DetectContentType(data)
	}
	return data, ct, nil
}

// ── Internal HTTP & DTO helpers ────────────────────────────────────────

type httpStatusError struct {
	Status int
}

func (e *httpStatusError) HTTPStatus() int { return e.Status }

func (e *httpStatusError) Error() string {
	switch e.Status {
	case http.StatusUnauthorized:
		return "服务器未接受登录凭据或会话已失效（401），请重新登录"
	case http.StatusForbidden:
		return "服务器拒绝此操作（403），请检查账户权限和服务器规则"
	case http.StatusTooManyRequests:
		return "服务器正在限流（429），请稍后再试"
	default:
		return fmt.Sprintf("媒体服务器返回错误 (%d)", e.Status)
	}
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
	base, err := c.discoverBase(ctx, ep)
	if err != nil || !ep.BackupLine {
		return base, err
	}
	address, err := normalizeBaseURL(ep.Address)
	if err != nil {
		return "", err
	}
	if id, ok := c.publicIDs.Load(address); ok {
		if ep.RemoteServerID == "" || id.(string) != ep.RemoteServerID {
			return "", errors.New("备用线路的服务器身份无法验证，请检查线路设置")
		}
		return base, nil
	}
	return base, c.VerifyServerIdentity(ctx, ep.Address, ep.RemoteServerID)
}

func (c *Client) discoverBase(ctx context.Context, ep Endpoint) (string, error) {
	base, err := normalizeBaseURL(ep.Address)
	if err != nil {
		return "", err
	}
	if !ep.BackupLine && ep.APIPrefix != nil && (*ep.APIPrefix == "" || *ep.APIPrefix == "/emby") {
		return base + *ep.APIPrefix, nil
	}
	if p, ok := c.prefixes.Load(base); ok {
		return base + p.(string), nil
	}
	// Concurrent artwork and metadata can be the first requests after restart.
	call := &prefixDiscovery{done: make(chan struct{})}
	if existing, loaded := c.discovery.LoadOrStore(base, call); loaded {
		other := existing.(*prefixDiscovery)
		select {
		case <-other.done:
			return other.base, other.err
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
	defer func() { close(call.done); c.discovery.Delete(base) }()
	if p, ok := c.prefixes.Load(base); ok {
		call.base = base + p.(string)
		return call.base, nil
	}
	_, prefix, err := c.publicServerInfo(ctx, ep.Address)
	if missingRoute(err) {
		// Compatible servers can expose only authenticated library routes.
		prefix = c.prefixCandidates(base)[0]
		c.prefixes.Store(base, prefix)
		err = nil
	}
	call.base, call.err = base+prefix, err
	return call.base, call.err
}

type prefixDiscovery struct {
	done chan struct{}
	base string
	err  error
}

func (c *Client) prefixCandidates(base string) []string {
	if prefix, ok := c.prefixes.Load(base); ok {
		return []string{prefix.(string)}
	}
	if u, err := url.Parse(base); err == nil && strings.HasSuffix(strings.ToLower(u.Path), "/emby") {
		return []string{""}
	}
	return []string{"", "/emby"}
}

func missingRoute(err error) bool {
	var e *httpStatusError
	return errors.As(err, &e) && (e.Status == http.StatusNotFound || e.Status == http.StatusMethodNotAllowed)
}

func (c *Client) doJSON(ctx context.Context, method, fullURL, token string, reqBody any, out any) error {
	var reader io.Reader
	if reqBody != nil {
		payload, err := json.Marshal(reqBody)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(payload)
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
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return &httpStatusError{Status: resp.StatusCode}
	}
	if out == nil {
		return nil
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, (16<<20)+1))
	if err != nil {
		return err
	}
	if len(raw) > 16<<20 {
		return errors.New("server response too large")
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("invalid server response: %w", err)
	}
	return nil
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

// AuthHeaders identifies the user when fetching negotiated media or subtitles.
func (c *Client) AuthHeaders(ep Endpoint) http.Header {
	h := make(http.Header)
	c.setAuthHeaders(h, ep.AccessToken)
	h.Set("Accept", "*/*")
	return h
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
	ErrorCode     string              `json:"ErrorCode"`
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
	PrimaryImageTag       string            `json:"PrimaryImageTag"`
	PrimaryImageItemID    string            `json:"PrimaryImageItemId"`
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
	VideoCodec            string            `json:"VideoCodec"`
	AudioCodec            string            `json:"AudioCodec"`
	Width                 int               `json:"Width"`
	Height                int               `json:"Height"`
	Size                  int64             `json:"Size"`
	RealFrameRate         float64           `json:"RealFrameRate"`
	AverageFrameRate      float64           `json:"AverageFrameRate"`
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
	ScreenshotImageTags   []string          `json:"ScreenshotImageTags"`
	ExternalURLs          []ExternalURL     `json:"ExternalUrls"`
	Studios               []struct {
		ID   json.RawMessage `json:"Id"`
		Name string          `json:"Name"`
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
	ChapterIndex       *int   `json:"ChapterIndex"`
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
	DefaultAudioIndex    *int            `json:"DefaultAudioStreamIndex"`
	ID                   string          `json:"Id"`
	Name                 string          `json:"Name"`
	Path                 string          `json:"Path"`
	Container            string          `json:"Container"`
	MimeType             string          `json:"MimeType"`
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
	DeliveryFormat       string  `json:"DeliveryFormat"`
	ExtendedVideoType    string  `json:"ExtendedVideoType"`
	ExtendedVideoSubType string  `json:"ExtendedVideoSubType"`
	IsForced             bool    `json:"IsForced"`
	IsHearingImpaired    bool    `json:"IsHearingImpaired"`
	DeliveryURL          string  `json:"DeliveryUrl"`
	VideoRangeType       string  `json:"VideoRangeType"`
	ColorTransfer        string  `json:"ColorTransfer"`
	ColorPrimaries       string  `json:"ColorPrimaries"`
	ColorSpace           string  `json:"ColorSpace"`
	SampleRate           int     `json:"SampleRate"`
	Index                int     `json:"Index"`
	Type                 string  `json:"Type"` // Video, Audio, Subtitle
	Codec                string  `json:"Codec"`
	Language             string  `json:"Language"`
	DisplayTitle         string  `json:"DisplayTitle"`
	Title                string  `json:"Title"`
	IsDefault            bool    `json:"IsDefault"`
	IsExternal           bool    `json:"IsExternal"`
	Width                int     `json:"Width"`
	Height               int     `json:"Height"`
	BitRate              int     `json:"BitRate"`
	VideoRange           string  `json:"VideoRange"`
	BitDepth             int     `json:"BitDepth"`
	Profile              string  `json:"Profile"`
	Channels             int     `json:"Channels"`
	ChannelLayout        string  `json:"ChannelLayout"`
	RealFrameRate        float64 `json:"RealFrameRate"`
	AvgFrameRate         float64 `json:"AverageFrameRate"`
}

func (c *Client) mapItems(ep Endpoint, dtos []rawItemDTO) []MediaItem {
	out := make([]MediaItem, 0, len(dtos))
	for _, d := range dtos {
		out = append(out, c.mapRawItem(ep, d))
	}
	return out
}

func isMultiItemContainer(itemType string) bool {
	switch itemType {
	case "Series", "Season", "BoxSet", "Folder", "Playlist":
		return true
	default:
		return false
	}
}

func primaryArtwork(ep Endpoint, d rawItemDTO) string {
	id, tag := d.ID, d.ImageTags["Primary"]
	if tag == "" && d.PrimaryImageTag != "" {
		id, tag = cmp.Or(d.PrimaryImageItemID, d.ID), d.PrimaryImageTag
	}
	if tag == "" && (d.Type == "Episode" || d.Type == "Season") && d.SeriesID != "" {
		id, tag = d.SeriesID, d.SeriesPrimaryImageTag
	}
	if tag == "" {
		return ""
	}
	return artworkURL(ep.ServerID, id, "primary", tag, widthForQuality(480, ep.ImageQuality))
}

func (c *Client) mapRawItem(ep Endpoint, d rawItemDTO) MediaItem {
	item := MediaItem{ID: d.ID, ServerID: ep.ServerID, Name: d.Name, OriginalTitle: d.OriginalTitle, Type: d.Type,
		Overview: d.Overview, Year: d.ProductionYear, PremiereDate: d.PremiereDate, RuntimeTicks: d.RunTimeTicks,
		CommunityRating: normalizeRating(d.CommunityRating), CriticRating: d.CriticRating, TMDBRating: normalizeRating(d.TMDBRating),
		IMDbRating: normalizeRating(d.IMDbRating), Genres: nonNilStrings(d.Genres), Taglines: nonNilStrings(d.Taglines),
		SeriesID: d.SeriesID, SeriesName: d.SeriesName, SeasonID: d.SeasonID, MediaBadges: []string{},
	}
	switch d.Type {
	case "Season":
		item.SeasonNumber = d.IndexNumber
	case "Episode":
		item.SeasonNumber, item.EpisodeNumber = d.ParentIndexNumber, d.IndexNumber
	}
	if d.UserData != nil {
		item.PositionTicks = d.UserData.PlaybackPositionTicks
		if isMultiItemContainer(d.Type) {
			item.UnplayedCount = d.UserData.UnplayedItemCount
		}
		item.Played = d.UserData.Played
		item.IsFavorite = d.UserData.IsFavorite
	}
	// Artwork paths routed through local Wails asset middleware (token-free in DOM).
	item.PrimaryImageURL = primaryArtwork(ep, d)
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
	version := summarizeMediaSource(source)
	// Emby can return item-level technical metadata even when streams are omitted.
	if len(d.MediaSources) <= 1 {
		version.VideoCodec = cmp.Or(version.VideoCodec, d.VideoCodec)
		version.AudioCodec = cmp.Or(version.AudioCodec, d.AudioCodec)
		if version.ResolutionLabel == "" {
			version.ResolutionLabel = resolutionLabel(d.Width, d.Height)
		}
		version.FPS = cmp.Or(version.FPS, max(0, d.RealFrameRate), max(0, d.AverageFrameRate))
		version.SizeBytes = cmp.Or(version.SizeBytes, d.Size)
	}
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
	v := summarizeMediaSource(ms)
	v.MediaStreams = mapMediaStreams(ms.MediaStreams)
	return v
}

// Lists display a source summary. Track selectors also need individual streams.
func summarizeMediaSource(ms rawMediaSourceDTO) MediaSourceInfo {
	v := MediaSourceInfo{
		ID:           ms.ID,
		Name:         ms.Name,
		Container:    ms.Container,
		Bitrate:      ms.Bitrate,
		SizeBytes:    ms.Size,
		RuntimeTicks: ms.RunTimeTicks,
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
				v.VideoRangeType = streamRangeType(st)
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
