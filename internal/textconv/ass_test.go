package textconv

import "testing"

func TestConvertASSPreservesEventsAndOverrides(t *testing.T) {
	source := "\ufeff[Script Info]\r\nTitle: 汉语\r\n[V4+ Styles]\r\nStyle: 汉语,汉语\r\n[Events]\r\n" +
		"Format: Layer, Start, End, Style, Name, MarginL, MarginR, MarginV, Effect, Text\r\n" +
		"Comment: 0,0:00:01.00,0:00:02.00,汉语,,0,0,0,,测试\r\n" +
		`Dialogue: 0,0:00:01.00,0:00:02.00,汉语,,0,0,0,,{\fn汉语\i1}测试,字幕\N欢迎\n视频\h{\i0}结束` + "\r\n"
	want := "\ufeff[Script Info]\r\nTitle: 汉语\r\n[V4+ Styles]\r\nStyle: 汉语,汉语\r\n[Events]\r\n" +
		"Format: Layer, Start, End, Style, Name, MarginL, MarginR, MarginV, Effect, Text\r\n" +
		"Comment: 0,0:00:01.00,0:00:02.00,汉语,,0,0,0,,测试\r\n" +
		`Dialogue: 0,0:00:01.00,0:00:02.00,汉语,,0,0,0,,{\fn汉语\i1}測試,字幕\N歡迎\n視頻\h{\i0}結束` + "\r\n"
	if got := ConvertASS(source, "s2t"); got != want {
		t.Fatalf("unexpected ASS conversion:\n%q\nwant:\n%q", got, want)
	}
	if got := ConvertASS(want, "t2s"); got != source {
		t.Fatalf("reverse conversion:\n%q", got)
	}
	if got := ConvertASS(source, "off"); got != source {
		t.Fatal("off changed the original")
	}
}

func TestConvertASSRecognizesSSAAndNonstandardColumnOrder(t *testing.T) {
	input := "[Events]\nFormat: Marked, End, Start, Style, Text\n" +
		`Dialogue: Marked=0,0:00:02.50,0:00:00.25,测试,{\fn测试}测试,视频`
	want := "[Events]\nFormat: Marked, End, Start, Style, Text\n" +
		`Dialogue: Marked=0,0:00:02.50,0:00:00.25,测试,{\fn测试}測試,視頻`
	if got := ConvertASS(input, "s2t"); got != want {
		t.Fatalf("unexpected SSA %q", got)
	}
	if got := ConvertASS(input, "OFF"); got != input {
		t.Fatal("uppercase OFF should be a no-op")
	}
	var visited []string
	WalkASSDialogue(input, func(fields []string, columns ASSColumns) {
		visited = append(visited, fields[columns.Start]+"->"+fields[columns.End]+":"+fields[columns.Text])
	})
	if len(visited) != 1 || visited[0] != `0:00:00.25->0:00:02.50:{\fn测试}测试,视频` {
		t.Fatalf("unexpected WalkASSDialogue result: %v", visited)
	}
}
