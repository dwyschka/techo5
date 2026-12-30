package addonapi

import "context"

// A barcode scan (barcode1): an add-on granted barcode.scan may put the device's own scan page up, which
// shows the camera with a Cancel button and reads the first code held up to it, and is told the code.
// It never sees a picture: the camera's frames stay in the daemon. Putting the page up is in answer to a
// person, as camera.open is (a tap on the add-on's card or page, its command, the assistant).
//
// The page stays up for seconds, so barcode.scan only starts it: what it read, or why it read nothing,
// comes as a barcode event. The Shows only: the Spot and the Dots answer unavailable.

// LevelBarcode1 is the catalog requires level for the barcode scan (barcode.scan).
const LevelBarcode1 = "barcode1"

// CapBarcodeScan ("barcode1") lets an add-on open the device's scan page and be told the code it reads.
const CapBarcodeScan = "barcode.scan"

// Barcode scan op and event, with the barcode.scan capability.
const (
	OpBarcodeScan = "barcode.scan"
	EventBarcode  = "barcode"
)

// What a scan reads (BarcodeScan.Kind): a product's barcode (EAN-13, EAN-8 or UPC-A, the last as the
// EAN-13 it is, with a leading 0), or a QR code.
const (
	BarcodeProduct = "product"
	BarcodeQR      = "qr"
)

// MinBarcodeSeconds and MaxBarcodeSeconds are what barcode.scan's seconds may be; DefaultBarcodeSeconds
// is what none means.
const (
	MinBarcodeSeconds     = 5
	MaxBarcodeSeconds     = 60
	DefaultBarcodeSeconds = 25
)

// Barcode.Why values: why a scan read nothing.
const (
	BarcodeWhyCanceled    = "canceled"    // somebody pressed Cancel, or something took the screen
	BarcodeWhyTime        = "time"        // the seconds ran out
	BarcodeWhyUnavailable = "unavailable" // the camera is muted, covered or would not start
)

// BarcodeScan is the arguments to barcode.scan: what to read, and for how many seconds at most (0 is
// DefaultBarcodeSeconds).
type BarcodeScan struct {
	Kind    string `json:"kind"`
	Seconds int    `json:"seconds,omitempty"`
}

// Barcode is the data of a barcode event: the code read, of the kind asked for, or none and why
// (BarcodeWhy*).
type Barcode struct {
	Kind string `json:"kind"`
	Code string `json:"code,omitempty"`
	Why  string `json:"why,omitempty"`
}

// ScanBarcode puts the device's scan page up for a code of kind, for seconds at most (0 for
// DefaultBarcodeSeconds), with the barcode.scan capability (barcode1). It answers at once; what was read
// comes as a barcode event. busy when nobody asked just now, or a scan, a call or a held screen has the
// screen; unavailable on a device without a camera.
func (c *Client) ScanBarcode(ctx context.Context, kind string, seconds int) error {
	return c.Call(ctx, OpBarcodeScan, BarcodeScan{Kind: kind, Seconds: seconds}, nil)
}
