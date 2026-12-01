// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package stats

import (
	"os"
	"testing"

	"dashboard.tw/backend/internal/pipeline"
)

var testCounties = pipeline.NewCounties(map[string][]string{"63000": {"臺北市"}, "65000": {"新北市"}, "09020": {"金門縣"}})

func TestPeriods(t *testing.T) {
	for in, want := range map[string]string{"2026": "2026", "2026Jan.-June": "2026H1", "2025July-Dec.": "2025H2", "x": ""} {
		if got := UnempPeriod(in); got != want {
			t.Errorf("UnempPeriod(%q) = %q", in, got)
		}
	}
	if y, m, ok := rocYM("63年 1月"); !ok || y != 1974 || m != 1 {
		t.Errorf("rocYM = %d %d %v", y, m, ok)
	}
	if y, m, ok := rocYM("114年 (1~9月)"); !ok || y != 2025 || m != 0 {
		t.Errorf("rocYM total = %d %d %v", y, m, ok)
	}
}

func TestFlatXML(t *testing.T) {
	recs, err := FlatXML([]byte(`<?xml version='1.0' encoding='utf-8'?><DataCollection><R><年月別_Year>2026</年月別_Year><臺北市_Taipei_百分比>3.1</臺北市_Taipei_百分比></R></DataCollection>`))
	if err != nil || len(recs) != 1 || recs[0][1] != [2]string{"臺北市_Taipei_百分比", "3.1"} {
		t.Fatalf("recs=%v err=%v", recs, err)
	}
}

func TestParsePermitAndTax(t *testing.T) {
	csv := "\"建造執照統計\",\"件數(件)\",\"住宿類(H類)/住宅\",\"總樓地板面積(平方公尺)\",\"住宿類(H類)/住宅\"\n" +
		"\"114年 (1~9月)/ 區域別總計\",9,9,9,9\n\"114年 1月/ 區域別總計\",1541,1009,3226460,1\n\"114年 1月/ 臺北市\",20,10,5000,1\n"
	rows, err := ParsePermit([]byte(csv), testCounties)
	if err != nil || len(rows) != 2 || rows[0][1] != "TW" || rows[1][1] != "63000" || rows[0][3] != 1009.0 || rows[0][4] != 3226460.0 {
		t.Fatalf("rows=%v err=%v", rows, err)
	}
	csv = "\"地區別\",\"總計\",\"所得稅小計\",\"遺產稅(撥入長照基金)\",\"關稅\"\n\"113年/ 總計\",100,50,1,3\n\"113年/ 新北市(改制後)\",10,5,1,－\n"
	rows, err = ParseTaxRegion([]byte(csv), testCounties, 2020)
	if err != nil || len(rows) != 3 || rows[2][1] != "65000" || rows[1][2] != "關稅" {
		t.Fatalf("tax rows=%v err=%v", rows, err)
	}
}

func TestParseCompany(t *testing.T) {
	if m, ok := CompanyMonth("2026年10月"); !ok || m != "2026-10-01" {
		t.Errorf("CompanyMonth = %q %v", m, ok)
	}
	if _, ok := CompanyMonth("說明文件"); ok {
		t.Error("CompanyMonth accepted a non-month")
	}
	csv := "\xef\xbb\xbf" + `"縣市別","上月底家數","新設立家數","新設立資本額","解散撤銷及廢止家數","解散撤銷及廢止資本額","本月底家數","本月底資本額"
"總計","814346","2823","11525.1","2297","14180.3","814871","18835472.6"
"   臺灣地區","812474","2817","1","2287","1","813003","1"
"      臺北市","183896","704","4797.3","544","5011","183998","9491512.3"
"   金馬地區","1872","6","1","10","1","1868","1"
"      金門縣","1596","5","2","8","3","1591","4"
`
	rows, err := ParseCompany([]byte(csv), "2026-10-01", testCounties)
	if err != nil || len(rows) != 3 || rows[0][1] != "TW" || rows[1][1] != "63000" || rows[2][1] != "09020" ||
		rows[0][2] != 2823.0 || rows[0][4] != 2297.0 || rows[0][6] != 814871.0 || rows[1][7] != 9491512.3 {
		t.Fatalf("rows=%v err=%v", rows, err)
	}
	if _, err := ParseCompany([]byte("\"縣市別\",\"新設立家數\"\n\"總計\",\"1\"\n"), "2026-10-01", testCounties); err == nil {
		t.Error("ParseCompany accepted a file with missing columns")
	}
}

func TestParseMarket(t *testing.T) {
	fx := "\xef\xbb\xbf日期,美元_新台幣(匯率),人民幣_新台幣(匯率),歐元_美元(匯率),美元_日幣(匯率)\n20261001,32,4.5,1.1,160\n"
	rows, err := ParseFX([]byte(fx))
	if err != nil || len(rows) != 4 || rows[2][1] != "日圓" || rows[2][2] != 0.2 || rows[3][2] != 35.2 {
		t.Fatalf("fx=%v err=%v", rows, err)
	}
	ix, err := ParseTAIEX([]byte("日期,開盤指數,最高指數,最低指數,收盤指數\n\"1151102\",\"1\",\"2\",\"3\",\"44,920.14\"\n"))
	if err != nil || len(ix) != 1 || ix[0][0] != "2026-11-02" || ix[0][2] != 44920.14 {
		t.Fatalf("taiex=%v err=%v", ix, err)
	}
	if m, ok := rocMonth("11509"); !ok || m != "2026-09-01" {
		t.Errorf("rocMonth = %q %v", m, ok)
	}
	v, err := ParseVisitors([]byte("國籍,細分,2024,2025\n亞洲地區,東南亞地區 越南 Vietnam,\"1,000\",-\n"))
	if err != nil || len(v) != 1 || v[0][2] != "越南" || v[0][3] != 1000.0 {
		t.Fatalf("visitors=%v err=%v", v, err)
	}
}

func TestElectionHelpers(t *testing.T) {
	for in, want := range map[string]bool{"0": true, "0000": true, "": true, "0597": false, "25": false} {
		if isSummaryBox(in) != want {
			t.Errorf("isSummaryBox(%q) != %v", in, want)
		}
	}
	for in, want := range map[string]string{"A": "親密關係", "G": "直系親屬", "Z": "其他家屬", "Q": "非家屬", "9": "不詳", "": "不詳"} {
		if got := relationGroup(in); got != want {
			t.Errorf("relationGroup(%q) = %q", in, got)
		}
	}
}

func TestReferendum(t *testing.T) {
	if n := referendumCaseNo("公投第１０案"); n != 10 {
		t.Fatalf("case no = %d", n)
	}
	rows, err := ParseReferendum([]byte("公投案編號,投票權人數,同意票,不同意票,有效票數,無效票數,投票人數,投票率%,有效同意票數對投票權人數%,投票結果\n公投第７案,100,30,10,40,2,42,42.00,30.00,通過\n"), 2026)
	if err != nil || len(rows) != 1 || rows[0][0] != 7 || rows[0][1] != 2018 || rows[0][9] != 75.0 || rows[0][10] != true {
		t.Fatalf("rows=%v err=%v", rows, err)
	}
	for in, want := range map[[2]string]string{{"", "01"}: "第1選區", {"平地原住民", "00"}: "平地原住民", {"", "00"}: "全縣市", {"山地原住民", "02"}: "山地原住民第2選區"} {
		if got := districtName(in[0], in[1]); got != want {
			t.Errorf("districtName(%v) = %q", in, got)
		}
	}
}

func TestParseLive(t *testing.T) {
	b, err := os.ReadFile("testdata/live_tc.html")
	if err != nil {
		t.Fatal(err)
	}
	cs, sent, total, err := ParseLiveCount(b)
	if err != nil || len(cs) != 3 || sent != 711 || total != 711 || !cs[2].Elected || cs[1].Votes != 206460 || cs[2].Pct != 49.09 {
		t.Fatalf("cs=%+v sent=%d total=%d err=%v", cs, sent, total, err)
	}
	// 2026 年的計票網站：沒有註記欄，進度字樣不同
	b, err = os.ReadFile("testdata/live_tc_2026.html")
	if err != nil {
		t.Fatal(err)
	}
	cs, sent, total, err = ParseLiveCount(b)
	if err != nil || len(cs) != 6 || sent != 0 || total != 1790 || cs[4].No != 5 || cs[4].Votes != 0 || cs[4].Elected {
		t.Fatalf("2026 cs=%+v sent=%d total=%d err=%v", cs, sent, total, err)
	}
	list, err := ParseLiveCands([]byte(`{"C1":[{"candNo":1,"name":"甲","party":"無","img":"/json/portrait/cand/C1/63000/63000000000001.jpg","victor":false}]}`))
	if err != nil || len(list) != 1 || list[0].No != 1 || !photoNameRe.MatchString(list[0].Img) {
		t.Fatalf("list=%+v err=%v", list, err)
	}
}
