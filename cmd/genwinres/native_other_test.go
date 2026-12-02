//go:build !windows

package main

import "testing"

func assertWindowsIcon(t *testing.T, _ string) {
	t.Helper()
	t.Skip("Windows is required to call ExtractIconExW")
}
