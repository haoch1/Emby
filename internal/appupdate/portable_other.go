//go:build !windows

package appupdate

import (
	"context"
	"errors"

	"github.com/wailsapp/wails/v3/pkg/updater"
)

func Restart(context.Context, *updater.Updater, func()) error {
	return errors.New("portable updates require Windows")
}

func DiscardPreparedUpdate(*updater.Updater) {}
func HandlePortableUpdateMode() error        { return nil }
