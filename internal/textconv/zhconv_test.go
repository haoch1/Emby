package textconv

import "testing"

func TestConvertChineseScripts(t *testing.T) {
	if got := Convert("中文简体字幕", "off"); got != "中文简体字幕" {
		t.Fatalf("expected off noop, got %q", got)
	}
	s2t := Convert("欢迎观看电影频道与弹幕系统", "s2t")
	if s2t != "歡迎觀看電影頻道與彈幕系統" {
		t.Fatalf("s2t mismatch: %q", s2t)
	}
	t2s := Convert("歡迎觀看繁體字幕與彈幕系統", "t2s")
	if t2s != "欢迎观看繁体字幕与弹幕系统" {
		t.Fatalf("t2s mismatch: %q", t2s)
	}
}
