// Package textconv provides pure-Go Simplified <-> Traditional Chinese conversion
// for subtitles and danmaku overlays without external C libraries.
package textconv

import "strings"

func lookupTable(mode string) map[rune]rune {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "s2t", "zh-tw", "zh-hk":
		return s2tTable
	case "t2s", "zh-cn":
		return t2sTable
	default:
		return nil
	}
}

// Convert converts Chinese characters between Simplified and Traditional scripts.
// Accepted modes: "off" / "" (no-op), "s2t" / "zh-TW" (Simplified -> Traditional),
// and "t2s" / "zh-CN" (Traditional -> Simplified).
func Convert(input, mode string) string {
	tbl := lookupTable(mode)
	if tbl == nil {
		return input
	}
	return mapRunes(input, tbl)
}

func mapRunes(s string, tbl map[rune]rune) string {
	if s == "" {
		return s
	}
	firstIdx := -1
	for i, r := range s {
		if _, ok := tbl[r]; ok {
			firstIdx = i
			break
		}
	}
	if firstIdx < 0 {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	b.WriteString(s[:firstIdx])
	for _, r := range s[firstIdx:] {
		if mapped, ok := tbl[r]; ok {
			b.WriteRune(mapped)
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// Alternating Simplified/Traditional rune pairs (non-identity, deduplicated).
const zhPairs = "" +
	"万萬与與专專业業东東丝絲两兩严嚴丧喪个個丰豐临臨为為丽麗举舉义義" +
	"乌烏乐樂乔喬习習乡鄉书書买買乱亂争爭于於亏虧云雲亚亞产產亲親亿億" +
	"仅僅从從仓倉仪儀们們价價众眾优優伙夥会會伟偉传傳伤傷伦倫伪偽体體" +
	"余餘佣傭侠俠侦偵侧側侨僑俩倆储儲儿兒党黨兰蘭关關兴興养養兽獸内內" +
	"军軍农農况況准準凉涼减減凤鳳凭憑击擊划劃刘劉则則刚剛创創删刪别別" +
	"剂劑剑劍剧劇劝勸办辦务務动動劳勞势勢勋勳区區医醫华華协協单單卖賣" +
	"卢盧卫衛厂廠历歷压壓厌厭厕廁县縣参參双雙发發变變叙敘叠疊叶葉号號" +
	"叹嘆吓嚇吗嗎吨噸听聽启啟吴吳员員咏詠响響哑啞唤喚喷噴嘘噓团團园園" +
	"围圍图圖圆圓圣聖场場坏壞块塊坚堅坛壇坝壩坟墳坠墜垒壘垦墾垫墊堕墮" +
	"墙牆壮壯声聲处處备備复復够夠头頭夸誇夹夾夺奪奋奮奖獎奥奧妆妝妇婦" +
	"妈媽娇嬌娱娛婴嬰学學宁寧宝寶实實宠寵审審宪憲宫宮宽寬宾賓寝寢对對" +
	"寻尋导導寿壽将將尔爾尘塵尝嘗尸屍尽盡层層属屬岁歲岂豈岗崗岛島岩巖" +
	"岭嶺峡峽币幣帅帥师師帐帳帘簾带帶帧幀帮幫干幹并並广廣庄莊庆慶" +
	"库庫应應庙廟废廢开開异異弃棄张張弥彌弯彎弹彈强強归歸当當录錄彻徹" +
	"忆憶忧憂怀懷态態总總恋戀恶惡悬懸惊驚惨慘惯慣愈癒愿願戏戲战戰户戶" +
	"扑撲执執扩擴扫掃扬揚扰擾护護报報担擔拟擬拥擁拦攔拨撥择擇挂掛" +
	"挡擋挣掙挤擠挥揮损損换換据據摄攝摆擺摇搖敌敵数數斗鬥" +
	"断斷无無旧舊时時显顯昼晝暂暫畅暢机機杀殺杂雜权權条條来來杨楊极極" +
	"构構枪槍标標栋棟栏欄树樹样樣档檔桥橋梦夢检檢楼樓横橫樱櫻" +
	"欢歡残殘气氣汇匯汉漢汤湯没沒沟溝测測浅淺涛濤涨漲渐漸" +
	"渔漁湾灣灭滅灯燈灵靈灾災点點烂爛热熱烧燒爱愛牺犧状狀犹猶独獨" +
	"狭狹狱獄猎獵献獻玛瑪环環现現画畫疗療疯瘋痴癡监監盖蓋" +
	"盗盜盘盤着著确確礼禮种種积積称稱税稅稳穩穷窮竞競" +
	"笔筆筑築节節范範荣榮药藥获獲营營蓝藍虫蟲" +
	"虽雖补補装裝见見观觀规規视視觉覺览覽誉譽计計订訂认認讨討让讓训訓" +
	"议議记記讲講许許论論设設访訪证證评評识識诉訴词詞译譯试試诗詩话話" +
	"该該详詳语語误誤说說请請诸諸读讀课課谁誰调調谈談谋謀谓謂谢謝贝貝" +
	"负負财財责責贤賢败敗货貨质質贪貪贫貧购購贯貫贴貼贵貴费費贺賀资資" +
	"赏賞赐賜赔賠赖賴赚賺赛賽赞讚赠贈赢贏赵趙赶趕趋趨跃躍车車轨軌转轉" +
	"轮輪轻輕载載较較辅輔辆輛辈輩辉輝输輸辞辭边邊达達迁遷过過迈邁运運" +
	"还還这這进進远遠违違连連迟遲选選逊遜递遞逻邏遗遺遥遙邻鄰" +
	"邮郵里裡针針钟鐘钢鋼钱錢钻鑽铁鐵铃鈴银銀锁鎖错錯键鍵镇鎮镜鏡" +
	"长長门門闭閉问問闲閒间間闷悶闹鬧闻聞阁閣阅閱队隊阳陽阴陰阵陣" +
	"阶階陆陸陈陳险險随隨隐隱难難电電静靜页頁顶頂项項" +
	"顺順须須顽頑顾顧顿頓预預领領颇頗频頻颗顆题題额額颜顏风風飞飛饭飯" +
	"饮飲饰飾馆館马馬驱驅驳駁驻駐驾駕验驗骑騎骗騙鱼魚鲁魯" +
	"鲜鮮鸟鳥鸡雞鸣鳴鸭鴨麦麥黄黃齐齊齿齒龙龍龟龜统統简簡结結"

var (
	s2tTable = buildS2T()
	t2sTable = buildT2S()
)

func buildS2T() map[rune]rune {
	runes := []rune(zhPairs)
	m := make(map[rune]rune, len(runes)/2)
	for i := 0; i+1 < len(runes); i += 2 {
		if runes[i] != runes[i+1] {
			m[runes[i]] = runes[i+1]
		}
	}
	return m
}

func buildT2S() map[rune]rune {
	runes := []rune(zhPairs)
	m := make(map[rune]rune, len(runes)/2)
	for i := 0; i+1 < len(runes); i += 2 {
		if runes[i] == runes[i+1] {
			continue
		}
		if _, exists := m[runes[i+1]]; !exists {
			m[runes[i+1]] = runes[i]
		}
	}
	m['裏'] = '里'
	m['餘'] = '余'
	m['後'] = '后'
	m['發'] = '发'
	m['臺'] = '台'
	return m
}
