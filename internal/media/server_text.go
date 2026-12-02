package media

import (
	"encoding/json"
	"errors"
	"net"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"emby/internal/store"
)

type ParsedServerHint struct {
	Name        string             `json:"name"`
	Address     string             `json:"address"`
	ServerType  string             `json:"serverType"`
	Host        string             `json:"host"`
	Port        int                `json:"port"`
	IsHTTPS     bool               `json:"isHttps"`
	Path        string             `json:"path"`
	Username    string             `json:"username"`
	Password    string             `json:"password"`
	AccessToken string             `json:"accessToken"`
	UserID      string             `json:"userId"`
	Note        string             `json:"note"`
	Lines       []store.ServerLine `json:"lines"`
}

var serverURLPattern = regexp.MustCompile("(?i)https?://[^\\s<>\"'）】，。；]+")
var importKeyPattern = regexp.MustCompile("(?i)(?:^|[·\\s|🔗📛📯🪄【])([^:：|】]+)[】\\s]*[:：|]\\s*(.*)$")

// ParseServerText reads Donby-style links, JSON exports, and labeled clipboard snippets.
func ParseServerText(raw string) (ParsedServerHint, error) {
	raw = strings.TrimSpace(raw)
	if hint, ok := parseServerJSON(raw); ok {
		return hint, nil
	}
	if hint, ok := parseServerLink(raw); ok {
		return hint, nil
	}
	hint := newServerHint()
	var lines []store.ServerLine
	port := 0
	for _, line := range strings.Split(strings.ReplaceAll(raw, "\r", "\n"), "\n") {
		line = strings.TrimSpace(line)
		key, value := importField(line)
		switch key {
		case "name", "title", "服务器名称", "服名称", "名称", "站点", "片库":
			if !strings.HasPrefix(strings.ToLower(value), "http") {
				setHintValue(&hint.Name, value)
			}
		case "user", "username", "account", "用户名称", "用户名", "账号", "帐号", "用户":
			setHintValue(&hint.Username, value)
			continue
		case "api key", "apikey", "api_key", "token", "令牌", "访问令牌", "密钥", "key":
			setHintValue(&hint.AccessToken, value)
			continue
		case "pw", "password", "pass", "用户密码", "密码":
			if !strings.Contains(line, "安全密码") {
				setHintValue(&hint.Password, value)
			}
			continue
		case "user id", "userid", "user_id", "用户id":
			setHintValue(&hint.UserID, value)
			continue
		case "note", "备注":
			setHintValue(&hint.Note, value)
			continue
		case "type", "servertype", "类型", "服务器类型":
			hint.ServerType = serverType(value)
		case "port", "端口":
			port = readImportPort(strings.TrimSpace(strings.TrimSuffix(value, "端口")))
		}
		if loc := serverURLPattern.FindStringIndex(line); loc != nil {
			label := strings.Trim(strings.TrimSpace(line[:loc[0]]), " :：|·(（【")
			target := strings.TrimRight(line[loc[0]:loc[1]], ",;).")
			lines = append(lines, store.ServerLine{Name: label, Address: target})
		} else {
			switch key {
			case "地址", "主机", "域名", "host", "address", "server", "url", "服务器", "线路":
				if value != "" {
					lines = append(lines, store.ServerLine{Name: key, Address: value})
				}
			}
		}
	}
	if len(lines) == 0 && validBareAddress(raw) {
		lines = append(lines, store.ServerLine{Address: raw})
	}
	if hint.applyLines(lines, port) {
		return hint, nil
	}
	return ParsedServerHint{}, errors.New("未能识别 Emby 或 Jellyfin 服务器地址")
}

func newServerHint() ParsedServerHint {
	return ParsedServerHint{ServerType: "emby", Lines: []store.ServerLine{}}
}

func parseServerJSON(raw string) (ParsedServerHint, bool) {
	if !strings.HasPrefix(raw, "{") {
		return ParsedServerHint{}, false
	}
	var dict map[string]json.RawMessage
	if json.Unmarshal([]byte(raw), &dict) != nil {
		return ParsedServerHint{}, false
	}
	fields := make(url.Values)
	var lines []store.ServerLine
	for key, rawValue := range dict {
		key = strings.ToLower(key)
		var value string
		if json.Unmarshal(rawValue, &value) == nil {
			fields.Set(key, value)
			continue
		}
		if key == "port" {
			var port int
			if json.Unmarshal(rawValue, &port) == nil {
				fields.Set(key, strconv.Itoa(port))
			}
		}
		if key == "backuplines" || key == "lines" {
			var rows []struct{ Name, URL, Address string }
			if json.Unmarshal(rawValue, &rows) == nil {
				for _, row := range rows {
					target := row.URL
					if target == "" {
						target = row.Address
					}
					lines = append(lines, store.ServerLine{Name: row.Name, Address: target})
				}
			}
		}
	}
	return structuredServerHint(fields, lines)
}

func parseServerLink(raw string) (ParsedServerHint, bool) {
	if strings.ContainsAny(raw, "\r\n\t ") {
		return ParsedServerHint{}, false
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" {
		return ParsedServerHint{}, false
	}
	fields := foldQuery(u.Query())
	switch strings.ToLower(u.Scheme) {
	case "http", "https":
		if queryValue(fields, "address", "host", "url", "server") == "" {
			fields.Set("address", raw)
		}
	case "donby", "senplayer", "yamby", "infuse", "emby", "jellyfin", "fileball":
		if u.Scheme == "jellyfin" && queryValue(fields, "type", "servertype") == "" {
			fields.Set("type", "jellyfin")
		}
	default:
		return ParsedServerHint{}, false
	}
	return structuredServerHint(fields, nil)
}

func structuredServerHint(q url.Values, backups []store.ServerLine) (ParsedServerHint, bool) {
	hint := newServerHint()
	hint.Name = queryValue(q, "name", "title")
	hint.Note = q.Get("note")
	hint.ServerType = serverType(queryValue(q, "type", "servertype"))
	hint.Username = queryValue(q, "username", "user", "account")
	hint.Password = queryValue(q, "password", "pw", "pass")
	hint.AccessToken = queryValue(q, "accesstoken", "api_key", "token", "apikey", "key", "x-emby-token")
	hint.UserID = queryValue(q, "userid", "user_id")
	lines := []store.ServerLine{{Address: queryValue(q, "address", "host", "url", "server")}}
	lines = append(lines, backups...)
	for i := 1; i <= 50; i++ {
		key := "address" + strconv.Itoa(i)
		if address := q.Get(key); address != "" {
			lines = append(lines, store.ServerLine{Name: q.Get(key + "name"), Address: address})
		}
	}
	ok := hint.applyLines(lines, readImportPort(q.Get("port")))
	return hint, ok
}

func (h *ParsedServerHint) applyLines(lines []store.ServerLine, port int) bool {
	seen := make(map[string]bool)
	for _, line := range lines {
		primary := h.Address == ""
		fallbackPort := 0
		if primary {
			fallbackPort = port
		}
		u, ok := importAddress(line.Address, fallbackPort)
		if !ok || seen[u.address] {
			continue
		}
		seen[u.address] = true
		line.Address, line.Primary = u.address, primary
		if primary {
			h.Address, h.Host, h.Port, h.IsHTTPS, h.Path = u.address, u.host, u.port, u.https, u.path
			setHintValue(&h.Username, u.username)
			setHintValue(&h.Password, u.password)
			setHintValue(&h.AccessToken, queryValue(u.query, "api_key", "token", "apikey", "key", "x-emby-token"))
			setHintValue(&h.UserID, queryValue(u.query, "userid", "user_id"))
			if h.Name == "" {
				if genericServerLabel(line.Name) {
					h.Name = u.host
				} else {
					h.Name = line.Name
				}
			}
			if line.Name == "" {
				line.Name = "主线路"
			}
		}
		if line.Name == "" {
			line.Name = "备用线路 " + strconv.Itoa(len(h.Lines))
		}
		h.Lines = append(h.Lines, line)
		if len(h.Lines) == 51 {
			break
		}
	}
	return h.Address != ""
}

type importedAddress struct {
	address, host, path, username, password string
	port                                    int
	https                                   bool
	query                                   url.Values
}

func importAddress(raw string, fallbackPort int) (importedAddress, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" || strings.ContainsAny(raw, " \r\n\t") {
		return importedAddress{}, false
	}
	if !strings.Contains(raw, "://") {
		switch {
		case strings.HasPrefix(raw, "https:"):
			raw = "https://" + strings.TrimLeft(strings.TrimPrefix(raw, "https:"), "/")
		case strings.HasPrefix(raw, "http:"):
			raw = "http://" + strings.TrimLeft(strings.TrimPrefix(raw, "http:"), "/")
		case strings.HasSuffix(raw, ":8096") || strings.HasSuffix(raw, ":80"):
			raw = "http://" + raw
		case strings.HasSuffix(raw, ":443") || fallbackPort != 80 && fallbackPort != 8096:
			raw = "https://" + raw
		default:
			raw = "http://" + raw
		}
	}
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || (u.Scheme != "https" && u.Scheme != "http") {
		return importedAddress{}, false
	}
	a := importedAddress{host: u.Hostname(), https: u.Scheme == "https", query: foldQuery(u.Query())}
	if u.User != nil {
		a.username = u.User.Username()
		a.password, _ = u.User.Password()
	}
	a.port = readImportPort(u.Port())
	if u.Port() != "" && a.port == 0 {
		return importedAddress{}, false
	}
	defaultPort := 80
	if a.https {
		defaultPort = 443
	}
	if a.port == 0 {
		a.port = fallbackPort
	}
	if a.port == 0 {
		a.port = defaultPort
	}
	if a.port != defaultPort {
		u.Host = net.JoinHostPort(a.host, strconv.Itoa(a.port))
	} else if strings.Contains(a.host, ":") {
		u.Host = "[" + a.host + "]"
	} else {
		u.Host = a.host
	}
	clean := strings.TrimRight(u.Path, "/")
	lower := strings.ToLower(clean)
	if lower == "/emby" || strings.HasPrefix(lower, "/emby/") {
		clean = clean[5:]
	}
	for _, suffix := range []string{"/web", "/play", "/videos", "/items", "/index.html"} {
		lower = strings.ToLower(clean)
		if i := strings.Index(lower, suffix); i >= 0 && (len(lower) == i+len(suffix) || lower[i+len(suffix)] == '/') {
			clean = clean[:i]
		}
	}
	if strings.HasSuffix(strings.ToLower(clean), "/emby") {
		clean = clean[:len(clean)-5]
	}
	u.Path, u.RawPath, u.RawQuery, u.Fragment, u.User, u.ForceQuery = clean, "", "", "", nil, false
	a.path, a.address = clean, u.String()
	return a, true
}

func importField(line string) (string, string) {
	m := importKeyPattern.FindStringSubmatch(line)
	if len(m) == 0 {
		return "", ""
	}
	key := strings.ToLower(strings.Trim(m[1], " \t·🔗📛📯🪄【】"))
	return key, strings.TrimSpace(m[2])
}

func genericServerLabel(label string) bool {
	label = strings.ToLower(label)
	return label == "" || containsAny(label, "地址", "线路", "主机", "域名", "address", "line", "host") || label == "url" || label == "server"
}

func validBareAddress(raw string) bool {
	if strings.ContainsAny(raw, " \t\r\n") {
		return false
	}
	return strings.ContainsAny(raw, ".:") || strings.EqualFold(raw, "localhost")
}

func foldQuery(values url.Values) url.Values {
	folded := make(url.Values, len(values))
	for key, items := range values {
		folded[strings.ToLower(key)] = items
	}
	return folded
}

func queryValue(values url.Values, keys ...string) string {
	for _, key := range keys {
		if value := values.Get(key); value != "" {
			return value
		}
	}
	return ""
}

func readImportPort(raw string) int {
	value, err := strconv.Atoi(raw)
	if err != nil || value < 1 || value > 65535 {
		return 0
	}
	return value
}

func setHintValue(target *string, value string) {
	if *target == "" {
		*target = value
	}
}
func serverType(raw string) string {
	if strings.Contains(strings.ToLower(raw), "jellyfin") {
		return "jellyfin"
	}
	return "emby"
}
