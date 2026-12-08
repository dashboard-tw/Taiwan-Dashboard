// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

// terraintiles 把內政部 20 公尺網格數值地形模型轉成 terrarium 地形圖磚。
//
//	go run ./cmd/terraintiles -in dem_20m.tif -tfw dem_20m.tfw -out terrain
package main

import (
	"bufio"
	"encoding/binary"
	"errors"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"log"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type grid struct {
	w, h     int
	x0, y0   float64
	cell     float64
	nodata   int16
	hasNoVal bool
	v        []int16
}

func readTFW(path string) (x0, y0, cell float64, err error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return
	}
	f := strings.Fields(string(b))
	if len(f) != 6 {
		return 0, 0, 0, errors.New("tfw 要有 6 個數字")
	}
	var n [6]float64
	for i, s := range f {
		if n[i], err = strconv.ParseFloat(s, 64); err != nil {
			return
		}
	}
	if n[0] != -n[3] || n[1] != 0 || n[2] != 0 {
		return 0, 0, 0, errors.New("只支援正方形且沒有旋轉的網格")
	}
	return n[4], n[5], n[0], nil
}

func readTIFF(path string, g *grid) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	head := make([]byte, 8)
	if _, err := io.ReadFull(f, head); err != nil {
		return err
	}
	var bo binary.ByteOrder = binary.LittleEndian
	if string(head[:2]) == "MM" {
		bo = binary.BigEndian
	}
	if _, err := f.Seek(int64(bo.Uint32(head[4:])), io.SeekStart); err != nil {
		return err
	}
	var n uint16
	if err := binary.Read(f, bo, &n); err != nil {
		return err
	}
	ent := make([]byte, 12*int(n))
	if _, err := io.ReadFull(f, ent); err != nil {
		return err
	}
	tags := map[uint16][3]uint32{}
	for i := 0; i < int(n); i++ {
		e := ent[i*12:]
		tags[bo.Uint16(e)] = [3]uint32{uint32(bo.Uint16(e[2:])), bo.Uint32(e[4:]), bo.Uint32(e[8:])}
	}
	short := func(t uint16) int {
		v := tags[t]
		if v[0] == 3 {
			return int(uint16(v[2]))
		}
		return int(v[2])
	}
	if bo == binary.BigEndian {
		return errors.New("只支援 little-endian")
	}
	g.w, g.h = short(256), short(257)
	if short(258) != 16 || short(259) != 1 || short(277) != 1 || short(339) != 2 {
		return errors.New("只支援沒壓縮的單一波段 int16")
	}
	if nd, ok := tags[42113]; ok {
		buf := make([]byte, nd[1])
		if _, err := f.ReadAt(buf, int64(nd[2])); err != nil {
			return err
		}
		s := strings.TrimRight(string(buf), "\x00 ")
		if v, err := strconv.ParseFloat(s, 64); err == nil {
			g.nodata, g.hasNoVal = int16(v), true
		}
	}
	so := tags[273]
	offs := make([]uint32, so[1])
	if so[1] == 1 {
		offs[0] = so[2]
	} else {
		buf := make([]byte, 4*so[1])
		if _, err := f.ReadAt(buf, int64(so[2])); err != nil {
			return err
		}
		for i := range offs {
			offs[i] = bo.Uint32(buf[i*4:])
		}
	}
	rows := short(278)
	g.v = make([]int16, g.w*g.h)
	buf := make([]byte, 2*g.w*rows)
	for i, off := range offs {
		r0 := i * rows
		nr := min(rows, g.h-r0)
		b := buf[:2*g.w*nr]
		if _, err := f.ReadAt(b, int64(off)); err != nil {
			return err
		}
		for j := 0; j < g.w*nr; j++ {
			g.v[r0*g.w+j] = int16(bo.Uint16(b[j*2:]))
		}
	}
	return nil
}

// tm2 把經緯度換成 TWD97 TM2 坐標，中央經線 121 度。
func tm2(lon, lat float64) (e, n float64) {
	const (
		a  = 6378137.0
		f  = 1 / 298.257222101
		k0 = 0.9999
	)
	e2 := f * (2 - f)
	ep2 := e2 / (1 - e2)
	phi := lat * math.Pi / 180
	lam := (lon - 121) * math.Pi / 180
	s, c := math.Sin(phi), math.Cos(phi)
	t := math.Tan(phi)
	N := a / math.Sqrt(1-e2*s*s)
	T := t * t
	C := ep2 * c * c
	A := c * lam
	M := a * ((1-e2/4-3*e2*e2/64-5*e2*e2*e2/256)*phi -
		(3*e2/8+3*e2*e2/32+45*e2*e2*e2/1024)*math.Sin(2*phi) +
		(15*e2*e2/256+45*e2*e2*e2/1024)*math.Sin(4*phi) -
		(35*e2*e2*e2/3072)*math.Sin(6*phi))
	e = 250000 + k0*N*(A+(1-T+C)*A*A*A/6+(5-18*T+T*T+72*C-58*ep2)*A*A*A*A*A/120)
	n = k0 * (M + N*t*(A*A/2+(5-T+9*C+4*C*C)*A*A*A*A/24+(61-58*T+T*T+600*C-330*ep2)*A*A*A*A*A*A/720))
	return
}

func (g *grid) at(e, n float64) (float64, bool) {
	fx := (e - g.x0) / g.cell
	fy := (g.y0 - n) / g.cell
	x, y := int(math.Floor(fx)), int(math.Floor(fy))
	if x < 0 || y < 0 || x+1 >= g.w || y+1 >= g.h {
		return 0, false
	}
	dx, dy := fx-float64(x), fy-float64(y)
	var sum, wsum float64
	for _, p := range [4]struct {
		x, y int
		w    float64
	}{{x, y, (1 - dx) * (1 - dy)}, {x + 1, y, dx * (1 - dy)}, {x, y + 1, (1 - dx) * dy}, {x + 1, y + 1, dx * dy}} {
		v := g.v[p.y*g.w+p.x]
		if g.hasNoVal && v == g.nodata {
			continue
		}
		sum += float64(v) * p.w
		wsum += p.w
	}
	if wsum < 0.5 {
		return 0, false
	}
	return sum / wsum, true
}

func lonOf(x float64, z int) float64 { return x/math.Exp2(float64(z))*360 - 180 }
func latOf(y float64, z int) float64 {
	return math.Atan(math.Sinh(math.Pi*(1-2*y/math.Exp2(float64(z))))) * 180 / math.Pi
}
func tileX(lon float64, z int) int { return int(math.Floor((lon + 180) / 360 * math.Exp2(float64(z)))) }
func tileY(lat float64, z int) int {
	r := lat * math.Pi / 180
	return int(math.Floor((1 - math.Log(math.Tan(r)+1/math.Cos(r))/math.Pi) / 2 * math.Exp2(float64(z))))
}

func tile(g *grid, z, tx, ty int) (*image.NRGBA, bool) {
	const size = 256
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	px := 40075016.0 * math.Cos(latOf(float64(ty)+0.5, z)*math.Pi/180) / math.Exp2(float64(z)) / size
	k := max(1, min(4, int(math.Ceil(px/g.cell))))
	land := false
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			var sum float64
			cnt := 0
			for sy := 0; sy < k; sy++ {
				for sx := 0; sx < k; sx++ {
					lon := lonOf(float64(tx)+(float64(x)+(float64(sx)+0.5)/float64(k))/size, z)
					lat := latOf(float64(ty)+(float64(y)+(float64(sy)+0.5)/float64(k))/size, z)
					e, n := tm2(lon, lat)
					if h, ok := g.at(e, n); ok {
						sum += h
						cnt++
					}
				}
			}
			h := 0.0
			if cnt > 0 {
				h = sum / float64(k*k)
				if h > 0.5 {
					land = true
				}
			}
			v := math.Max(0, h) + 32768
			img.SetNRGBA(x, y, color.NRGBA{uint8(int(v) / 256), uint8(int(v) % 256), uint8((v - math.Floor(v)) * 256), 255})
		}
	}
	return img, land
}

func main() {
	in := flag.String("in", "dem_20m.tif", "DTM GeoTIFF")
	tfw := flag.String("tfw", "dem_20m.tfw", "世界檔")
	out := flag.String("out", "terrain", "輸出資料夾")
	minZ := flag.Int("minzoom", 5, "最小縮放層級")
	maxZ := flag.Int("maxzoom", 12, "最大縮放層級")
	flag.Parse()

	var g grid
	var err error
	if g.x0, g.y0, g.cell, err = readTFW(*tfw); err != nil {
		log.Fatal(err)
	}
	if err := readTIFF(*in, &g); err != nil {
		log.Fatal(err)
	}
	log.Printf("網格 %d×%d，間距 %.0f 公尺", g.w, g.h, g.cell)

	west, south, east, north := 119.95, 21.85, 122.05, 25.35
	files, bytes := 0, int64(0)
	for z := *minZ; z <= *maxZ; z++ {
		for ty := tileY(north, z); ty <= tileY(south, z); ty++ {
			for tx := tileX(west, z); tx <= tileX(east, z); tx++ {
				img, land := tile(&g, z, tx, ty)
				if !land {
					continue
				}
				dir := filepath.Join(*out, strconv.Itoa(z), strconv.Itoa(tx))
				if err := os.MkdirAll(dir, 0o755); err != nil {
					log.Fatal(err)
				}
				p := filepath.Join(dir, strconv.Itoa(ty)+".png")
				fh, err := os.Create(p)
				if err != nil {
					log.Fatal(err)
				}
				w := bufio.NewWriter(fh)
				enc := png.Encoder{CompressionLevel: png.BestCompression}
				if err := enc.Encode(w, img); err != nil {
					log.Fatal(err)
				}
				if err := w.Flush(); err != nil {
					log.Fatal(err)
				}
				st, _ := fh.Stat()
				bytes += st.Size()
				fh.Close()
				files++
			}
		}
		log.Printf("z%d 完成，累計 %d 張、%.1f MB", z, files, float64(bytes)/1e6)
	}
	fmt.Printf("%d 張圖磚，共 %.1f MB\n", files, float64(bytes)/1e6)
}
