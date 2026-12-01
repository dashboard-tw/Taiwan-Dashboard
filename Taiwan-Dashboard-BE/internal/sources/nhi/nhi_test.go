// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package nhi

import "testing"

func TestQuarter(t *testing.T) {
	for in, want := range map[string]string{"2016Q1": "2016Q1", "2009年第一季": "2009Q1", "2024年第四季": "2024Q4", "x": ""} {
		if got := Quarter(in); got != want {
			t.Errorf("Quarter(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestParseIndicator(t *testing.T) {
	csv := "\xef\xbb\xbf年度季別,分區業務組別,縣市別,醫事機構代碼,醫事機構名稱,特約類別,人次,住院人次,比率,分區值,全國值\n" +
		"2016Q1,1,63000060,0101090517,臺北市立聯合醫院,2,3499,4653,0.7520,0.6143,0.691\n"
	var got []IndicatorRow
	if err := ParseIndicator([]byte(csv), 100, func(r IndicatorRow) { got = append(got, r) }); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Quarter != "2016Q1" || got[0].County != "63000060" || *got[0].Value != 75.2 || *got[0].National != 69.1 {
		t.Fatalf("got %+v", got)
	}
	csv = "年度季別,分區業務組別,縣市別,醫事機構代碼,醫事機構名稱,院所指標值,分區值,全國指標值\n" +
		"2006年第一季,1,63000,2101010013,松山門診部,1.40000,13.02,11.56\n"
	got = nil
	_ = ParseIndicator([]byte(csv+"2025年第一季,1,63000,2101010013,松山門診部,0.1200,0.13,0.147\n"), 0, func(r IndicatorRow) { got = append(got, r) })
	if len(got) != 2 || got[0].Quarter != "2006Q1" || *got[0].Value != 1.4 || *got[0].National != 11.56 || *got[1].Value != 12 || *got[1].National != 14.7 {
		t.Fatalf("got %+v", got)
	}
}

func TestParseSelfPayAndImaging(t *testing.T) {
	known := map[string]bool{"66000": true, "63000": true}
	csv := "縣市,類別,代碼,名稱,簡稱,品項類別,功能分類,中文名稱,英文名稱,品項代碼,許可證,健保給付點數,特約院所收費,分區,說明\n" +
		`66000,2,0136010010,衛生福利部豐原醫院,部豐原,特殊功能人工水晶體,多焦點,"""眼力健""多焦點人工水晶體",X,LENS1,字號,2744,60000,3,說明` + "\n"
	rows, err := ParseSelfPay([]byte(csv), known)
	if err != nil || len(rows) != 1 || rows[0][2] != "66000" || rows[0][6] != `"眼力健"多焦點人工水晶體` || rows[0][8] != 60000.0 {
		t.Fatalf("rows=%v err=%v", rows, err)
	}
	csv = "分區,縣市別,代碼,名稱,類別,廠牌,型號,切數,機齡,備註\n1,63000,0101090517,臺北市立聯合醫院,2,CANON,TSX-305A,640,5,中興院區\n"
	img, err := ParseImaging([]byte(csv), "CT", known)
	if err != nil || len(img) != 1 || img[0][3] != "63000" || *(img[0][6].(*float64)) != 640 || img[0][7] != 5 {
		t.Fatalf("img=%v err=%v", img, err)
	}
}

func TestParseDrug(t *testing.T) {
	csv := "費用年,藥品代碼,分類分組名稱,起始,結束,男,女,合計\n" +
		"114,A1,ACETAMINOPHEN ，  錠劑 ， 500 MG,11401,11412,1,2,3\n" +
		"114,A2,ACETAMINOPHEN ， 錠劑 ， 500 MG,11401,11412,1,1,2\n"
	sum, months, err := ParseDrug([]byte(csv))
	if err != nil || sum[[2]string{"114", "ACETAMINOPHEN，錠劑，500 MG"}] != 5 || months["114"] != 12 {
		t.Fatalf("sum=%v months=%v err=%v", sum, months, err)
	}
}
