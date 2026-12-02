//go:build !windows || !amd64

package mpv

func Probe() Capabilities { return Capabilities{Error: "native libmpv requires Windows amd64"} }

func NewController(_ func(Event)) (*Controller, error) { return nil, ErrUnavailable }
