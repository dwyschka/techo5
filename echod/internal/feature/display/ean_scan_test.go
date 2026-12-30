//go:build !dot && !spot

package display

import (
	"image"
	"image/color"
	"testing"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/oned"
)

// barcodePicture is code drawn as format, scale pixels a module, on a white picture with a margin, as
// the camera's RGBA frames are; turned a quarter when upright.
func barcodePicture(t *testing.T, code string, format gozxing.BarcodeFormat, upright bool) *image.RGBA {
	t.Helper()
	var w gozxing.Writer
	switch format {
	case gozxing.BarcodeFormat_EAN_13:
		w = oned.NewEAN13Writer()
	case gozxing.BarcodeFormat_EAN_8:
		w = oned.NewEAN8Writer()
	case gozxing.BarcodeFormat_UPC_A:
		w = oned.NewUPCAWriter()
	}
	bits, err := w.Encode(code, format, 380, 160, nil)
	if err != nil {
		t.Fatal(err)
	}
	bw, bh := bits.GetWidth(), bits.GetHeight()
	const margin = 40
	W, H := bw+2*margin, bh+2*margin
	if upright {
		W, H = H, W
	}
	img := image.NewRGBA(image.Rect(0, 0, W, H))
	for y := range H {
		for x := range W {
			img.Set(x, y, color.White)
		}
	}
	for y := range bh {
		for x := range bw {
			if !bits.Get(x, y) {
				continue
			}
			px, py := x+margin, y+margin
			if upright {
				px, py = y+margin, x+margin
			}
			img.Set(px, py, color.Black)
		}
	}
	return img
}

func TestReadEAN(t *testing.T) {
	cases := []struct {
		name    string
		code    string
		format  gozxing.BarcodeFormat
		upright bool
		want    string
	}{
		{"EAN-13", "4006381333931", gozxing.BarcodeFormat_EAN_13, false, "4006381333931"},
		{"EAN-13 upright", "4006381333931", gozxing.BarcodeFormat_EAN_13, true, "4006381333931"},
		{"EAN-8", "96385074", gozxing.BarcodeFormat_EAN_8, false, "96385074"},
		{"UPC-A as EAN-13", "036000291452", gozxing.BarcodeFormat_UPC_A, false, "0036000291452"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, ok := readEAN(barcodePicture(t, c.code, c.format, c.upright))
			if !ok || got != c.want {
				t.Errorf("read %q %v, want %q", got, ok, c.want)
			}
		})
	}
}

func TestReadEANFindsNothingInABlankPicture(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 320, 240))
	for i := range img.Pix {
		img.Pix[i] = 0xFF
	}
	if code, ok := readEAN(img); ok {
		t.Errorf("read %q from nothing", code)
	}
}

func TestTurnGray(t *testing.T) {
	// 3 wide, 2 high: 1 2 3 / 4 5 6, turned clockwise: 4 1 / 5 2 / 6 3.
	got, w, h := turnGray([]byte{1, 2, 3, 4, 5, 6}, 3, 2)
	want := []byte{4, 1, 5, 2, 6, 3}
	if w != 2 || h != 3 || string(got) != string(want) {
		t.Errorf("%v %dx%d, want %v 2x3", got, w, h, want)
	}
}
