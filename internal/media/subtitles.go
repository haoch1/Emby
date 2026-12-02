package media

import (
	"bytes"
	"errors"
	"io"
	"unicode/utf8"

	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/encoding/traditionalchinese"
	"golang.org/x/text/encoding/unicode"
	"golang.org/x/text/transform"
)

// DecodeSubtitleText decodes common legacy subtitle encodings without changing the format.
func DecodeSubtitleText(raw []byte) (string, error) {
	// UTF-8 BOM
	if bytes.HasPrefix(raw, []byte{0xEF, 0xBB, 0xBF}) {
		raw = raw[3:]
	}
	// UTF-16 BOMs
	if bytes.HasPrefix(raw, []byte{0xFF, 0xFE}) || bytes.HasPrefix(raw, []byte{0xFE, 0xFF}) {
		dec := unicode.UTF16(unicode.LittleEndian, unicode.UseBOM).NewDecoder()
		b, err := io.ReadAll(transform.NewReader(bytes.NewReader(raw), dec))
		if err == nil {
			return string(b), nil
		}
	}
	if utf8.Valid(raw) {
		return string(raw), nil
	}

	// Prefer GB18030 for Simplified Chinese legacy SRT/ASS files; verify printable score vs Big5.
	gbBytes, gbErr := io.ReadAll(transform.NewReader(bytes.NewReader(raw), simplifiedchinese.GB18030.NewDecoder()))
	if gbErr == nil && utf8.Valid(gbBytes) && !bytes.ContainsRune(gbBytes, '\uFFFD') {
		return string(gbBytes), nil
	}
	bigBytes, bigErr := io.ReadAll(transform.NewReader(bytes.NewReader(raw), traditionalchinese.Big5.NewDecoder()))
	if bigErr == nil && utf8.Valid(bigBytes) {
		return string(bigBytes), nil
	}
	if gbErr == nil {
		return string(gbBytes), nil
	}
	return "", errors.New("无法识别字幕文件编码")
}
