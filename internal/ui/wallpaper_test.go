package ui

import (
	"image/color"
	"math"
	"testing"
)

func TestDoodleLayout(t *testing.T) {
	items := doodleLayout()
	if len(items) < 100 {
		t.Fatalf("only %d doodles on the tile", len(items))
	}
	kinds := map[doodleKind]int{}
	for i, a := range items {
		kinds[a.kind]++
		if a.x < 0 || a.x > doodleTile || a.y < 0 || a.y > doodleTile {
			t.Errorf("%d: at (%v, %v) outside tile", i, a.x, a.y)
		}
		for j := 0; j < i; j++ {
			b := items[j]
			dx := math.Abs(float64(a.x - b.x))
			dy := math.Abs(float64(a.y - b.y))
			dx = math.Min(dx, doodleTile-dx)
			dy = math.Min(dy, doodleTile-dy)
			if d := float32(math.Hypot(dx, dy)); d < a.r+b.r+doodleGap-1e-3 {
				t.Errorf("%d and %d overlap: gap %v", j, i, d-a.r-b.r)
			}
		}
	}
	for _, k := range []doodleKind{doodleGlyph, doodleRing, doodleDot, doodleSparkle} {
		if kinds[k] == 0 {
			t.Errorf("no item of kind %d", k)
		}
	}
}

func TestRenderDoodlesAndCorners(t *testing.T) {
	img := renderDoodles(160, 160, 0.5, color.NRGBA{R: 0xff, A: 0xff})
	var clear, drawn int
	for i := 3; i < len(img.Pix); i += 4 {
		if img.Pix[i] == 0 {
			clear++
		} else {
			drawn++
		}
	}
	if clear == 0 || drawn == 0 {
		t.Fatalf("doodles: clear %d, drawn %d", clear, drawn)
	}
	roundCorners(img, 20)
	if a := img.RGBAAt(0, 0).A; a != 0 {
		t.Fatalf("corner alpha %d after rounding", a)
	}
	if a := img.RGBAAt(80, 80).A; a != 0 && a != 0xff {
		t.Fatalf("center alpha %d", a)
	}
}
