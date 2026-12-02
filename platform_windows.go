package main

import (
	"errors"
	"fmt"
	"sync"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// The optional description also preserves the existing one-argument caller.
func showStartupError(title string, description ...string) {
	message := title
	if len(description) > 0 {
		message = description[0]
	} else {
		title = "Emby"
	}
	body, _ := windows.UTF16PtrFromString(message)
	caption, _ := windows.UTF16PtrFromString(title)
	windows.MessageBox(0, body, caption, windows.MB_OK|windows.MB_ICONERROR)
}

const (
	wsChild        = 0x40000000
	wsDisabled     = 0x08000000
	wsClipSiblings = 0x04000000
	wsClipChildren = 0x02000000
	swpNoSize      = 0x0001
	swpNoMove      = 0x0002
	swpNoZOrder    = 0x0004
	swpNoActivate  = 0x0010
	swpShowWindow  = 0x0040
	swpHideWindow  = 0x0080
)

var (
	videoUser32            = windows.NewLazySystemDLL("user32.dll")
	videoRegisterClass     = videoUser32.NewProc("RegisterClassExW")
	videoDefaultProc       = videoUser32.NewProc("DefWindowProcW")
	videoCreateWindow      = videoUser32.NewProc("CreateWindowExW")
	videoDestroyWindow     = videoUser32.NewProc("DestroyWindow")
	videoClientRect        = videoUser32.NewProc("GetClientRect")
	videoSetWindowPos      = videoUser32.NewProc("SetWindowPos")
	videoIsIconic          = videoUser32.NewProc("IsIconic")
	videoIsWindow          = videoUser32.NewProc("IsWindow")
	videoWindowThread      = videoUser32.NewProc("GetWindowThreadProcessId")
	videoCreateComposition = windows.NewLazySystemDLL("dcomp.dll").NewProc("DCompositionCreateDevice2")
	videoGetStockObject    = windows.NewLazySystemDLL("gdi32.dll").NewProc("GetStockObject")
	videoClassName, _      = windows.UTF16PtrFromString("EmbyVideoHostClass")
	videoClassOnce         sync.Once
	videoClassError        error
	videoModule            windows.Handle
	dwmSetWindowAttribute  = windows.NewLazySystemDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")
)

// ConfigureWindowChrome applies supported DWM attributes to the main window.
func ConfigureWindowChrome(hwnd uintptr, dark bool) {
	if hwnd == 0 || dwmSetWindowAttribute.Find() != nil {
		return
	}
	const (
		dwmUseImmersiveDarkMode = 20
		dwmCornerPreference     = 33
		dwmBorderColor          = 34
		dwmCornerRound          = 2
	)
	var darkMode uint32
	borderColor := uint32(0x00DCDFE6)
	if dark {
		darkMode = 1
		borderColor = 0x002A2C32
	}
	for _, attribute := range [...]struct {
		id    uintptr
		value uint32
	}{{dwmCornerPreference, dwmCornerRound}, {dwmUseImmersiveDarkMode, darkMode}, {dwmBorderColor, borderColor}} {
		// Older Windows builds reject the attributes they don't support.
		dwmSetWindowAttribute.Call(hwnd, attribute.id, uintptr(unsafe.Pointer(&attribute.value)), unsafe.Sizeof(attribute.value))
	}
}

type videoWndClass struct {
	Size, Style                        uint32
	Proc                               uintptr
	ClassExtra, WindowExtra            int32
	Instance, Icon, Cursor, Background uintptr
	MenuName, ClassName                *uint16
	SmallIcon                          uintptr
}

type videoRect struct{ Left, Top, Right, Bottom int32 }

// VideoHost is a disabled child HWND owned by the parent's UI thread.
// Create, position and destroy it on that thread using application.InvokeSync.
type VideoHost struct {
	hwnd, parent uintptr
	threadID     uint32
	bounds       [4]int32
}

func NewVideoHost(parentHWND uintptr) (*VideoHost, error) {
	var pid uint32
	thread, _, _ := videoWindowThread.Call(parentHWND, uintptr(unsafe.Pointer(&pid)))
	if thread == 0 || pid != windows.GetCurrentProcessId() || uint32(thread) != windows.GetCurrentThreadId() {
		return nil, errors.New("create video host on the parent window's UI thread")
	}
	videoClassOnce.Do(func() {
		if err := windows.GetModuleHandleEx(windows.GET_MODULE_HANDLE_EX_FLAG_UNCHANGED_REFCOUNT, nil, &videoModule); err != nil {
			videoClassError = err
			return
		}
		blackBrush, _, err := videoGetStockObject.Call(4) // BLACK_BRUSH is process-owned.
		if blackBrush == 0 {
			videoClassError = fmt.Errorf("get video host background brush: %w", err)
			return
		}
		class := videoWndClass{Proc: videoDefaultProc.Addr(), Instance: uintptr(videoModule), Background: blackBrush, ClassName: videoClassName}
		class.Size = uint32(unsafe.Sizeof(class))
		if atom, _, err := videoRegisterClass.Call(uintptr(unsafe.Pointer(&class))); atom == 0 {
			videoClassError = fmt.Errorf("register video host class: %w", err)
		}
	})
	if videoClassError != nil {
		return nil, videoClassError
	}
	hwnd, _, err := videoCreateWindow.Call(0, uintptr(unsafe.Pointer(videoClassName)), 0,
		wsChild|wsClipChildren|wsClipSiblings|wsDisabled, 0, 0, 1, 1, parentHWND, 0, uintptr(videoModule), 0)
	if hwnd == 0 {
		return nil, fmt.Errorf("create video host window: %w", err)
	}
	return &VideoHost{hwnd: hwnd, parent: parentHWND, threadID: uint32(thread)}, nil
}

func (h *VideoHost) HWND() uintptr {
	if h == nil {
		return 0
	}
	return h.hwnd
}

func (h *VideoHost) SetBounds(x, y, width, height int32, visible bool) error {
	if h == nil || h.hwnd == 0 {
		return nil
	}
	if err := h.checkThread(); err != nil {
		return err
	}
	h.bounds = [4]int32{x, y, width, height}
	if width <= 0 || height <= 0 {
		return h.Hide()
	}
	if minimized, _, _ := videoIsIconic.Call(h.parent); minimized != 0 {
		return h.Hide()
	}

	var r videoRect
	if ok, _, err := videoClientRect.Call(h.parent, uintptr(unsafe.Pointer(&r))); ok == 0 {
		_ = h.Hide()
		return fmt.Errorf("get video host client bounds: %w", err)
	}
	left, top := max(int64(x), int64(r.Left)), max(int64(y), int64(r.Top))
	right, bottom := min(int64(x)+int64(width), int64(r.Right)), min(int64(y)+int64(height), int64(r.Bottom))
	if right <= left || bottom <= top {
		return h.Hide()
	}
	flag := uintptr(swpHideWindow)
	if visible {
		flag = swpShowWindow
	}
	return h.position(uintptr(left), uintptr(top), uintptr(right-left), uintptr(bottom-top), flag)
}

func (h *VideoHost) Show() error {
	if h == nil || h.hwnd == 0 {
		return nil
	}
	b := h.bounds
	return h.SetBounds(b[0], b[1], b[2], b[3], true)
}

func (h *VideoHost) Hide() error {
	if h == nil || h.hwnd == 0 {
		return nil
	}
	if err := h.checkThread(); err != nil {
		return err
	}
	return h.position(0, 0, 0, 0, swpNoMove|swpNoSize|swpHideWindow)
}

func (h *VideoHost) position(x, y, width, height, flags uintptr) error {
	ok, _, err := videoSetWindowPos.Call(h.hwnd, 0, x, y, width, height, flags|swpNoZOrder|swpNoActivate)
	if ok == 0 {
		return fmt.Errorf("position video host: %w", err)
	}
	return nil
}

func (h *VideoHost) Destroy() error {
	if h == nil || h.hwnd == 0 {
		return nil
	}
	if err := h.checkThread(); err != nil {
		return err
	}
	if exists, _, _ := videoIsWindow.Call(h.hwnd); exists != 0 {
		if ok, _, err := videoDestroyWindow.Call(h.hwnd); ok == 0 {
			return fmt.Errorf("destroy video host: %w", err)
		}
	}
	h.hwnd = 0
	return nil
}

func (h *VideoHost) checkThread() error {
	if windows.GetCurrentThreadId() != h.threadID {
		return errors.New("video host must be operated on the parent UI thread")
	}
	return nil
}

type videoCompositionDevice struct{ vtable *[7]uintptr }
type videoCompositionTarget struct{ vtable *[3]uintptr }

var videoCompositionIID = windows.GUID{
	Data1: 0xc37ea93a, Data2: 0xe7aa, Data3: 0x450d, Data4: [8]byte{0xb1, 0x6f, 0x97, 0x46, 0xcb, 0x04, 0x07, 0xf3},
}

// IsCompositionSafe checks the actual topmost DirectComposition target of a
// Wails parent HWND. Call on the UI thread after WebView initialization or
// recovery. Wails owns this slot only when using its composition controller.
func IsCompositionSafe(parentHWND uintptr) bool {
	thread, _, _ := videoWindowThread.Call(parentHWND, 0)
	if thread == 0 || uint32(thread) != windows.GetCurrentThreadId() || videoCreateComposition.Find() != nil {
		return false
	}
	var device *videoCompositionDevice
	hr, _, _ := videoCreateComposition.Call(0, uintptr(unsafe.Pointer(&videoCompositionIID)), uintptr(unsafe.Pointer(&device)))
	if int32(hr) < 0 || device == nil {
		return false
	}
	defer syscall.SyscallN(device.vtable[2], uintptr(unsafe.Pointer(device))) // IUnknown::Release
	var target *videoCompositionTarget
	const topmost = 1
	const windowAlreadyComposed = 0x88980800
	hr, _, _ = syscall.SyscallN(device.vtable[6], uintptr(unsafe.Pointer(device)),
		parentHWND, topmost, uintptr(unsafe.Pointer(&target)))
	if target != nil {
		syscall.SyscallN(target.vtable[2], uintptr(unsafe.Pointer(target)))
	}
	return uint32(hr) == windowAlreadyComposed
}

func (h *VideoHost) IsCompositionSafe() bool {
	return h != nil && h.hwnd != 0 && IsCompositionSafe(h.parent)
}
