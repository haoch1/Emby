//go:build !windows

package appupdate

// ScheduleAsideCleanup is only needed by the Windows update helper.
func ScheduleAsideCleanup() {}
