package main

import (
	"bytes"
	"debug/pe"
	"encoding/binary"
	"fmt"
)

const (
	rtIcon      = 3
	rtGroupIcon = 14
	rtVersion   = 16
	rtManifest  = 24

	languageNeutral = 0
	languageEnglish = 0x0409
	codePageUnicode = 1200
	codePageUTF8    = 65001

	directoryFlag = 0x80000000
	addr32NB      = 0x0003 // IMAGE_REL_AMD64_ADDR32NB
)

type resourceType struct {
	id, language, codePage uint32
	items                  [][]byte // IDs start at 1.
}

func compileResources(frames []iconFrame, version appVersion) ([]byte, error) {
	iconData := make([][]byte, len(frames))
	for i, frame := range frames {
		iconData[i] = frame.data
	}
	section, relocs := resourceSection([]resourceType{
		{rtIcon, languageNeutral, 0, iconData},
		{rtGroupIcon, languageNeutral, 0, [][]byte{makeGroupIcon(frames)}},
		{rtVersion, languageEnglish, codePageUnicode, [][]byte{makeVersionInfo(version)}},
		{rtManifest, languageNeutral, codePageUTF8, [][]byte{makeManifest(version)}},
	})
	return writeCOFF(section, relocs)
}

func resourceSection(types []resourceType) ([]byte, []pe.Reloc) {
	type leaf struct {
		languages uint32
		language  uint32
		codePage  uint32
		data      []byte
	}

	// Resource directories use section-relative offsets and ascending numeric
	// IDs at all three levels: type, resource ID, and language.
	section, root := addDirectory(nil, len(types))
	var leaves []leaf
	for i, kind := range types {
		var names uint32
		section, names = addDirectory(section, len(kind.items))
		setDirectoryEntry(section, root, i, kind.id, names|directoryFlag)
		for j, data := range kind.items {
			var languages uint32
			section, languages = addDirectory(section, 1)
			setDirectoryEntry(section, names, j, uint32(j+1), languages|directoryFlag)
			leaves = append(leaves, leaf{languages, kind.language, kind.codePage, data})
		}
	}

	// Place all data entries before the payloads. Only each data RVA is
	// relocated, using its payload's section-relative offset as the addend.
	const dataEntrySize = 16
	dataEntries := uint32(len(section))
	section = append(section, make([]byte, len(leaves)*dataEntrySize)...)
	relocs := make([]pe.Reloc, 0, len(leaves))
	for i, item := range leaves {
		entry := dataEntries + uint32(i*dataEntrySize)
		setDirectoryEntry(section, item.languages, 0, item.language, entry)
		le.PutUint32(section[entry:], uint32(len(section)))
		le.PutUint32(section[entry+4:], uint32(len(item.data)))
		le.PutUint32(section[entry+8:], item.codePage)
		section = alignDWORD(append(section, item.data...))
		relocs = append(relocs, pe.Reloc{VirtualAddress: entry, SymbolTableIndex: 0, Type: addr32NB})
	}
	return section, relocs
}

func addDirectory(section []byte, count int) ([]byte, uint32) {
	offset := len(section)
	section = append(section, make([]byte, 16+8*count)...)
	le.PutUint16(section[offset+14:], uint16(count))
	return section, uint32(offset)
}

func setDirectoryEntry(section []byte, directory uint32, index int, id, target uint32) {
	entry := section[int(directory)+16+8*index:]
	le.PutUint32(entry, id)
	le.PutUint32(entry[4:], target)
}

func alignDWORD(data []byte) []byte {
	var padding [3]byte
	return append(data, padding[:(-len(data))&3]...)
}

func writeCOFF(section []byte, relocs []pe.Reloc) ([]byte, error) {
	const storageClassStatic = 3
	const sectionAlign4 = 0x00300000 // IMAGE_SCN_ALIGN_4BYTES
	name := [8]byte{'.', 'r', 's', 'r', 'c'}
	header := struct {
		file    pe.FileHeader
		section pe.SectionHeader32
	}{
		file: pe.FileHeader{
			Machine:          pe.IMAGE_FILE_MACHINE_AMD64,
			NumberOfSections: 1,
			NumberOfSymbols:  2, // Section symbol and its auxiliary definition.
		},
		section: pe.SectionHeader32{
			Name:                name,
			SizeOfRawData:       uint32(len(section)),
			NumberOfRelocations: uint16(len(relocs)),
			Characteristics:     pe.IMAGE_SCN_CNT_INITIALIZED_DATA | pe.IMAGE_SCN_MEM_READ | sectionAlign4,
		},
	}
	header.section.PointerToRawData = uint32(binary.Size(header))
	header.section.PointerToRelocations = header.section.PointerToRawData + header.section.SizeOfRawData
	header.file.PointerToSymbolTable = header.section.PointerToRelocations + uint32(binary.Size(relocs))

	symbols := struct {
		symbol     pe.COFFSymbol
		aux        pe.COFFSymbolAuxFormat5
		stringSize uint32
	}{
		symbol: pe.COFFSymbol{
			Name:               name,
			SectionNumber:      1,
			StorageClass:       storageClassStatic,
			NumberOfAuxSymbols: 1,
		},
		aux: pe.COFFSymbolAuxFormat5{
			Size:      uint32(len(section)),
			NumRelocs: uint16(len(relocs)),
		},
		stringSize: 4, // The empty COFF string table includes its own length.
	}

	var out bytes.Buffer
	for _, part := range []any{header, section, relocs, symbols} {
		if err := binary.Write(&out, le, part); err != nil {
			return nil, fmt.Errorf("encode resource COFF: %w", err)
		}
	}
	return out.Bytes(), nil
}
