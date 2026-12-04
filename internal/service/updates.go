package service

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"emby/internal/appupdate"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/updater"
)

// UpdateStatus matches frontend UpdateStatus JSON contract.
type UpdateStatus struct {
	Enabled        bool   `json:"enabled"`
	CurrentVersion string `json:"currentVersion"`
	LatestVersion  string `json:"latestVersion"`
	ReleaseNotes   string `json:"releaseNotes"`
	State          string `json:"state"`
	Error          string `json:"error"`
	Percent        int    `json:"percent"`
}

type updateController struct {
	manager                     *updater.Updater
	mu                          sync.Mutex
	status                      UpdateStatus
	cancel                      context.CancelFunc
	quit                        func()
	closing, handoff, cancelled bool
}

func ConfigureUpdates(a *App, app *application.App, repository, version, publicKey string, quit func()) error {
	cfg, err := appupdate.PortableConfig(repository, version, strings.TrimSpace(publicKey))
	if err != nil {
		return err
	}
	if err := app.Updater.Init(cfg); err != nil {
		return err
	}
	u := &updateController{
		manager: app.Updater, quit: quit,
		status: UpdateStatus{Enabled: true, CurrentVersion: cfg.CurrentVersion, State: "idle"},
	}
	app.Event.On(updater.EventDownloadProgress, func(event *application.CustomEvent) {
		progress, ok := event.Data.(updater.Progress)
		if !ok || progress.Total <= 0 {
			return
		}
		u.mu.Lock()
		defer u.mu.Unlock()
		if u.status.State == "downloading" {
			u.status.Percent = int(min(99, progress.Written*100/progress.Total))
		}
	})
	a.updates = u
	return nil
}

// GetUpdateStatus reads the installed version and local updater state without contacting GitHub.
func (a *App) GetUpdateStatus() (UpdateStatus, error) {
	u := a.updates
	if u == nil {
		return UpdateStatus{}, errors.New("更新器不可用")
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.status, nil
}

func (a *App) CheckForUpdates(ctx context.Context) (UpdateStatus, error) {
	u := a.updates
	if u == nil {
		return UpdateStatus{}, errors.New("更新器不可用")
	}
	u.mu.Lock()
	if u.closing || u.cancel != nil || u.status.State == "ready" {
		status := u.status
		u.mu.Unlock()
		return status, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	u.cancel, u.cancelled = cancel, false
	u.resetStatus("checking")
	u.mu.Unlock()
	defer cancel()

	release, err := u.manager.Check(ctx)
	u.mu.Lock()
	defer u.mu.Unlock()
	u.cancel = nil
	switch {
	case u.cancelled || u.closing:
		u.resetStatus("idle")
	case err != nil:
		u.status.State, u.status.Error = "error", "无法检查 GitHub 更新，请确认网络正常且仓库有公开的稳定版发布。"
		a.log("WARN", "update", u.status.Error)
	case release == nil:
		u.status.State = "upToDate"
	default:
		u.status.State = "available"
		u.status.LatestVersion, u.status.ReleaseNotes = release.Version, release.Notes
	}
	return u.status, nil
}

func (a *App) DownloadUpdate(ctx context.Context) (UpdateStatus, error) {
	u := a.updates
	if u == nil {
		return UpdateStatus{}, errors.New("更新器不可用")
	}
	u.mu.Lock()
	if u.closing || u.status.State != "available" {
		status := u.status
		u.mu.Unlock()
		return status, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	u.cancel, u.cancelled = cancel, false
	u.status.State, u.status.Error, u.status.Percent = "downloading", "", 0
	u.mu.Unlock()
	defer cancel()

	err := u.manager.DownloadAndInstall(ctx)
	u.mu.Lock()
	defer u.mu.Unlock()
	u.cancel = nil
	switch {
	case u.cancelled || u.closing:
		appupdate.DiscardPreparedUpdate(u.manager)
		u.resetStatus("idle")
	case err != nil:
		u.status.State, u.status.Error = "error", "下载或校验便携更新失败"
		a.log("WARN", "update", u.status.Error)
	default:
		u.status.State, u.status.Percent = "ready", 100
	}
	return u.status, nil
}

func (a *App) ApplyUpdateAndRestart(ctx context.Context) error {
	u := a.updates
	if u == nil {
		return errors.New("更新器不可用")
	}
	u.mu.Lock()
	if u.closing || u.status.State != "ready" || u.handoff {
		u.mu.Unlock()
		return errors.New("当前没有可以应用的已验证更新")
	}
	u.handoff = true
	u.mu.Unlock()
	if err := appupdate.Restart(ctx, u.manager, u.quit); err != nil {
		u.mu.Lock()
		defer u.mu.Unlock()
		u.handoff = false
		if u.closing {
			appupdate.DiscardPreparedUpdate(u.manager)
		}
		a.log("WARN", "update", "无法启动便携更新助手")
		return err
	}
	return nil
}

func (a *App) CancelUpdate() (UpdateStatus, error) {
	u := a.updates
	if u == nil {
		return UpdateStatus{State: "idle"}, nil
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	if !u.handoff && !u.closing {
		if u.cancel != nil {
			u.cancelled = true
			u.cancel()
		} else {
			appupdate.DiscardPreparedUpdate(u.manager)
		}
		u.resetStatus("idle")
	}
	return u.status, nil
}

func (u *updateController) resetStatus(state string) {
	u.status = UpdateStatus{Enabled: true, CurrentVersion: u.status.CurrentVersion, State: state}
}

func (u *updateController) shutdown() {
	if u == nil {
		return
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	u.closing = true
	if u.cancel != nil {
		u.cancel()
	} else if !u.handoff {
		appupdate.DiscardPreparedUpdate(u.manager)
	}
}
