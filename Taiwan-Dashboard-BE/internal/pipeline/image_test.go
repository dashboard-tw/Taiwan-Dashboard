// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package pipeline

import (
	"bytes"
	"image"
	"image/png"
	"testing"
)

func TestCheckImageSize(t *testing.T) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewGray(image.Rect(0, 0, 100, 50))); err != nil {
		t.Fatal(err)
	}
	if err := CheckImageSize(buf.Bytes(), 5000); err != nil {
		t.Errorf("5000 pixels within 5000: %v", err)
	}
	if err := CheckImageSize(buf.Bytes(), 4999); err == nil {
		t.Error("an image over the limit was accepted")
	}
	if err := CheckImageSize([]byte("not an image"), 5000); err == nil {
		t.Error("garbage was accepted")
	}
}
