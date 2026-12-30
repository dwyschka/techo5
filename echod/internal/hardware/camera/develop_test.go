//go:build !dot && !spot && !panel

package camera

import (
	"bytes"
	"image"
	"math"
	"math/rand"
	"testing"
)

// fullReference is Full a pixel at a time: Malvar, He and Cutler's filters as the paper gives them, in
// eighths, the edges mirrored. It holds the banded Full to them.
func fullReference(f *Frame) *image.RGBA {
	g := streamed()
	w, h := g.w, g.h
	px := make([]uint16, w*h)
	for y := 0; y < h; y++ {
		unpackLine(f.raw[y*g.bpl:(y+1)*g.bpl], px[y*w:(y+1)*w])
	}
	at := func(x, y int) float64 {
		if x < 0 {
			x = -x
		} else if x >= w {
			x = 2*(w-1) - x
		}
		if y < 0 {
			y = -y
		} else if y >= h {
			y = 2*(h-1) - y
		}
		return float64(px[y*w+x])
	}
	// The paper's kernels: a weight for the pixel, its four beside, four diagonal, and the four two away,
	// split by direction where it matters.
	cross := func(x, y int) float64 { // green at red or blue
		return (4*at(x, y) + 2*(at(x-1, y)+at(x+1, y)+at(x, y-1)+at(x, y+1)) -
			(at(x-2, y) + at(x+2, y) + at(x, y-2) + at(x, y+2))) / 8
	}
	diagonal := func(x, y int) float64 { // red at blue, blue at red
		return (6*at(x, y) + 2*(at(x-1, y-1)+at(x+1, y-1)+at(x-1, y+1)+at(x+1, y+1)) -
			1.5*(at(x-2, y)+at(x+2, y)+at(x, y-2)+at(x, y+2))) / 8
	}
	beside := func(x, y int) float64 { // at green, the color left and right of it
		return (5*at(x, y) + 4*(at(x-1, y)+at(x+1, y)) - (at(x-2, y) + at(x+2, y)) -
			(at(x-1, y-1) + at(x+1, y-1) + at(x-1, y+1) + at(x+1, y+1)) + 0.5*(at(x, y-2)+at(x, y+2))) / 8
	}
	above := func(x, y int) float64 { // at green, the color above and below it
		return (5*at(x, y) + 4*(at(x, y-1)+at(x, y+1)) - (at(x, y-2) + at(x, y+2)) -
			(at(x-1, y-1) + at(x+1, y-1) + at(x-1, y+1) + at(x+1, y+1)) + 0.5*(at(x-2, y)+at(x+2, y))) / 8
	}
	clip := func(v float64) uint32 { return uint32(min(max(math.Floor(v*16)/16, 0), 1023)) }
	luts := f.level().tables()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var r, g, b uint32
			c := uint32(at(x, y))
			switch (y&1)<<1 | x&1 {
			case 0:
				r, g, b = c, clip(cross(x, y)), clip(diagonal(x, y))
			case 1:
				r, g, b = clip(beside(x, y)), c, clip(above(x, y))
			case 2:
				r, g, b = clip(above(x, y)), c, clip(beside(x, y))
			default:
				r, g, b = clip(diagonal(x, y)), clip(cross(x, y)), c
			}
			if sensor.blueFirst {
				r, b = b, r
			}
			j := (y*w + x) * 4
			img.Pix[j] = luts[0][r<<1]
			img.Pix[j+1] = luts[1][g<<1]
			img.Pix[j+2] = luts[2][b<<1]
			img.Pix[j+3] = 255
		}
	}
	return img
}

// The banded Full gives exactly the reference's pixels, for either Bayer order.
func TestFullMatchesTheReference(t *testing.T) {
	saved := sensor
	defer func() { sensor = saved }()
	for _, blue := range []bool{false, true} {
		sensor.blueFirst = blue
		g := streamed()
		raw := make([]byte, g.bpl*g.h)
		rand.New(rand.NewSource(7)).Read(raw)
		got := (&Frame{raw: raw}).Full()
		want := fullReference(&Frame{raw: raw})
		if !bytes.Equal(got.Pix, want.Pix) {
			t.Fatalf("blueFirst=%v: the fast Full differs from the reference", blue)
		}
	}
}

// FullYUYV is Full's picture in YUYV, whether Full has developed the frame already or not.
func TestFullYUYVIsFullsPicture(t *testing.T) {
	g := streamed()
	raw := make([]byte, g.bpl*g.h)
	rand.New(rand.NewSource(11)).Read(raw)
	img := (&Frame{raw: raw}).Full()
	want := make([]byte, g.w*g.h*2)
	for y := range g.h {
		rgbaToYUYV(want[y*g.w*2:(y+1)*g.w*2], img.Pix[y*img.Stride:])
	}
	fresh := make([]byte, len(want))
	if !(&Frame{raw: raw}).FullYUYV(fresh) || !bytes.Equal(fresh, want) {
		t.Error("FullYUYV of a frame not developed yet is not Full's picture")
	}
	developed := &Frame{raw: raw}
	developed.Full()
	again := make([]byte, len(want))
	if !developed.FullYUYV(again) || !bytes.Equal(again, want) {
		t.Error("FullYUYV of a frame Full developed is not its picture")
	}
	if (&Frame{raw: raw}).FullYUYV(make([]byte, len(want)-1)) {
		t.Error("FullYUYV took a buffer too small")
	}
}

// YUYV of known colors: white, black, red and blue, full-range BT.601.
func TestRGBAToYUYV(t *testing.T) {
	out := make([]byte, 8)
	rgbaToYUYV(out, []uint8{255, 255, 255, 255, 0, 0, 0, 255, 255, 0, 0, 255, 0, 0, 255, 255})
	// The pairs are white with black, red with blue: luma each, chroma their average.
	want := []byte{255, 128, 0, 128, 76, 170, 29, 181}
	for i := range want {
		if d := int(out[i]) - int(want[i]); d < -1 || d > 1 {
			t.Fatalf("YUYV %v, want %v", out, want)
		}
	}
}
