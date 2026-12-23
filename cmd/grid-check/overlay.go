package main

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

type overlayOpts struct {
	Image     string
	Output    string
	Mode      string
	Cell      string
	ShortSide int
	Size      string
	Step      int
	Opacity   *float64
	Boxes     string
}

var reCell = regexp.MustCompile(`^([A-Ha-h])([1-8])(?::([A-Ha-h])([1-8]))?$`)

func roundEven(x float64) int {
	return int(math.RoundToEven(x))
}

func roundFloat4(x float64) float64 {
	return math.RoundToEven(x*10000) / 10000
}

func parseCellRange(spec string) (int, int, int, int, error) {
	m := reCell.FindStringSubmatch(strings.TrimSpace(spec))
	if m == nil {
		return 0, 0, 0, 0, fmt.Errorf("Invalid 8x8 cell spec '%s'. Expected A1..H8 or range like C4:D5.", spec)
	}
	c0 := int(strings.ToUpper(m[1])[0] - 'A')
	r0, _ := strconv.Atoi(m[2])
	r0--
	c1, r1 := c0, r0
	if m[3] != "" {
		c1 = int(strings.ToUpper(m[3])[0] - 'A')
		r1, _ = strconv.Atoi(m[4])
		r1--
	}
	if c1 < c0 || r1 < r0 {
		return 0, 0, 0, 0, fmt.Errorf("Invalid cell range '%s': end cell must be >= start cell.", spec)
	}
	return c0, r0, c1, r1, nil
}

func cellBoxPx(width, height int, spec string, cols, rows int) (int, int, int, int, error) {
	if width <= 0 || height <= 0 {
		return 0, 0, 0, 0, fmt.Errorf("Image width and height must be positive.")
	}
	c0, r0, c1, r1, err := parseCellRange(spec)
	if err != nil {
		return 0, 0, 0, 0, err
	}
	x0 := min(width-1, roundEven(float64(c0*width)/float64(cols)))
	y0 := min(height-1, roundEven(float64(r0*height)/float64(rows)))
	x1 := min(width, max(x0+1, roundEven(float64((c1+1)*width)/float64(cols))))
	y1 := min(height, max(y0+1, roundEven(float64((r1+1)*height)/float64(rows))))
	return x0, y0, x1, y1, nil
}

func resolveCoarseFine(width, height int, coarse, fine string) (map[string]any, error) {
	if width <= 0 || height <= 0 {
		return nil, fmt.Errorf("width and height must be positive integers.")
	}
	cx0, cy0, cx1, cy1, err := cellBoxPx(width, height, coarse, 8, 8)
	if err != nil {
		return nil, err
	}
	cw, ch := cx1-cx0, cy1-cy0
	fc0, fr0, fc1, fr1, err := parseCellRange(fine)
	if err != nil {
		return nil, err
	}
	ox0 := cx0 + roundEven(float64(fc0*cw)/8.0)
	oy0 := cy0 + roundEven(float64(fr0*ch)/8.0)
	ox1 := min(cx1, max(ox0+1, cx0+roundEven(float64((fc1+1)*cw)/8.0)))
	oy1 := min(cy1, max(oy0+1, cy0+roundEven(float64((fr1+1)*ch)/8.0)))
	return map[string]any{
		"image":       map[string]int{"width": width, "height": height},
		"coarse":      strings.ToUpper(coarse),
		"fine":        strings.ToUpper(fine),
		"coarse_bbox": []int{cx0, cy0, cx1, cy1},
		"target_bbox": []int{ox0, oy0, ox1, oy1},
		"center":      map[string]int{"x": roundEven(float64(ox0+ox1) / 2.0), "y": roundEven(float64(oy0+oy1) / 2.0)},
	}, nil
}

// 5x7 crisp bitmap font (digits, A-Z, brackets) for zero-dependency overlay badges
var font5x7 = map[rune][7]uint8{
	'0': {0x0E, 0x11, 0x13, 0x15, 0x19, 0x11, 0x0E},
	'1': {0x04, 0x0C, 0x04, 0x04, 0x04, 0x04, 0x0E},
	'2': {0x0E, 0x11, 0x01, 0x06, 0x08, 0x10, 0x1F},
	'3': {0x1F, 0x02, 0x04, 0x02, 0x01, 0x11, 0x0E},
	'4': {0x02, 0x06, 0x0A, 0x12, 0x1F, 0x02, 0x02},
	'5': {0x1F, 0x10, 0x1E, 0x01, 0x01, 0x11, 0x0E},
	'6': {0x06, 0x08, 0x10, 0x1E, 0x11, 0x11, 0x0E},
	'7': {0x1F, 0x01, 0x02, 0x04, 0x08, 0x08, 0x08},
	'8': {0x0E, 0x11, 0x11, 0x0E, 0x11, 0x11, 0x0E},
	'9': {0x0E, 0x11, 0x11, 0x0F, 0x01, 0x02, 0x0C},
	'A': {0x0E, 0x11, 0x11, 0x1F, 0x11, 0x11, 0x11},
	'B': {0x1E, 0x11, 0x11, 0x1E, 0x11, 0x11, 0x1E},
	'C': {0x0E, 0x11, 0x10, 0x10, 0x10, 0x11, 0x0E},
	'D': {0x1C, 0x12, 0x11, 0x11, 0x11, 0x12, 0x1C},
	'E': {0x1F, 0x10, 0x10, 0x1E, 0x10, 0x10, 0x1F},
	'F': {0x1F, 0x10, 0x10, 0x1E, 0x10, 0x10, 0x10},
	'G': {0x0E, 0x11, 0x10, 0x17, 0x11, 0x11, 0x0F},
	'H': {0x11, 0x11, 0x11, 0x1F, 0x11, 0x11, 0x11},
	'I': {0x0E, 0x04, 0x04, 0x04, 0x04, 0x04, 0x0E},
	'J': {0x07, 0x02, 0x02, 0x02, 0x02, 0x12, 0x0C},
	'K': {0x11, 0x12, 0x14, 0x18, 0x14, 0x12, 0x11},
	'L': {0x10, 0x10, 0x10, 0x10, 0x10, 0x10, 0x1F},
	'M': {0x11, 0x1B, 0x15, 0x15, 0x11, 0x11, 0x11},
	'N': {0x11, 0x19, 0x15, 0x13, 0x11, 0x11, 0x11},
	'O': {0x0E, 0x11, 0x11, 0x11, 0x11, 0x11, 0x0E},
	'P': {0x1E, 0x11, 0x11, 0x1E, 0x10, 0x10, 0x10},
	'Q': {0x0E, 0x11, 0x11, 0x11, 0x15, 0x12, 0x0D},
	'R': {0x1E, 0x11, 0x11, 0x1E, 0x14, 0x12, 0x11},
	'S': {0x0F, 0x10, 0x10, 0x0E, 0x01, 0x01, 0x1E},
	'T': {0x1F, 0x04, 0x04, 0x04, 0x04, 0x04, 0x04},
	'U': {0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x0E},
	'V': {0x11, 0x11, 0x11, 0x11, 0x11, 0x0A, 0x04},
	'W': {0x11, 0x11, 0x11, 0x15, 0x15, 0x1B, 0x11},
	'X': {0x11, 0x11, 0x0A, 0x04, 0x0A, 0x11, 0x11},
	'Y': {0x11, 0x11, 0x0A, 0x04, 0x04, 0x04, 0x04},
	'Z': {0x1F, 0x01, 0x02, 0x04, 0x08, 0x10, 0x1F},
	'[': {0x0E, 0x08, 0x08, 0x08, 0x08, 0x08, 0x0E},
	']': {0x0E, 0x02, 0x02, 0x02, 0x02, 0x02, 0x0E},
	'-': {0x00, 0x00, 0x00, 0x1F, 0x00, 0x00, 0x00},
	':': {0x00, 0x04, 0x04, 0x00, 0x04, 0x04, 0x00},
}

func blendPixel(img *image.RGBA, x, y int, c color.NRGBA) {
	b := img.Bounds()
	if x < b.Min.X || x >= b.Max.X || y < b.Min.Y || y >= b.Max.Y {
		return
	}
	a := uint32(c.A)
	if a == 0 {
		return
	}
	off := img.PixOffset(x, y)
	if a == 255 {
		img.Pix[off+0] = c.R
		img.Pix[off+1] = c.G
		img.Pix[off+2] = c.B
		img.Pix[off+3] = 255
		return
	}
	inv := 255 - a
	img.Pix[off+0] = uint8((uint32(c.R)*a + uint32(img.Pix[off+0])*inv + 127) / 255)
	img.Pix[off+1] = uint8((uint32(c.G)*a + uint32(img.Pix[off+1])*inv + 127) / 255)
	img.Pix[off+2] = uint8((uint32(c.B)*a + uint32(img.Pix[off+2])*inv + 127) / 255)
	img.Pix[off+3] = 255
}

func fillRect(img *image.RGBA, x0, y0, x1, y1 int, c color.NRGBA) {
	b := img.Bounds()
	if x0 < b.Min.X {
		x0 = b.Min.X
	}
	if y0 < b.Min.Y {
		y0 = b.Min.Y
	}
	if x1 > b.Max.X {
		x1 = b.Max.X
	}
	if y1 > b.Max.Y {
		y1 = b.Max.Y
	}
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			blendPixel(img, x, y, c)
		}
	}
}

func strokeRect(img *image.RGBA, x0, y0, x1, y1, width int, c color.NRGBA) {
	if width <= 0 || x1 <= x0 || y1 <= y0 {
		return
	}
	fillRect(img, x0, y0, x1, y0+width, c)
	fillRect(img, x0, y1-width, x1, y1, c)
	fillRect(img, x0, y0+width, x0+width, y1-width, c)
	fillRect(img, x1-width, y0+width, x1, y1-width, c)
}

func drawText(img *image.RGBA, x, y int, text string, c color.NRGBA) {
	cx := x
	for _, ch := range strings.ToUpper(text) {
		glyph, ok := font5x7[ch]
		if ok {
			for row := 0; row < 7; row++ {
				bits := glyph[row]
				for col := 0; col < 5; col++ {
					if (bits & (1 << (4 - col))) != 0 {
						blendPixel(img, cx+col, y+row, c)
					}
				}
			}
		}
		cx += 6
	}
}

func toRGBA(src image.Image) *image.RGBA {
	b := src.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(dst, dst.Bounds(), src, b.Min, draw.Src)
	return dst
}

func cropRGBA(src *image.RGBA, x0, y0, x1, y1 int) *image.RGBA {
	w, h := x1-x0, y1-y0
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(dst, dst.Bounds(), src, image.Pt(x0, y0), draw.Src)
	return dst
}

// Bilinear resizer (zero external dependencies; clean anti-aliased UI scaling)
func resizeRGBA(src *image.RGBA, nw, nh int) *image.RGBA {
	sw, sh := src.Bounds().Dx(), src.Bounds().Dy()
	if sw == nw && sh == nh {
		out := image.NewRGBA(image.Rect(0, 0, nw, nh))
		copy(out.Pix, src.Pix)
		return out
	}
	dst := image.NewRGBA(image.Rect(0, 0, nw, nh))
	scaleX := float64(sw) / float64(nw)
	scaleY := float64(sh) / float64(nh)
	for y := 0; y < nh; y++ {
		sy := (float64(y)+0.5)*scaleY - 0.5
		if sy < 0 {
			sy = 0
		}
		y0 := int(math.Floor(sy))
		y1 := y0 + 1
		if y0 >= sh-1 {
			y0 = sh - 1
			y1 = sh - 1
		}
		fy := sy - float64(y0)
		for x := 0; x < nw; x++ {
			sx := (float64(x)+0.5)*scaleX - 0.5
			if sx < 0 {
				sx = 0
			}
			x0 := int(math.Floor(sx))
			x1 := x0 + 1
			if x0 >= sw-1 {
				x0 = sw - 1
				x1 = sw - 1
			}
			fx := sx - float64(x0)

			o00 := src.PixOffset(x0, y0)
			o10 := src.PixOffset(x1, y0)
			o01 := src.PixOffset(x0, y1)
			o11 := src.PixOffset(x1, y1)
			doff := dst.PixOffset(x, y)
			for ch := 0; ch < 3; ch++ {
				top := float64(src.Pix[o00+ch])*(1-fx) + float64(src.Pix[o10+ch])*fx
				bot := float64(src.Pix[o01+ch])*(1-fx) + float64(src.Pix[o11+ch])*fx
				v := top*(1-fy) + bot*fy
				if v < 0 {
					v = 0
				} else if v > 255 {
					v = 255
				}
				dst.Pix[doff+ch] = uint8(v + 0.5)
			}
			dst.Pix[doff+3] = 255
		}
	}
	return dst
}

func draw8x8Grid(src *image.RGBA, opacity float64) (*image.RGBA, map[string][]int) {
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	copy(out.Pix, src.Pix)
	alpha := max(30, min(255, roundEven(opacity*255)))
	lineColor := color.NRGBA{239, 68, 68, uint8(alpha)}
	bgColor := color.NRGBA{15, 23, 42, 185}
	fgColor := color.NRGBA{248, 250, 252, 235}

	for c := 1; c < 8; c++ {
		x := roundEven(float64(c*w) / 8.0)
		fillRect(out, x, 0, x+1, h, lineColor)
	}
	for r := 1; r < 8; r++ {
		y := roundEven(float64(r*h) / 8.0)
		fillRect(out, 0, y, w, y+1, lineColor)
	}

	cells := make(map[string][]int, 64)
	for r := 0; r < 8; r++ {
		for c := 0; c < 8; c++ {
			cid := fmt.Sprintf("%c%d", 'A'+c, r+1)
			x0, y0 := roundEven(float64(c*w)/8.0), roundEven(float64(r*h)/8.0)
			x1, y1 := roundEven(float64((c+1)*w)/8.0), roundEven(float64((r+1)*h)/8.0)
			cells[cid] = []int{x0, y0, x1, y1}
			fillRect(out, x0+2, y0+2, x0+24, y0+15, bgColor)
			drawText(out, x0+5, y0+5, cid, fgColor)
		}
	}
	return out, cells
}

func loadImage(path string) (*image.RGBA, error) {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("image not found: %s", path)
		}
		return nil, err
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		return nil, err
	}
	return toRGBA(img), nil
}

func saveImage(path string, img *image.RGBA) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	ext := strings.ToLower(filepath.Ext(path))
	if ext == ".jpg" || ext == ".jpeg" {
		return jpeg.Encode(f, img, &jpeg.Options{Quality: 92})
	}
	return png.Encode(f, img)
}

func executeOverlay(opts overlayOpts) (map[string]any, error) {
	img, err := loadImage(opts.Image)
	if err != nil {
		return nil, err
	}
	w, h := img.Bounds().Dx(), img.Bounds().Dy()

	switch opts.Mode {
	case "coarse":
		opacity := 0.45
		if opts.Opacity != nil {
			opacity = *opts.Opacity
		}
		outImg, cells := draw8x8Grid(img, opacity)
		if err := saveImage(opts.Output, outImg); err != nil {
			return nil, err
		}
		return map[string]any{
			"mode": "coarse", "source": opts.Image, "output": opts.Output,
			"width": w, "height": h, "grid": "8x8", "cells": cells,
		}, nil

	case "fine":
		if opts.Cell == "" {
			return nil, fmt.Errorf("--cell (e.g. C4 or C4:D5) is required for --mode fine.")
		}
		opacity := 0.45
		if opts.Opacity != nil {
			opacity = *opts.Opacity
		}
		x0, y0, x1, y1, err := cellBoxPx(w, h, opts.Cell, 8, 8)
		if err != nil {
			return nil, err
		}
		crop := cropRGBA(img, x0, y0, x1, y1)
		cw, ch := crop.Bounds().Dx(), crop.Bounds().Dy()
		shortSide := max(64, opts.ShortSide)
		scale := float64(shortSide) / float64(min(cw, ch))
		nw := max(1, roundEven(float64(cw)*scale))
		nh := max(1, roundEven(float64(ch)*scale))
		resized := resizeRGBA(crop, nw, nh)
		outImg, _ := draw8x8Grid(resized, opacity)
		if err := saveImage(opts.Output, outImg); err != nil {
			return nil, err
		}
		subcells := make(map[string]any, 64)
		for r := 0; r < 8; r++ {
			for c := 0; c < 8; c++ {
				cid := fmt.Sprintf("%c%d", 'A'+c, r+1)
				res, _ := resolveCoarseFine(w, h, opts.Cell, cid)
				subcells[cid] = map[string]any{
					"orig_bbox":   res["target_bbox"],
					"orig_center": res["center"],
				}
			}
		}
		return map[string]any{
			"mode": "fine", "source": opts.Image, "output": opts.Output,
			"source_size": []int{w, h}, "coarse_cell": strings.ToUpper(opts.Cell),
			"crop_bbox": []int{x0, y0, x1, y1}, "resized_size": []int{nw, nh},
			"short_side": shortSide, "scale": roundFloat4(scale), "subcells": subcells,
		}, nil

	case "single":
		parts := strings.Split(strings.ToLower(opts.Size), "x")
		if len(parts) != 2 {
			return nil, fmt.Errorf("Invalid --size '%s'. Expected WxH (e.g. 1280x800).", opts.Size)
		}
		tw, err1 := strconv.Atoi(parts[0])
		th, err2 := strconv.Atoi(parts[1])
		if err1 != nil || err2 != nil || tw <= 0 || th <= 0 {
			return nil, fmt.Errorf("--size dimensions must be positive integers.")
		}
		scale := min(float64(tw)/float64(w), float64(th)/float64(h), 1.0)
		nw := max(1, roundEven(float64(w)*scale))
		nh := max(1, roundEven(float64(h)*scale))
		outImg := resizeRGBA(img, nw, nh)
		step := max(20, opts.Step)
		opacity := 0.30
		if opts.Opacity != nil {
			opacity = *opts.Opacity
		}
		opacity = max(0.10, min(0.90, opacity))
		warnings := make([]string, 0)
		if step < 50 || step > 100 {
			warnings = append(warnings, fmt.Sprintf("step=%dpx outside recommended 50-100px single-pass range.", step))
		}
		if opacity < 0.25 || opacity > 0.35 {
			warnings = append(warnings, fmt.Sprintf("opacity=%g outside recommended 0.25-0.35 range.", opacity))
		}
		alpha := uint8(roundEven(opacity * 255))
		lineCol := color.NRGBA{29, 78, 216, alpha}
		bgCol := color.NRGBA{15, 23, 42, 165}
		fgCol := color.NRGBA{248, 250, 252, 220}
		for x := step; x < nw; x += step {
			fillRect(outImg, x, 0, x+1, nh, lineCol)
			fillRect(outImg, x+2, 2, x+28, 14, bgCol)
			drawText(outImg, x+4, 4, strconv.Itoa(x), fgCol)
		}
		for y := step; y < nh; y += step {
			fillRect(outImg, 0, y, nw, y+1, lineCol)
			fillRect(outImg, 2, y+2, 28, y+14, bgCol)
			drawText(outImg, 4, y+4, strconv.Itoa(y), fgCol)
		}
		if err := saveImage(opts.Output, outImg); err != nil {
			return nil, err
		}
		return map[string]any{
			"mode": "single", "source": opts.Image, "output": opts.Output,
			"source_size": []int{w, h}, "output_size": []int{nw, nh},
			"scale": roundFloat4(scale), "step_px": step, "opacity": opacity, "warnings": warnings,
		}, nil

	case "som":
		if opts.Boxes == "" {
			return nil, fmt.Errorf("--boxes <boxes.json> is required for --mode som.")
		}
		rawBytes, err := os.ReadFile(opts.Boxes)
		if err != nil {
			return nil, err
		}
		var payload any
		if err := json.Unmarshal(rawBytes, &payload); err != nil {
			return nil, err
		}
		scaleX, scaleY := 1.0, 1.0
		var rawBoxes []any
		switch v := payload.(type) {
		case map[string]any:
			arr, ok := v["somBoxes"].([]any)
			if !ok {
				return nil, fmt.Errorf("boxes JSON must be a list of {id, x, y, w, h} objects (or dom_audit output).")
			}
			rawBoxes = arr
			if vp, ok := v["viewport"].(map[string]any); ok {
				if vw, ok := vp["width"].(float64); ok && vw > 0 {
					scaleX = float64(w) / vw
					scaleY = scaleX
				} else if dpr, ok := vp["devicePixelRatio"].(float64); ok && dpr > 0 {
					scaleX = dpr
					scaleY = dpr
				}
			}
		case []any:
			rawBoxes = v
		default:
			return nil, fmt.Errorf("boxes JSON must be a list of {id, x, y, w, h} objects (or dom_audit output).")
		}

		palette := [][3]uint8{
			{185, 28, 28},
			{29, 78, 216},
			{21, 128, 61},
			{180, 83, 9},
			{63, 63, 70},
			{15, 118, 110},
		}
		outImg := image.NewRGBA(image.Rect(0, 0, w, h))
		copy(outImg.Pix, img.Pix)
		drawn := make([]map[string]any, 0, len(rawBoxes))

		for idx, item := range rawBoxes {
			bm, ok := item.(map[string]any)
			if !ok {
				return nil, fmt.Errorf("box entry %d is not an object", idx)
			}
			fx, ok1 := bm["x"].(float64)
			fy, ok2 := bm["y"].(float64)
			fw, ok3 := bm["w"].(float64)
			fh, ok4 := bm["h"].(float64)
			if !ok1 || !ok2 || !ok3 || !ok4 {
				return nil, fmt.Errorf("box entry %d missing numeric x/y/w/h", idx)
			}
			x := roundEven(fx * scaleX)
			y := roundEven(fy * scaleY)
			bw := roundEven(fw * scaleX)
			bh := roundEven(fh * scaleY)
			if bw <= 0 || bh <= 0 {
				continue
			}
			var bid any = idx + 1
			if rawID, exists := bm["id"]; exists && rawID != nil {
				if fID, isNum := rawID.(float64); isNum && fID == math.Trunc(fID) {
					bid = int(fID)
				} else {
					bid = rawID
				}
			}
			rgb := palette[idx%len(palette)]
			strokeRect(outImg, x, y, x+bw, y+bh, 2, color.NRGBA{rgb[0], rgb[1], rgb[2], 230})
			tag := fmt.Sprintf("[%v]", bid)
			tw := max(20, len(tag)*6+6)
			th := 14
			tx := max(0, min(w-tw, x))
			ty := min(h-th, y)
			if y >= th {
				ty = max(0, y-th)
			}
			fillRect(outImg, tx, ty, tx+tw, ty+th, color.NRGBA{rgb[0], rgb[1], rgb[2], 235})
			drawText(outImg, tx+3, ty+4, tag, color.NRGBA{255, 255, 255, 255})
			drawn = append(drawn, map[string]any{
				"id":     bid,
				"center": map[string]int{"x": x + bw/2, "y": y + bh/2},
				"bbox":   []int{x, y, x + bw, y + bh},
			})
		}

		if err := saveImage(opts.Output, outImg); err != nil {
			return nil, err
		}
		return map[string]any{
			"mode": "som", "source": opts.Image, "output": opts.Output,
			"scale": []float64{roundFloat4(scaleX), roundFloat4(scaleY)},
			"count": len(drawn), "marks": drawn,
		}, nil

	default:
		return nil, fmt.Errorf("unsupported overlay mode: %s", opts.Mode)
	}
}
