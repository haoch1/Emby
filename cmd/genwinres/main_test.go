package main

import (
	"bytes"
	"debug/pe"
	"encoding/xml"
	"image"
	"image/color"
	"image/png"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
	"unicode/utf8"
)

const repoRoot = "../.."

func TestPNGAsset(t *testing.T) {
	assertRGBA(t, readFile(t, filepath.Join(repoRoot, "assets/emby.png")), 512)
}

func assertRGBA(t *testing.T, data []byte, size int) {
	t.Helper()
	decoded, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	img, ok := decoded.(*image.NRGBA)
	if !ok || img.Bounds() != image.Rect(0, 0, size, size) {
		t.Fatalf("PNG decoded as %T with bounds %v, want %dx%d 8-bit RGBA", decoded, decoded.Bounds(), size, size)
	}
	if corner := img.NRGBAAt(0, 0); corner.A != 0 {
		t.Fatalf("expected a transparent PNG corner, got %v", corner)
	}
	assertIconPalette(t, size, img.NRGBAAt)
}

func TestICOAsset(t *testing.T) {
	readICO(t, readFile(t, filepath.Join(repoRoot, "assets/emby.ico")))
}

func readICO(t *testing.T, data []byte) [][]byte {
	t.Helper()
	sizes := [...]int{16, 24, 32, 48, 64, 128, 256}
	offset := 6 + 16*len(sizes)
	if len(data) < offset || le.Uint16(data) != 0 || le.Uint16(data[2:]) != 1 || int(le.Uint16(data[4:])) != len(sizes) {
		t.Fatal("invalid ICO header")
	}
	frames := make([][]byte, 0, len(sizes))
	for i, size := range sizes {
		e := data[6+i*16 : 6+(i+1)*16]
		if e[0] != byte(size) || e[1] != byte(size) || e[2] != 0 || e[3] != 0 ||
			le.Uint16(e[4:]) != 1 || le.Uint16(e[6:]) != 32 {
			t.Fatalf("invalid ICO entry for %dpx: %x", size, e)
		}
		length := le.Uint32(e[8:])
		if le.Uint32(e[12:]) != uint32(offset) || length == 0 || uint64(length) > uint64(len(data)-offset) {
			t.Fatalf("invalid ICO payload range for %dpx: %x", size, e)
		}
		frame := data[offset : offset+int(length)]
		if size == 256 {
			assertRGBA(t, frame, size)
		} else {
			assertDIB(t, frame, size)
		}
		frames = append(frames, frame)
		offset += int(length)
	}
	if offset != len(data) {
		t.Fatal("unexpected trailing ICO data")
	}
	return frames
}

func assertDIB(t *testing.T, data []byte, size int) {
	t.Helper()
	colorBytes := 4 * size * size
	maskStride := (size + 31) / 32 * 4
	maskOffset := 40 + colorBytes
	if len(data) != maskOffset+size*maskStride || le.Uint32(data) != 40 ||
		le.Uint32(data[4:]) != uint32(size) || le.Uint32(data[8:]) != uint32(2*size) ||
		le.Uint16(data[12:]) != 1 || le.Uint16(data[14:]) != 32 ||
		le.Uint32(data[16:]) != 0 || le.Uint32(data[20:]) != uint32(colorBytes) {
		t.Fatalf("invalid %dpx 32-bit BI_RGB DIB", size)
	}
	var transparent, translucent, opaque bool
	for y := range size {
		for x := range size {
			alpha := data[40+4*(y*size+x)+3]
			masked := data[maskOffset+y*maskStride+x/8]&(0x80>>(x%8)) != 0
			if masked != (alpha == 0) {
				t.Fatalf("%dpx AND mask disagrees with alpha at (%d, %d)", size, x, y)
			}
			transparent = transparent || alpha == 0
			translucent = translucent || alpha > 0 && alpha < 255
			opaque = opaque || alpha == 255
		}
	}
	if !transparent || !translucent || !opaque {
		t.Fatalf("%dpx icon is missing transparency, antialiasing, or opaque pixels", size)
	}
	assertIconPalette(t, size, func(x, y int) color.NRGBA {
		pos := 40 + 4*((size-1-y)*size+x)
		return color.NRGBA{R: data[pos+2], G: data[pos+1], B: data[pos], A: data[pos+3]}
	})
}

func assertIconPalette(t *testing.T, size int, pixelAt func(x, y int) color.NRGBA) {
	t.Helper()
	black := color.NRGBA{R: 0x09, G: 0x09, B: 0x0B, A: 255}
	pillar, dome := pixelAt(3*size/8, size/2), pixelAt(5*size/8, size/2)
	if pillar != black || dome != black {
		t.Fatalf("%dpx icon: expected two solid black pieces, got %v and %v", size, pillar, dome)
	}
	slit := int(0.517 * float64(size))
	for _, y := range []int{3 * size / 8, size / 2, 5 * size / 8} {
		if p := pixelAt(slit, y); p.A != 255 || min(p.R, p.G, p.B) < 248 {
			t.Fatalf("%dpx icon: expected a clear vertical slit at row %d, got %v", size, y, p)
		}
	}
	top, bottom := pixelAt(size/2, size/8), pixelAt(size/2, 13*size/16)
	if top.A != 255 || bottom.A != 255 || min(top.R, top.G, top.B) < 252 ||
		min(bottom.R, bottom.G, bottom.B) < 247 || top.R <= bottom.R || bottom.R > bottom.B {
		t.Fatalf("%dpx icon: expected a porcelain gradient, got %v at the top and %v at the bottom", size, top, bottom)
	}
}

func TestVersionParsing(t *testing.T) {
	for _, input := range []string{"1.2", "1.2.3.4.5", "01.2.3", "-1.2.3", "1.2.3-rc.1", "1.2.65536"} {
		if _, err := parseVersion(input); err == nil {
			t.Errorf("parseVersion(%q) accepted an invalid version", input)
		}
	}
	version, err := parseVersion("65535.17.405.9")
	if err != nil || version.parts != [4]uint16{65535, 17, 405, 9} {
		t.Fatalf("parseVersion returned %+v, %v", version, err)
	}
	assertFixedVersion(t, makeVersionInfo(version), 0xffff0011, 0x01950009)
}

func TestWindowsResourceLink(t *testing.T) {
	dir := t.TempDir()
	objectPath := filepath.Join(dir, "rsrc_windows_amd64.syso")
	iconPath := filepath.Join(dir, "emby.ico")
	pngPath := filepath.Join(dir, "emby.png")
	if err := run([]string{"-version", "1.0.0", "-out", objectPath, "-icon", iconPath, "-png", pngPath}, io.Discard); err != nil {
		t.Fatal(err)
	}
	// PNG compression can change between Go toolchains without changing any pixels.
	assertMatchingPixels := func(generated, committed []byte) {
		t.Helper()
		a, err := png.Decode(bytes.NewReader(generated))
		if err != nil {
			t.Fatal(err)
		}
		b, err := png.Decode(bytes.NewReader(committed))
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(a, b) {
			t.Fatal("generated and committed icon pixels differ")
		}
	}
	assertMatchingPixels(readFile(t, pngPath), readFile(t, filepath.Join(repoRoot, "assets/emby.png")))
	frames := readICO(t, readFile(t, iconPath))
	committed := readICO(t, readFile(t, filepath.Join(repoRoot, "assets/emby.ico")))
	for i, frame := range frames {
		if bytes.HasPrefix(frame, []byte("\x89PNG")) {
			assertMatchingPixels(frame, committed[i])
			continue
		}
		if !bytes.Equal(frame, committed[i]) {
			t.Fatalf("icon bitmap %d differs", i)
		}
	}
	obj := openPE(t, objectPath)
	if obj.Machine != pe.IMAGE_FILE_MACHINE_AMD64 || obj.OptionalHeader != nil || len(obj.Sections) != 1 {
		t.Fatal("expected a single-section AMD64 COFF object")
	}
	objectSection, objectData := readResourceSection(t, obj)
	input := readResources(t, objectData, 0)
	if len(objectSection.Relocs) != len(input) {
		t.Fatalf("got %d COFF relocations for %d resource data entries", len(objectSection.Relocs), len(input))
	}
	fields := make(map[uint32]bool)
	for _, resource := range input {
		fields[resource.entry] = true
	}
	for _, reloc := range objectSection.Relocs {
		if reloc.Type != 0x0003 || !fields[reloc.VirtualAddress] || reloc.SymbolTableIndex != 0 {
			t.Fatalf("unexpected relocation %+v", reloc)
		}
		delete(fields, reloc.VirtualAddress)
	}

	exePath := buildResourceExecutable(t, dir)
	exe := openPE(t, exePath)
	header, ok := exe.OptionalHeader.(*pe.OptionalHeader64)
	if !ok || exe.Machine != pe.IMAGE_FILE_MACHINE_AMD64 {
		t.Fatal("expected a PE32+ Windows AMD64 executable")
	}
	section, data := readResourceSection(t, exe)
	directory := header.DataDirectory[pe.IMAGE_DIRECTORY_ENTRY_RESOURCE]
	if directory.VirtualAddress != section.VirtualAddress || directory.Size != uint32(len(objectData)) ||
		directory.Size > uint32(len(data)) {
		t.Fatalf("invalid PE resource data directory: %+v", directory)
	}
	resources := readResources(t, data[:directory.Size], directory.VirtualAddress)
	if !reflect.DeepEqual(resources, input) {
		t.Fatal("the PE resource tree or payloads differ from the COFF object")
	}
	assertResources(t, resources, frames)
	t.Run("ShellExtraction", func(t *testing.T) { assertWindowsIcon(t, exePath) })
}

func buildResourceExecutable(t *testing.T, dir string) string {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\nfunc main() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(dir, "Emby.exe")
	build := exec.Command("go", "build", "-ldflags=-linkmode=internal", "-o", exe, ".")
	build.Dir = dir
	build.Env = append(os.Environ(), "GO111MODULE=off", "GOWORK=off", "GOFLAGS=", "CGO_ENABLED=0", "GOOS=windows", "GOARCH=amd64")
	if output, err := build.CombinedOutput(); err != nil || len(output) != 0 {
		t.Fatalf("go build returned %v with output:\n%s", err, output)
	}
	t.Log("Go internal linker built Emby.exe without warnings")
	return exe
}

type resourceKey struct{ kind, id, language uint32 }

type parsedResource struct {
	entry uint32
	data  []byte
}

func readResources(t *testing.T, data []byte, baseRVA uint32) map[resourceKey]parsedResource {
	t.Helper()
	resources := make(map[resourceKey]parsedResource)
	const subdirectoryBit = 1 << 31
	for _, kind := range directoryEntries(t, data, 0, subdirectoryBit) {
		for _, name := range directoryEntries(t, data, kind.target, subdirectoryBit) {
			for _, language := range directoryEntries(t, data, name.target, 0) {
				entry := checkedSlice(t, data, language.target, 16)
				rva, size := le.Uint32(entry), le.Uint32(entry[4:])
				if rva < baseRVA || rva%4 != 0 || size == 0 || le.Uint32(entry[12:]) != 0 {
					t.Fatalf("invalid data entry at %#x: %x", language.target, entry)
				}
				key := resourceKey{kind.id, name.id, language.id}
				resources[key] = parsedResource{language.target, checkedSlice(t, data, rva-baseRVA, size)}
			}
		}
	}
	return resources
}

type directoryEntry struct{ id, target uint32 }

func directoryEntries(t *testing.T, data []byte, offset, flag uint32) []directoryEntry {
	t.Helper()
	header := checkedSlice(t, data, offset, 16)
	if offset%4 != 0 || le.Uint16(header[12:]) != 0 {
		t.Fatalf("invalid numeric resource directory at %#x", offset)
	}
	rows := make([]directoryEntry, le.Uint16(header[14:]))
	for i := range rows {
		entry := checkedSlice(t, data, offset+16+8*uint32(i), 8)
		id, target := le.Uint32(entry), le.Uint32(entry[4:])
		if id > 0xffff || target&(1<<31) != flag || (i > 0 && id <= rows[i-1].id) {
			t.Fatalf("invalid resource directory entry at %#x: %x", offset, entry)
		}
		rows[i] = directoryEntry{id, target &^ flag}
	}
	return rows
}

func assertResources(t *testing.T, resources map[resourceKey]parsedResource, frames [][]byte) {
	t.Helper()
	if len(resources) != 10 {
		t.Fatalf("expected ten PE resources, got %d", len(resources))
	}
	group := resources[resourceKey{14, 1, 0}].data
	if len(group) != 6+14*len(frames) || le.Uint16(group) != 0 || le.Uint16(group[2:]) != 1 ||
		int(le.Uint16(group[4:])) != len(frames) {
		t.Fatal("invalid RT_GROUP_ICON ID 1")
	}
	for i, icon := range frames {
		id := uint32(i + 1)
		entry := group[6+14*i:]
		if le.Uint16(entry[12:]) != uint16(id) || le.Uint32(entry[8:]) != uint32(len(icon)) ||
			!bytes.Equal(resources[resourceKey{3, id, 0}].data, icon) {
			t.Fatalf("icon group does not reference the matching ICO frame for RT_ICON %d", id)
		}
	}
	assertFixedVersion(t, resources[resourceKey{16, 1, 0x0409}].data, 0x00010000, 0)
	assertManifest(t, resources[resourceKey{24, 1, 0}].data)
}

func assertFixedVersion(t *testing.T, data []byte, ms, ls uint32) {
	t.Helper()
	const fixedOffset = 40 // 6-byte header, 16 UTF-16 code units, then padding.
	if len(data) < fixedOffset+52 || int(le.Uint16(data)) != len(data) || le.Uint16(data[2:]) != 52 ||
		le.Uint16(data[4:]) != 0 || !bytes.Equal(data[6:38], utf16z("VS_VERSION_INFO")) {
		t.Fatal("invalid VS_VERSION_INFO header")
	}
	fixed := data[fixedOffset:]
	if le.Uint32(fixed) != 0xFEEF04BD || le.Uint32(fixed[4:]) != 0x00010000 ||
		le.Uint32(fixed[8:]) != ms || le.Uint32(fixed[12:]) != ls ||
		le.Uint32(fixed[16:]) != ms || le.Uint32(fixed[20:]) != ls {
		t.Fatalf("unexpected numeric file and product versions: %x", fixed[:24])
	}
}

func assertManifest(t *testing.T, data []byte) {
	t.Helper()
	var manifest struct {
		XMLName       xml.Name `xml:"urn:schemas-microsoft-com:asm.v1 assembly"`
		Compatibility struct {
			OS struct {
				ID string `xml:"Id,attr"`
			} `xml:"application>supportedOS"`
		} `xml:"urn:schemas-microsoft-com:compatibility.v1 compatibility"`
		Dependency struct {
			Identity struct {
				Name    string `xml:"name,attr"`
				Version string `xml:"version,attr"`
			} `xml:"dependentAssembly>assemblyIdentity"`
		} `xml:"dependency"`
		Application struct {
			Settings struct {
				DPI      string `xml:"http://schemas.microsoft.com/SMI/2016/WindowsSettings dpiAwareness"`
				LongPath string `xml:"http://schemas.microsoft.com/SMI/2016/WindowsSettings longPathAware"`
			} `xml:"windowsSettings"`
		} `xml:"urn:schemas-microsoft-com:asm.v3 application"`
	}
	if !utf8.Valid(data) {
		t.Fatal("missing or invalid UTF-8 manifest")
	}
	if err := xml.Unmarshal(data, &manifest); err != nil {
		t.Fatal(err)
	}
	if manifest.Compatibility.OS.ID != "{8e0f7a12-bfb3-4fe8-b9a5-48fd50a15a9a}" ||
		manifest.Dependency.Identity.Name != "Microsoft.Windows.Common-Controls" ||
		manifest.Dependency.Identity.Version != "6.0.0.0" ||
		manifest.Application.Settings.DPI != "PerMonitorV2, PerMonitor" || manifest.Application.Settings.LongPath != "true" {
		t.Fatalf("unexpected manifest settings: %+v", manifest)
	}
}

func checkedSlice(t *testing.T, data []byte, offset, size uint32) []byte {
	t.Helper()
	end := uint64(offset) + uint64(size)
	if end > uint64(len(data)) {
		t.Fatalf("out-of-bounds PE resource range %#x + %#x", offset, size)
	}
	return data[offset:end]
}

func readResourceSection(t *testing.T, file *pe.File) (*pe.Section, []byte) {
	t.Helper()
	section := file.Section(".rsrc")
	if section == nil {
		t.Fatal("missing .rsrc section")
	}
	data, err := section.Data()
	if err != nil {
		t.Fatal(err)
	}
	return section, data
}

func readFile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func openPE(t *testing.T, path string) *pe.File {
	t.Helper()
	file, err := pe.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { file.Close() })
	return file
}
