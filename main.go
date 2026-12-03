package main

import (
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"sync/atomic"

	"emby/internal/appupdate"
	"emby/internal/media"
	"emby/internal/netx"
	"emby/internal/service"
	"emby/internal/store"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

const releaseRepository = "haoch1/Emby"

var appVersion = "1.0.0"

//go:embed all:frontend/dist
var frontend embed.FS

//go:embed assets/emby.png
var appIcon []byte

//go:embed update_public_key.txt
var updatePublicKey string

// App binds the desktop RPCs under main.App.
type App struct {
	*service.App
	desktop *desktopWindow
}

func main() {
	if err := appupdate.HandlePortableUpdateMode(); err != nil {
		showStartupError("无法恢复便携更新", err.Error())
		os.Exit(1)
	}
	appupdate.ScheduleAsideCleanup()
	if err := run(); err != nil {
		showStartupError(err.Error())
		os.Exit(1)
	}
}

func run() error {
	assets, err := fs.Sub(frontend, "frontend/dist")
	if err != nil {
		return fmt.Errorf("读取应用界面失败: %w", err)
	}
	dataDir, _, err := store.ResolveDataDirectory()
	if err != nil {
		return err
	}
	media.ClientVersion = appVersion
	netx.DefaultUserAgent = "EmbyDesktop/" + appVersion + " (Windows NT 10.0; Win64; x64)"
	d := &desktopWindow{}
	svc, err := service.New(service.Options{
		DataDir: dataDir, Emit: d.emit, PickSubtitle: d.pickSubtitle,
		VideoTarget: d.videoTarget, HideVideo: d.hideVideo, ThemeChanged: d.refreshChrome,
	})
	if err != nil {
		return fmt.Errorf("初始化后端服务失败: %w", err)
	}
	defer service.Shutdown(svc)
	d.service = svc
	applicationApp := application.New(application.Options{
		Name: "Emby", Icon: appIcon, Description: "Windows Emby / Jellyfin 桌面播放器",
		Windows:        application.WindowsOptions{WebviewUserDataPath: filepath.Join(dataDir, "webview2")},
		SingleInstance: &application.SingleInstanceOptions{UniqueID: "org.embydesktop.client"},
		ShouldQuit: func() bool {
			if d.closePhase.Load() == closeReady {
				return true
			}
			d.beginClose()
			return false
		},
		Services: []application.Service{application.NewService(&App{App: svc, desktop: d})},
		Assets: application.AssetOptions{
			Handler:        application.BundledAssetFileServer(assets),
			Middleware:     func(next http.Handler) http.Handler { return service.ArtworkMiddleware(svc, next) },
			DisableLogging: true,
		},
	})
	d.app = applicationApp
	if err := service.ConfigureUpdates(svc, applicationApp, releaseRepository, appVersion, updatePublicKey, d.beginClose); err != nil {
		return err
	}
	prefs, _ := svc.GetPreferences()
	primary := applicationApp.Screen.GetPrimary()
	var workArea application.Rect
	if primary != nil {
		workArea = primary.WorkArea
	}
	winW, winH := initialWindowSize(workArea)
	d.window = applicationApp.Window.NewWithOptions(application.WebviewWindowOptions{
		Name: "main", Title: "Emby", Frameless: true, URL: "/",
		Width: winW, Height: winH, MinWidth: 760, MinHeight: 560,
		StartState:       application.WindowStateNormal,
		InitialPosition:  application.WindowCentered,
		Screen:           primary,
		BackgroundType:   application.BackgroundTypeSolid,
		BackgroundColour: application.NewRGBA(20, 23, 30, 0),
		Windows:          application.WindowsWindow{Theme: windowTheme(prefs.Theme), WebView2CompositionHosting: true},
	})
	d.bindEvents()
	return applicationApp.Run()
}

func initialWindowSize(work application.Rect) (int, int) {
	const (
		defaultW = 1240
		defaultH = 780
		minW     = 760
		minH     = 560
	)
	w, h := defaultW, defaultH
	if work.Width > 0 {
		if work.Width*86/100 < w {
			w = max(minW, work.Width*86/100)
		}
		if w > work.Width {
			w = work.Width
		}
	}
	if work.Height > 0 {
		if work.Height*86/100 < h {
			h = max(minH, work.Height*86/100)
		}
		if h > work.Height {
			h = work.Height
		}
	}
	return w, h
}

const (
	closeOpen uint32 = iota
	closePending
	closeReady
)

type WindowState struct {
	Maximized   bool `json:"maximized"`
	Fullscreen  bool `json:"fullscreen"`
	AlwaysOnTop bool `json:"alwaysOnTop"`
	Focused     bool `json:"focused"`
}

type desktopWindow struct {
	app        *application.App
	window     *application.WebviewWindow
	service    *service.App
	closePhase atomic.Uint32

	// Accessed only on the UI thread.
	host           *VideoHost
	alwaysOnTop    bool
	sequence       int64
	bounds         [4]int32
	videoRequested bool
	centered       atomic.Bool
}

func windowTheme(theme string) application.Theme {
	switch theme {
	case "dark":
		return application.Dark
	case "light":
		return application.Light
	default:
		return application.SystemDefault
	}
}

func (d *desktopWindow) bindEvents() {
	d.window.RegisterHook(events.Common.WindowClosing, func(event *application.WindowEvent) {
		if d.closePhase.Load() != closeReady {
			event.Cancel()
			d.beginClose()
		}
	})
	for _, windowEvent := range []events.WindowEventType{events.Common.WindowShow, events.Common.WindowRuntimeReady} {
		ev := windowEvent
		d.window.OnWindowEvent(ev, func(*application.WindowEvent) {
			application.InvokeAsync(func() {
				if ev == events.Common.WindowShow && d.centered.CompareAndSwap(false, true) {
					d.window.Center()
				}
				d.configureChrome()
				d.ensureVideoHost()
				d.emit("window:state", d.state())
			})
		})
	}
	d.app.Event.OnApplicationEvent(events.Windows.SystemThemeChanged, func(*application.ApplicationEvent) { d.refreshChrome() })
	for _, event := range []events.WindowEventType{
		events.Common.WindowFocus, events.Common.WindowLostFocus, events.Common.WindowMaximise,
		events.Common.WindowUnMaximise, events.Common.WindowFullscreen, events.Common.WindowUnFullscreen,
		events.Common.WindowMinimise, events.Common.WindowRestore, events.Common.WindowHide,
	} {
		d.window.OnWindowEvent(event, func(*application.WindowEvent) {
			application.InvokeAsync(func() {
				if d.closePhase.Load() == closeOpen {
					_ = d.placeVideo()
					d.emit("window:state", d.state())
				}
			})
		})
	}
	for _, event := range []events.WindowEventType{events.Common.WindowDidResize, events.Common.WindowDPIChanged} {
		d.window.OnWindowEvent(event, func(*application.WindowEvent) {
			application.InvokeAsync(func() { _ = d.placeVideo() })
		})
	}
}

func (d *desktopWindow) configureChrome() {
	if d.closePhase.Load() != closeOpen {
		return
	}
	hwnd := uintptr(d.window.NativeWindow())
	if hwnd == 0 {
		return
	}
	prefs, _ := d.service.GetPreferences()
	dark := prefs.Theme == "dark" || (prefs.Theme == "system" && d.app.Env.IsDarkMode())
	ConfigureWindowChrome(hwnd, dark)
}

func (d *desktopWindow) refreshChrome() { application.InvokeAsync(d.configureChrome) }

func (d *desktopWindow) ensureVideoHost() (hwnd uintptr, ready bool) {
	if d.closePhase.Load() != closeOpen {
		return 0, false
	}
	parent := uintptr(d.window.NativeWindow())
	if parent == 0 || !IsCompositionSafe(parent) {
		return 0, false
	}
	if d.host == nil {
		d.host, _ = NewVideoHost(parent)
	}
	hwnd = d.host.HWND()
	return hwnd, hwnd != 0
}

func (d *desktopWindow) videoTarget() (uintptr, bool) {
	return application.InvokeSyncWithResultAndOther(d.ensureVideoHost)
}

func (d *desktopWindow) beginClose() {
	if !d.closePhase.CompareAndSwap(closeOpen, closePending) {
		return
	}
	application.InvokeAsync(func() {
		d.clearVideo()
		go func() {
			service.Shutdown(d.service)
			application.InvokeAsync(func() {
				_ = d.host.Destroy()
				d.host = nil
				d.closePhase.Store(closeReady)
				d.window.Close()
			})
		}()
	})
}

func (d *desktopWindow) emit(name string, payload any) {
	if d.closePhase.Load() == closeOpen {
		d.app.Event.Emit(name, payload)
	}
}

func (d *desktopWindow) clearVideo() {
	d.videoRequested = false
	d.bounds = [4]int32{}
	_ = d.host.Hide()
}

func (d *desktopWindow) hideVideo() {
	if d.closePhase.Load() == closeOpen {
		application.InvokeSync(d.clearVideo)
	}
}

func (d *desktopWindow) placeVideo() error {
	if d.host == nil {
		return nil
	}
	b := d.bounds
	show := d.closePhase.Load() == closeOpen && d.videoRequested && service.NativeVideoVisible(d.service) &&
		d.window.IsVisible() && !d.window.IsMinimised()
	return d.host.SetBounds(b[0], b[1], b[2], b[3], show)
}

func (a *App) SetNativeVideoBounds(x, y, width, height int, visible bool, seq int64) error {
	d := a.desktop
	if d == nil {
		return errors.New("窗口不可用")
	}
	if seq <= 0 || width < 0 || height < 0 {
		return errors.New("视频区域参数无效")
	}
	var bounds [4]int32
	for i, value := range [4]int{x, y, width, height} {
		if value < math.MinInt32 || value > math.MaxInt32 {
			return errors.New("视频区域超出范围")
		}
		bounds[i] = int32(value)
	}
	return application.InvokeSyncWithError(func() error {
		if d.closePhase.Load() != closeOpen || seq <= d.sequence {
			return nil
		}
		d.sequence = seq
		if !service.NativeVideoVisible(d.service) {
			return nil
		}
		d.bounds, d.videoRequested = bounds, visible
		return d.placeVideo()
	})
}

func (d *desktopWindow) pickSubtitle() (string, error) {
	return d.app.Dialog.OpenFile().AttachToWindow(d.window).SetTitle("选择字幕文件").
		CanChooseFiles(true).AddFilter("字幕文件", "*.srt;*.ass;*.ssa;*.vtt").PromptForSingleSelection()
}

func (d *desktopWindow) state() WindowState {
	return WindowState{Maximized: d.window.IsMaximised(), Fullscreen: d.window.IsFullscreen(),
		AlwaysOnTop: d.alwaysOnTop, Focused: d.window.IsFocused()}
}

func (a *App) GetWindowState() (WindowState, error) {
	if a.desktop == nil {
		return WindowState{}, errors.New("窗口不可用")
	}
	return application.InvokeSyncWithResult(a.desktop.state), nil
}

func (a *App) WindowMinimize() error {
	return a.windowAction(func(d *desktopWindow) {
		_ = d.host.Hide()
		d.window.Minimise()
	})
}
func (a *App) WindowToggleMaximize() error {
	return a.windowAction(func(d *desktopWindow) { d.window.ToggleMaximise() })
}
func (a *App) WindowToggleFullscreen() error {
	return a.windowAction(func(d *desktopWindow) { d.window.ToggleFullscreen() })
}
func (a *App) WindowSetAlwaysOnTop(on bool) error {
	return a.windowAction(func(d *desktopWindow) {
		d.alwaysOnTop = on
		d.window.SetAlwaysOnTop(on)
		d.emit("window:state", d.state())
	})
}
func (a *App) WindowClose() error {
	return a.windowAction(func(d *desktopWindow) { d.beginClose() })
}

func (a *App) windowAction(apply func(*desktopWindow)) error {
	d := a.desktop
	if d == nil {
		return errors.New("窗口不可用")
	}
	application.InvokeAsync(func() {
		if d.closePhase.Load() == closeOpen {
			apply(d)
		}
	})
	return nil
}
