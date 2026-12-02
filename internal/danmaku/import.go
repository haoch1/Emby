package danmaku

import (
	"encoding/xml"
	"errors"
	"io"
	"math"
	"sort"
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
	comments := []Comment{}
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
			var data struct {
				Params string `xml:"p,attr"`
				Text   string `xml:",chardata"`
			}
			if err := decoder.DecodeElement(&data, &node); err != nil {
				return nil, err
			}
			depth--
			comment, ok := bilibiliComment(data.Params)
			if !ok {
				continue
			}
			original := strings.TrimSpace(data.Text)
			comment.Text = textconv.Convert(original, tcMode)
			if original == "" || filter.blocked(original) || (comment.Text != original && filter.blocked(comment.Text)) {
				continue
			}
			comments = append(comments, comment)
		case xml.EndElement:
			depth--
		}
	}
	if !validRoot {
		return nil, errors.New("expected a Bilibili danmaku XML document")
	}
	sort.SliceStable(comments, func(i, j int) bool { return comments[i].TimeSeconds < comments[j].TimeSeconds })
	return comments, nil
}

func bilibiliComment(params string) (Comment, bool) {
	fields := strings.SplitN(params, ",", 5)
	if len(fields) < 4 {
		return Comment{}, false
	}
	at, err := strconv.ParseFloat(strings.TrimSpace(fields[0]), 64)
	if err != nil || at < 0 || math.IsNaN(at) || math.IsInf(at, 0) {
		return Comment{}, false
	}
	var mode string
	switch strings.TrimSpace(fields[1]) {
	case "1", "2", "3", "6":
		mode = "scroll"
	case "4":
		mode = "bottom"
	case "5":
		mode = "top"
	default:
		return Comment{}, false
	}
	color, err := strconv.ParseUint(strings.TrimSpace(fields[3]), 10, 24)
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
