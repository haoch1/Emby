package appupdate

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/sys/windows"
)

var asideCleanupOnce sync.Once

// ScheduleAsideCleanup best-effort removes Wails rename-asides after the
// application's main window shows. The updater owns its separate .bak rollback
// file and uses the aside for recovery only during the pre-launch rename.
func ScheduleAsideCleanup() {
	asideCleanupOnce.Do(func() {
		go func() {
			target, err := os.Executable()
			if err != nil {
				return
			}
			cutoff := time.Now().UnixNano()
			// A replaced image can remain mapped for a few seconds after its
			// process exits. Leave inaccessible files for a later startup.
			for _, delay := range []time.Duration{0, time.Second, 2 * time.Second, 4 * time.Second, 6 * time.Second} {
				time.Sleep(delay)
				if !cleanUpdateAsides(target, cutoff) {
					return
				}
			}
		}()
	})
}

func cleanUpdateAsides(target string, cutoff int64) (retry bool) {
	directory := filepath.Dir(target)
	entries, err := os.ReadDir(directory)
	if err != nil {
		return false
	}
	prefix := filepath.Base(target) + ".old."
	for _, entry := range entries {
		if !isUpdateAside(entry.Name(), prefix, cutoff) {
			continue
		}
		err := deleteAsideFile(filepath.Join(directory, entry.Name()))
		if errors.Is(err, windows.ERROR_SHARING_VIOLATION) || errors.Is(err, windows.ERROR_LOCK_VIOLATION) ||
			errors.Is(err, windows.ERROR_USER_MAPPED_FILE) || errors.Is(err, windows.ERROR_ACCESS_DENIED) {
			retry = true
		}
	}
	return retry
}

func isUpdateAside(name, prefix string, cutoff int64) bool {
	suffix, matches := strings.CutPrefix(name, prefix)
	if !matches || len(suffix) != 19 {
		return false
	}
	stamp, err := strconv.ParseInt(suffix, 10, 64)
	return err == nil && stamp > 0 && stamp <= cutoff && strconv.FormatInt(stamp, 10) == suffix
}

func deleteAsideFile(path string) error {
	entry, err := os.Lstat(path)
	if err != nil || !entry.Mode().IsRegular() {
		return err
	}
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	handle, err := windows.CreateFile(name, windows.DELETE|windows.FILE_READ_ATTRIBUTES,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_EXISTING,
		windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(handle)

	// Verify the opened entry as well as the path examined by Lstat. Mark it
	// for deletion by handle so a path swap cannot redirect the removal.
	var info windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(handle, &info); err != nil {
		return err
	}
	if info.FileAttributes&(windows.FILE_ATTRIBUTE_DIRECTORY|windows.FILE_ATTRIBUTE_REPARSE_POINT) != 0 {
		return nil
	}
	deleteFile := byte(1) // FILE_DISPOSITION_INFO.DeleteFile is a Windows BOOLEAN.
	return windows.SetFileInformationByHandle(handle, windows.FileDispositionInfo, &deleteFile, 1)
}
