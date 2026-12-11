// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package pipeline_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"testing"

	"dashboard.tw/backend/internal/pipeline"
	"dashboard.tw/backend/internal/testdb"
)

func batchTable(t *testing.T) *sql.DB {
	t.Helper()
	db := testdb.NewEmpty(t)
	if _, err := db.Exec(`CREATE TABLE kv (k int PRIMARY KEY, v text NOT NULL, n int NOT NULL DEFAULT 1)`); err != nil {
		t.Fatal(err)
	}
	return db
}

func dump(t *testing.T, db *sql.DB) string {
	t.Helper()
	rows, err := db.Query(`SELECT k, v, n FROM kv ORDER BY k`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var b strings.Builder
	for rows.Next() {
		var k, n int
		var v string
		if err := rows.Scan(&k, &v, &n); err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&b, "%d=%s/%d;", k, v, n)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

type step struct {
	q    string
	args []any
}

// 同一個鍵會出現好幾次，也混了更新和刪除
func mixedSteps() []step {
	var s []step
	for i := 0; i < 2500; i++ {
		k := i % 700
		s = append(s, step{`INSERT INTO kv (k, v) VALUES ($1, $2) ON CONFLICT (k) DO UPDATE SET v = EXCLUDED.v, n = kv.n + 1`, []any{k, fmt.Sprintf("v%d", i)}})
		if i%97 == 0 {
			s = append(s, step{`DELETE FROM kv WHERE k = $1`, []any{(k + 3) % 700}})
		}
		if i%13 == 0 {
			s = append(s, step{`INSERT INTO kv (k, v) VALUES ($1, 'x') ON CONFLICT (k) DO NOTHING`, []any{k + 1000}})
		}
	}
	return s
}

func TestBatchMatchesRowByRow(t *testing.T) {
	ctx := context.Background()
	steps := mixedSteps()

	plain := batchTable(t)
	tx, err := plain.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := 0
	for _, s := range steps {
		r, err := tx.ExecContext(ctx, s.q, s.args...)
		if err != nil {
			t.Fatal(err)
		}
		n, _ := r.RowsAffected()
		want += int(n)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}

	batched := batchTable(t)
	btx, err := pipeline.Begin(ctx, batched)
	if err != nil {
		t.Fatal(err)
	}
	defer btx.Rollback()
	got := 0
	for i, s := range steps {
		if err := btx.Exec(fmt.Sprintf("step %d", i), &got, s.q, s.args...); err != nil {
			t.Fatal(err)
		}
	}
	if err := btx.Commit(); err != nil {
		t.Fatal(err)
	}

	if got != want {
		t.Errorf("affected rows = %d, row by row = %d", got, want)
	}
	if a, b := dump(t, batched), dump(t, plain); a != b {
		t.Errorf("table differs from row by row\nbatch: %.200s\nplain: %.200s", a, b)
	}
}

func TestBatchFailureRollsBackEverything(t *testing.T) {
	ctx := context.Background()
	db := batchTable(t)
	tx, err := pipeline.Begin(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	for i := 0; i < pipeline.BatchOps+10; i++ {
		if err := tx.Exec("row", nil, `INSERT INTO kv (k, v) VALUES ($1, 'a')`, i); err != nil {
			t.Fatal(err)
		}
	}
	if err := tx.Exec("bad row 5", nil, `INSERT INTO kv (k, v) VALUES ($1, NULL)`, 5_000_000); err != nil {
		t.Fatal(err)
	}
	err = tx.Commit()
	if err == nil || !strings.Contains(err.Error(), "bad row 5") {
		t.Fatalf("commit error = %v, want it to name the failed row", err)
	}
	if got := dump(t, db); got != "" {
		t.Errorf("rows were kept after a failed batch: %.80s", got)
	}
}

func TestBatchReadsItsOwnWrites(t *testing.T) {
	ctx := context.Background()
	db := batchTable(t)
	tx, err := pipeline.Begin(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	for i := 0; i < 3; i++ {
		if err := tx.Exec("row", nil, `INSERT INTO kv (k, v) VALUES ($1, 'a')`, i); err != nil {
			t.Fatal(err)
		}
	}
	var n int
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM kv`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 3 {
		t.Errorf("count inside the transaction = %d, want 3", n)
	}
	var outside int
	if err := db.QueryRow(`SELECT count(*) FROM kv`).Scan(&outside); err != nil {
		t.Fatal(err)
	}
	if outside != 0 {
		t.Errorf("uncommitted rows are visible outside: %d", outside)
	}
}

func TestBatchQueryAfterFailureIsAnError(t *testing.T) {
	ctx := context.Background()
	db := batchTable(t)
	tx, err := pipeline.Begin(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if err := tx.Exec("bad", nil, `INSERT INTO kv (k, v) VALUES (1, NULL)`); err != nil {
		t.Fatal(err)
	}
	var k int
	err = tx.QueryRowContext(ctx, `SELECT k FROM kv WHERE k = 1`).Scan(&k)
	if err == nil || errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("query after a failed batch = %v, want a real error", err)
	}
	if err := tx.Exec("next", nil, `INSERT INTO kv (k, v) VALUES (2, 'a')`); err == nil {
		t.Error("exec after a failed batch was accepted")
	}
	if err := tx.Commit(); err == nil {
		t.Error("commit after a failed batch succeeded")
	}
}

func TestBatchLeavesConnectionClean(t *testing.T) {
	ctx := context.Background()
	db := batchTable(t)
	db.SetMaxOpenConns(1)

	tx, err := pipeline.Begin(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if err := tx.Exec("row", nil, `INSERT INTO kv (k, v) VALUES (1, 'a')`); err != nil {
		t.Fatal(err)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	if err := tx.Rollback(); err != nil {
		t.Errorf("second rollback = %v", err)
	}

	tx, err = pipeline.Begin(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if err := tx.Exec("row", nil, `INSERT INTO kv (k, v) VALUES (2, 'b')`); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if err := tx.Rollback(); err != nil {
		t.Errorf("rollback after commit = %v", err)
	}
	if err := tx.Exec("late", nil, `SELECT 1`); !errors.Is(err, sql.ErrTxDone) {
		t.Errorf("exec after commit = %v, want ErrTxDone", err)
	}

	if _, err := db.Exec(`INSERT INTO kv (k, v) VALUES (3, 'c')`); err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(2)
	other, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	var n int
	if err := other.QueryRowContext(ctx, `SELECT count(*) FROM kv`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Errorf("rows visible to another connection = %d, want 2 (the pooled connection was left inside a transaction)", n)
	}
}

func TestBatchCanceledWritesNothing(t *testing.T) {
	db := batchTable(t)
	ctx, cancel := context.WithCancel(context.Background())
	tx, err := pipeline.Begin(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	for i := 0; i < 10; i++ {
		if err := tx.Exec("row", nil, `INSERT INTO kv (k, v) VALUES ($1, 'a')`, i); err != nil {
			t.Fatal(err)
		}
	}
	cancel()
	if err := tx.Commit(); err == nil {
		t.Fatal("commit after cancel succeeded")
	}
	if got := dump(t, db); got != "" {
		t.Errorf("rows were written after cancel: %s", got)
	}
}

func TestInsertRowsAcceptsBatchTx(t *testing.T) {
	ctx := context.Background()
	db := batchTable(t)
	tx, err := pipeline.Begin(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if err := tx.Exec("first", nil, `INSERT INTO kv (k, v) VALUES (1, 'queued')`); err != nil {
		t.Fatal(err)
	}
	n, err := pipeline.InsertRows(ctx, tx, `INSERT INTO kv (k, v) VALUES`, [][]any{{2, "b"}, {3, "c"}}, `ON CONFLICT DO NOTHING`)
	if err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if n != 2 || dump(t, db) != "1=queued/1;2=b/1;3=c/1;" {
		t.Errorf("n=%d table=%s", n, dump(t, db))
	}
}

func TestBatchKeepsQueuedValues(t *testing.T) {
	ctx := context.Background()
	db := testdb.NewEmpty(t)
	if _, err := db.Exec(`CREATE TABLE b (k int PRIMARY KEY, raw bytea, tags text[], n float8)`); err != nil {
		t.Fatal(err)
	}
	tx, err := pipeline.Begin(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	buf := []byte("aaa")
	tags := []string{"x", "y"}
	n := 1.5
	for k := 1; k <= 3; k++ {
		if err := tx.Exec("row", nil, `INSERT INTO b VALUES ($1, $2, $3, $4)`, k, buf, tags, &n); err != nil {
			t.Fatal(err)
		}
		buf[0]++
		tags[0] += "!"
		n++
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	rows, err := db.Query(`SELECT k, raw, array_to_string(tags, ','), n FROM b ORDER BY k`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var got []string
	for rows.Next() {
		var k int
		var raw []byte
		var tg string
		var f float64
		if err := rows.Scan(&k, &raw, &tg, &f); err != nil {
			t.Fatal(err)
		}
		got = append(got, fmt.Sprintf("%d:%s:%s:%g", k, raw, tg, f))
	}
	want := "1:aaa:x,y:1.5 2:baa:x!,y:2.5 3:caa:x!!,y:3.5"
	if strings.Join(got, " ") != want {
		t.Errorf("rows = %v, want %s", got, want)
	}
}
