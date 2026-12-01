// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"

	"dashboard.tw/backend/internal/db"
	"dashboard.tw/backend/internal/report"
)

func newAdminReportCmd() *cobra.Command {
	var month, from, to string
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "report",
		Short: "Print site and API usage for a month or date range as Markdown",
		Example: "  dashboardtw admin report --month 2026-11\n" +
			"  dashboardtw admin report --from 2026-06-01 --to 2026-11-30 --json",
		RunE: func(cmd *cobra.Command, _ []string) error {
			start, end, err := reportRange(month, from, to, time.Now())
			if err != nil {
				return err
			}
			sqlDB, gdb, err := openDatabase(cmd.Context())
			if err != nil {
				return err
			}
			defer db.Close(gdb)
			r, err := report.Build(cmd.Context(), sqlDB, start, end)
			if err != nil {
				return err
			}
			if asJSON {
				return json.NewEncoder(os.Stdout).Encode(r)
			}
			return r.Markdown(os.Stdout)
		},
	}
	cmd.Flags().StringVar(&month, "month", "", "month in YYYY-MM, default last month")
	cmd.Flags().StringVar(&from, "from", "", "first day, YYYY-MM-DD")
	cmd.Flags().StringVar(&to, "to", "", "last day, YYYY-MM-DD")
	cmd.Flags().BoolVar(&asJSON, "json", false, "print JSON instead of Markdown")
	return cmd
}

var taipei = time.FixedZone("Asia/Taipei", 8*3600)

func reportRange(month, from, to string, now time.Time) (time.Time, time.Time, error) {
	if from != "" || to != "" {
		if from == "" || to == "" || month != "" {
			return time.Time{}, time.Time{}, fmt.Errorf("use --from and --to together, without --month")
		}
		f, err := time.ParseInLocation(time.DateOnly, from, taipei)
		if err != nil {
			return time.Time{}, time.Time{}, fmt.Errorf("--from: %w", err)
		}
		t, err := time.ParseInLocation(time.DateOnly, to, taipei)
		if err != nil {
			return time.Time{}, time.Time{}, fmt.Errorf("--to: %w", err)
		}
		if t.Before(f) {
			return time.Time{}, time.Time{}, fmt.Errorf("--to is before --from")
		}
		return f, t, nil
	}
	var m time.Time
	if month == "" {
		n := now.In(taipei)
		m = time.Date(n.Year(), n.Month(), 1, 0, 0, 0, 0, taipei).AddDate(0, -1, 0)
	} else {
		var err error
		if m, err = time.ParseInLocation("2006-01", month, taipei); err != nil {
			return time.Time{}, time.Time{}, fmt.Errorf("--month: %w", err)
		}
	}
	return m, m.AddDate(0, 1, -1), nil
}
