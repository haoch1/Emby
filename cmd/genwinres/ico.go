package main

import (
	"encoding/binary"
	"image"
)

var le = binary.LittleEndian

type iconFrame struct {
	size int
	data []byte
}

func renderIconFrames() ([]iconFrame, error) {
	sizes := [...]int{16, 24, 32, 48, 64, 128, 256}
	frames := make([]iconFrame, 0, len(sizes))
	for _, size := range sizes {
		img := drawIcon(size)
		if size == 256 {
			pngData, err := encodePNG(img)
			if err != nil {
				return nil, err
			}
			frames = append(frames, iconFrame{size, pngData})
		} else {
			frames = append(frames, iconFrame{size, makeIconDIB(img)})
		}
	}
	return frames, nil
}

// A DIB icon has a BITMAPINFOHEADER, bottom-up BGRA pixels, and a
// bottom-up, row-aligned 1-bit AND mask for fully transparent pixels.
func makeIconDIB(img *image.NRGBA) []byte {
	const headerSize = 40
	size := img.Bounds().Dx()
	pixelStride := 4 * size
	maskStride := ((size + 31) / 32) * 4
	maskOffset := headerSize + size*pixelStride
	dib := make([]byte, maskOffset+size*maskStride)
	le.PutUint32(dib[0:], headerSize)
	le.PutUint32(dib[4:], uint32(size))
	le.PutUint32(dib[8:], uint32(2*size)) // Combined height of color and mask.
	le.PutUint16(dib[12:], 1)
	le.PutUint16(dib[14:], 32)
	le.PutUint32(dib[20:], uint32(size*pixelStride))
	for row := range size {
		for x := range size {
			c := img.NRGBAAt(x, size-1-row)
			pos := headerSize + row*pixelStride + 4*x
			dib[pos], dib[pos+1], dib[pos+2], dib[pos+3] = c.B, c.G, c.R, c.A
			if c.A == 0 {
				dib[maskOffset+row*maskStride+x/8] |= 0x80 >> (x % 8)
			}
		}
	}
	return dib
}

// ICO and RT_GROUP_ICON share the first twelve bytes of each entry. The ICO
// tail is a file offset, while the resource tail is an RT_ICON identifier.
func iconDirectory(frames []iconFrame, entrySize int) []byte {
	const headerSize = 6
	directory := make([]byte, headerSize+entrySize*len(frames))
	le.PutUint16(directory[2:], 1) // Icons.
	le.PutUint16(directory[4:], uint16(len(frames)))
	for i, frame := range frames {
		entry := directory[headerSize+i*entrySize:]
		entry[0], entry[1] = byte(frame.size), byte(frame.size) // 256 is encoded as zero.
		le.PutUint16(entry[4:], 1)
		le.PutUint16(entry[6:], 32)
		le.PutUint32(entry[8:], uint32(len(frame.data)))
	}
	return directory
}

func makeICO(frames []iconFrame) []byte {
	ico := iconDirectory(frames, 16)
	for i, frame := range frames {
		le.PutUint32(ico[6+16*i+12:], uint32(len(ico)))
		ico = append(ico, frame.data...)
	}
	return ico
}

func makeGroupIcon(frames []iconFrame) []byte {
	group := iconDirectory(frames, 14)
	for i := range frames {
		le.PutUint16(group[6+14*i+12:], uint16(i+1))
	}
	return group
}
