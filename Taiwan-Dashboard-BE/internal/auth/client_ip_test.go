// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package auth_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"dashboard.tw/backend/internal/auth"
	"dashboard.tw/backend/internal/testdb"
)

func TestCreateClientLimitsAccountsPerIP(t *testing.T) {
	db := testdb.App(t, testdb.New(t))
	s := &auth.Store{DB: db}
	ctx := context.Background()
	var ids []int64
	for i := range auth.MaxAccountsPerIP + 1 {
		u, _, err := s.SignInExternal(ctx, "github", auth.Identity{Subject: fmt.Sprint("ip", i), Name: "Octo"})
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, u.ID)
	}
	for _, id := range ids[:auth.MaxAccountsPerIP] {
		if _, _, err := s.CreateClient(ctx, id, "App", "203.0.113.7"); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := s.CreateClient(ctx, ids[0], "App 2", "203.0.113.7"); err != nil {
		t.Errorf("the same account again: %v", err)
	}
	last := ids[auth.MaxAccountsPerIP]
	if _, _, err := s.CreateClient(ctx, last, "App", "203.0.113.7"); !errors.Is(err, auth.ErrBusyNetwork) {
		t.Errorf("one more account: err = %v, want ErrBusyNetwork", err)
	}
	if _, _, err := s.CreateClient(ctx, last, "App", "198.51.100.4"); err != nil {
		t.Errorf("another network: %v", err)
	}
}
