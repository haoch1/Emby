package appupdate

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

const portableSwapDirectory = "EMBY_PORTABLE_SWAP_TEST_DIRECTORY"
const portableSwapTail = "EMBY PORTABLE TEST REPLACEMENT"

func TestMain(m *testing.M) {
	portableTestMain()
	os.Exit(m.Run())
}

func TestWindowsPortableSwapAndRollback(t *testing.T) {
	if os.Getenv("EMBY_TEST_UPDATE_SWAP") != "1" {
		t.Skip("set EMBY_TEST_UPDATE_SWAP=1 to exercise the real portable helper")
	}
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	old, err := os.ReadFile(self)
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name    string
		payload []byte
		want    string
	}{
		{"swap both components", append(bytes.Clone(old), []byte(portableSwapTail)...), "replacement"},
		{"rollback both components", makePE(), "original"},
	} {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			target := filepath.Join(dir, portableExecutable)
			for _, sub := range []string{"runtime", "data"} {
				if err := os.Mkdir(filepath.Join(dir, sub), 0o700); err != nil {
					t.Fatal(err)
				}
			}
			for path, data := range map[string][]byte{
				target: old,
				filepath.Join(dir, "runtime", "original.txt"): []byte("old runtime"),
				filepath.Join(dir, "data", "config.json"):     []byte("keep my bytes"),
				filepath.Join(dir, "fixture.zip"):             fixturePortableZIP(t, test.payload),
			} {
				if err := os.WriteFile(path, data, 0o700); err != nil {
					t.Fatal(err)
				}
			}

			ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, target, "-test.run=^TestWindowsPortableSwapChild$")
			cmd.Env = append(os.Environ(), portableSwapDirectory+"="+dir)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("stage child: %v\n%s", err, out)
			}

			restarted := filepath.Join(dir, "restarted")
			for {
				if value, _ := os.ReadFile(restarted); string(value) == test.want {
					break
				}
				select {
				case <-time.After(25 * time.Millisecond):
				case <-ctx.Done():
					logs, _ := filepath.Glob(filepath.Join(dir, "wails-update-*", "helper.error"))
					for _, log := range logs {
						data, _ := os.ReadFile(log)
						t.Logf("helper: %s", data)
					}
					t.Fatalf("portable update did not relaunch %s", test.want)
				}
			}
			config, err := os.ReadFile(filepath.Join(dir, "data", "config.json"))
			if err != nil || string(config) != "keep my bytes" {
				t.Fatalf("data directory changed: %q, %v", config, err)
			}
			expected := test.payload
			file := filepath.Join(dir, "runtime", "libmpv-2.dll")
			if test.want == "original" {
				expected, file = old, filepath.Join(dir, "runtime", "original.txt")
			}
			if payload, err := os.ReadFile(target); err != nil || !bytes.Equal(payload, expected) {
				t.Fatalf("unexpected installed executable: %v", err)
			}
			if _, err := os.Stat(file); err != nil {
				t.Fatalf("unexpected installed runtime: %v", err)
			}
			if _, err := os.Stat(filepath.Join(dir, portableJournal)); !os.IsNotExist(err) {
				t.Fatalf("transaction journal was retained: %v", err)
			}
		})
	}
}

func TestWindowsPortableSwapChild(t *testing.T) {
	dir := os.Getenv(portableSwapDirectory)
	if dir == "" {
		return
	}
	archive, err := os.ReadFile(filepath.Join(dir, "fixture.zip"))
	if err != nil {
		t.Fatal(err)
	}
	u := fixturePortableUpdater(t, archive)
	if err := u.DownloadAndInstall(t.Context()); err != nil {
		t.Fatal(err)
	}
	quit := false
	if err := Restart(t.Context(), u, func() { quit = true }); err != nil || !quit {
		t.Fatalf("portable helper handoff: %v, quit=%v", err, quit)
	}
}

func TestPortableStartupRecoversInterruptedSwap(t *testing.T) {
	if os.Getenv("EMBY_TEST_UPDATE_SWAP") != "1" {
		t.Skip("set EMBY_TEST_UPDATE_SWAP=1 to exercise Windows recovery")
	}
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	original, err := os.ReadFile(self)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	stage, err := os.MkdirTemp(dir, "wails-update-")
	if err != nil {
		t.Fatal(err)
	}
	p := portableUpdate{root: dir, updateJournal: updateJournal{Stage: filepath.Base(stage), Target: portableExecutable}}
	if err := os.WriteFile(p.executable(), original, 0o700); err != nil {
		t.Fatal(err)
	}
	archive := fixturePortableZIP(t, append(bytes.Clone(original), []byte(portableSwapTail)...))
	if err := extractPortableArchive(bytes.NewReader(archive), int64(len(archive)), stage); err != nil {
		t.Fatal(err)
	}
	if err := copySync(p.executable(), filepath.Join(stage, portableHelper)); err != nil {
		t.Fatal(err)
	}
	if err := writeJournal(p, false); err != nil {
		t.Fatal(err)
	}
	// Simulate power loss after replacing both components and before commit.
	if err := swapPortable(p); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, p.executable())
	cmd.Env = append(os.Environ(), portableSwapDirectory+"="+dir)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("start interrupted installation: %v\n%s", err, output)
	}
	for {
		if value, _ := os.ReadFile(filepath.Join(dir, "restarted")); string(value) == "original" {
			break
		}
		select {
		case <-ctx.Done():
			t.Fatal("recovery helper did not relaunch the original installation")
		case <-time.After(25 * time.Millisecond):
		}
	}
	if _, err := os.Stat(p.runtime()); !os.IsNotExist(err) {
		t.Fatalf("recovery left a runtime in the original EXE-only installation: %v", err)
	}
}

func TestPreparedPlanAcceptsWindowsShortPath(t *testing.T) {
	longDir := filepath.Join(t.TempDir(), "Emby Portable Long Directory")
	stageDir := filepath.Join(longDir, "wails-update-12345")
	if err := os.MkdirAll(stageDir, 0o700); err != nil {
		t.Fatal(err)
	}
	self := filepath.Join(longDir, portableExecutable)
	staged := filepath.Join(stageDir, portableStagedAsset)
	for _, file := range []string{self, staged} {
		if err := os.WriteFile(file, []byte("test"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	selfLong, err := filepath.EvalSymlinks(self)
	if err != nil {
		t.Fatal(err)
	}
	wailsStyleStaged := filepath.Join(windowsShortPath(t, longDir), "wails-update-12345", portableStagedAsset)
	stagedShort := windowsShortPath(t, staged)
	for _, candidate := range []string{wailsStyleStaged, stagedShort} {
		p, err := preparedPlan(selfLong, candidate)
		if err != nil {
			t.Fatalf("preparedPlan rejected Windows short staging path %q (self %q): %v", candidate, selfLong, err)
		}
		if p.Stage != "wails-update-12345" || p.Target != portableExecutable {
			t.Fatalf("unexpected plan for %q: %+v", candidate, p)
		}
	}

	otherStage := filepath.Join(t.TempDir(), "Other Directory", "wails-update-12345")
	if err := os.MkdirAll(otherStage, 0o700); err != nil {
		t.Fatal(err)
	}
	otherStaged := filepath.Join(otherStage, portableStagedAsset)
	if err := os.WriteFile(otherStaged, []byte("test"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := preparedPlan(selfLong, otherStaged); err == nil {
		t.Fatal("preparedPlan accepted staging directory outside installation root")
	}
}

func windowsShortPath(t *testing.T, path string) string {
	t.Helper()
	longPtr, err := windows.UTF16PtrFromString(path)
	if err != nil {
		t.Fatal(err)
	}
	n, err := windows.GetShortPathName(longPtr, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	if n == 0 {
		t.Fatalf("empty short path length for %q", path)
	}
	buf := make([]uint16, n)
	if _, err := windows.GetShortPathName(longPtr, &buf[0], n); err != nil {
		t.Fatal(err)
	}
	return windows.UTF16ToString(buf)
}

func portableTestMain() {
	dir := os.Getenv(portableSwapDirectory)
	if dir == "" {
		return
	}
	if err := HandlePortableUpdateMode(); err != nil {
		_, _ = os.Stderr.WriteString(err.Error())
		os.Exit(5)
	}
	if len(os.Args) != 1 {
		return
	}
	self, err := os.Executable()
	if err != nil {
		os.Exit(6)
	}
	data, err := os.ReadFile(self)
	if err != nil {
		os.Exit(7)
	}
	launched := "original"
	if bytes.HasSuffix(data, []byte(portableSwapTail)) {
		launched = "replacement"
	}
	if err := os.WriteFile(filepath.Join(dir, "restarted"), []byte(launched), 0o600); err != nil {
		os.Exit(8)
	}
	os.Exit(0)
}
