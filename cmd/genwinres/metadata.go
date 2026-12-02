package main

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf16"
)

type appVersion struct {
	text  string
	parts [4]uint16
}

func parseVersion(text string) (appVersion, error) {
	parts := strings.Split(text, ".")
	versionError := fmt.Errorf("invalid version %q: expected MAJOR.MINOR.PATCH[.BUILD] with components from 0 to 65535", text)
	if len(parts) < 3 || len(parts) > 4 {
		return appVersion{}, versionError
	}
	version := appVersion{text: text}
	for i, part := range parts {
		value, err := strconv.ParseUint(part, 10, 16)
		if err != nil || strconv.FormatUint(value, 10) != part {
			return appVersion{}, versionError
		}
		version.parts[i] = uint16(value)
	}
	return version, nil
}

func makeManifest(version appVersion) []byte {
	v := version.parts
	// Windows 10 and Windows 11 use the same supportedOS GUID.
	return fmt.Appendf(nil, `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<assembly xmlns="urn:schemas-microsoft-com:asm.v1" manifestVersion="1.0">
  <assemblyIdentity name="Emby.Desktop" version="%d.%d.%d.%d" processorArchitecture="amd64" type="win32"/>
  <description>Emby Desktop</description>
  <dependency>
    <dependentAssembly>
      <assemblyIdentity type="win32" name="Microsoft.Windows.Common-Controls" version="6.0.0.0" processorArchitecture="*" publicKeyToken="6595b64144ccf1df" language="*"/>
    </dependentAssembly>
  </dependency>
  <compatibility xmlns="urn:schemas-microsoft-com:compatibility.v1">
    <application>
      <supportedOS Id="{8e0f7a12-bfb3-4fe8-b9a5-48fd50a15a9a}"/>
    </application>
  </compatibility>
  <application xmlns="urn:schemas-microsoft-com:asm.v3">
    <windowsSettings>
      <dpiAware xmlns="http://schemas.microsoft.com/SMI/2005/WindowsSettings">true/pm</dpiAware>
      <dpiAwareness xmlns="http://schemas.microsoft.com/SMI/2016/WindowsSettings">PerMonitorV2, PerMonitor</dpiAwareness>
      <longPathAware xmlns="http://schemas.microsoft.com/SMI/2016/WindowsSettings">true</longPathAware>
    </windowsSettings>
  </application>
</assembly>
`, v[0], v[1], v[2], v[3])
}

func makeVersionInfo(version appVersion) []byte {
	v := version.parts
	ms := uint32(v[0])<<16 | uint32(v[1])
	ls := uint32(v[2])<<16 | uint32(v[3])
	var fixed []byte
	for _, field := range []uint32{
		0xFEEF04BD, 0x00010000, // Signature and VS_FIXEDFILEINFO structure version.
		ms, ls, ms, ls, // Numeric file version and product version.
		0x0000003F, 0, // Flags mask and flags.
		0x00040004, 1, // VOS_NT_WINDOWS32 and VFT_APP.
		0, 0, 0, // Subtype and timestamp.
	} {
		fixed = le.AppendUint32(fixed, field)
	}

	var stringsTable [][]byte
	for _, pair := range [][2]string{
		{"FileDescription", "Emby Desktop"},
		{"FileVersion", version.text},
		{"InternalName", "Emby"},
		{"OriginalFilename", "Emby.exe"},
		{"ProductName", "Emby Desktop"},
		{"ProductVersion", version.text},
	} {
		stringsTable = append(stringsTable, versionBlock(pair[0], true, utf16z(pair[1])))
	}
	tableKey := fmt.Sprintf("%04X%04X", languageEnglish, codePageUnicode)
	text := versionBlock("StringFileInfo", true, nil, versionBlock(tableKey, true, nil, stringsTable...))
	translation := le.AppendUint16(nil, languageEnglish)
	translation = le.AppendUint16(translation, codePageUnicode)
	languages := versionBlock("VarFileInfo", true, nil, versionBlock("Translation", false, translation))
	return versionBlock("VS_VERSION_INFO", false, fixed, text, languages)
}

func versionBlock(key string, isText bool, value []byte, children ...[]byte) []byte {
	block := make([]byte, 6)
	valueLength := len(value)
	if isText {
		le.PutUint16(block[4:], 1)
		valueLength /= 2 // Text wValueLength is counted in UTF-16 code units.
	}
	le.PutUint16(block[2:], uint16(valueLength))
	block = append(block, utf16z(key)...)
	if len(value) > 0 {
		block = append(alignDWORD(block), value...)
	}
	for _, child := range children {
		block = append(alignDWORD(block), child...)
	}
	le.PutUint16(block, uint16(len(block)))
	return block
}

func utf16z(s string) []byte {
	var encoded []byte
	for _, unit := range utf16.Encode([]rune(s)) {
		encoded = le.AppendUint16(encoded, unit)
	}
	return le.AppendUint16(encoded, 0)
}
