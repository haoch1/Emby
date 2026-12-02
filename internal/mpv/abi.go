package mpv

import (
	"math"
	"unsafe"
)

type mpvFormat int32

const (
	formatNone mpvFormat = iota
	formatString
	formatOSDString
	formatFlag
	formatInt64
	formatDouble
	formatNode
	formatNodeArray
	formatNodeMap
	formatByteArray
)

type mpvEvent struct {
	ID            int32
	Error         int32
	ReplyUserdata uint64
	Data          unsafe.Pointer
}

type mpvEventProperty struct {
	Name   *byte
	Format mpvFormat
	Data   unsafe.Pointer
}

type mpvEventStartFile struct{ PlaylistEntryID int64 }

type mpvEventEndFile struct {
	Reason                   int32
	Error                    int32
	PlaylistEntryID          int64
	PlaylistInsertID         int64
	PlaylistInsertNumEntries int32
}

type mpvEventLogMessage struct {
	Prefix   *byte
	Level    *byte
	Text     *byte
	LogLevel int32
}

type mpvNode struct {
	Value  uint64
	Format mpvFormat
}

type mpvNodeList struct {
	Count  int32
	Values *mpvNode
	Keys   **byte
}

type mpvByteArray struct {
	Data *byte
	Size uintptr
}

func cString(p *byte) string {
	if p == nil {
		return ""
	}
	n := 0
	for *(*byte)(unsafe.Add(unsafe.Pointer(p), n)) != 0 {
		n++
	}
	return string(unsafe.Slice(p, n))
}

func copyNode(n *mpvNode, depth int) any {
	if n == nil || depth > 32 {
		return nil
	}
	switch n.Format {
	case formatString, formatOSDString:
		return cString(*(**byte)(unsafe.Pointer(&n.Value)))
	case formatFlag:
		return int32(n.Value) != 0
	case formatInt64:
		return int64(n.Value)
	case formatDouble:
		value := math.Float64frombits(n.Value)
		if finite(value) {
			return value
		}
	case formatNodeArray, formatNodeMap:
		list := *(**mpvNodeList)(unsafe.Pointer(&n.Value))
		if list == nil || list.Count < 0 || list.Count > 1<<20 {
			return nil
		}
		values := unsafe.Slice(list.Values, list.Count)
		if n.Format == formatNodeMap {
			keys := unsafe.Slice(list.Keys, list.Count)
			result := make(map[string]any, list.Count)
			for i := range values {
				result[cString(keys[i])] = copyNode(&values[i], depth+1)
			}
			return result
		}
		result := make([]any, list.Count)
		for i := range values {
			result[i] = copyNode(&values[i], depth+1)
		}
		return result
	case formatByteArray:
		bytes := *(**mpvByteArray)(unsafe.Pointer(&n.Value))
		if bytes != nil && bytes.Size <= 64<<20 {
			return append([]byte(nil), unsafe.Slice(bytes.Data, bytes.Size)...)
		}
	}
	return nil
}

func copyProperty(p *mpvEventProperty) any {
	if p == nil || p.Data == nil {
		return nil
	}
	switch p.Format {
	case formatString, formatOSDString:
		return cString(*(**byte)(p.Data))
	case formatFlag:
		return *(*int32)(p.Data) != 0
	case formatInt64:
		return *(*int64)(p.Data)
	case formatDouble:
		value := *(*float64)(p.Data)
		if finite(value) {
			return value
		}
	case formatNode:
		return copyNode((*mpvNode)(p.Data), 0)
	}
	return nil
}
