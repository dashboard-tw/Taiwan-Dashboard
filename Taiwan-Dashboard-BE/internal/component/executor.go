// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package component

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"time"
)

const DefaultTimeout = 5 * time.Second

var ErrTimeout = errors.New("component query timed out")

type Executor struct {
	DB      *sql.DB
	Timeout time.Duration
}

func (e *Executor) Query(ctx context.Context, q Compiled, p Params) (Rows, error) {
	timeout := e.Timeout
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, timeout+time.Second)
	defer cancel()

	tx, err := e.DB.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return Rows{}, err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, fmt.Sprintf("SET LOCAL statement_timeout = %d", timeout.Milliseconds())); err != nil {
		return Rows{}, err
	}
	if !p.AsOf.IsZero() {
		if _, err := tx.ExecContext(ctx, `SELECT set_config($1, $2, true)`, AsOfSetting, p.AsOf.Format(time.RFC3339Nano)); err != nil {
			return Rows{}, err
		}
	}

	return queryAll(ctx, tx, q, p)
}

func queryAll(ctx context.Context, tx *sql.Tx, q Compiled, p Params) (Rows, error) {
	rows, err := tx.QueryContext(ctx, q.SQL, q.Args(p)...)
	if err != nil {
		return Rows{}, classify(err)
	}
	defer rows.Close()

	cols, err := rows.Columns()
	if err != nil {
		return Rows{}, err
	}
	out := Rows{Columns: cols}
	if types, err := rows.ColumnTypes(); err == nil {
		for _, t := range types {
			out.Types = append(out.Types, t.DatabaseTypeName())
		}
	}
	for rows.Next() {
		if len(out.Values) >= MaxRows {
			return Rows{}, ErrTooManyRows
		}
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return Rows{}, err
		}
		out.Values = append(out.Values, vals)
	}
	if err := rows.Err(); err != nil {
		return Rows{}, classify(err)
	}
	return out, nil
}

func VerifyReader(ctx context.Context, db *sql.DB) error {
	var user, roles, create, definer string
	var appUsage, superuser, attrs, canWrite bool
	err := db.QueryRowContext(ctx, `
		SELECT current_user,
		       has_schema_privilege('app', 'USAGE'),
		       r.rolsuper,
		       r.rolcreaterole OR r.rolcreatedb OR r.rolbypassrls OR r.rolreplication,
		       EXISTS (SELECT 1 FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
		                WHERE c.relkind IN ('r', 'p') AND n.nspname NOT IN ('pg_catalog', 'information_schema')
		                  AND (has_table_privilege(c.oid, 'INSERT') OR has_table_privilege(c.oid, 'UPDATE')
		                       OR has_table_privilege(c.oid, 'DELETE') OR has_table_privilege(c.oid, 'TRUNCATE'))),
		       coalesce((SELECT string_agg(g.rolname, ',') FROM pg_roles g
		                  WHERE g.rolname IN ('pg_read_server_files', 'pg_write_server_files', 'pg_execute_server_program',
		                                      'pg_read_all_data', 'pg_write_all_data', 'pg_signal_backend', 'dashboardtw')
		                    AND pg_has_role(current_user, g.oid, 'USAGE')), ''),
		       coalesce((SELECT string_agg(nspname, ',') FROM pg_namespace
		                  WHERE nspname NOT LIKE 'pg\_%' AND nspname <> 'information_schema'
		                    AND has_schema_privilege(oid, 'CREATE')), ''),
		       coalesce((SELECT string_agg(p.oid::regprocedure::text, ',') FROM pg_proc p
		                   JOIN pg_namespace n ON n.oid = p.pronamespace
		                  WHERE p.prosecdef AND n.nspname NOT IN ('pg_catalog', 'information_schema')
		                    AND has_function_privilege(p.oid, 'EXECUTE')), '')
		  FROM pg_roles r WHERE r.rolname = current_user`).
		Scan(&user, &appUsage, &superuser, &attrs, &canWrite, &roles, &create, &definer)
	if err != nil {
		return fmt.Errorf("check reader role: %w", err)
	}
	switch {
	case superuser:
		return fmt.Errorf("%w: connected as superuser %s", ErrUnsafeReader, user)
	case appUsage:
		return fmt.Errorf("%w: role %s can read the app schema", ErrUnsafeReader, user)
	case attrs:
		return fmt.Errorf("%w: role %s can create roles or databases, bypass RLS or replicate", ErrUnsafeReader, user)
	case canWrite:
		return fmt.Errorf("%w: role %s can modify tables", ErrUnsafeReader, user)
	case roles != "":
		return fmt.Errorf("%w: role %s is a member of %s", ErrUnsafeReader, user, roles)
	case create != "":
		return fmt.Errorf("%w: role %s can create objects in %s", ErrUnsafeReader, user, create)
	case definer != "":
		return fmt.Errorf("%w: role %s can run security definer functions %s", ErrUnsafeReader, user, definer)
	}
	return nil
}

const MaxRows = 200000

var ErrTooManyRows = errors.New("query returned too many rows")

var ErrUnsafeReader = errors.New("component queries need the dashboard_reader role")

type Verified struct {
	Exec *Executor

	mu sync.Mutex
	ok bool
}

func (v *Verified) Query(ctx context.Context, q Compiled, p Params) (Rows, error) {
	v.mu.Lock()
	if !v.ok {
		if err := VerifyReader(ctx, v.Exec.DB); err != nil {
			v.mu.Unlock()
			return Rows{}, err
		}
		v.ok = true
	}
	v.mu.Unlock()
	return v.Exec.Query(ctx, q, p)
}

func classify(err error) error {
	if errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("%w: %v", ErrTimeout, err)
	}
	var coded interface{ SQLState() string }
	if errors.As(err, &coded) && coded.SQLState() == "57014" { // query_canceled
		return fmt.Errorf("%w: %v", ErrTimeout, err)
	}
	return err
}
