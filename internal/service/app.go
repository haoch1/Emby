// Package service coordinates the Emby and Jellyfin desktop backend.
package service

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"emby/internal/danmaku"
	"emby/internal/gateway"
	"emby/internal/media"
	"emby/internal/netx"
	"emby/internal/records"
	"emby/internal/store"
)

type App struct {
	store   *store.ConfigStore
	cache   *store.DiskCache
	netMgr  *netx.Manager
	media   *media.Client
	danmaku *danmaku.Client
	gateway *gateway.Server
	history *records.History
	options Options
	updates *updateController
	logs    runtimeLog

	ctx      context.Context
	cancel   context.CancelFunc
	shutdown sync.Once
	closing  atomic.Bool

	// The UI reads visibility without taking playMu while libmpv may be closing.
	openMu       sync.Mutex
	playMu       sync.Mutex
	play         *playback
	videoVisible atomic.Bool
	reporters    sync.WaitGroup
	reportDone   <-chan struct{} // guarded by playMu; previous session's final check-in

	settingsMu     sync.Mutex
	serverMu       sync.Mutex
	lineMu         sync.Mutex
	lineTests      map[string]map[string]lineSample
	artworkSem     chan struct{}
	artworkPending sync.Map // cache key -> *artworkRequest
	danmakuMu      sync.Mutex
	danmakuLoads   map[string]danmakuLoad
	danmakuLoaded  danmakuItem
	danmakuStatus  DanmakuMatchStatus
}

type Options struct {
	DataDir      string
	SecretBox    store.SecretBox
	Emit         func(string, any)
	PickSubtitle func() (string, error)
	VideoTarget  func() (hwnd uintptr, compositionReady bool)
	HideVideo    func()
	ThemeChanged func()
}

func New(opts Options) (*App, error) {
	if opts.DataDir == "" {
		dir, _, err := store.ResolveDataDirectory()
		if err != nil {
			return nil, err
		}
		opts.DataDir = dir
	}
	config, err := store.OpenConfigStore(opts.DataDir, opts.SecretBox)
	if err != nil {
		return nil, err
	}
	prefs := config.GetPreferences()
	manager := netx.NewManager(prefs.ToNetPolicy())
	gw, err := gateway.Start(manager)
	if err != nil {
		manager.CloseIdle()
		return nil, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	mc := media.NewClient(manager)
	mc.SetDeviceID(config.DeviceID())
	a := &App{
		store: config, cache: store.NewDiskCache(filepath.Join(opts.DataDir, "cache"), prefs.Network.ImageCacheLimitMB),
		netMgr: manager, gateway: gw, media: mc, danmaku: danmaku.NewClient(manager),
		history: records.NewHistory(config), options: opts, ctx: ctx, cancel: cancel,
		lineTests:  make(map[string]map[string]lineSample),
		artworkSem: make(chan struct{}, 8),
	}
	a.log("INFO", "runtime", "后端服务已启动")
	return a, nil
}

func Shutdown(a *App) {
	a.shutdown.Do(func() {
		a.closing.Store(true)
		a.cancel()
		a.updates.shutdown()
		a.playMu.Lock()
		a.closePlaybackLocked(-1)
		a.playMu.Unlock()
		a.gateway.Close()
		a.reporters.Wait()
		a.netMgr.CloseIdle()
	})
}

func NativeVideoVisible(a *App) bool { return a.videoVisible.Load() }

func (a *App) emit(name string, payload any) {
	if a.options.Emit != nil && !a.closing.Load() {
		a.options.Emit(name, payload)
	}
}

func (a *App) endpoint(serverID string) (media.Endpoint, error) {
	ep, err := a.store.ResolveEndpoint(serverID)
	return mediaEndpoint(ep), err
}

func mediaEndpoint(ep store.ActiveEndpoint) media.Endpoint {
	return media.Endpoint{
		APIPrefix: ep.APIPrefix, BackupLine: ep.BackupLine, RemoteServerID: ep.RemoteServerID,
		ServerType: ep.ServerType, ServerID: ep.ServerID, ServerName: ep.ServerName,
		Address: ep.Address, Username: ep.Username, UserID: ep.UserID, AccessToken: ep.AccessToken,
	}
}

// ArtworkMiddleware keeps authenticated artwork requests behind Wails and bounds their disk cache.
func ArtworkMiddleware(a *App, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path, ok := strings.CutPrefix(r.URL.EscapedPath(), "/api/artwork/")
		if !ok {
			path, ok = strings.CutPrefix(r.URL.EscapedPath(), "/artwork/")
		}
		if !ok {
			next.ServeHTTP(w, r)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		parts := strings.Split(path, "/")
		if len(parts) != 3 || parts[0] == "" || parts[1] == "" {
			http.NotFound(w, r)
			return
		}
		for i, raw := range parts {
			parts[i], _ = url.PathUnescape(raw)
		}
		kind := strings.ToLower(parts[2])
		if _, valid := media.ArtworkImageType(kind); !valid {
			http.NotFound(w, r)
			return
		}
		ep, err := a.endpoint(parts[0])
		if err != nil {
			http.NotFound(w, r)
			return
		}
		query := r.URL.Query()
		width, _ := strconv.Atoi(query.Get("maxWidth"))
		width = min(max(width, 0), 1920)
		tag := query.Get("tag")
		key := strings.Join([]string{ep.ServerID, ep.Address, ep.UserID, parts[1], kind, tag, strconv.Itoa(width)}, "\x00")
		data, contentType, err := a.loadArtwork(r.Context(), key, ep, parts[1], kind, tag, width)
		if err != nil {
			status := http.StatusBadGateway
			var upstream interface{ HTTPStatus() int }
			if errors.As(err, &upstream) && upstream.HTTPStatus() >= 400 && upstream.HTTPStatus() <= 599 {
				status = upstream.HTTPStatus()
			}
			w.Header().Set("Cache-Control", "no-store")
			if status == http.StatusNotFound || status == http.StatusGone {
				w.Header().Set("Cache-Control", "private, max-age=30")
			}
			http.Error(w, http.StatusText(status), status)
			return
		}
		w.Header().Set("Content-Type", contentType)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		cacheControl := "private, max-age=86400"
		if tag != "" {
			cacheControl = "private, max-age=604800, immutable"
		}
		w.Header().Set("Cache-Control", cacheControl)
		http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(data))
	})
}

type artworkRequest struct {
	done        chan struct{}
	data        []byte
	contentType string
	err         error
}

func validArtwork(contentType string, data []byte) bool {
	// Forward native image formats (including AVIF and SVG), but do not keep
	// a proxy's HTML error page as an immutable, version-tagged image.
	return strings.HasPrefix(strings.ToLower(contentType), "image/") &&
		!strings.HasPrefix(http.DetectContentType(data), "text/html")
}

func (a *App) loadArtwork(ctx context.Context, key string, ep media.Endpoint, itemID, kind, tag string, width int) ([]byte, string, error) {
	// The full gallery index can omit version tags. Disk entries have no TTL,
	// so only persist artwork whose URL changes when the image is replaced.
	cached := func() ([]byte, string, bool) {
		if tag == "" {
			return nil, "", false
		}
		data, ct, ok := a.cache.Get(key)
		return data, ct, ok && validArtwork(ct, data)
	}
	for {
		if data, ct, ok := cached(); ok {
			return data, ct, nil
		}
		call := &artworkRequest{done: make(chan struct{})}
		if existing, loaded := a.artworkPending.LoadOrStore(key, call); loaded {
			other := existing.(*artworkRequest)
			select {
			case <-ctx.Done():
				return nil, "", ctx.Err()
			case <-other.done:
				if errors.Is(other.err, context.Canceled) && ctx.Err() == nil {
					continue
				}
				return other.data, other.contentType, other.err
			}
		}
		defer func() { a.artworkPending.Delete(key); close(call.done) }()
		if data, ct, ok := cached(); ok {
			call.data, call.contentType = data, ct
			return data, ct, nil
		}
		select {
		case a.artworkSem <- struct{}{}:
			defer func() { <-a.artworkSem }()
		case <-ctx.Done():
			call.err = ctx.Err()
			return nil, "", call.err
		}
		ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
		defer cancel()
		call.data, call.contentType, call.err = a.media.FetchArtwork(ctx, ep, itemID, kind, tag, width, 92)
		if call.err == nil && !validArtwork(call.contentType, call.data) {
			call.err = errors.New("服务器返回的封面格式无效")
		}
		if call.err == nil && tag != "" {
			if err := a.cache.Put(key, call.contentType, call.data); err != nil {
				a.log("WARN", "cache", "无法写入图片缓存")
			}
		}
		return call.data, call.contentType, call.err
	}
}
