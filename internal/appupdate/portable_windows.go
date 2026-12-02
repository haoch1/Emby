package appupdate

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/wailsapp/wails/v3/pkg/updater"
	"golang.org/x/sys/windows"
)

const (
	portableJournal = ".emby-update.json"
	portableHelper  = "emby-update-helper.exe"
	portableReady   = "helper.ready"
	oldExecutable   = "executable.old"
	oldRuntime      = "runtime.old"
	helperModeEnv   = "EMBY_PORTABLE_UPDATE_MODE"
	helperPIDEnv    = "EMBY_PORTABLE_UPDATE_PID"
	helperTargetEnv = "EMBY_PORTABLE_UPDATE_TARGET"
)

type updateJournal struct {
	Stage      string
	Target     string
	HadRuntime bool
	Finalized  bool
}

type portableUpdate struct {
	root string
	updateJournal
}

func (p portableUpdate) stage() string      { return filepath.Join(p.root, p.Stage) }
func (p portableUpdate) executable() string { return filepath.Join(p.root, p.Target) }
func (p portableUpdate) runtime() string    { return filepath.Join(p.root, portableRuntime) }

// Restart hands an authenticated staged ZIP to Emby's portable update helper.
func Restart(ctx context.Context, manager *updater.Updater, quit func()) error {
	if manager == nil {
		return updater.ErrNotReady
	}
	staged := manager.DownloadedPath()
	if filepath.Base(staged) != portableStagedAsset {
		return updater.ErrNotReady
	}
	if quit == nil {
		return errors.New("portable update needs an application shutdown callback")
	}
	self, err := installedExecutable()
	if err != nil {
		return err
	}
	p, err := preparedPlan(self, staged)
	if err != nil {
		return err
	}
	if err := stageUpdate(ctx, p, filepath.Join(p.stage(), portableStagedAsset)); err != nil {
		return err
	}
	if err := startPortableHelper(ctx, p, "apply"); err != nil {
		return err
	}
	quit()
	return nil
}

func stageUpdate(ctx context.Context, p portableUpdate, archive string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if _, err := os.Lstat(filepath.Join(p.root, portableJournal)); !errors.Is(err, os.ErrNotExist) {
		return errors.New("a portable update transaction is pending")
	}
	extracted := filepath.Join(p.stage(), portableRoot)
	if err := os.RemoveAll(extracted); err != nil {
		return err
	}
	file, err := os.Open(archive)
	if err != nil {
		return err
	}
	info, err := file.Stat()
	if err == nil {
		err = extractPortableArchive(file, info.Size(), p.stage())
	}
	_ = file.Close()
	if err != nil {
		_ = os.RemoveAll(extracted)
		return err
	}
	helper := filepath.Join(p.stage(), portableHelper)
	if err := os.Remove(helper); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return copySync(p.executable(), helper)
}

func installedExecutable() (string, error) {
	self, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(self)
}

func preparedPlan(self, staged string) (portableUpdate, error) {
	if err := checkExisting(filepath.Dir(staged), true); err != nil {
		return portableUpdate{}, err
	}
	if err := checkExisting(staged, false); err != nil {
		return portableUpdate{}, err
	}
	root, err := filepath.EvalSymlinks(filepath.Dir(self))
	if err != nil {
		return portableUpdate{}, errors.New("invalid portable update staging directory")
	}
	stagedCanonical, err := filepath.EvalSymlinks(staged)
	if err != nil {
		return portableUpdate{}, errors.New("invalid portable update staging directory")
	}
	stagedParent := filepath.Dir(filepath.Dir(stagedCanonical))
	rootInfo, rootErr := os.Stat(root)
	parentInfo, parentErr := os.Stat(stagedParent)
	p := portableUpdate{root: root, updateJournal: updateJournal{
		Stage: filepath.Base(filepath.Dir(stagedCanonical)), Target: filepath.Base(self),
	}}
	if rootErr != nil || parentErr != nil || !os.SameFile(rootInfo, parentInfo) ||
		!strings.EqualFold(stagedParent, p.root) || !validPlan(p.updateJournal) {
		return portableUpdate{}, errors.New("invalid portable update staging directory")
	}
	if err := checkExisting(p.stage(), true); err != nil {
		return portableUpdate{}, err
	}
	canonicalStaged := filepath.Join(p.stage(), filepath.Base(stagedCanonical))
	if err := checkExisting(canonicalStaged, false); err != nil {
		return portableUpdate{}, err
	}
	stagedInfo, stagedErr := os.Lstat(staged)
	canonicalInfo, canonErr := os.Lstat(canonicalStaged)
	if stagedErr != nil || canonErr != nil || !os.SameFile(stagedInfo, canonicalInfo) {
		return portableUpdate{}, errors.New("invalid portable update staging directory")
	}
	return p, nil
}

func validPlan(p updateJournal) bool {
	suffix, ok := strings.CutPrefix(p.Stage, "wails-update-")
	if !ok || suffix == "" || strings.IndexFunc(suffix, func(r rune) bool { return r < '0' || r > '9' }) >= 0 {
		return false
	}
	return safeWindowsName(p.Target) && strings.EqualFold(filepath.Ext(p.Target), ".exe")
}

// DiscardPreparedUpdate deletes the Wails staging directory for a cancelled
// download. Call before helper handoff, using the application's update lock.
func DiscardPreparedUpdate(manager *updater.Updater) {
	if manager == nil {
		return
	}
	staged := manager.DownloadedPath()
	if filepath.Base(staged) != portableStagedAsset {
		return
	}
	self, err := installedExecutable()
	if err != nil {
		return
	}
	p, err := preparedPlan(self, staged)
	if err != nil {
		return
	}
	_ = os.RemoveAll(p.stage())
}

// HandlePortableUpdateMode runs the detached helper when requested. During
// normal startup it also resumes interrupted transactions before app init.
func HandlePortableUpdateMode() error {
	mode := os.Getenv(helperModeEnv)
	if mode == "apply" || mode == "recover" {
		err := runPortableHelper(mode)
		if err != nil {
			self, _ := os.Executable()
			if self != "" {
				_ = os.WriteFile(filepath.Join(filepath.Dir(self), "helper.error"), []byte(err.Error()), 0o600)
			}
			os.Exit(1)
		}
		os.Exit(0)
	}
	self, err := installedExecutable()
	if err != nil {
		return err
	}
	root := filepath.Dir(self)
	if _, err := os.Lstat(filepath.Join(root, portableJournal)); errors.Is(err, os.ErrNotExist) {
		return nil
	}
	unlock, err := lockInstall(root, 15000)
	if err != nil {
		return err
	}
	p, err := readJournal(root)
	if errors.Is(err, os.ErrNotExist) {
		unlock()
		return nil
	}
	if err == nil && !strings.EqualFold(p.Target, filepath.Base(self)) {
		err = errors.New("portable update journal belongs to another executable")
	}
	if err != nil {
		unlock()
		return err
	}
	if p.Finalized {
		// The helper may still hold its own image open just after releasing
		// the mutex. Wait briefly before cleaning the signed staging folder.
		for i := 0; i < 30; i++ {
			if err = cleanupFinalized(p); err == nil {
				break
			}
			time.Sleep(25 * time.Millisecond)
		}
		unlock()
		return err
	}
	unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	if err := startPortableHelper(ctx, p, "recover"); err != nil {
		return err
	}
	os.Exit(0)
	return nil
}

func startPortableHelper(ctx context.Context, p portableUpdate, mode string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	ready := filepath.Join(p.stage(), portableReady)
	diagnostic := filepath.Join(p.stage(), "helper.error")
	_ = os.Remove(ready)
	_ = os.Remove(diagnostic)
	helper := filepath.Join(p.stage(), portableHelper)
	if err := checkExisting(helper, false); err != nil {
		return err
	}
	cmd := detachedCommand(helper, p.root)
	cmd.Env = append(cleanHelperEnv(), helperModeEnv+"="+mode,
		helperPIDEnv+"="+strconv.Itoa(os.Getpid()), helperTargetEnv+"="+p.Target)
	if err := cmd.Start(); err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	timeout := time.NewTimer(8 * time.Second)
	defer timeout.Stop()
	ticks := time.NewTicker(25 * time.Millisecond)
	defer ticks.Stop()
	for {
		if _, err := os.Stat(ready); err == nil {
			return nil
		}
		select {
		case <-ticks.C:
		case err := <-done:
			if data, readErr := os.ReadFile(diagnostic); readErr == nil {
				return fmt.Errorf("portable update helper did not start: %s", data)
			}
			return fmt.Errorf("portable update helper exited before handoff: %v", err)
		case <-ctx.Done():
			_ = cmd.Process.Kill()
			<-done
			return ctx.Err()
		case <-timeout.C:
			_ = cmd.Process.Kill()
			<-done
			return errors.New("portable update helper startup timed out")
		}
	}
}

func runPortableHelper(mode string) error {
	self, err := installedExecutable()
	if err != nil {
		return err
	}
	stage := filepath.Dir(self)
	p := portableUpdate{root: filepath.Dir(stage), updateJournal: updateJournal{
		Stage: filepath.Base(stage), Target: os.Getenv(helperTargetEnv),
	}}
	if !validPlan(p.updateJournal) || filepath.Base(self) != portableHelper {
		return errors.New("invalid portable helper location")
	}
	pid, err := strconv.ParseUint(os.Getenv(helperPIDEnv), 10, 32)
	if err != nil || pid == 0 || pid == uint64(os.Getpid()) {
		return errors.New("invalid portable update parent")
	}
	parent, err := windows.OpenProcess(windows.SYNCHRONIZE, false, uint32(pid))
	if err != nil {
		return fmt.Errorf("open portable update parent: %w", err)
	}
	defer windows.CloseHandle(parent)
	unlock, err := lockInstall(p.root, 0)
	if err != nil {
		return err
	}
	defer unlock()
	if mode == "recover" {
		existing, err := readJournal(p.root)
		if err != nil {
			return err
		}
		if existing.Stage != p.Stage || existing.Target != p.Target || existing.Finalized {
			return errors.New("portable update recovery journal changed")
		}
		p = existing
	} else {
		if _, err := os.Lstat(filepath.Join(p.root, portableJournal)); !errors.Is(err, os.ErrNotExist) {
			return errors.New("a portable update transaction already exists")
		}
		if err := checkExisting(p.executable(), false); err != nil {
			return err
		}
		if err := checkExisting(p.runtime(), true); err == nil {
			p.HadRuntime = true
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}
		if err := checkExisting(filepath.Join(p.stage(), portableRoot, portableExecutable), false); err != nil {
			return err
		}
		if err := checkExisting(filepath.Join(p.stage(), portableRoot, portableRuntime), true); err != nil {
			return err
		}
	}
	if err := writeSync(filepath.Join(stage, portableReady), nil); err != nil {
		return err
	}
	status, err := windows.WaitForSingleObject(parent, 90000)
	if err != nil || status != windows.WAIT_OBJECT_0 {
		return errors.New("parent did not close for portable update")
	}
	if mode == "recover" {
		if err := rollback(p); err != nil {
			return err
		}
		if err := finalize(p); err != nil {
			return err
		}
		return launchPortableApp(p)
	}
	if err := writeJournal(p, false); err != nil {
		return err
	}
	err = installPortable(p, launchPortableApp)
	return err
}

func installPortable(p portableUpdate, launch func(portableUpdate) error) error {
	err := swapPortable(p)
	if err == nil {
		err = launch(p)
	}
	if err == nil {
		return finalize(p)
	}
	if restore := rollback(p); restore != nil {
		return errors.Join(err, restore)
	}
	if journalErr := finalize(p); journalErr != nil {
		return errors.Join(err, journalErr)
	}
	return errors.Join(err, launch(p))
}

func swapPortable(p portableUpdate) error {
	stage := p.stage()
	if err := copySync(p.executable(), filepath.Join(stage, oldExecutable)); err != nil {
		return err
	}
	if p.HadRuntime {
		if err := moveUpdateFile(p.runtime(), filepath.Join(stage, oldRuntime), false); err != nil {
			return err
		}
	}
	payload := filepath.Join(stage, portableRoot)
	if err := moveUpdateFile(filepath.Join(payload, portableRuntime), p.runtime(), false); err != nil {
		return err
	}
	// Keep the executable name resolvable even if power is lost mid-swap.
	// The original image was already backed up above.
	return moveUpdateFile(filepath.Join(payload, portableExecutable), p.executable(), true)
}

func rollback(p portableUpdate) error {
	stage := p.stage()
	payload := filepath.Join(stage, portableRoot)
	backupEXE := filepath.Join(stage, oldExecutable)
	if exists(backupEXE) && !exists(filepath.Join(payload, portableExecutable)) {
		if err := moveUpdateFile(backupEXE, p.executable(), true); err != nil {
			return err
		}
	}
	backupRuntime := filepath.Join(stage, oldRuntime)
	newRuntime := filepath.Join(payload, portableRuntime)
	if (exists(backupRuntime) || !p.HadRuntime) && !exists(newRuntime) && exists(p.runtime()) {
		if err := moveUpdateFile(p.runtime(), newRuntime, false); err != nil {
			return err
		}
	}
	if exists(backupRuntime) {
		return moveUpdateFile(backupRuntime, p.runtime(), false)
	}
	return nil
}

func finalize(p portableUpdate) error {
	p.Finalized = true
	return writeJournal(p, true)
}

func writeJournal(p portableUpdate, replace bool) error {
	data, err := json.Marshal(p.updateJournal)
	if err != nil {
		return err
	}
	pending := filepath.Join(p.stage(), "journal.new")
	_ = os.Remove(pending)
	if err := writeSync(pending, data); err != nil {
		return err
	}
	return moveUpdateFile(pending, filepath.Join(p.root, portableJournal), replace)
}

func readJournal(root string) (portableUpdate, error) {
	file, err := os.Open(filepath.Join(root, portableJournal))
	if err != nil {
		return portableUpdate{}, err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, 1025))
	if err != nil {
		return portableUpdate{}, err
	}
	var plan updateJournal
	if len(data) > 1024 || json.Unmarshal(data, &plan) != nil || !validPlan(plan) {
		return portableUpdate{}, errors.New("invalid portable update journal")
	}
	p := portableUpdate{root, plan}
	if err := checkExisting(p.stage(), true); err != nil && !(plan.Finalized && errors.Is(err, os.ErrNotExist)) {
		return portableUpdate{}, err
	}
	return p, nil
}

func cleanupFinalized(p portableUpdate) error {
	if !p.Finalized || !validPlan(p.updateJournal) {
		return errors.New("invalid finalized update")
	}
	if err := os.RemoveAll(p.stage()); err != nil {
		return err
	}
	return os.Remove(filepath.Join(p.root, portableJournal))
}

func checkExisting(path string, directory bool) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if attributes, ok := info.Sys().(*syscall.Win32FileAttributeData); !ok ||
		attributes.FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 ||
		(directory && !info.IsDir()) || (!directory && !info.Mode().IsRegular()) {
		return errors.New("invalid portable update file or directory")
	}
	return nil
}

func exists(path string) bool {
	_, err := os.Lstat(path)
	return !errors.Is(err, os.ErrNotExist)
}

func copySync(source, dest string) error {
	in, err := os.Open(source)
	if err != nil {
		return err
	}
	defer in.Close()
	return writeSyncFrom(dest, in)
}

func writeSync(path string, data []byte) error {
	return writeSyncFrom(path, strings.NewReader(string(data)))
}

func writeSyncFrom(path string, reader io.Reader) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	_, err = io.Copy(file, reader)
	if err == nil {
		err = file.Sync()
	}
	if err = errors.Join(err, file.Close()); err != nil {
		_ = os.Remove(path)
	}
	return err
}

func moveUpdateFile(src, dst string, replace bool) error {
	from, err := windows.UTF16PtrFromString(src)
	if err != nil {
		return err
	}
	to, err := windows.UTF16PtrFromString(dst)
	if err != nil {
		return err
	}
	flags := uint32(windows.MOVEFILE_WRITE_THROUGH)
	if replace {
		flags |= windows.MOVEFILE_REPLACE_EXISTING
	}
	return windows.MoveFileEx(from, to, flags)
}

func lockInstall(root string, timeout uint32) (func(), error) {
	digest := sha256.Sum256([]byte(strings.ToLower(root)))
	name, _ := windows.UTF16PtrFromString(fmt.Sprintf("Local\\EmbyPortableUpdate-%x", digest))
	mutex, err := windows.CreateMutex(nil, false, name)
	if err != nil && !errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		return nil, err
	}
	runtime.LockOSThread()
	status, err := windows.WaitForSingleObject(mutex, timeout)
	if err != nil || status != windows.WAIT_OBJECT_0 && status != windows.WAIT_ABANDONED {
		_ = windows.CloseHandle(mutex)
		runtime.UnlockOSThread()
		return nil, errors.New("another portable update is in progress")
	}
	return func() {
		_ = windows.ReleaseMutex(mutex)
		_ = windows.CloseHandle(mutex)
		runtime.UnlockOSThread()
	}, nil
}

func cleanHelperEnv() []string {
	var env []string
	for _, entry := range os.Environ() {
		key, _, _ := strings.Cut(entry, "=")
		switch strings.ToUpper(key) {
		case helperModeEnv, helperPIDEnv, helperTargetEnv:
		default:
			env = append(env, entry)
		}
	}
	return env
}

func detachedCommand(path, dir string) *exec.Cmd {
	cmd := exec.Command(path)
	cmd.Dir = dir
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW | windows.CREATE_NEW_PROCESS_GROUP,
	}
	return cmd
}

func launchPortableApp(p portableUpdate) error {
	cmd := detachedCommand(p.executable(), p.root)
	cmd.Env = cleanHelperEnv()
	if err := cmd.Start(); err != nil {
		return err
	}
	_ = cmd.Process.Release()
	return nil
}
