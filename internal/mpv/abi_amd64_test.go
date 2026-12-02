//go:build amd64

package mpv

import "unsafe"

var (
	_ [24]byte = [unsafe.Sizeof(mpvEvent{})]byte{}
	_ [0]byte  = [unsafe.Offsetof(mpvEvent{}.ID)]byte{}
	_ [4]byte  = [unsafe.Offsetof(mpvEvent{}.Error)]byte{}
	_ [8]byte  = [unsafe.Offsetof(mpvEvent{}.ReplyUserdata)]byte{}
	_ [16]byte = [unsafe.Offsetof(mpvEvent{}.Data)]byte{}

	_ [24]byte = [unsafe.Sizeof(mpvEventProperty{})]byte{}
	_ [0]byte  = [unsafe.Offsetof(mpvEventProperty{}.Name)]byte{}
	_ [8]byte  = [unsafe.Offsetof(mpvEventProperty{}.Format)]byte{}
	_ [16]byte = [unsafe.Offsetof(mpvEventProperty{}.Data)]byte{}

	_ [8]byte = [unsafe.Sizeof(mpvEventStartFile{})]byte{}
	_ [0]byte = [unsafe.Offsetof(mpvEventStartFile{}.PlaylistEntryID)]byte{}

	_ [32]byte = [unsafe.Sizeof(mpvEventEndFile{})]byte{}
	_ [0]byte  = [unsafe.Offsetof(mpvEventEndFile{}.Reason)]byte{}
	_ [4]byte  = [unsafe.Offsetof(mpvEventEndFile{}.Error)]byte{}
	_ [8]byte  = [unsafe.Offsetof(mpvEventEndFile{}.PlaylistEntryID)]byte{}
	_ [16]byte = [unsafe.Offsetof(mpvEventEndFile{}.PlaylistInsertID)]byte{}
	_ [24]byte = [unsafe.Offsetof(mpvEventEndFile{}.PlaylistInsertNumEntries)]byte{}

	_ [16]byte = [unsafe.Sizeof(mpvNode{})]byte{}
	_ [0]byte  = [unsafe.Offsetof(mpvNode{}.Value)]byte{}
	_ [8]byte  = [unsafe.Offsetof(mpvNode{}.Format)]byte{}

	_ [24]byte = [unsafe.Sizeof(mpvNodeList{})]byte{}
	_ [0]byte  = [unsafe.Offsetof(mpvNodeList{}.Count)]byte{}
	_ [8]byte  = [unsafe.Offsetof(mpvNodeList{}.Values)]byte{}
	_ [16]byte = [unsafe.Offsetof(mpvNodeList{}.Keys)]byte{}

	_ [16]byte = [unsafe.Sizeof(mpvByteArray{})]byte{}
	_ [0]byte  = [unsafe.Offsetof(mpvByteArray{}.Data)]byte{}
	_ [8]byte  = [unsafe.Offsetof(mpvByteArray{}.Size)]byte{}
	_ [4]byte  = [unsafe.Sizeof(mpvFormat(0))]byte{}
)
