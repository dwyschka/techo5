//go:build !dot && !spot && !panel

package camera

import "testing"

// identityLUTs maps the 11-bit scale straight to 8 bits, so a test reads what the demosaic made.
func identityLUTs() *[3][2048]uint8 {
	var l [3][2048]uint8
	for ch := range l {
		for v := range l[ch] {
			l[ch][v] = uint8(min(v>>3, 255))
		}
	}
	return &l
}

// mosaic is a gray picture as the sensor sees it: every sample the gray at its column.
func mosaic(w, h int, gray func(x int) uint16) []uint16 {
	px := make([]uint16, w*h)
	for y := range h {
		for x := range w {
			px[y*w+x] = gray(x)
		}
	}
	return px
}

func develop(dev func([]uint8, []uint16, int, int, int, int, *[3][2048]uint8), px []uint16, w, h, y int) []uint8 {
	out := make([]uint8, w*4)
	dev(out, px, 0, w, h, y, identityLUTs())
	return out
}

// A flat field comes out as it went in, to the edges, in both kinds of row.
func TestSharpDevelopKeepsAFlatField(t *testing.T) {
	const w, h = 16, 8
	px := mosaic(w, h, func(int) uint16 { return 600 })
	for _, y := range []int{0, 1, 4, 7} {
		out := develop(developRowSharp, px, w, h, y)
		for x := range w {
			if r, g, b := out[4*x], out[4*x+1], out[4*x+2]; r != 150 || g != 150 || b != 150 {
				t.Fatalf("row %d, pixel %d: %d %d %d, want 150", y, x, r, g, b)
			}
		}
	}
}

// A hard black-to-white edge in a gray picture keeps its colors gray and spreads over fewer pixels than
// the bilinear one: the bars of a code.
func TestSharpDevelopKeepsAnEdge(t *testing.T) {
	const w, h = 32, 8
	px := mosaic(w, h, func(x int) uint16 {
		if x < 15 {
			return 80
		}
		return 900
	})
	smear := func(dev func([]uint8, []uint16, int, int, int, int, *[3][2048]uint8)) (worst int) {
		for _, y := range []int{2, 3} {
			out := develop(dev, px, w, h, y)
			for x := 10; x < 20; x++ {
				r, g, b := int(out[4*x]), int(out[4*x+1]), int(out[4*x+2])
				// Far from both sides is the smear: how far the pixel is from the black or white it belongs to.
				want := 20
				if x >= 15 {
					want = 225
				}
				for _, v := range []int{r, g, b} {
					worst = max(worst, abs(v-want))
				}
			}
		}
		return worst
	}
	sharp, soft := smear(developRowSharp), smear(bilinearRow)
	if sharp >= soft {
		t.Errorf("the edge smears by %d, the bilinear one by %d", sharp, soft)
	}
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func BenchmarkSharpDevelop(b *testing.B) {
	const w, h = 1280, 720
	px := mosaic(w, h, func(x int) uint16 { return uint16(x % 1024) })
	out := make([]uint8, w*4)
	luts := identityLUTs()
	for b.Loop() {
		for y := range h {
			developRowSharp(out, px, 0, w, h, y, luts)
		}
	}
}

func BenchmarkBilinearDevelop(b *testing.B) {
	const w, h = 1280, 720
	px := mosaic(w, h, func(x int) uint16 { return uint16(x % 1024) })
	out := make([]uint8, w*4)
	luts := identityLUTs()
	for b.Loop() {
		for y := range h {
			bilinearRow(out, px, 0, w, h, y, luts)
		}
	}
}

// bilinearRow is one row of Full as it was before developRowSharp, bilinear: the pixel and its neighbors in the rows above and below (mirrored at
// the edges, row 1 standing for row -1 and the next-to-last for the one past the end), and the same
// for columns. px holds rows from lo on.
func bilinearRow(out []uint8, px []uint16, lo, w, h, y int, luts *[3][2048]uint8) {
	ym, yp := y-1, y+1
	if ym < 0 {
		ym = 1
	}
	if yp >= h {
		yp = h - 2
	}
	ym, y0, yp := ym-lo, y-lo, yp-lo
	up, cur, dn := px[ym*w:ym*w+w], px[y0*w:y0*w+w], px[yp*w:yp*w+w]
	swap := sensor.blueFirst
	lr, lg, lb := &luts[0], &luts[1], &luts[2]
	put := func(x int, r, g, b uint32) {
		if swap {
			r, b = b, r
		}
		// The tables run on the 11-bit scale of a summed green pair; single samples double up.
		j := x * 4
		out[j] = lr[r<<1]
		out[j+1] = lg[g<<1]
		out[j+2] = lb[b<<1]
		out[j+3] = 255
	}
	for x := 0; x < w; x += 2 {
		xm, xp, xpp := x-1, x+1, x+2
		if xm < 0 {
			xm = 1
		}
		if xpp >= w {
			xpp = w - 2
		}
		c0, c1 := uint32(cur[x]), uint32(cur[xp])
		l0, r1 := uint32(cur[xm]), uint32(cur[xpp])
		u0, u1, d0, d1 := uint32(up[x]), uint32(up[xp]), uint32(dn[x]), uint32(dn[xp])
		um, dm, upp, dpp := uint32(up[xm]), uint32(dn[xm]), uint32(up[xpp]), uint32(dn[xpp])
		if y&1 == 0 {
			// A red row: red at x, green at x+1.
			put(x, c0, (l0+c1+u0+d0)/4, (um+u1+dm+d1)/4)
			put(xp, (c0+r1)/2, c1, (u1+d1)/2)
		} else {
			// A blue row: green at x, blue at x+1.
			put(x, (u0+d0)/2, c0, (l0+c1)/2)
			put(xp, (u0+upp+d0+dpp)/4, (c0+r1+u1+d1)/4, c1)
		}
	}
}
