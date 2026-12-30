//go:build !dot && !spot

package display

import (
	"context"
	"errors"
	"image"
	"log/slog"
	"sync"
	"time"

	"github.com/HuskerMinion/techo5/echod/internal/feature/addonhost"
	"github.com/HuskerMinion/techo5/echod/internal/lib/safe"
	"github.com/HuskerMinion/techo5/echod/pkg/addonapi"
)

// The barcode scan for add-ons (barcode1): the scan page (qrscan_page.go), put up for an add-on that was
// asked to by a person (serve/barcode.go), and the code it reads told to it alone. The add-on never sees
// a frame.

// addonBarcodeRead tells the add-on what its scan read: a variable for tests.
var addonBarcodeRead = func(id string, b addonapi.Barcode) { addonhost.Get().BarcodeRead(id, b) }

// addonBarcode is the display's side of serve.Barcode.
type addonBarcode struct {
	d *Display

	mu     sync.Mutex
	cancel map[string]context.CancelFunc // the scan up for each add-on
}

// startAddonBarcode offers the scan page to the add-ons.
// It also gives the host the page's readers, for camera.barcode: a code read in an add-on's camera view.
func (d *Display) startAddonBarcode() {
	addonhost.Get().SetBarcode(&addonBarcode{d: d, cancel: map[string]context.CancelFunc{}})
	addonhost.Get().SetBarcodeReader(readBarcode)
}

// readBarcode reads a code of kind in img with the scan page's readers.
func readBarcode(kind string, img image.Image) (string, bool) {
	if kind == addonapi.BarcodeProduct {
		return eanRead(img)
	}
	return readQR(img)
}

// BarcodeScan puts the scan page up for the add-on id, reading a code of kind for d at most.
func (b *addonBarcode) BarcodeScan(id, kind string, d time.Duration) error {
	q, err := b.d.beginQRScan(d, false, kind == addonapi.BarcodeProduct)
	if err != nil {
		return addonapi.Errorf(addonapi.CodeBusy, "a scan is on the screen already")
	}
	ctx, cancel := context.WithCancel(context.Background())
	b.mu.Lock()
	b.cancel[id] = cancel
	b.mu.Unlock()
	slog.Info("qr scan: for an add-on", "addon", id, "kind", kind)
	safe.Go("addon barcode scan", func() {
		defer func() {
			b.mu.Lock()
			delete(b.cancel, id)
			b.mu.Unlock()
			cancel()
		}()
		code, err := b.d.runQRScan(ctx, q, d)
		read := addonapi.Barcode{Kind: kind, Code: code}
		switch {
		case err == nil:
		case !errors.Is(err, ErrNothingScanned):
			read.Why = addonapi.BarcodeWhyUnavailable
		case ctx.Err() == nil && !time.Now().Before(q.until):
			read.Why = addonapi.BarcodeWhyTime
		default:
			read.Why = addonapi.BarcodeWhyCanceled
		}
		addonBarcodeRead(id, read)
	})
	return nil
}

// BarcodeCancel takes the add-on's scan page down, if it is up.
func (b *addonBarcode) BarcodeCancel(id string) {
	b.mu.Lock()
	cancel := b.cancel[id]
	b.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}
