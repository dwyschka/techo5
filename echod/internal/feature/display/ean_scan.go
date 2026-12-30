//go:build !dot && !spot

package display

import (
	"image"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/oned"
)

// The barcode on a product, for ScanEAN: what the food scale's page scans after a weighing.

// eanRead is what ScanEAN reads frames with; a variable so that a test can stand in its own.
var eanRead = readEAN

// eanFormats are the barcodes on food: EAN-13 in Europe, EAN-8 on small packs, UPC-A on imports.
var eanFormats = []gozxing.BarcodeFormat{
	gozxing.BarcodeFormat_EAN_13, gozxing.BarcodeFormat_EAN_8, gozxing.BarcodeFormat_UPC_A,
}

// readEAN is the number in the product barcode in img, if it has one. A barcode is read along rows,
// so a picture that has none across is read again turned a quarter, for a pack held upright; and each
// is tried averaged down to half too, as readQR does, for a code held close whose bars the sensor's
// grain breaks up.
func readEAN(img image.Image) (string, bool) {
	gray, w, h, ok := grayLevels(img)
	if !ok {
		return decodeEAN(gozxing.NewLuminanceSourceFromImage(img))
	}
	for _, k := range []int{1, 2} {
		g, gw, gh := shrinkGray(gray, w, h, k)
		for _, turn := range []bool{false, true} {
			pix, pw, ph := g, gw, gh
			if turn {
				pix, pw, ph = turnGray(g, gw, gh)
			}
			src, err := gozxing.NewPlanarYUVLuminanceSource(pix, pw, ph, 0, 0, pw, ph, false)
			if err != nil {
				continue
			}
			if code, ok := decodeEAN(src); ok {
				return code, true
			}
		}
	}
	return "", false
}

func decodeEAN(src gozxing.LuminanceSource) (string, bool) {
	bmp, err := gozxing.NewBinaryBitmap(gozxing.NewHybridBinarizer(src))
	if err != nil {
		return "", false
	}
	hints := map[gozxing.DecodeHintType]interface{}{
		gozxing.DecodeHintType_TRY_HARDER:       true,
		gozxing.DecodeHintType_POSSIBLE_FORMATS: eanFormats,
	}
	res, err := oned.NewMultiFormatUPCEANReader(hints).Decode(bmp, hints)
	if err != nil || res.GetText() == "" {
		return "", false
	}
	code := res.GetText()
	if res.GetBarcodeFormat() == gozxing.BarcodeFormat_UPC_A && len(code) == 12 {
		code = "0" + code
	}
	return code, true
}

// turnGray is gray (w by h) turned a quarter clockwise: h by w.
func turnGray(gray []byte, w, h int) ([]byte, int, int) {
	out := make([]byte, w*h)
	for y := range h {
		for x := range w {
			out[x*h+(h-1-y)] = gray[y*w+x]
		}
	}
	return out, h, w
}
