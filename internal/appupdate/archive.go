package appupdate

import (
	"archive/zip"
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const (
	portableRoot            = "Emby"
	portableExecutable      = "Emby.exe"
	portableRuntime         = "runtime"
	maxPortableExpandedSize = 512 << 20

	executablePath = portableRoot + "/" + portableExecutable
	runtimePath    = portableRoot + "/" + portableRuntime
	dllPath        = runtimePath + "/libmpv-2.dll"
	licensesPath   = runtimePath + "/LICENSES"
	licensePath    = licensesPath + "/LICENSE.LGPL"
)

func openPortableArchive(reader io.ReaderAt, size int64) ([]*zip.File, error) {
	if reader == nil || size <= 0 || size > maxArtifactSize {
		return nil, errors.New("invalid portable ZIP size")
	}
	z, err := zip.NewReader(reader, size)
	if err != nil {
		return nil, fmt.Errorf("read portable ZIP: %w", err)
	}
	const maxPortableEntries = 6 // three files and their optional directory entries
	if len(z.File) < 3 || len(z.File) > maxPortableEntries {
		return nil, errors.New("invalid portable ZIP file count")
	}
	seen := make(map[string]bool)
	var total uint64
	for _, file := range z.File {
		dir := false
		name := file.Name
		switch name {
		case portableRoot + "/", runtimePath + "/", licensesPath + "/":
			dir = true
		case executablePath, dllPath, licensePath:
		default:
			return nil, fmt.Errorf("unexpected portable ZIP entry %q", name)
		}
		if dir != file.FileInfo().IsDir() || file.Flags&1 != 0 ||
			dir && file.UncompressedSize64 != 0 || !dir && (!file.Mode().IsRegular() || file.UncompressedSize64 == 0) {
			return nil, fmt.Errorf("invalid portable ZIP entry %q", file.Name)
		}
		if seen[name] || file.UncompressedSize64 > maxPortableExpandedSize-total {
			return nil, fmt.Errorf("duplicate or oversized portable ZIP entry %q", file.Name)
		}
		seen[name] = true
		total += file.UncompressedSize64
		if name == executablePath || name == dllPath {
			in, err := file.Open()
			if err != nil {
				return nil, err
			}
			valid := isWindowsAMD64PE(bufio.NewReaderSize(in, maxPEHeaderSize), name == dllPath)
			_ = in.Close()
			if !valid {
				return nil, fmt.Errorf("invalid Windows AMD64 PE in %q", file.Name)
			}
		}
	}
	for _, path := range []string{executablePath, dllPath, licensePath} {
		if !seen[path] {
			return nil, fmt.Errorf("portable ZIP is missing %s", path)
		}
	}
	return z.File, nil
}

func safeWindowsName(name string) bool {
	if name == "" || strings.HasSuffix(name, ".") || strings.HasSuffix(name, " ") ||
		strings.IndexFunc(name, func(r rune) bool {
			return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune(" -_.", r))
		}) >= 0 {
		return false
	}
	base, _, _ := strings.Cut(strings.ToUpper(name), ".")
	base = strings.TrimRight(base, " ")
	switch base {
	case "CON", "PRN", "AUX", "NUL", "COM0", "COM1", "COM2", "COM3", "COM4", "COM5", "COM6", "COM7", "COM8", "COM9",
		"LPT0", "LPT1", "LPT2", "LPT3", "LPT4", "LPT5", "LPT6", "LPT7", "LPT8", "LPT9":
		return false
	}
	return true
}

func extractPortableArchive(reader io.ReaderAt, size int64, destination string) error {
	entries, err := openPortableArchive(reader, size)
	if err != nil {
		return err
	}
	root, err := os.OpenRoot(destination)
	if err != nil {
		return err
	}
	defer root.Close()
	for _, item := range entries {
		name := filepath.FromSlash(strings.TrimSuffix(item.Name, "/"))
		if item.FileInfo().IsDir() {
			if err := root.MkdirAll(name, 0o755); err != nil {
				return err
			}
			continue
		}
		if err := root.MkdirAll(filepath.Dir(name), 0o755); err != nil {
			return err
		}
		if err := extractPortableFile(root, name, item); err != nil {
			return fmt.Errorf("extract %s: %w", item.Name, err)
		}
	}
	return nil
}

func extractPortableFile(root *os.Root, name string, item *zip.File) error {
	src, err := item.Open()
	if err != nil {
		return err
	}
	defer src.Close()
	dst, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	n, err := io.Copy(dst, io.LimitReader(src, int64(item.UncompressedSize64)+1))
	if err == nil && uint64(n) != item.UncompressedSize64 {
		err = errors.New("uncompressed size differs from ZIP directory")
	}
	if err == nil {
		err = dst.Sync()
	}
	return errors.Join(err, dst.Close())
}
