package danmaku

import (
	"reflect"
	"testing"
)

func TestImportBilibiliXMLFiltersAndBuildsHeatmap(t *testing.T) {
	data := `<?xml version="1.0" encoding="UTF-8"?>
<i><chatserver>danmaku</chatserver>
<d p="3.5,5,25,65280,0,0,0,0">测试 &amp; 顶部</d>
<d p="1.2,1,25,16711680,0,0,0,0">欢迎</d>
<d p="2.0,4,25,16777215,0,0,0,0">[blocked,tag]</d>
<d p="4.0,4,25,255,0,0,0,0">海底</d>
<d p="4.1,8,25,0,0,0,0,0">unsupported</d>
<d p="NaN,1,25,0,0,0,0,0">invalid time</d>
</i>`
	comments, err := ParseBilibiliXML(data, "s2t", `/\[blocked,tag\]/`)
	if err != nil || len(comments) != 3 {
		t.Fatalf("comments = %+v, %v", comments, err)
	}
	if comments[0].Mode != "scroll" || comments[0].Color != 0xff0000 || comments[0].Text != "歡迎" ||
		comments[1].Mode != "top" || comments[1].Text != "測試 & 頂部" || comments[2].Mode != "bottom" {
		t.Fatalf("unexpected decoded comments %+v", comments)
	}
	if got := Heatmap(comments, 4, 4); !reflect.DeepEqual(got, []int{0, 1, 0, 2}) {
		t.Fatalf("heatmap = %v", got)
	}
	if _, err := ParseBilibiliXML("<i><d>", "off", ""); err == nil {
		t.Fatal("accepted malformed XML")
	}
}
