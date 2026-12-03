package media

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/saintfish/chardet"
	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/encoding/traditionalchinese"
	"golang.org/x/text/encoding/unicode"
)

func validSubtitleID(id string) bool {
	return id != "" && id != "." && id != ".." && len(id) <= 4096 && !strings.ContainsAny(id, "\r\n\x00")
}

// ReadProviderSubtitle retrieves subtitle bytes for local playback, without a library write.
func (c *Client) ReadProviderSubtitle(ctx context.Context, ep Endpoint, id string) ([]byte, error) {
	if !validSubtitleID(id) {
		return nil, errors.New("无效的字幕编号")
	}
	base, err := c.resolvedBase(ctx, ep)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/Providers/Subtitles/Subtitles/"+url.PathEscape(id), nil)
	if err != nil {
		return nil, err
	}
	c.setAuthHeaders(req.Header, ep.AccessToken)
	req.Header.Set("Accept", "text/plain, text/vtt, application/x-subrip, application/octet-stream")
	resp, err := c.netMgr.APIClient().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, &httpStatusError{Status: resp.StatusCode}
	}
	const maxBytes = 8 << 20
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) == 0 || len(data) > maxBytes {
		return nil, errors.New("在线字幕为空或超过 8 MiB")
	}
	return data, nil
}

// DecodeSubtitleText decodes common legacy subtitle encodings without changing the format.
func DecodeSubtitleText(raw []byte, labels ...string) (string, error) {
	bad := errors.New("无法识别字幕文件编码")
	for _, order := range []unicode.Endianness{unicode.LittleEndian, unicode.BigEndian} {
		bom := []byte{0xff, 0xfe}
		if order == unicode.BigEndian {
			bom = []byte{0xfe, 0xff}
		}
		if bytes.HasPrefix(raw, bom) || looksUTF16(raw, order) {
			if len(raw)%2 != 0 {
				return "", bad
			}
			text, err := unicode.UTF16(order, unicode.UseBOM).NewDecoder().Bytes(raw)
			if err != nil || bytes.IndexByte(text, 0) >= 0 {
				return "", bad
			}
			return string(text), nil
		}
	}
	if bytes.IndexByte(raw, 0) >= 0 {
		return "", bad
	}
	if bytes.HasPrefix(raw, []byte{0xef, 0xbb, 0xbf}) {
		raw = raw[3:]
		if !utf8.Valid(raw) {
			return "", bad
		}
	}
	if utf8.Valid(raw) {
		return string(raw), nil
	}

	// GB18030 also accepts many valid Big5 byte pairs. Use the relative
	// statistical confidence, with language/filename hints for short texts.
	var gb, big, western int
	sample := raw[:min(len(raw), 32<<10)]
	var highBytes int
	for _, b := range sample {
		if b >= 0x80 {
			highBytes++
		}
	}
	results, _ := chardet.NewTextDetector().DetectAll(sample)
	for _, result := range results {
		switch strings.ToLower(result.Charset) {
		case "big5":
			big = result.Confidence
		case "gb18030":
			gb = result.Confidence
		case "iso-8859-1", "windows-1252":
			western = max(western, result.Confidence)
		}
	}
	hint := strings.ToLower(strings.Join(labels, " "))
	bigHint := containsAny(hint, "zh-tw", "zh-hant", "zh-hk", "big5", "cht", "繁體", "繁体", "繁中")
	decoders := []encoding.Encoding{simplifiedchinese.GB18030, traditionalchinese.Big5}
	if (highBytes >= 24 && big > gb) || ((highBytes < 24 || big == gb) && bigHint) {
		decoders[0], decoders[1] = decoders[1], decoders[0]
	}
	if western > max(gb, big) && western >= 40 && containsAny(hint, "english", "french", "français", "german", "spanish") {
		decoders = append([]encoding.Encoding{charmap.Windows1252}, decoders...)
	} else if western > 0 {
		decoders = append(decoders, charmap.Windows1252)
	}
	for _, candidate := range decoders {
		text, err := candidate.NewDecoder().Bytes(raw)
		if err == nil && !bytes.ContainsRune(text, utf8.RuneError) {
			return string(text), nil
		}
	}
	return "", bad
}

// Subtitle timestamps and file headers include ASCII and distinguish the byte
// order of unmarked UTF-16 files from legacy single-byte encodings.
func looksUTF16(raw []byte, order unicode.Endianness) bool {
	sample := raw[:min(len(raw), 1024)]
	n := len(sample) / 2
	var ascii, reverse int
	for i := 0; i < n; i++ {
		low, high := sample[2*i], sample[2*i+1]
		if order == unicode.BigEndian {
			low, high = high, low
		}
		if low != 0 && low < 128 && high == 0 {
			ascii++
		}
		if high != 0 && high < 128 && low == 0 {
			reverse++
		}
	}
	return ascii >= 4 && ascii >= n/8 && ascii > 4*reverse
}
