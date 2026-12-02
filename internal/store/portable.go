package store

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

var dataDirectoryMu sync.Mutex

// DefaultDataDirectory resolves the portable or per-user application data directory.
func DefaultDataDirectory() (string, error) {
	dir, _, err := ResolveDataDirectory()
	return dir, err
}

// ResolveDataDirectory returns the selected directory and whether it is beside the executable.
func ResolveDataDirectory() (dir string, portable bool, err error) {
	dataDirectoryMu.Lock()
	defer dataDirectoryMu.Unlock()
	exe, _ := os.Executable()
	userConfig, configErr := os.UserConfigDir()
	if configErr != nil && (exe == "" || temporaryExecutable(exe, os.TempDir())) {
		return "", false, configErr
	}
	legacy := ""
	if userConfig != "" {
		legacy = filepath.Join(userConfig, "Emby")
	}
	return resolveDataDirectory(exe, os.TempDir(), legacy)
}

func resolveDataDirectory(exe, temp, legacy string) (string, bool, error) {
	if exe != "" && !temporaryExecutable(exe, temp) {
		portable := filepath.Join(filepath.Dir(exe), "data")
		if err := preparePortable(portable, legacy); err == nil {
			return portable, true, nil
		} else if legacy == "" {
			return "", false, err
		}
	}
	if legacy == "" {
		return "", false, errors.New("application data directory unavailable")
	}
	return legacy, false, os.MkdirAll(legacy, 0o700)
}

func temporaryExecutable(exe, temp string) bool {
	// A cached go test binary may be copied or launched outside go-build.
	if strings.HasSuffix(strings.TrimSuffix(strings.ToLower(exe), ".exe"), ".test") {
		return true
	}
	if runtime.GOOS == "windows" {
		exe, temp = strings.ToLower(exe), strings.ToLower(temp)
	}
	relative, err := filepath.Rel(temp, exe)
	if err != nil {
		return false
	}
	folder, _, _ := strings.Cut(relative, string(filepath.Separator))
	return strings.HasPrefix(folder, "go-build")
}

func preparePortable(dir, legacy string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	probe, err := os.CreateTemp(dir, ".write-*")
	if err != nil {
		return err
	}
	closeErr := probe.Close()
	if err := os.Remove(probe.Name()); err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if len(entries) != 0 || legacy == "" {
		info, err := os.Stat(filepath.Join(dir, "config.json"))
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() || info.Mode().Perm()&0200 == 0 {
			return errors.New("portable configuration is not writable")
		}
		return nil
	}
	payload, err := os.ReadFile(filepath.Join(legacy, "config.json"))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	// Copy encrypted settings on the same machine without modifying the legacy installation.
	return writeConfigAtomic(filepath.Join(dir, "config.json"), payload)
}
