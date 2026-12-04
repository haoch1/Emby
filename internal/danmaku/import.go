package danmaku

import (
	"cmp"
	"encoding/xml"
	"errors"
	"io"
	"math"
	"slices"
	"strconv"
	"strings"

	"emby/internal/textconv"
)

const maxXMLBytes = 32 << 20

// ParseBilibiliXML imports scrolling and fixed-position Bilibili danmaku.
func ParseBilibiliXML(input, tcMode, blockSpec string) ([]Comment, error) {
	if len(input) > maxXMLBytes {
		return nil, errors.New("danmaku XML exceeds size limit")
	}
	decoder := xml.NewDecoder(strings.NewReader(strings.TrimPrefix(input, "\ufeff")))
	filter := compileBlockFilter(blockSpec)
	convert := tcMode != "" && tcMode != "off"
	comments := []Comment{}
	var data struct {
		Params string `xml:"p,attr"`
		Text   string `xml:",chardata"`
	}
	var depth int
	var validRoot bool
	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		switch node := token.(type) {
		case xml.StartElement:
			depth++
			if depth == 1 {
				if validRoot || node.Name.Local != "i" {
					return nil, errors.New("expected a Bilibili danmaku XML document")
				}
				validRoot = true
			}
			if depth != 2 || node.Name.Local != "d" {
				continue
			}
			data.Params, data.Text = "", ""
			if err := decoder.DecodeElement(&data, &node); err != nil {
				return nil, err
			}
			depth--
			comment, ok := bilibiliComment(data.Params)
			if !ok {
				continue
			}
			original := strings.TrimSpace(data.Text)
			if original == "" || filter.blocked(original) {
				continue
			}
			text := original
			if convert {
				text = textconv.Convert(original, tcMode)
				if text != original && filter.blocked(text) {
					continue
				}
			}
			comment.Text = text
			comments = append(comments, comment)
		case xml.EndElement:
			depth--
		}
	}
	if !validRoot {
		return nil, errors.New("expected a Bilibili danmaku XML document")
	}
	slices.SortStableFunc(comments, func(a, b Comment) int { return cmp.Compare(a.TimeSeconds, b.TimeSeconds) })
	return comments, nil
}

func bilibiliComment(params string) (Comment, bool) {
	f0, rest, ok := strings.Cut(params, ",")
	if !ok {
		return Comment{}, false
	}
	f1, rest, ok := strings.Cut(rest, ",")
	if !ok {
		return Comment{}, false
	}
	_, rest, ok = strings.Cut(rest, ",")
	if !ok {
		return Comment{}, false
	}
	f3, _, _ := strings.Cut(rest, ",")
	at, err := strconv.ParseFloat(strings.TrimSpace(f0), 64)
	if err != nil || at < 0 || math.IsNaN(at) || math.IsInf(at, 0) {
		return Comment{}, false
	}
	var mode string
	switch strings.TrimSpace(f1) {
	case "1", "2", "3", "6":
		mode = "scroll"
	case "4":
		mode = "bottom"
	case "5":
		mode = "top"
	default:
		return Comment{}, false
	}
	color, err := strconv.ParseUint(strings.TrimSpace(f3), 10, 24)
	if err != nil {
		color = 0xffffff
	}
	return Comment{TimeSeconds: at, Mode: mode, Color: int(color)}, true
}

// Heatmap returns one comment count per equal-width interval over the media duration.
func Heatmap(comments []Comment, durationSeconds float64, buckets int) []int {
	if buckets <= 0 || durationSeconds <= 0 || math.IsNaN(durationSeconds) || math.IsInf(durationSeconds, 0) {
		return []int{}
	}
	counts := make([]int, buckets)
	for _, comment := range comments {
		at := comment.TimeSeconds
		if at < 0 || at > durationSeconds || math.IsNaN(at) {
			continue
		}
		bucket := min(len(counts)-1, int(at/durationSeconds*float64(len(counts))))
		counts[bucket]++
	}
	return counts
}
