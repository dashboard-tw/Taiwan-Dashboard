// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package enso

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
)

type ncVar struct {
	dims   []int
	typ    uint32
	vsize  int64
	begin  int64
	record bool
}

type ncFile struct {
	data    []byte
	dims    []int
	numrecs int64
	recsize int64
	vars    map[string]*ncVar
}

type ncReader struct {
	b   []byte
	off int
	err error
}

func (r *ncReader) u32() uint32 {
	if r.err != nil || r.off+4 > len(r.b) {
		r.err = errors.New("檔頭不完整")
		return 0
	}
	v := binary.BigEndian.Uint32(r.b[r.off:])
	r.off += 4
	return v
}

func (r *ncReader) u64() uint64 {
	hi := uint64(r.u32())
	return hi<<32 | uint64(r.u32())
}

func (r *ncReader) skip(n int) {
	n = (n + 3) &^ 3
	if r.err != nil || r.off+n > len(r.b) || n < 0 {
		r.err = errors.New("檔頭不完整")
		return
	}
	r.off += n
}

func (r *ncReader) name() string {
	n := int(r.u32())
	if r.err != nil || n < 0 || r.off+n > len(r.b) {
		r.err = errors.New("檔頭不完整")
		return ""
	}
	s := string(r.b[r.off : r.off+n])
	r.skip(n)
	return s
}

var ncTypeSize = map[uint32]int{1: 1, 2: 1, 3: 2, 4: 4, 5: 4, 6: 8}

func (r *ncReader) attrs() {
	tag, n := r.u32(), int(r.u32())
	if tag == 0 {
		return
	}
	for i := 0; i < n && r.err == nil; i++ {
		r.name()
		size, ok := ncTypeSize[r.u32()]
		if !ok {
			r.err = errors.New("不認得的屬性型別")
			return
		}
		r.skip(size * int(r.u32()))
	}
}

// readNetCDF 讀傳統格式 NetCDF（CDF-1 與 CDF-2）
func readNetCDF(b []byte) (*ncFile, error) {
	if len(b) < 8 || string(b[:3]) != "CDF" || (b[3] != 1 && b[3] != 2) {
		return nil, errors.New("不是傳統格式的 NetCDF")
	}
	r := &ncReader{b: b, off: 4}
	f := &ncFile{data: b, vars: map[string]*ncVar{}}
	f.numrecs = int64(r.u32())
	recDim := -1
	if tag, n := r.u32(), int(r.u32()); tag != 0 {
		for i := 0; i < n && r.err == nil; i++ {
			r.name()
			l := int(r.u32())
			if l == 0 {
				recDim = i
			}
			f.dims = append(f.dims, l)
		}
	}
	r.attrs()
	if tag, n := r.u32(), int(r.u32()); tag != 0 {
		for i := 0; i < n && r.err == nil; i++ {
			v := &ncVar{}
			name := r.name()
			nd := int(r.u32())
			for j := 0; j < nd && r.err == nil; j++ {
				d := int(r.u32())
				if d >= len(f.dims) {
					return nil, fmt.Errorf("%s 的維度編號不對", name)
				}
				v.dims = append(v.dims, d)
			}
			r.attrs()
			v.typ = r.u32()
			v.vsize = int64(r.u32())
			if b[3] == 2 {
				v.begin = int64(r.u64())
			} else {
				v.begin = int64(r.u32())
			}
			v.record = len(v.dims) > 0 && v.dims[0] == recDim
			f.vars[name] = v
		}
	}
	if r.err != nil {
		return nil, r.err
	}
	var recVars []*ncVar
	for _, v := range f.vars {
		if v.record {
			recVars = append(recVars, v)
		}
	}
	for _, v := range recVars {
		f.recsize += v.vsize
	}
	if len(recVars) == 1 {
		f.recsize = int64(recVars[0].slab(f) * ncTypeSize[recVars[0].typ])
	}
	return f, nil
}

func (v *ncVar) slab(f *ncFile) int {
	n := 1
	for i, d := range v.dims {
		if i == 0 && v.record {
			continue
		}
		n *= f.dims[d]
	}
	return n
}

// floats 回傳變數全部的值，記錄維度在最外層。只支援 float 與 double
func (f *ncFile) floats(name string) ([]float64, error) {
	v, ok := f.vars[name]
	if !ok {
		return nil, fmt.Errorf("檔案裡沒有 %s", name)
	}
	size := ncTypeSize[v.typ]
	if v.typ != 5 && v.typ != 6 {
		return nil, fmt.Errorf("%s 不是浮點數", name)
	}
	n := v.slab(f)
	recs := int64(1)
	if v.record {
		recs = f.numrecs
	}
	out := make([]float64, 0, int64(n)*recs)
	for rec := int64(0); rec < recs; rec++ {
		off := v.begin + rec*f.recsize
		end := off + int64(n*size)
		if off < 0 || end > int64(len(f.data)) {
			return nil, fmt.Errorf("%s 的資料超出檔案範圍", name)
		}
		for i := 0; i < n; i++ {
			p := f.data[off+int64(i*size):]
			if v.typ == 5 {
				out = append(out, float64(math.Float32frombits(binary.BigEndian.Uint32(p))))
			} else {
				out = append(out, math.Float64frombits(binary.BigEndian.Uint64(p)))
			}
		}
	}
	return out, nil
}
