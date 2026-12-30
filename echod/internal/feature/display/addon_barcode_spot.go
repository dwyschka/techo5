//go:build spot

package display

// startAddonBarcode offers nothing on the Spot, which has no scan page: barcode.scan answers unavailable.
func (d *Display) startAddonBarcode() {}
