// Package store persists Emby and Jellyfin profiles, preferences, and watch history.
package store

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"emby/internal/protected"
)

type SecretBox interface {
	Protect([]byte) ([]byte, error)
	Unprotect([]byte) ([]byte, error)
}

type dpapiBox struct{}

func (dpapiBox) Protect(plain []byte) ([]byte, error)    { return protected.Protect(plain) }
func (dpapiBox) Unprotect(cipher []byte) ([]byte, error) { return protected.Unprotect(cipher) }
func DefaultSecretBox() SecretBox                        { return dpapiBox{} }

type ServerLine struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Address string `json:"address"`
	Primary bool   `json:"primary"`
	Active  bool   `json:"active,omitempty"`
}

type ServerProfile struct {
	APIPrefix       *string      `json:"apiPrefix,omitempty"`
	ID              string       `json:"id"`
	Name            string       `json:"name"`
	Address         string       `json:"address"`
	Username        string       `json:"username"`
	UserID          string       `json:"userId"`
	RemoteServerID  string       `json:"remoteServerId"`
	ServerName      string       `json:"serverName"`
	ServerType      string       `json:"serverType"`
	Private         bool         `json:"private"`
	ActiveLineID    string       `json:"activeLineId"`
	ActiveLineName  string       `json:"activeLineName,omitempty"`
	Lines           []ServerLine `json:"lines"`
	LastWatchedText string       `json:"lastWatchedText,omitempty"`
}

type DanmakuSource struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Address string `json:"address"`
}

type DanmakuBinding struct {
	SourceID  string `json:"sourceId"`
	EpisodeID string `json:"episodeId"`
	Title     string `json:"title,omitempty"`
	Disabled  bool   `json:"disabled,omitempty"`
}

type serverEntry struct {
	ServerProfile
	TokenEnc    []byte            `json:"tokenEnc,omitempty"`
	PasswordEnc []byte            `json:"passwordEnc,omitempty"`
	LineTokens  map[string][]byte `json:"lineTokens,omitempty"`
}

type configData struct {
	Version         int                                        `json:"version"`
	DeviceID        string                                     `json:"deviceId,omitempty"`
	ActiveServerID  string                                     `json:"activeServerId,omitempty"`
	Servers         []serverEntry                              `json:"servers,omitempty"`
	Preferences     Preferences                                `json:"preferences"`
	DanmakuBindings map[string]DanmakuBinding                  `json:"danmakuBindings,omitempty"`
	SeriesPlayback  map[string]map[string]SeriesPlaybackMemory `json:"seriesPlayback,omitempty"`
	WatchRecords    []WatchRecord                              `json:"watchRecords,omitempty"`
}

type ActiveEndpoint struct {
	APIPrefix      *string
	BackupLine     bool
	ServerType     string
	ServerID       string
	ServerName     string
	RemoteServerID string
	LineID         string
	LineName       string
	Address        string
	Username       string
	UserID         string
	AccessToken    string
}

type ConfigStore struct {
	mu   sync.RWMutex
	dir  string
	path string
	box  SecretBox
	data configData
}

func OpenConfigStore(dataDir string, box SecretBox) (*ConfigStore, error) {
	if dataDir == "" {
		var err error
		dataDir, err = DefaultDataDirectory()
		if err != nil {
			return nil, err
		}
	}
	if box == nil {
		box = DefaultSecretBox()
	}
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		return nil, fmt.Errorf("create data directory: %w", err)
	}
	s := &ConfigStore{dir: dataDir, path: filepath.Join(dataDir, "config.json"), box: box}
	raw, err := os.ReadFile(s.path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("read config: %w", err)
	}
	if err == nil && len(raw) == 0 {
		return nil, errors.New("empty configuration file")
	}
	parsed, rewrite, err := decodeConfig(raw)
	if err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	if strings.TrimSpace(parsed.DeviceID) == "" {
		parsed.DeviceID = NewID("win")
		rewrite = true
	}
	if rewrite {
		if err := s.save(parsed); err != nil {
			return nil, err
		}
	}
	s.data = parsed
	return s, nil
}

func (s *ConfigStore) DeviceID() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.data.DeviceID
}

// change publishes a snapshot only after it is saved successfully.
func (s *ConfigStore) change(update func(*configData) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := s.data
	next.Servers = slices.Clone(next.Servers)
	next.WatchRecords = slices.Clone(next.WatchRecords)
	next.DanmakuBindings = maps.Clone(next.DanmakuBindings)
	next.SeriesPlayback = make(map[string]map[string]SeriesPlaybackMemory, len(s.data.SeriesPlayback))
	for id, memory := range s.data.SeriesPlayback {
		next.SeriesPlayback[id] = maps.Clone(memory)
	}
	for i := range next.Servers {
		next.Servers[i].Lines = slices.Clone(next.Servers[i].Lines)
		next.Servers[i].LineTokens = maps.Clone(next.Servers[i].LineTokens)
	}
	if err := update(&next); err != nil {
		return err
	}
	if err := s.save(next); err != nil {
		return err
	}
	s.data = next
	return nil
}

func (s *ConfigStore) save(data configData) error {
	payload, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	return writeConfigAtomic(s.path, payload)
}

func writeConfigAtomic(path string, payload []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), "config-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	if _, err := tmp.Write(payload); err != nil {
		return err
	}
	if err := tmp.Sync(); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return replaceFile(tmp.Name(), path)
}

func (s *ConfigStore) protect(value string) ([]byte, error) {
	plain := []byte(value)
	defer clear(plain)
	enc, err := s.box.Protect(plain)
	return slices.Clone(enc), err
}

func (s *ConfigStore) ProtectToken(token string) ([]byte, error) {
	if strings.TrimSpace(token) == "" {
		return nil, errors.New("empty access token")
	}
	return s.protect(token)
}

func (s *ConfigStore) UnprotectToken(enc []byte) (string, error) {
	if len(enc) == 0 {
		return "", errors.New("missing encrypted token")
	}
	plain, err := s.box.Unprotect(slices.Clone(enc))
	if err != nil {
		return "", err
	}
	defer clear(plain)
	return string(plain), nil
}

func (s *ConfigStore) GetPreferences() Preferences {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return normalizePreferences(s.data.Preferences)
}

func (s *ConfigStore) SavePreferences(p Preferences) (Preferences, error) {
	p = normalizePreferences(p)
	sources, err := normalizeSources(p.Danmaku.Sources)
	if err != nil {
		return Preferences{}, err
	}
	p.Danmaku.Sources = sources
	err = s.change(func(next *configData) error { next.Preferences = p; return nil })
	if err != nil {
		return Preferences{}, err
	}
	return normalizePreferences(p), nil
}

func (s *ConfigStore) ResetPreferences() (Preferences, error) {
	return s.SavePreferences(DefaultPreferences())
}

func (s *ConfigStore) Servers() ([]ServerProfile, string) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]ServerProfile, len(s.data.Servers))
	for i, e := range s.data.Servers {
		out[i] = profileView(e.ServerProfile)
	}
	return out, s.data.ActiveServerID
}

func (s *ConfigStore) FindServer(id string) (ServerProfile, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	entry := s.data.server(id)
	if entry == nil {
		return ServerProfile{}, false
	}
	return profileView(entry.ServerProfile), true
}

func profileView(profile ServerProfile) ServerProfile {
	profile.Lines = slices.Clone(profile.Lines)
	profile.ActiveLineName = ""
	for i := range profile.Lines {
		line := &profile.Lines[i]
		line.Active = line.ID == profile.ActiveLineID
		if line.Active {
			profile.ActiveLineName = line.Name
		}
	}
	return profile
}

func (d *configData) server(id string) *serverEntry {
	for i := range d.Servers {
		if d.Servers[i].ID == id {
			return &d.Servers[i]
		}
	}
	return nil
}

func (s *ConfigStore) ResolveEndpoint(serverID string) (ActiveEndpoint, error) {
	return s.ResolveLineEndpoint(serverID, "")
}

func (s *ConfigStore) ResolveLineEndpoint(serverID, lineID string) (ActiveEndpoint, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if serverID == "" {
		serverID = s.data.ActiveServerID
	}
	entry := s.data.server(serverID)
	if entry == nil {
		return ActiveEndpoint{}, errors.New("服务器不存在")
	}
	if lineID == "" {
		lineID = entry.ActiveLineID
	}
	ep := ActiveEndpoint{APIPrefix: entry.APIPrefix, ServerType: entry.ServerType, ServerID: entry.ID, ServerName: entry.Name,
		RemoteServerID: entry.RemoteServerID, Address: entry.Address, Username: entry.Username, UserID: entry.UserID}
	token := entry.TokenEnc
	if lineID != "" {
		line, ok := findLine(entry.Lines, lineID)
		if !ok {
			return ActiveEndpoint{}, errors.New("线路不存在")
		}
		ep.BackupLine = !line.Primary
		ep.LineID, ep.LineName, ep.Address = line.ID, line.Name, line.Address
		if enc := entry.LineTokens[lineID]; len(enc) > 0 {
			token = enc
		}
	}
	access, err := s.UnprotectToken(token)
	if err != nil {
		return ActiveEndpoint{}, fmt.Errorf("无法解密服务器凭据，请重新登录: %w", err)
	}
	ep.AccessToken = access
	return ep, nil
}

func (s *ConfigStore) ServerPassword(serverID string) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	entry := s.data.server(serverID)
	if entry == nil {
		return "", errors.New("服务器不存在")
	}
	if len(entry.PasswordEnc) == 0 {
		return "", nil
	}
	return s.UnprotectToken(entry.PasswordEnc)
}

func (s *ConfigStore) UpsertServer(profile ServerProfile, accessToken string, makeActive bool) (ServerProfile, error) {
	return s.SaveServer(profile, accessToken, nil, makeActive)
}

// SaveServer preserves existing credentials when accessToken is empty or password is nil.
// A non-nil empty password clears the saved password.
func (s *ConfigStore) SaveServer(profile ServerProfile, accessToken string, password *string, makeActive bool) (ServerProfile, error) {
	address, err := serverAddress(profile.Address)
	if err != nil {
		return ServerProfile{}, err
	}
	profile.Lines = slices.Clone(profile.Lines)
	profile.Address = address
	profile.ServerType = choice(strings.ToLower(strings.TrimSpace(profile.ServerType)), "emby", "jellyfin")
	var tokenEnc, passwordEnc []byte
	if accessToken != "" {
		tokenEnc, err = s.ProtectToken(accessToken)
		if err != nil {
			return ServerProfile{}, err
		}
	}
	if password != nil && *password != "" {
		passwordEnc, err = s.protect(*password)
		if err != nil {
			return ServerProfile{}, err
		}
	}
	err = s.change(func(next *configData) error {
		entry := next.server(profile.ID)
		if profile.ID == "" {
			for i := range next.Servers {
				candidate := &next.Servers[i]
				if candidate.Address == profile.Address && ((profile.UserID != "" && candidate.UserID == profile.UserID) ||
					(profile.Username != "" && strings.EqualFold(candidate.Username, profile.Username))) {
					entry = candidate
					break
				}
			}
		}
		if entry == nil {
			if len(tokenEnc) == 0 {
				return errors.New("需要服务器访问令牌")
			}
			if profile.ID == "" {
				profile.ID = NewID("srv")
			}
			next.Servers = append(next.Servers, serverEntry{})
			entry = &next.Servers[len(next.Servers)-1]
		} else {
			profile.ID = entry.ID
			if len(profile.Lines) == 0 {
				profile.Lines = slices.Clone(entry.Lines)
			}
			if profile.ActiveLineID == "" {
				profile.ActiveLineID = entry.ActiveLineID
			}
			if profile.LastWatchedText == "" {
				profile.LastWatchedText = entry.LastWatchedText
			}
		}
		if profile.Name == "" {
			profile.Name = firstNonEmpty(profile.ServerName, profile.Address)
		}
		if err := normalizeLines(&profile); err != nil {
			return err
		}
		entry.ServerProfile = profile
		for id := range entry.LineTokens {
			line, ok := findLine(profile.Lines, id)
			if !ok || line.Primary {
				delete(entry.LineTokens, id)
			}
		}
		if len(tokenEnc) > 0 {
			entry.TokenEnc = tokenEnc
		}
		if password != nil {
			entry.PasswordEnc = passwordEnc
		}
		if makeActive || next.ActiveServerID == "" {
			next.ActiveServerID = profile.ID
		}
		return nil
	})
	if err != nil {
		return ServerProfile{}, err
	}
	return profileView(profile), nil
}

func normalizeLines(profile *ServerProfile) error {
	if len(profile.Lines) == 0 {
		profile.Lines = []ServerLine{{Primary: true}}
	}
	primary := slices.IndexFunc(profile.Lines, func(line ServerLine) bool { return line.Primary })
	primary = max(0, primary)
	ids := make(map[string]bool, len(profile.Lines))
	profile.ActiveLineName = ""
	for i := range profile.Lines {
		line := &profile.Lines[i]
		if line.ID == "" {
			line.ID = NewID("line")
		}
		if ids[line.ID] {
			return errors.New("线路 ID 重复")
		}
		ids[line.ID] = true
		line.Primary = i == primary
		line.Active = false
		if line.Primary {
			line.Address = profile.Address
			if line.Name == "" {
				line.Name = "主线路"
			}
		} else {
			address, err := serverAddress(line.Address)
			if err != nil {
				return err
			}
			line.Address = address
			if line.Name == "" {
				line.Name = address
			}
		}
	}
	if !ids[profile.ActiveLineID] {
		profile.ActiveLineID = profile.Lines[primary].ID
	}
	return nil
}

func serverAddress(raw string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" ||
		u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return "", errors.New("需要有效的 HTTP 或 HTTPS 服务器地址")
	}
	return strings.TrimRight(u.String(), "/"), nil
}

func findLine(lines []ServerLine, id string) (ServerLine, bool) {
	for _, line := range lines {
		if line.ID == id {
			return line, true
		}
	}
	return ServerLine{}, false
}

func (s *ConfigStore) SetActiveServer(id string) error {
	return s.change(func(next *configData) error {
		if id != "" && next.server(id) == nil {
			return errors.New("服务器不存在")
		}
		next.ActiveServerID = id
		return nil
	})
}

func (s *ConfigStore) RemoveServer(id string) (string, error) {
	var active string
	err := s.change(func(next *configData) error {
		idx := slices.IndexFunc(next.Servers, func(entry serverEntry) bool { return entry.ID == id })
		if idx < 0 {
			return errors.New("服务器不存在")
		}
		next.Servers = slices.Delete(next.Servers, idx, idx+1)
		delete(next.SeriesPlayback, id)
		if next.ActiveServerID == id {
			next.ActiveServerID = ""
			if len(next.Servers) > 0 {
				next.ActiveServerID = next.Servers[0].ID
			}
		}
		active = next.ActiveServerID
		return nil
	})
	if err != nil {
		return "", err
	}
	return active, nil
}

func (s *ConfigStore) SaveServerLine(serverID string, line ServerLine, token string) (ServerProfile, error) {
	address, err := serverAddress(line.Address)
	if err != nil {
		return ServerProfile{}, err
	}
	line.Address = address
	var enc []byte
	if token != "" {
		enc, err = s.ProtectToken(token)
		if err != nil {
			return ServerProfile{}, err
		}
	}
	return s.editServer(serverID, func(entry *serverEntry) error {
		if line.ID == "" {
			line.ID = NewID("line")
		}
		index := slices.IndexFunc(entry.Lines, func(existing ServerLine) bool { return existing.ID == line.ID })
		line.Primary = index >= 0 && entry.Lines[index].Primary
		line.Active = false
		if line.Name == "" {
			line.Name = line.Address
		}
		if line.Primary {
			entry.Address = address
			delete(entry.LineTokens, line.ID)
			if len(enc) > 0 {
				entry.TokenEnc = enc
			}
		} else if len(enc) > 0 {
			if entry.LineTokens == nil {
				entry.LineTokens = map[string][]byte{}
			}
			entry.LineTokens[line.ID] = enc
		} else if index >= 0 && entry.Lines[index].Address != address {
			delete(entry.LineTokens, line.ID)
		}
		if index < 0 {
			entry.Lines = append(entry.Lines, line)
		} else {
			entry.Lines[index] = line
		}
		return nil
	})
}

// AppendServerLines adds discovered candidates in one transaction. It preserves
// existing names, line-specific credentials, active selection and watch data.
func (s *ConfigStore) AppendServerLines(serverID string, lines []ServerLine) (ServerProfile, error) {
	return s.editServer(serverID, func(entry *serverEntry) error {
		for _, line := range lines {
			address, err := serverAddress(line.Address)
			if err != nil {
				return err
			}
			entry.Lines = append(entry.Lines, ServerLine{ID: NewID("line"), Name: line.Name, Address: address})
		}
		return nil
	})
}

func (s *ConfigStore) SwitchServerLine(serverID, lineID string) (ServerProfile, error) {
	return s.editServer(serverID, func(entry *serverEntry) error {
		if _, ok := findLine(entry.Lines, lineID); !ok {
			return errors.New("线路不存在")
		}
		entry.ActiveLineID = lineID
		return nil
	})
}

func (s *ConfigStore) RemoveServerLine(serverID, lineID string) (ServerProfile, error) {
	return s.editServer(serverID, func(entry *serverEntry) error {
		idx := slices.IndexFunc(entry.Lines, func(line ServerLine) bool { return line.ID == lineID })
		if idx < 0 {
			return errors.New("线路不存在")
		}
		if entry.Lines[idx].Primary {
			return errors.New("主线路不可删除")
		}
		entry.Lines = slices.Delete(entry.Lines, idx, idx+1)
		delete(entry.LineTokens, lineID)
		return normalizeLines(&entry.ServerProfile)
	})
}

func (s *ConfigStore) UpdateLastWatched(serverID, summary string) error {
	_, err := s.editServer(serverID, func(entry *serverEntry) error {
		entry.LastWatchedText = strings.TrimSpace(summary)
		return nil
	})
	return err
}

func (s *ConfigStore) editServer(id string, edit func(*serverEntry) error) (ServerProfile, error) {
	var profile ServerProfile
	err := s.change(func(next *configData) error {
		entry := next.server(id)
		if entry == nil {
			return errors.New("服务器不存在")
		}
		if err := edit(entry); err != nil {
			return err
		}
		profile = profileView(entry.ServerProfile)
		return nil
	})
	if err != nil {
		return ServerProfile{}, err
	}
	return profile, nil
}

func (s *ConfigStore) DanmakuSources() []DanmakuSource { return s.GetPreferences().Danmaku.Sources }

func (s *ConfigStore) SaveDanmakuSources(sources []DanmakuSource) ([]DanmakuSource, error) {
	sources, err := normalizeSources(sources)
	if err != nil {
		return nil, err
	}
	err = s.change(func(next *configData) error { next.Preferences.Danmaku.Sources = sources; return nil })
	if err != nil {
		return nil, err
	}
	return slices.Clone(sources), nil
}

func normalizeSources(sources []DanmakuSource) ([]DanmakuSource, error) {
	sources = append([]DanmakuSource{}, sources...)
	seen := make(map[string]bool, len(sources))
	for i := range sources {
		src := &sources[i]
		address, err := serverAddress(src.Address)
		if err != nil {
			return nil, err
		}
		src.Address = address
		if src.ID == "" {
			src.ID = NewID("dm")
		}
		if seen[src.ID] {
			return nil, errors.New("弹幕源 ID 重复")
		}
		seen[src.ID] = true
		if src.Name == "" {
			src.Name = src.Address
		}
	}
	return sources, nil
}

func (s *ConfigStore) GetDanmakuBinding(key string) (DanmakuBinding, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	b, ok := s.data.DanmakuBindings[key]
	return b, ok
}

func (s *ConfigStore) SetDanmakuBinding(key string, binding DanmakuBinding) error {
	if key == "" {
		return nil
	}
	return s.change(func(next *configData) error { next.DanmakuBindings[key] = binding; return nil })
}

func NewID(prefix string) string {
	var b [12]byte
	_, _ = rand.Read(b[:])
	return prefix + "_" + hex.EncodeToString(b[:])
}
