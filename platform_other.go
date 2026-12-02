//go:build !windows

package main

import (
	"fmt"
	"os"
)

func showStartupError(title string, description ...string) {
	if len(description) == 0 {
		fmt.Fprintln(os.Stderr, title)
	} else {
		fmt.Fprintf(os.Stderr, "%s\n%s\n", title, description[0])
	}
}

type VideoHost struct{}

func NewVideoHost(_ uintptr) (*VideoHost, error)                    { return &VideoHost{}, nil }
func (*VideoHost) HWND() uintptr                                    { return 0 }
func (*VideoHost) SetBounds(int32, int32, int32, int32, bool) error { return nil }
func (*VideoHost) Hide() error                                      { return nil }
func (*VideoHost) Show() error                                      { return nil }
func (*VideoHost) Destroy() error                                   { return nil }
func (*VideoHost) IsCompositionSafe() bool                          { return false }
func IsCompositionSafe(uintptr) bool                                { return false }
func ConfigureWindowChrome(uintptr, bool)                           {}
