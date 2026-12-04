package service

import (
	"context"
	"errors"
	"net/url"
	"slices"
	"strings"
	"sync"

	"emby/internal/media"
	"emby/internal/store"
)

type SessionState struct {
	ServerID   string `json:"serverId,omitempty"`
	ServerName string `json:"serverName,omitempty"`
	Username   string `json:"username,omitempty"`
	UserID     string `json:"userId,omitempty"`
}

type ServerProfile struct {
	store.ServerProfile
	LatencyMs *int64 `json:"latencyMs,omitempty"`
}

type ServerInput struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	Address    string  `json:"address"`
	Username   string  `json:"username"`
	Password   *string `json:"password"`
	Token      string  `json:"token"`
	UserID     string  `json:"userId"`
	ServerType string  `json:"serverType"`
	Private    bool    `json:"private"`
}

type ServerLine struct {
	store.ServerLine
	Password *string `json:"password,omitempty"`
}

type lineSample struct {
	address string
	result  media.ServerLineTest
}

func (a *App) GetSession() (SessionState, error) {
	_, id := a.store.Servers()
	if id == "" {
		return SessionState{}, nil
	}
	ep, err := a.store.ResolveEndpoint(id)
	if err != nil {
		return SessionState{}, err
	}
	return SessionState{ep.ServerID, ep.ServerName, ep.Username, ep.UserID}, nil
}

func (a *App) ListServers() ([]ServerProfile, error) {
	profiles, _ := a.store.Servers()
	result := make([]ServerProfile, 0, len(profiles))
	for _, p := range profiles {
		result = append(result, a.serverView(p))
	}
	return result, nil
}

func (a *App) serverView(p store.ServerProfile) ServerProfile {
	out := ServerProfile{ServerProfile: p}
	a.lineMu.Lock()
	defer a.lineMu.Unlock()
	for _, line := range p.Lines {
		sample, ok := a.lineTests[p.ID][line.ID]
		if line.Active && ok && sample.address == line.Address && sample.result.LatencyMs > 0 {
			out.LatencyMs = &sample.result.LatencyMs
		}
	}
	return out
}

func serverAddress(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw != "" && !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery ||
		u.Fragment != "" || (u.Scheme != "http" && u.Scheme != "https") {
		return "", errors.New("需要有效的 HTTP 或 HTTPS 服务器地址")
	}
	return strings.TrimRight(u.String(), "/"), nil
}

func (a *App) SaveServer(ctx context.Context, input ServerInput) (ServerProfile, error) {
	a.serverMu.Lock()
	defer a.serverMu.Unlock()
	var p store.ServerProfile
	if input.ID != "" {
		var found bool
		p, found = a.store.FindServer(input.ID)
		if !found {
			return ServerProfile{}, errors.New("服务器不存在")
		}
	}
	address, err := serverAddress(input.Address)
	if err != nil {
		return ServerProfile{}, err
	}
	username := strings.TrimSpace(input.Username)
	changed := p.ID == "" || p.Address != address || !strings.EqualFold(p.Username, username)
	var token string
	password := input.Password
	if p.ID != "" && password != nil && *password == "" {
		// The editor sends an empty password when retaining saved credentials.
		password = nil
	}
	if p.ID != "" && p.Address != address {
		if password == nil && input.Token == "" {
			return ServerProfile{}, errors.New("更改主线路地址时，请重新输入密码或令牌")
		}
		if p.RemoteServerID != "" {
			if err := a.media.VerifyServerIdentity(ctx, address, p.RemoteServerID); err != nil {
				return ServerProfile{}, err
			}
		}
	}
	if changed || input.Token != "" || password != nil {
		var auth media.AuthResult
		if input.Token != "" {
			auth, err = a.media.AuthenticateToken(ctx, address, strings.TrimSpace(input.Token), strings.TrimSpace(input.UserID))
			if password == nil && (changed || p.UserID != auth.UserID) {
				empty := ""
				password = &empty
			}
		} else {
			if password == nil {
				saved := ""
				if p.ID != "" && strings.EqualFold(p.Username, username) {
					saved, err = a.store.ServerPassword(p.ID)
					if err != nil {
						return ServerProfile{}, err
					}
				}
				password = &saved
			}
			auth, err = a.media.Authenticate(ctx, address, username, *password)
		}
		if err != nil {
			return ServerProfile{}, err
		}
		if p.ID != "" && (p.UserID != auth.UserID || p.RemoteServerID != "" && auth.RemoteServerID != "" && p.RemoteServerID != auth.RemoteServerID) {
			return ServerProfile{}, errors.New("请将不同账号或服务器保存为新连接")
		}
		p.Username, p.UserID, p.ServerType = auth.Username, auth.UserID, auth.ServerType
		p.APIPrefix = &auth.APIPrefix
		p.RemoteServerID, p.ServerName, token = auth.RemoteServerID, auth.ServerName, auth.AccessToken
	}
	if p.ServerType != "jellyfin" && input.ServerType == "jellyfin" {
		p.ServerType = "jellyfin"
	}
	p.Name, p.Address, p.Private = strings.TrimSpace(input.Name), address, input.Private
	p, err = a.store.SaveServer(p, token, password, false)
	return a.serverView(p), err
}

func (a *App) DeleteServer(serverID string) error {
	if serverID == "" {
		return errors.New("服务器不存在")
	}
	a.serverMu.Lock()
	defer a.serverMu.Unlock()
	if _, err := a.store.RemoveServer(serverID); err != nil {
		return err
	}
	a.lineMu.Lock()
	delete(a.lineTests, serverID)
	a.lineMu.Unlock()
	return nil
}

func (a *App) SwitchServer(serverID string) (SessionState, error) {
	a.serverMu.Lock()
	defer a.serverMu.Unlock()
	if err := a.store.SetActiveServer(serverID); err != nil {
		return SessionState{}, err
	}
	return a.GetSession()
}

func (a *App) ListServerLines(serverID string) ([]store.ServerLine, error) {
	p, found := a.store.FindServer(serverID)
	if !found {
		return nil, errors.New("服务器不存在")
	}
	return p.Lines, nil
}

func (a *App) SyncServerLines(ctx context.Context, serverID string) (ServerProfile, error) {
	p, found := a.store.FindServer(serverID)
	if !found {
		return ServerProfile{}, errors.New("服务器不存在")
	}
	primary := slices.IndexFunc(p.Lines, func(line store.ServerLine) bool { return line.Primary })
	if primary < 0 || p.ServerType == "jellyfin" {
		return ServerProfile{}, errors.New("需要已登录的 Emby 主线路")
	}
	ep, err := a.store.ResolveLineEndpoint(serverID, p.Lines[primary].ID)
	if err != nil {
		return ServerProfile{}, err
	}
	domains, err := a.media.ServerDomains(ctx, ep.Address, ep.AccessToken)
	if err != nil {
		return ServerProfile{}, err
	}
	a.serverMu.Lock()
	defer a.serverMu.Unlock()
	latest, found := a.store.FindServer(serverID)
	if !found || latest.Address != ep.Address || latest.UserID != ep.UserID || latest.RemoteServerID != ep.RemoteServerID {
		return ServerProfile{}, errors.New("服务器连接已更改，请重新同步")
	}
	seen := make(map[string]bool, len(latest.Lines))
	for _, line := range latest.Lines {
		u, _ := url.Parse(line.Address)
		if u != nil {
			seen[lineAddressKey(u)] = true
		}
	}
	var additions []store.ServerLine
	for _, domain := range domains {
		u, err := url.Parse(strings.TrimSpace(domain.URL))
		if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") ||
			u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
			continue
		}
		key := lineAddressKey(u)
		if seen[key] {
			continue
		}
		seen[key] = true
		name := strings.TrimSpace(domain.Name)
		if name == "" {
			name = u.Host
		}
		additions = append(additions, store.ServerLine{Name: name, Address: strings.TrimRight(u.String(), "/")})
	}
	if len(additions) > 0 {
		latest, err = a.store.AppendServerLines(serverID, additions)
		if err != nil {
			return ServerProfile{}, err
		}
	}
	return a.serverView(latest), nil
}

func lineAddressKey(address *url.URL) string {
	u := *address
	u.Host = strings.ToLower(u.Host)
	if u.Scheme == "http" {
		u.Host = strings.TrimSuffix(u.Host, ":80")
	} else {
		u.Host = strings.TrimSuffix(u.Host, ":443")
	}
	path := strings.TrimRight(u.EscapedPath(), "/")
	if strings.HasSuffix(strings.ToLower(path), "/emby") {
		path = strings.TrimRight(path[:len(path)-len("/emby")], "/")
	}
	return u.Scheme + "://" + u.Host + path
}

func (a *App) SaveServerLine(ctx context.Context, serverID string, line ServerLine) (ServerProfile, error) {
	a.serverMu.Lock()
	defer a.serverMu.Unlock()
	p, found := a.store.FindServer(serverID)
	if !found {
		return ServerProfile{}, errors.New("服务器不存在")
	}
	addr, err := serverAddress(line.Address)
	if err != nil {
		return ServerProfile{}, err
	}
	line.Address = addr
	prior := slices.IndexFunc(p.Lines, func(l store.ServerLine) bool { return l.ID == line.ID })
	var token string
	if prior >= 0 && p.Lines[prior].Primary && p.Lines[prior].Address != addr {
		return ServerProfile{}, errors.New("请通过服务器设置修改主线路地址")
	}
	if addr != p.Address && (prior < 0 || p.Lines[prior].Address != addr || line.Password != nil) {
		if err := a.media.VerifyServerIdentity(ctx, addr, p.RemoteServerID); err != nil {
			return ServerProfile{}, err
		}
	}
	if line.Password != nil {
		auth, err := a.media.Authenticate(ctx, addr, p.Username, *line.Password)
		if err != nil {
			return ServerProfile{}, err
		}
		if auth.UserID != p.UserID || p.RemoteServerID != "" && auth.RemoteServerID != "" && p.RemoteServerID != auth.RemoteServerID {
			return ServerProfile{}, errors.New("线路须指向同一服务器及账户")
		}
		token = auth.AccessToken
	}
	p, err = a.store.SaveServerLine(serverID, line.ServerLine, token)
	return a.serverView(p), err
}

func (a *App) DeleteServerLine(serverID, lineID string) (ServerProfile, error) {
	a.serverMu.Lock()
	defer a.serverMu.Unlock()
	p, err := a.store.RemoveServerLine(serverID, lineID)
	if err == nil {
		a.lineMu.Lock()
		delete(a.lineTests[serverID], lineID)
		a.lineMu.Unlock()
	}
	return a.serverView(p), err
}

func (a *App) SwitchServerLine(ctx context.Context, serverID, lineID string) (ServerProfile, error) {
	a.serverMu.Lock()
	defer a.serverMu.Unlock()
	ep, err := a.store.ResolveLineEndpoint(serverID, lineID)
	if err != nil {
		return ServerProfile{}, err
	}
	if ep.BackupLine {
		if err := a.media.VerifyServerIdentity(ctx, ep.Address, ep.RemoteServerID); err != nil {
			return ServerProfile{}, err
		}
	}
	p, err := a.store.SwitchServerLine(serverID, lineID)
	if err == nil {
		a.netMgr.Redirects().Clear()
	}
	return a.serverView(p), err
}

func (a *App) TestServerLines(ctx context.Context, serverID string) ([]media.ServerLineTest, error) {
	lines, err := a.ListServerLines(serverID)
	if err != nil {
		return nil, err
	}
	results := make([]media.ServerLineTest, len(lines))
	var workers sync.WaitGroup
	count := min(2, len(lines))
	for worker := range count {
		workers.Go(func() {
			for i := worker; i < len(lines) && ctx.Err() == nil; i += count {
				line := lines[i]
				result, _ := a.media.TestServerLine(ctx, media.Endpoint{Address: line.Address}, line.ID)
				results[i] = result
			}
		})
	}
	workers.Wait()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if latest, ok := a.store.FindServer(serverID); ok {
		a.lineMu.Lock()
		samples := make(map[string]lineSample, len(lines))
		for _, line := range latest.Lines {
			i := slices.IndexFunc(lines, func(old store.ServerLine) bool { return old.ID == line.ID && old.Address == line.Address })
			if i >= 0 {
				samples[line.ID] = lineSample{line.Address, results[i]}
			}
		}
		a.lineTests[serverID] = samples
		a.lineMu.Unlock()
	}
	return results, nil
}
