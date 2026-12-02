//go:build windows && amd64

package mpv

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

const minimumClientAPI = 2<<16 | 6

type nativeLibrary struct {
	api                                            uint32
	version, create, initialize, terminate         *windows.LazyProc
	option, typedOption, property, get, getString  *windows.LazyProc
	command, async, abortProc, observe, wait, logs *windows.LazyProc
	free, freeNode, errorString                    *windows.LazyProc
}

var loaded struct {
	sync.Mutex
	byPath map[string]*nativeLibrary
}

func Probe() Capabilities {
	_, caps := loadLibrary()
	return caps
}

func NewController(onEvent func(Event)) (*Controller, error) {
	lib, caps := loadLibrary()
	if lib == nil {
		return nil, fmt.Errorf("%w: %s", ErrUnavailable, caps.Error)
	}
	return newController(lib.open, onEvent), nil
}

func loadLibrary() (*nativeLibrary, Capabilities) {
	paths := libraryPaths()
	loaded.Lock()
	defer loaded.Unlock()
	var result *nativeLibrary
	caps := probePaths(paths, func(path string, caps *Capabilities) error {
		if lib := loaded.byPath[path]; lib != nil {
			result, caps.APIVersion = lib, lib.api
			return nil
		}
		lib, err := openLibrary(path, caps)
		if err == nil {
			if loaded.byPath == nil {
				loaded.byPath = make(map[string]*nativeLibrary)
			}
			loaded.byPath[path], result = lib, lib
		}
		return err
	})
	return result, caps
}

func libraryPaths() []string {
	if override := os.Getenv("EMBY_LIBMPV_PATH"); override != "" {
		path, err := filepath.Abs(override)
		if err == nil {
			return []string{path}
		}
		return nil
	}
	exe, exeErr := os.Executable()
	cwd, cwdErr := os.Getwd()
	var paths []string
	if exeErr == nil {
		paths = append(paths, filepath.Join(filepath.Dir(exe), "runtime", "libmpv-2.dll"))
	}
	if cwdErr == nil {
		path := filepath.Join(cwd, "runtime", "libmpv-2.dll")
		if !slices.Contains(paths, path) {
			paths = append(paths, path)
		}
	}
	return paths
}

func openLibrary(path string, caps *Capabilities) (*nativeLibrary, error) {
	// The first load restricts implicit dependency resolution to the DLL's
	// folder and System32. The LazyDLL then takes a reference to that module.
	handle, err := windows.LoadLibraryEx(path, 0, windows.LOAD_LIBRARY_SEARCH_DLL_LOAD_DIR|windows.LOAD_LIBRARY_SEARCH_SYSTEM32)
	if err != nil {
		return nil, err
	}
	defer windows.FreeLibrary(handle)

	dll := windows.NewLazyDLL(path)
	if err := dll.Load(); err != nil {
		return nil, err
	}
	var lib nativeLibrary
	required := []struct {
		name string
		proc **windows.LazyProc
	}{
		{"mpv_client_api_version", &lib.version}, {"mpv_create", &lib.create},
		{"mpv_initialize", &lib.initialize}, {"mpv_terminate_destroy", &lib.terminate},
		{"mpv_set_option_string", &lib.option}, {"mpv_set_property_string", &lib.property},
		{"mpv_set_option", &lib.typedOption},
		{"mpv_get_property", &lib.get}, {"mpv_get_property_string", &lib.getString},
		{"mpv_command", &lib.command}, {"mpv_observe_property", &lib.observe},
		{"mpv_command_async", &lib.async}, {"mpv_abort_async_command", &lib.abortProc},
		{"mpv_wait_event", &lib.wait}, {"mpv_request_log_messages", &lib.logs},
		{"mpv_free", &lib.free}, {"mpv_free_node_contents", &lib.freeNode}, {"mpv_error_string", &lib.errorString},
	}
	keep := false
	defer func() {
		if !keep {
			_ = windows.FreeLibrary(windows.Handle(dll.Handle()))
		}
	}()
	for _, entry := range required {
		*entry.proc = dll.NewProc(entry.name)
		if err := (*entry.proc).Find(); err != nil {
			return nil, fmt.Errorf("missing %s: %w", entry.name, err)
		}
	}
	version, _, _ := lib.version.Call()
	caps.APIVersion = uint32(version)
	if caps.APIVersion>>16 != 2 || caps.APIVersion < minimumClientAPI {
		return nil, fmt.Errorf("unsupported libmpv client API %d.%d (requires 2.6+)", caps.APIVersion>>16, caps.APIVersion&0xffff)
	}
	keep = true
	lib.api = caps.APIVersion
	return &lib, nil
}

type nativeBackend struct {
	lib    *nativeLibrary
	handle uintptr
}

func (lib *nativeLibrary) open(cfg backendConfig) (backend, error) {
	handle, _, _ := lib.create.Call()
	if handle == 0 {
		return nil, errors.New("mpv_create failed")
	}
	b := &nativeBackend{lib: lib, handle: handle}
	ready := false
	defer func() {
		if !ready {
			b.close()
		}
	}()
	options := []option{
		{"config", "no"}, {"idle", "yes"}, {"force-window", "no"},
		{"osc", "no"}, {"osd-level", "0"}, {"input-default-bindings", "no"},
		{"input-vo-keyboard", "no"}, {"input-cursor", "no"}, {"drag-and-drop", "no"},
		{"load-scripts", "no"}, {"autoload-files", "no"}, {"save-position-on-quit", "no"},
		{"gpu-api", "d3d11"}, {"gpu-context", "d3d11"}, {"d3d11-output-mode", "window"},
		{"d3d11-exclusive-fs", "no"}, {"vo", cfg.vo},
		{"hwdec", cfg.req.HWDec}, {"hwdec-software-fallback", "yes"},
	}
	options = append(options, colorPipelineOptions(cfg.req.ColorPipeline, cfg.adjust, cfg.vo)...)
	adjust, err := adjustOptions(cfg.adjust)
	if err != nil {
		return nil, err
	}
	options = append(options, adjust...)
	if cfg.req.StartSeconds > 0 {
		options = append(options, option{"start", number(cfg.req.StartSeconds)})
	}
	for _, name := range slices.Sorted(maps.Keys(cfg.settings)) {
		options = append(options, option{name, cfg.settings[name]})
	}
	for _, p := range options {
		if err := b.setString(lib.option, p.name, p.value); err != nil {
			return nil, err
		}
	}
	widName, _ := windows.BytePtrFromString("wid")
	wid := int64(uint32(cfg.req.WID))
	rc, _, _ := lib.typedOption.Call(handle, uintptr(unsafe.Pointer(widName)), uintptr(formatInt64), uintptr(unsafe.Pointer(&wid)))
	if err := b.check("set wid", rc); err != nil {
		return nil, err
	}
	fields, _ := headerFields(cfg.req.Headers)
	if err := b.setHeaders(fields); err != nil {
		return nil, err
	}
	logLevel, _ := windows.BytePtrFromString("warn")
	rc, _, _ = lib.logs.Call(handle, uintptr(unsafe.Pointer(logLevel)))
	if err := b.check("request warning log", rc); err != nil {
		return nil, err
	}

	rc, _, _ = lib.initialize.Call(handle)
	if err := b.check("initialize", rc); err != nil {
		return nil, err
	}
	for i, name := range observedProperties {
		key, _ := windows.BytePtrFromString(name)
		rc, _, _ := lib.observe.Call(handle, uintptr(i+1), uintptr(unsafe.Pointer(key)), uintptr(formatNode))
		if err := b.check("observe "+name, rc); err != nil {
			return nil, err
		}
	}
	ready = true
	return b, nil
}

func (b *nativeBackend) check(operation string, result uintptr) error {
	code := int32(result)
	if code >= 0 {
		return nil
	}
	p, _, _ := b.lib.errorString.Call(uintptr(code))
	return nativeError{code, fmt.Sprintf("libmpv %s: %s", operation, cString(nativePointer[byte](p)))}
}

// The result of a DLL procedure is an address in C-owned memory. Reinterpret
// its bits without making Go's pointer-arithmetic checker associate it with a
// Go allocation.
func nativePointer[T any](p uintptr) *T { return *(**T)(unsafe.Pointer(&p)) }

func (b *nativeBackend) setString(proc *windows.LazyProc, name, value string) error {
	key, err := windows.BytePtrFromString(name)
	if err != nil {
		return err
	}
	val, err := windows.BytePtrFromString(value)
	if err != nil {
		return err
	}
	rc, _, _ := proc.Call(b.handle, uintptr(unsafe.Pointer(key)), uintptr(unsafe.Pointer(val)))
	return b.check("set "+name, rc)
}

func (b *nativeBackend) set(name, value string) error {
	return b.setString(b.lib.property, name, value)
}

func (b *nativeBackend) get(name string) any {
	key, _ := windows.BytePtrFromString(name)
	if name == "current-vo" {
		value, _, _ := b.lib.getString.Call(b.handle, uintptr(unsafe.Pointer(key)))
		if value == 0 {
			return nil
		}
		defer b.lib.free.Call(value)
		return cString(nativePointer[byte](value))
	}
	var node mpvNode
	rc, _, _ := b.lib.get.Call(b.handle, uintptr(unsafe.Pointer(key)), uintptr(formatNode), uintptr(unsafe.Pointer(&node)))
	if int32(rc) < 0 {
		return nil
	}
	defer b.lib.freeNode.Call(uintptr(unsafe.Pointer(&node)))
	return copyNode(&node, 0)
}

func (b *nativeBackend) command(args ...string) error {
	return b.callCommand(0, args)
}

func (b *nativeBackend) commandAsync(id uint64, args ...string) error {
	return b.callCommand(id, args)
}

func (b *nativeBackend) callCommand(id uint64, args []string) error {
	pointers := make([]*byte, len(args)+1)
	for i, arg := range args {
		p, err := windows.BytePtrFromString(arg)
		if err != nil {
			return errors.New("libmpv command contains a NUL byte")
		}
		pointers[i] = p
	}
	var rc uintptr
	if id == 0 {
		rc, _, _ = b.lib.command.Call(b.handle, uintptr(unsafe.Pointer(&pointers[0])))
	} else {
		rc, _, _ = b.lib.async.Call(b.handle, uintptr(id), uintptr(unsafe.Pointer(&pointers[0])))
	}
	runtime.KeepAlive(pointers)
	return b.check(args[0], rc)
}

func (b *nativeBackend) setHeaders(fields []string) error {
	if len(fields) == 0 {
		return nil
	}
	pointers := make([]*byte, len(fields))
	nodes := make([]mpvNode, len(fields))
	var pin runtime.Pinner
	defer pin.Unpin()
	for i, field := range fields {
		pointers[i], _ = windows.BytePtrFromString(field)
		pin.Pin(pointers[i])
		nodes[i] = mpvNode{Value: uint64(uintptr(unsafe.Pointer(pointers[i]))), Format: formatString}
	}
	list := &mpvNodeList{Count: int32(len(nodes)), Values: &nodes[0]}
	pin.Pin(list)
	pin.Pin(&nodes[0])
	node := mpvNode{Value: uint64(uintptr(unsafe.Pointer(list))), Format: formatNodeArray}
	name, _ := windows.BytePtrFromString("http-header-fields")
	rc, _, _ := b.lib.typedOption.Call(b.handle, uintptr(unsafe.Pointer(name)), uintptr(formatNode), uintptr(unsafe.Pointer(&node)))
	return b.check("set http-header-fields", rc)
}

func (b *nativeBackend) wait(seconds float64) backendEvent {
	// Go's Windows amd64 syscall trampoline loads the second argument slot
	// into both RDX and XMM1. libmpv reads its double from XMM1.
	p, _, _ := b.lib.wait.Call(b.handle, uintptr(math.Float64bits(seconds)))
	if p == 0 {
		return backendEvent{}
	}
	event := *nativePointer[mpvEvent](p)
	result := backendEvent{kind: backendEventKind(event.ID)}
	switch result.kind {
	case backendStart:
		if event.Data != nil {
			result.entry = (*mpvEventStartFile)(event.Data).PlaylistEntryID
		}
	case backendEnd:
		if event.Data != nil {
			end := *(*mpvEventEndFile)(event.Data)
			result.entry, result.insert, result.reason, result.code = end.PlaylistEntryID, end.PlaylistInsertID, end.Reason, end.Error
		}
	case backendProperty:
		if event.ReplyUserdata > 0 && event.ReplyUserdata <= uint64(len(observedProperties)) {
			result.name = observedProperties[event.ReplyUserdata-1]
			result.value = copyProperty((*mpvEventProperty)(event.Data))
		}
	case backendCommandReply:
		result.reply, result.code = event.ReplyUserdata, event.Error
	case backendLog:
		if event.Data != nil {
			log := (*mpvEventLogMessage)(event.Data)
			result.failure = classifyLog(cString(log.Prefix), cString(log.Text))
		}
	}
	return result
}

func (b *nativeBackend) abort(id uint64) { b.lib.abortProc.Call(b.handle, uintptr(id)) }
func (b *nativeBackend) close()          { b.lib.terminate.Call(b.handle) }
