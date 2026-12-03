//go:build windows

package store

import (
	"os"
	"time"

	"golang.org/x/sys/windows"
)

func replaceFile(source, target string) error {
	from, err := windows.UTF16PtrFromString(source)
	if err != nil {
		return err
	}
	to, err := windows.UTF16PtrFromString(target)
	if err != nil {
		return err
	}
	// Readers on Windows can momentarily hold the destination without
	// FILE_SHARE_DELETE. Retrying the rename preserves the old file throughout.
	for _, delay := range [...]time.Duration{0, 10, 20, 40, 80, 160, 240} {
		time.Sleep(delay * time.Millisecond)
		err = windows.MoveFileEx(from, to, windows.MOVEFILE_REPLACE_EXISTING|windows.MOVEFILE_WRITE_THROUGH)
		if err == nil {
			return nil
		}
		if err != windows.ERROR_ACCESS_DENIED && err != windows.ERROR_SHARING_VIOLATION && err != windows.ERROR_LOCK_VIOLATION {
			break
		}
	}
	return &os.LinkError{Op: "replace", Old: source, New: target, Err: err}
}
