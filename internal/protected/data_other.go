//go:build !windows

package protected

import "errors"

func Protect([]byte) ([]byte, error)   { return nil, errors.New("Windows DPAPI is required") }
func Unprotect([]byte) ([]byte, error) { return nil, errors.New("Windows DPAPI is required") }
