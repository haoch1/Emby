package media

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type ServerDomain struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

// ServerDomains contacts only the configured login route. The UHD extension is
// optional and its own token validator does not speak for Emby's core API.
func (c *Client) ServerDomains(ctx context.Context, address, token string) ([]ServerDomain, error) {
	base, err := url.Parse(address)
	if err != nil || base.Hostname() == "" || base.User != nil || base.RawQuery != "" || base.ForceQuery || base.Fragment != "" ||
		(base.Scheme != "https" && base.Scheme != "http") || token == "" {
		return nil, errors.New("需要已登录的主线路")
	}
	prefix := strings.TrimRight(base.String(), "/")
	if !strings.HasSuffix(strings.ToLower(strings.TrimRight(base.Path, "/")), "/emby") {
		prefix += "/emby"
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, prefix+"/System/Ext/ServerDomains", nil)
	if err != nil {
		return nil, errors.New("服务器线路地址无效")
	}
	c.setAuthHeaders(req.Header, token)
	client := http.Client{
		Transport:     c.netMgr.MediaClient().Transport,
		Timeout:       5 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	resp, err := client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if errors.Is(err, context.DeadlineExceeded) {
			return nil, nil
		}
		return nil, errors.New("无法连接服务器线路同步接口")
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusNotFound, http.StatusMethodNotAllowed:
		return nil, nil
	case http.StatusUnauthorized:
		return nil, errors.New("线路扩展未接受当前凭据（401）")
	case http.StatusOK:
	default:
		return nil, &httpStatusError{Status: resp.StatusCode}
	}
	const maxBytes = 512 << 10
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if errors.Is(err, context.DeadlineExceeded) {
			return nil, nil
		}
	}
	var reply struct {
		OK   bool           `json:"ok"`
		Data []ServerDomain `json:"data"`
	}
	if err != nil || len(body) > maxBytes || json.Unmarshal(body, &reply) != nil || !reply.OK {
		return nil, errors.New("服务器未提供有效的线路列表")
	}
	return reply.Data, nil
}
