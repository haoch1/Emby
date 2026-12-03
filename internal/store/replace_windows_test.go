//go:build windows

package store

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

func TestAtomicWriteWhileTargetIsOpen(t *testing.T) {
	for _, release := range []bool{true, false} {
		dir := t.TempDir()
		target := filepath.Join(dir, "config.json")
		if err := os.WriteFile(target, []byte("original"), 0600); err != nil {
			t.Fatal(err)
		}
		name, err := windows.UTF16PtrFromString(target)
		if err != nil {
			t.Fatal(err)
		}
		handle, err := windows.CreateFile(name, windows.GENERIC_READ, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
		if err != nil {
			t.Fatal(err)
		}
		done := make(chan error, 1)
		go func() { done <- writeConfigAtomic(target, []byte("replacement")) }()
		if release {
			time.Sleep(40 * time.Millisecond)
			if err := windows.CloseHandle(handle); err != nil {
				t.Fatal(err)
			}
		}
		err = <-done
		want := "replacement"
		if !release {
			if e := windows.CloseHandle(handle); e != nil {
				t.Fatal(e)
			}
			want = "original"
		}
		if (err == nil) != release {
			t.Fatalf("release=%t, write=%v", release, err)
		}
		data, e := os.ReadFile(target)
		if e != nil || string(data) != want {
			t.Fatalf("release=%t content=%q err=%v", release, data, e)
		}
		files, e := os.ReadDir(dir)
		if e != nil || len(files) != 1 {
			t.Fatalf("temporary file remained: %v, %v", files, e)
		}
	}
}
