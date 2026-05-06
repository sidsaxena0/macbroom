// make-icon — generate a 1024×1024 app icon as PNG.
//
//   - Always renders a rounded-square gradient background (sky → violet).
//   - If env var OVERLAY points to a PNG, composites it centered on top.
//     The overlay is *not* resized here; pre-scale it with sips before piping.
//   - Without OVERLAY, draws procedural sparkles instead.
//
// Output goes to stdout; the Makefile pipes it into the iconset.
package main

import (
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
)

const (
	canvas  = 1024
	cornerR = 224.0
)

var (
	gStart = color.RGBA{0x0e, 0xa5, 0xe9, 0xff} // sky-500
	gEnd   = color.RGBA{0x8b, 0x5c, 0xf6, 0xff} // violet-500
)

func main() {
	img := image.NewRGBA(image.Rect(0, 0, canvas, canvas))
	drawRoundedGradient(img)

	if path := os.Getenv("OVERLAY"); path != "" {
		if overlay, err := loadPNG(path); err == nil {
			compositeCentered(img, overlay)
		} else {
			drawSparkles(img)
		}
	} else {
		drawSparkles(img)
	}

	if err := png.Encode(os.Stdout, img); err != nil {
		panic(err)
	}
}

// ── background ──────────────────────────────────────────────────────────────

func drawRoundedGradient(img *image.RGBA) {
	for y := 0; y < canvas; y++ {
		for x := 0; x < canvas; x++ {
			if !insideRoundedRect(x, y, canvas, canvas, cornerR) {
				img.Set(x, y, color.RGBA{0, 0, 0, 0})
				continue
			}
			t := (float64(x) + float64(y)) / (2 * float64(canvas))
			img.Set(x, y, lerpRGBA(gStart, gEnd, t))
		}
	}
}

// ── overlay compositor ──────────────────────────────────────────────────────

func loadPNG(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return png.Decode(f)
}

func compositeCentered(dst *image.RGBA, src image.Image) {
	sb := src.Bounds()
	ox := (canvas - sb.Dx()) / 2
	oy := (canvas - sb.Dy()) / 2
	r := image.Rect(ox, oy, ox+sb.Dx(), oy+sb.Dy())
	draw.Draw(dst, r, src, sb.Min, draw.Over)
}

// ── procedural fallback (no overlay) ────────────────────────────────────────

func drawSparkles(img *image.RGBA) {
	drawSparkle(img, canvas/2, canvas/2, 360, color.RGBA{255, 255, 255, 255})
	drawSparkle(img, canvas/2-260, canvas/2-280, 120, color.RGBA{255, 255, 255, 220})
	drawSparkle(img, canvas/2+250, canvas/2+260, 100, color.RGBA{255, 255, 255, 200})
}

func drawSparkle(img *image.RGBA, cx, cy, R int, c color.RGBA) {
	rOuter := float64(R)
	rInner := rOuter * 0.36 * 0.55
	pts := make([][2]float64, 0, 8)
	for i := 0; i < 8; i++ {
		angle := float64(i)*math.Pi/4 - math.Pi/2
		r := rOuter
		if i%2 == 1 {
			r = rInner
		}
		pts = append(pts, [2]float64{
			float64(cx) + r*math.Cos(angle),
			float64(cy) + r*math.Sin(angle),
		})
	}
	bbox := R + 2
	for y := cy - bbox; y <= cy+bbox; y++ {
		if y < 0 || y >= canvas {
			continue
		}
		for x := cx - bbox; x <= cx+bbox; x++ {
			if x < 0 || x >= canvas {
				continue
			}
			if pointInPolygon(float64(x)+0.5, float64(y)+0.5, pts) {
				img.Set(x, y, c)
			}
		}
	}
}

// ── helpers ─────────────────────────────────────────────────────────────────

func insideRoundedRect(x, y, w, h int, r float64) bool {
	fx, fy, fw, fh := float64(x), float64(y), float64(w), float64(h)
	if fx >= r && fx <= fw-r {
		return true
	}
	if fy >= r && fy <= fh-r {
		return true
	}
	cx, cy := r, r
	if fx > fw-r {
		cx = fw - r
	}
	if fy > fh-r {
		cy = fh - r
	}
	dx, dy := fx-cx, fy-cy
	return dx*dx+dy*dy <= r*r
}

func lerpRGBA(a, b color.RGBA, t float64) color.RGBA {
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}
	return color.RGBA{
		R: uint8(float64(a.R) + (float64(b.R)-float64(a.R))*t),
		G: uint8(float64(a.G) + (float64(b.G)-float64(a.G))*t),
		B: uint8(float64(a.B) + (float64(b.B)-float64(a.B))*t),
		A: 255,
	}
}

func pointInPolygon(x, y float64, poly [][2]float64) bool {
	inside := false
	n := len(poly)
	j := n - 1
	for i := 0; i < n; i++ {
		xi, yi := poly[i][0], poly[i][1]
		xj, yj := poly[j][0], poly[j][1]
		if (yi > y) != (yj > y) && x < (xj-xi)*(y-yi)/(yj-yi)+xi {
			inside = !inside
		}
		j = i
	}
	return inside
}
