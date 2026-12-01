// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package labor

import (
	"context"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"dashboard.tw/backend/internal/pipeline"
	"dashboard.tw/backend/internal/pipeline/pipelinetest"
	"dashboard.tw/backend/internal/testdb"
)

func TestCleanUnitName(t *testing.T) {
	cases := map[string]string{
		"富威工業股份有限公司(范小雯)":          "富威工業股份有限公司",
		"錸寶科技股份有限公司((葉小景))":        "錸寶科技股份有限公司",
		"千才科技股份有限公司(\n高小岳)":        "千才科技股份有限公司",
		"阮小慧即雙木便當":                 "雙木便當",
		"黃小信即小樹苗診所\n(負責人：黃小信)":     "小樹苗診所",
		"張小育[即新北市私立傅英老人照顧中心(養護型)]": "新北市私立傅英老人照顧中心(養護型)",
		"酷澎股份有限公司(John Smith)":     "酷澎股份有限公司",
		"台灣一條根生醫實業股份有限公司林小光)":      "台灣一條根生醫實業股份有限公司",
		"星展(台灣)商業銀行股份有限公司":         "星展(台灣)商業銀行股份有限公司",
		"即時通股份有限公司(王小明)":           "即時通股份有限公司",
		"真豪國際股份有限公司":               "真豪國際股份有限公司",
		"唐小宗":                      "",
		"南天宮":                      "南天宮",
		"瓜吉茶行(楊小汎)":                "瓜吉茶行",
		"好食多有限公司JOHN DOE":          "好食多有限公司",
		"台灣寶格麗股份有限公司(Jane Roe":     "台灣寶格麗股份有限公司",
		"新加坡商佳智科技股份有限公司台灣分公司王小明 Wang, Xiao-Ming": "新加坡商佳智科技股份有限公司台灣分公司",
		"群創光電股份有限公司D廠":                           "群創光電股份有限公司D廠",
		"友達光電股份有限公司后里廠":                          "友達光電股份有限公司后里廠",
		"大陸工程股份有限公司(欣陸投資控股股份有限公司 殷小琪)":           "大陸工程股份有限公司",
	}
	for in, want := range cases {
		if got := CleanUnitName(in); got != want {
			t.Errorf("CleanUnitName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestArticles(t *testing.T) {
	cases := []struct {
		raw, law string
		want     []string
	}{
		{"勞動基準法第32條第2項;勞動基準法第39條", "勞動基準法", []string{"勞動基準法第32條", "勞動基準法第39條"}},
		{"勞基法第24條第2項;勞基法第36條第1項", "勞動基準法", []string{"勞動基準法第24條", "勞動基準法第36條"}},
		{"營造安全衛生設施標準第19條第1項暨職業安全衛生法第6條第1項", "職業安全衛生法", []string{"營造安全衛生設施標準第19條"}},
		{"職業安全衛生法第6條第1項第1款、第5款", "職業安全衛生法", []string{"職業安全衛生法第6條"}},
		{"性平法第13條第2項", "性別平等工作法", []string{"性別平等工作法第13條"}},
		{"第13條第2項", "性別平等工作法", []string{"性別平等工作法第13條"}},
		{"勞動基準法勞動基準法第84-1條", "勞動基準法", []string{"勞動基準法第84條之1"}},
		{"職業安全衛生設施規則第324之3條第1項暨職業安全衛生法第6條第2項", "職業安全衛生法", []string{"職業安全衛生設施規則第324條之3"}},
		{"職業安全衛生設施規則324條之6第2款暨職業安全衛生法第6條第2項", "職業安全衛生法", []string{"職業安全衛生設施規則第324條之6"}},
		{"職業安全衛生法第 037條第2項第03款", "職業安全衛生法", []string{"職業安全衛生法第37條"}},
		{"營造安全衛生設施標準第18條之1", "職業安全衛生法", []string{"營造安全衛生設施標準第18條之1"}},
		{"性別平等工作法", "性別平等工作法", nil},
	}
	for _, c := range cases {
		if got := Articles(c.raw, c.law); !reflect.DeepEqual(got, c.want) {
			t.Errorf("Articles(%q) = %q, want %q", c.raw, got, c.want)
		}
	}
}

func TestParseViolations(t *testing.T) {
	b, err := os.ReadFile("testdata/lsa.csv")
	if err != nil {
		t.Fatal(err)
	}
	list, bad, err := ParseViolations(b, "勞動基準法")
	if err != nil || bad != 0 || len(list) != 18 {
		t.Fatalf("rows=%d bad=%d err=%v", len(list), bad, err)
	}
	persons := 0
	for _, v := range list {
		if v.Unit == "" {
			persons++
		}
		for _, n := range []string{"王小明", "林美玲", "陳大文", "張志強", "李淑芬"} {
			if v.Unit != "" && strings.Contains(v.Unit, n) {
				t.Errorf("unit keeps a person's name: %q", v.Unit)
			}
		}
		if len(v.Articles) == 0 || v.DocNo == "" || v.Published.IsZero() {
			t.Errorf("incomplete row %+v", v)
		}
	}
	if persons != 2 {
		t.Errorf("individual employers = %d", persons)
	}
	if v := list[2]; len(v.Articles) != 2 || v.Fine == nil || *v.Fine != 40000 {
		t.Errorf("multi-article row %+v", v)
	}

	b, err = os.ReadFile("testdata/osh.csv")
	if err != nil {
		t.Fatal(err)
	}
	list, _, err = ParseViolations(b, "職業安全衛生法")
	if err != nil || len(list) != 14 {
		t.Fatalf("osh rows=%d err=%v", len(list), err)
	}
	located := 0
	for _, v := range list {
		if v.Location != "" {
			located++
		}
	}
	if located == 0 {
		t.Error("no accident location")
	}
}

func TestRun(t *testing.T) {
	db := testdb.New(t)
	srv := pipelinetest.NewServer(t, map[string]string{
		"/lsa.csv":    "testdata/lsa.csv",
		"/gender.csv": "testdata/gender.csv",
		"/osh.csv":    "testdata/osh.csv",
	})
	env := srv.Env(db, time.Date(2026, 12, 2, 13, 0, 0, 0, pipeline.Taipei))
	p := &Pipeline{Sources: []Source{
		{"勞動基準法", srv.URL + "/lsa.csv"},
		{"性別平等工作法", srv.URL + "/gender.csv"},
		{"職業安全衛生法", srv.URL + "/osh.csv"},
	}}
	ctx := context.Background()
	res, err := p.Run(ctx, env)
	if err != nil || len(res.Warnings) != 0 {
		t.Fatalf("run %+v, %v", res, err)
	}
	// 每份最後一列是重複列。勞基法另有一列 2019 年的舊資料
	if res.RowsInserted != 16+6+13 {
		t.Errorf("inserted %d", res.RowsInserted)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.labor_violation WHERE county_code IS NULL AND law = '勞動基準法'`); n != 2 {
		t.Errorf("science park rows without a county = %d", n)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.labor_violation WHERE authority = '職業安全衛生署' AND county_code IS NOT NULL`); n != 3 {
		t.Errorf("OSHA rows placed by accident location = %d", n)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.labor_violation WHERE unit_name IS NULL`); n != 2 {
		t.Errorf("individual employers = %d", n)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.labor_violation
		WHERE unit_name ~ '(王小明|林美玲|陳大文|張志強|李淑芬)'`); n != 0 {
		t.Errorf("rows with a person's name = %d", n)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.labor_violation WHERE '勞動基準法第24條' = ANY (articles)`); n == 0 {
		t.Error("no article 24 rows")
	}

	srv.Fail("/gender.csv", 500)
	res, err = p.Run(ctx, env)
	if err != nil || len(res.Warnings) != 1 {
		t.Fatalf("run without one file %+v, %v", res, err)
	}
	if n := pipelinetest.Count(t, db, `SELECT count(*) FROM data.labor_violation WHERE law = '性別平等工作法'`); n != 6 {
		t.Errorf("a failed file must keep its old rows, got %d", n)
	}
	srv.Fail("/lsa.csv", 500)
	srv.Fail("/osh.csv", 500)
	if _, err := p.Run(ctx, env); err == nil {
		t.Error("all files failing must fail the run")
	}
}
