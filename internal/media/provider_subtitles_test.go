package media

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/traditionalchinese"
	"golang.org/x/text/encoding/unicode"
)

func TestWindowsSubtitleEncodings(t *testing.T) {
	short := "1\r\n00:00:00,000 --> 00:00:02,000\r\n歡迎觀看電影\r\n"
	for _, sample := range []struct {
		name       string
		enc        encoding.Encoding
		text, hint string
	}{
		{"Big5 short with language hint", traditionalchinese.Big5, short, "zh-Hant"},
		{"Big5 unlabelled", traditionalchinese.Big5, strings.Repeat(short+"這個世界還有許多值得我們珍惜的事情，希望你能堅持自己的夢想。\r\n", 30), ""},
		{"UTF-16LE BOM", unicode.UTF16(unicode.LittleEndian, unicode.UseBOM), short, ""},
		{"UTF-16BE BOM", unicode.UTF16(unicode.BigEndian, unicode.UseBOM), short, ""},
		{"UTF-16LE unmarked", unicode.UTF16(unicode.LittleEndian, unicode.IgnoreBOM), short, ""},
		{"UTF-16BE unmarked", unicode.UTF16(unicode.BigEndian, unicode.IgnoreBOM), short, ""},
	} {
		t.Run(sample.name, func(t *testing.T) {
			b, err := sample.enc.NewEncoder().Bytes([]byte(sample.text))
			if err != nil {
				t.Fatal(err)
			}
			got, err := DecodeSubtitleText(b, sample.hint)
			if err != nil || got != sample.text {
				t.Fatalf("unexpected charset decoding %q: %v", []rune(got)[:min(90, len([]rune(got)))], err)
			}
		})
	}
	if _, err := DecodeSubtitleText([]byte{0xff, 0xfe, 0x41}); err == nil {
		t.Fatal("accepted a truncated UTF-16 file")
	}
}

func TestProviderSubtitleReadOnlyForSelectedVersion(t *testing.T) {
	const subtitle = "1\n00:00:01,000 --> 00:00:02,000\nEnglish\n"
	var writes int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writes++
			http.Error(w, "no writes", 403)
			return
		}
		switch r.URL.Path {
		case "/System/Info/Public":
			io.WriteString(w, `{"Id":"server","ServerName":"test"}`)
		case "/Items/movie/RemoteSearch/Subtitles/eng":
			if r.URL.Query().Get("MediaSourceId") != "cut-2" {
				t.Error("missing selected version")
			}
			io.WriteString(w, `[{"Id":"id+1","Name":"English","Format":"SubRip","Language":"English"},{"Id":"id+1","Format":"srt"},{"Id":"binary","Format":"sub"}]`)
		case "/Providers/Subtitles/Subtitles/id+1":
			if r.Header.Get("X-Emby-Token") != "fixture" {
				t.Error("missing viewer authentication")
			}
			io.WriteString(w, subtitle)
		case "/Providers/Subtitles/Subtitles/blocked":
			w.WriteHeader(http.StatusForbidden)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	client := NewClient(nil)
	ep := Endpoint{Address: server.URL, AccessToken: "fixture"}
	rows, err := client.SearchRemoteSubtitles(t.Context(), ep, "movie", "cut-2", "eng")
	if err != nil || len(rows) != 1 || rows[0].Format != "srt" || rows[0].Language != "English" {
		t.Fatalf("unexpected search: %+v %v", rows, err)
	}
	data, err := client.ReadProviderSubtitle(t.Context(), ep, rows[0].ID)
	if err != nil || string(data) != subtitle {
		t.Fatalf("read subtitle: %q %v", data, err)
	}
	var failure *httpStatusError
	if _, err := client.ReadProviderSubtitle(t.Context(), ep, "blocked"); !errors.As(err, &failure) || failure.Status != 403 || writes != 0 {
		t.Fatalf("unexpected fallback: %v, writes=%d", err, writes)
	}
}
