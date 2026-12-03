// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package mcpserver

import (
	"bytes"
	"encoding/json"
	"strings"
	"unicode"
)

// maxField 是單一上游文字欄位回給 AI 的最大字數
const maxField = 2000

// cleanOut 移除上游文字裡的控制字元與方向控制字元，過長的欄位截斷
func cleanOut(out any) (any, []byte, error) {
	raw, err := json.Marshal(out)
	if err != nil {
		return nil, nil, err
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, nil, err
	}
	v = cleanValue(v, "")
	raw, err = json.Marshal(v)
	return v, raw, err
}

func cleanValue(v any, key string) any {
	switch x := v.(type) {
	case string:
		return cleanText(x, key == "text")
	case []any:
		for i := range x {
			x[i] = cleanValue(x[i], "")
		}
		return x
	case map[string]any:
		for k, e := range x {
			x[k] = cleanValue(e, k)
		}
		return x
	}
	return v
}

func cleanText(s string, long bool) string {
	s = strings.Map(func(r rune) rune {
		switch {
		case r == '\n' || r == '\t':
			return r
		case unicode.IsControl(r), unicode.Is(unicode.Bidi_Control, r), r == 0x200b, r == 0xfeff:
			return -1
		}
		return r
	}, s)
	if !long {
		if r := []rune(s); len(r) > maxField {
			s = string(r[:maxField]) + "…"
		}
	}
	return s
}
