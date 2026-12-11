// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package pipeline

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"reflect"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
)

// BatchOps 是累積多少筆指令就先送出一次
const BatchOps = 1000

// Tx 把逐筆的寫入排隊後一次送出，資料庫依原本的順序在同一個交易裡執行
type Tx struct {
	ctx    context.Context
	conn   *sql.Conn
	batch  *pgx.Batch
	ops    []queued
	err    error
	closed bool
}

type queued struct {
	label string
	count *int
}

func Begin(ctx context.Context, db *sql.DB) (*Tx, error) {
	conn, err := db.Conn(ctx)
	if err != nil {
		return nil, err
	}
	if err := conn.Raw(func(dc any) error {
		if _, ok := dc.(*stdlib.Conn); !ok {
			return fmt.Errorf("batch needs a pgx connection, got %T", dc)
		}
		return nil
	}); err != nil {
		conn.Close()
		return nil, err
	}
	if _, err := conn.ExecContext(ctx, "BEGIN"); err != nil {
		conn.Close()
		return nil, err
	}
	return &Tx{ctx: ctx, conn: conn, batch: &pgx.Batch{}}, nil
}

func (t *Tx) usable() error {
	if t.closed {
		return sql.ErrTxDone
	}
	return t.err
}

// Exec 排入一筆指令。count 不是 nil 時，送出後把影響的筆數加上去
func (t *Tx) Exec(label string, count *int, query string, args ...any) error {
	if err := t.usable(); err != nil {
		return err
	}
	t.batch.Queue(query, snapshot(args)...)
	t.ops = append(t.ops, queued{label: label, count: count})
	if len(t.ops) >= BatchOps {
		return t.Flush()
	}
	return nil
}

// Flush 送出排隊中的指令。失敗後這個交易只能 Rollback
func (t *Tx) Flush() error {
	if err := t.usable(); err != nil {
		return err
	}
	if len(t.ops) == 0 {
		return nil
	}
	batch, ops := t.batch, t.ops
	t.batch, t.ops = &pgx.Batch{}, nil
	err := t.conn.Raw(func(dc any) error {
		c, ok := dc.(*stdlib.Conn)
		if !ok {
			return fmt.Errorf("batch needs a pgx connection, got %T", dc)
		}
		br := c.Conn().SendBatch(t.ctx, batch)
		var first error
		for _, op := range ops {
			tag, err := br.Exec()
			if err != nil {
				if first == nil {
					first = fmt.Errorf("%s: %w", op.label, err)
				}
				continue
			}
			if op.count != nil {
				*op.count += int(tag.RowsAffected())
			}
		}
		return errors.Join(first, br.Close())
	})
	if err != nil {
		t.err = err
	}
	return err
}

func (t *Tx) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	if err := t.Flush(); err != nil {
		return nil, err
	}
	return t.conn.ExecContext(ctx, query, args...)
}

func (t *Tx) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	if err := t.Flush(); err != nil {
		return nil, err
	}
	return t.conn.QueryContext(ctx, query, args...)
}

// QueryRowContext 在送出失敗後照樣查詢。交易已經中止，所以 Scan 一定會拿到錯誤
func (t *Tx) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	if t.closed {
		return t.conn.QueryRowContext(ctx, query, args...)
	}
	_ = t.Flush()
	return t.conn.QueryRowContext(ctx, query, args...)
}

func (t *Tx) Commit() error {
	if err := t.Flush(); err != nil {
		if !errors.Is(err, sql.ErrTxDone) {
			t.Rollback()
		}
		return err
	}
	if _, err := t.conn.ExecContext(t.ctx, "COMMIT"); err != nil {
		t.Rollback()
		return err
	}
	t.closed = true
	return t.conn.Close()
}

// Rollback 在 Commit 之後呼叫不做任何事，可以放在 defer
func (t *Tx) Rollback() error {
	if t.closed {
		return nil
	}
	t.closed = true
	t.batch, t.ops = nil, nil
	_, err := t.conn.ExecContext(context.WithoutCancel(t.ctx), "ROLLBACK")
	return errors.Join(err, t.conn.Close())
}

// snapshot 複製參數。排隊到送出之間，呼叫端改動原本的值也不會影響送出的內容
func snapshot(args []any) []any {
	out := make([]any, len(args))
	for i, a := range args {
		out[i] = snapshotValue(a)
	}
	return out
}

func snapshotValue(a any) any {
	switch v := a.(type) {
	case nil:
		return nil
	case []byte:
		if v == nil {
			return v
		}
		return append([]byte{}, v...)
	}
	rv := reflect.ValueOf(a)
	switch rv.Kind() {
	case reflect.Slice:
		if rv.IsNil() {
			return a
		}
		c := reflect.MakeSlice(rv.Type(), rv.Len(), rv.Len())
		reflect.Copy(c, rv)
		return c.Interface()
	case reflect.Pointer:
		if rv.IsNil() {
			return a
		}
		e := rv.Elem()
		switch e.Kind() {
		case reflect.Bool, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
			reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
			reflect.Float32, reflect.Float64, reflect.String:
			c := reflect.New(e.Type())
			c.Elem().Set(e)
			return c.Interface()
		case reflect.Struct:
			if _, ok := e.Interface().(time.Time); ok {
				c := reflect.New(e.Type())
				c.Elem().Set(e)
				return c.Interface()
			}
		}
	}
	return a
}
