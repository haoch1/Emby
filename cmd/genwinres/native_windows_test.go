package main

import (
	"os/exec"
	"runtime"
	"syscall"
	"testing"
	"unsafe"
)

func assertWindowsIcon(t *testing.T, exePath string) {
	t.Helper()
	if output, err := exec.Command(exePath).CombinedOutput(); err != nil {
		t.Fatalf("Windows did not launch Emby.exe: %v\n%s", err, output)
	}
	path, err := syscall.UTF16PtrFromString(exePath)
	if err != nil {
		t.Fatal(err)
	}
	extract := syscall.NewLazyDLL("shell32.dll").NewProc("ExtractIconExW")
	destroy := syscall.NewLazyDLL("user32.dll").NewProc("DestroyIcon")
	count, _, callErr := extract.Call(uintptr(unsafe.Pointer(path)), ^uintptr(0), 0, 0, 0)
	if count != 1 {
		t.Fatalf("ExtractIconExW counted %d icon groups, want 1 (%v)", count, callErr)
	}

	var large, small uintptr
	count, _, callErr = extract.Call(
		uintptr(unsafe.Pointer(path)), 0,
		uintptr(unsafe.Pointer(&large)), uintptr(unsafe.Pointer(&small)), 1,
	)
	for _, icon := range []uintptr{large, small} {
		if icon != 0 {
			defer destroy.Call(icon)
		}
	}
	if count == 0 || uint32(count) == ^uint32(0) || large == 0 || small == 0 {
		t.Fatalf("ExtractIconExW returned count %d, large HICON %#x, small HICON %#x (%v)", count, large, small, callErr)
	}
	t.Logf("ExtractIconExW returned non-zero large and small HICONs (%#x, %#x)", large, small)
	assertWindowsVersion(t, path)
}

func assertWindowsVersion(t *testing.T, path *uint16) {
	t.Helper()
	dll := syscall.NewLazyDLL("version.dll")
	size, _, callErr := dll.NewProc("GetFileVersionInfoSizeW").Call(uintptr(unsafe.Pointer(path)), 0)
	if size == 0 {
		t.Fatalf("GetFileVersionInfoSizeW: %v", callErr)
	}
	buffer := make([]byte, size)
	ok, _, callErr := dll.NewProc("GetFileVersionInfoW").Call(
		uintptr(unsafe.Pointer(path)), 0, size, uintptr(unsafe.Pointer(&buffer[0])),
	)
	if ok == 0 {
		t.Fatalf("GetFileVersionInfoW: %v", callErr)
	}

	query := dll.NewProc("VerQueryValueW")
	for _, field := range [][2]string{
		{"FileDescription", "Emby Desktop"},
		{"ProductName", "Emby Desktop"},
		{"OriginalFilename", "Emby.exe"},
		{"InternalName", "Emby"},
		{"FileVersion", "1.0.0"},
		{"ProductVersion", "1.0.0"},
	} {
		key, err := syscall.UTF16PtrFromString(`\StringFileInfo\040904B0\` + field[0])
		if err != nil {
			t.Fatal(err)
		}
		var value *uint16
		var units uint32
		ok, _, callErr := query.Call(
			uintptr(unsafe.Pointer(&buffer[0])), uintptr(unsafe.Pointer(key)),
			uintptr(unsafe.Pointer(&value)), uintptr(unsafe.Pointer(&units)),
		)
		if ok == 0 || value == nil || units == 0 {
			t.Fatalf("VerQueryValueW(%s): %v", field[0], callErr)
		}
		if got := syscall.UTF16ToString(unsafe.Slice(value, units)); got != field[1] {
			t.Errorf("%s = %q, want %q", field[0], got, field[1])
		}
	}
	runtime.KeepAlive(buffer)
	t.Log("Windows version APIs read all six version strings")
}
