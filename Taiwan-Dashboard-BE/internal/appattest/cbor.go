// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package appattest

import "errors"

var errCBOR = errors.New("appattest: bad CBOR")

type cborReader struct {
	b     []byte
	depth int
}

func decodeCBOR(b []byte) (any, error) {
	r := &cborReader{b: b}
	v, err := r.value()
	if err != nil {
		return nil, err
	}
	if len(r.b) != 0 {
		return nil, errCBOR
	}
	return v, nil
}

func (r *cborReader) head() (byte, uint64, error) {
	if len(r.b) == 0 {
		return 0, 0, errCBOR
	}
	major, info := r.b[0]>>5, r.b[0]&0x1f
	r.b = r.b[1:]
	var n int
	switch {
	case info < 24:
		return major, uint64(info), nil
	case info == 24:
		n = 1
	case info == 25:
		n = 2
	case info == 26:
		n = 4
	case info == 27:
		n = 8
	default:
		return 0, 0, errCBOR
	}
	if len(r.b) < n {
		return 0, 0, errCBOR
	}
	var v uint64
	for _, c := range r.b[:n] {
		v = v<<8 | uint64(c)
	}
	r.b = r.b[n:]
	return major, v, nil
}

func (r *cborReader) value() (any, error) {
	r.depth++
	defer func() { r.depth-- }()
	if r.depth > 16 {
		return nil, errCBOR
	}
	major, n, err := r.head()
	if err != nil {
		return nil, err
	}
	switch major {
	case 0:
		return n, nil
	case 1:
		if n > 1<<62 {
			return nil, errCBOR
		}
		return -1 - int64(n), nil
	case 2, 3:
		if n > uint64(len(r.b)) {
			return nil, errCBOR
		}
		v := r.b[:n:n]
		r.b = r.b[n:]
		if major == 3 {
			return string(v), nil
		}
		return v, nil
	case 4:
		if n > uint64(len(r.b)) {
			return nil, errCBOR
		}
		out := make([]any, 0, n)
		for range n {
			v, err := r.value()
			if err != nil {
				return nil, err
			}
			out = append(out, v)
		}
		return out, nil
	case 5:
		if n > uint64(len(r.b)) {
			return nil, errCBOR
		}
		out := make(map[string]any, n)
		for range n {
			k, err := r.value()
			if err != nil {
				return nil, err
			}
			v, err := r.value()
			if err != nil {
				return nil, err
			}
			if ks, ok := k.(string); ok {
				out[ks] = v
			}
		}
		return out, nil
	}
	return nil, errCBOR
}
