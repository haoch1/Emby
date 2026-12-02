package appupdate

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"
)

const asideTestCutoff = int64(1795866345005007110)

func TestUpdateAsideCleanupPreservesOtherSiblings(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "Emby.exe")
	stale := "Emby.exe.old.1795866345005007100"
	keep := []string{
		"Emby.exe",
		"Emby.exe.bak",
		"Emby.exe.old.1795866345005007111",
		"Emby.exe.old.179586634500500710",
		"Emby.exe.old.0795866345005007100",
		"Emby.exe.old.9999999999999999999",
		"Emby.exe.old.1795866345005007100.save",
		"Other.exe.old.1795866345005007100",
		"emby.exe.old.1795866345005007101",
		"wails-update-1795866345005007100.ready",
	}
	for _, file := range append(append([]string(nil), keep...), stale) {
		if err := os.WriteFile(filepath.Join(dir, file), []byte("fixture"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	subdir := filepath.Join(dir, "Emby.exe.old.1795866345005007102")
	if err := os.Mkdir(subdir, 0700); err != nil {
		t.Fatal(err)
	}
	nested := filepath.Join(subdir, stale)
	if err := os.WriteFile(nested, []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}

	if retry := cleanUpdateAsides(target, asideTestCutoff); retry {
		t.Fatal("an unlocked aside requested a retry")
	}
	if _, err := os.Lstat(filepath.Join(dir, stale)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("managed aside was not removed: %v", err)
	}
	for _, file := range keep {
		if _, err := os.Lstat(filepath.Join(dir, file)); err != nil {
			t.Errorf("cleanup touched %q: %v", file, err)
		}
	}
	if _, err := os.Lstat(nested); err != nil {
		t.Errorf("cleanup touched a nested file: %v", err)
	}
}

func TestUpdateAsideCleanupRetriesSharingViolation(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "Emby.exe")
	stale := target + ".old.1795866345005007100"
	if err := os.WriteFile(stale, []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	name, err := windows.UTF16PtrFromString(stale)
	if err != nil {
		t.Fatal(err)
	}
	lock, err := windows.CreateFile(name, windows.GENERIC_READ, windows.FILE_SHARE_READ, nil,
		windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	retry := cleanUpdateAsides(target, asideTestCutoff)
	if err := windows.CloseHandle(lock); err != nil {
		t.Fatal(err)
	}
	if !retry {
		t.Fatal("the open aside did not request a retry")
	}
	if retry := cleanUpdateAsides(target, asideTestCutoff); retry {
		t.Fatal("the released aside still requested a retry")
	}
	if _, err := os.Lstat(stale); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("released aside was not removed: %v", err)
	}
}
