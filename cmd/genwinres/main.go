// Command genwinres draws Emby's application icon and compiles its Windows AMD64 resources.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"image"
	"image/png"
	"io"
	"os"
)

func main() {
	if err := run(os.Args[1:], os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, stderr io.Writer) error {
	flags := flag.NewFlagSet("genwinres", flag.ContinueOnError)
	flags.SetOutput(stderr)
	version := flags.String("version", "1.0.0", "file and product version (MAJOR.MINOR.PATCH[.BUILD])")
	out := flags.String("out", "rsrc_windows_amd64.syso", "output Windows AMD64 COFF resource object")
	icon := flags.String("icon", "assets/emby.ico", "output multi-resolution Windows ICO")
	pngPath := flags.String("png", "assets/emby.png", "output 512x512 RGBA PNG")
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return nil
		}
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("unexpected arguments: %v", flags.Args())
	}

	build, err := parseVersion(*version)
	if err != nil {
		return err
	}
	art, err := encodePNG(drawIcon(512))
	if err != nil {
		return err
	}
	frames, err := renderIconFrames()
	if err != nil {
		return err
	}
	object, err := compileResources(frames, build)
	if err != nil {
		return err
	}
	for _, file := range []struct {
		path string
		data []byte
	}{
		{*pngPath, art},
		{*icon, makeICO(frames)},
		{*out, object},
	} {
		if err := os.WriteFile(file.path, file.data, 0o644); err != nil {
			return err
		}
	}
	return nil
}

func encodePNG(img image.Image) ([]byte, error) {
	var out bytes.Buffer
	err := png.Encode(&out, img)
	return out.Bytes(), err
}
