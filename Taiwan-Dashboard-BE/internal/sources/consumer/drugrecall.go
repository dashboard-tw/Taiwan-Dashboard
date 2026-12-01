// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package consumer

import (
	"bytes"
	"context"
	"crypto/sha1"
	"encoding/csv"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

const DefaultDrugRecallURL = "https://data.fda.gov.tw/data/opendata/export/34/csv"

type DrugRecall struct {
	ID                                            string
	Date                                          time.Time
	Grade, DocNo, Product, License, Batch, Holder string
	Reason                                        string
}

func oneLine(s string) string {
	s = strings.NewReplacer("\r", "", "\n", "").Replace(s)
	return strings.Join(strings.Fields(s), " ")
}

func readCSV(body []byte) (map[string]int, [][]string, error) {
	r := csv.NewReader(bytes.NewReader(pipeline.StripBOM(body)))
	r.LazyQuotes = true
	r.FieldsPerRecord = -1
	head, err := r.Read()
	if err != nil {
		return nil, nil, fmt.Errorf("read header: %w", err)
	}
	col := map[string]int{}
	for i, h := range head {
		col[strings.TrimSpace(h)] = i
	}
	var rows [][]string
	for {
		rec, err := r.Read()
		if errors.Is(err, io.EOF) {
			return col, rows, nil
		}
		if err != nil {
			return nil, nil, err
		}
		rows = append(rows, rec)
	}
}

func field(rec []string, col map[string]int, name string) string {
	if i, ok := col[name]; ok && i < len(rec) {
		return oneLine(rec[i])
	}
	return ""
}

// RecallGrade 把「2」「二」「第2級」統一成「第二級」。
func RecallGrade(s string) string {
	s = strings.TrimSpace(s)
	if s == "" || s == "-" {
		return ""
	}
	prefix := ""
	if strings.HasPrefix(s, "疑似") {
		prefix = "疑似"
	}
	switch {
	case strings.ContainsAny(s, "1一"):
		return prefix + "第一級"
	case strings.ContainsAny(s, "2二"):
		return prefix + "第二級"
	case strings.ContainsAny(s, "3三"):
		return prefix + "第三級"
	}
	return s
}

func ParseDrugRecall(body []byte) ([]DrugRecall, error) {
	col, rows, err := readCSV(body)
	if err != nil {
		return nil, fmt.Errorf("回收藥品：%w", err)
	}
	for _, need := range []string{"回收分級", "日期", "產品", "許可證字號", "批號", "許可證持有者", "原因"} {
		if _, ok := col[need]; !ok {
			return nil, fmt.Errorf("回收藥品少了欄位 %s", need)
		}
	}
	seen := map[string]bool{}
	var out []DrugRecall
	for _, rec := range rows {
		d, err := time.ParseInLocation("2006/01/02", field(rec, col, "日期"), pipeline.Taipei)
		if err != nil {
			continue
		}
		x := DrugRecall{Date: d, Grade: RecallGrade(field(rec, col, "回收分級")), DocNo: pipeline.Truncate(field(rec, col, "文號"), 200),
			Product: pipeline.Truncate(field(rec, col, "產品"), 300), License: pipeline.Truncate(field(rec, col, "許可證字號"), 100),
			Batch: pipeline.Truncate(field(rec, col, "批號"), 500), Holder: pipeline.Truncate(field(rec, col, "許可證持有者"), 200),
			Reason: pipeline.Truncate(field(rec, col, "原因"), 500)}
		if x.Product == "" {
			continue
		}
		sum := sha1.Sum([]byte(d.Format(time.DateOnly) + "|" + x.License + "|" + x.Product + "|" + x.Batch + "|" + x.DocNo))
		x.ID = hex.EncodeToString(sum[:10])
		if seen[x.ID] {
			continue
		}
		seen[x.ID] = true
		out = append(out, x)
	}
	return out, nil
}

type DrugRecallPipeline struct{ URL string }

func (p *DrugRecallPipeline) Dataset() pipeline.Dataset {
	return pipeline.Dataset{
		ID:           "drug_recall",
		Name:         "回收藥品",
		SourceAgency: "衛生福利部食品藥物管理署",
		SourceURL:    "https://data.gov.tw/dataset/6947",
		UpdateFreq:   24 * time.Hour,
		StaleAfter:   120 * 24 * time.Hour,
	}
}

func (p *DrugRecallPipeline) Run(ctx context.Context, env pipeline.Env) (pipeline.Result, error) {
	var res pipeline.Result
	body, err := env.Fetch.Get(ctx, p.URL, p.URL)
	if err != nil {
		return res, err
	}
	list, err := ParseDrugRecall(body)
	if err != nil {
		return res, err
	}
	res.RowsFetched = len(list)
	if len(list) == 0 {
		return res, errors.New("回收藥品是空的")
	}
	rows := make([][]any, 0, len(list))
	for _, x := range list {
		rows = append(rows, []any{x.ID, x.Date.Format(time.DateOnly), pipeline.NullIfEmpty(x.Grade), pipeline.NullIfEmpty(x.DocNo),
			x.Product, pipeline.NullIfEmpty(x.License), pipeline.NullIfEmpty(x.Batch), pipeline.NullIfEmpty(x.Holder),
			pipeline.NullIfEmpty(x.Reason)})
		res.ObserveTime(x.Date)
	}
	tx, err := env.DB.BeginTx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer tx.Rollback()
	res.RowsInserted, err = pipeline.InsertRows(ctx, tx,
		`INSERT INTO data.drug_recall (recall_id, recalled_on, grade, doc_no, product, license_no, batch, holder, reason) VALUES`,
		rows, `ON CONFLICT (recall_id) DO UPDATE SET grade = EXCLUDED.grade, holder = EXCLUDED.holder,
		reason = EXCLUDED.reason, last_seen_at = now()`)
	if err != nil {
		return res, fmt.Errorf("insert data.drug_recall: %w", err)
	}
	return res, tx.Commit()
}
