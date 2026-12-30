package addonhost

import (
	"github.com/HuskerMinion/techo5/echod/pkg/addonapi"
	"github.com/HuskerMinion/techo5/echod/pkg/addonapi/serve"
)

// The barcode scan for add-ons (barcode1, pkg/addonapi/barcode.go): the scan page is the display's,
// which registers it here as it starts (SetBarcode), on a device that has one; who may put it up and
// when is the server's (serve/barcode.go).

// SetBarcode connects the add-ons' barcode scan to the display's scan page.
func (h *Host) SetBarcode(b serve.Barcode) { h.srv.SetBarcode(b) }

// BarcodeRead is what an add-on's scan read, or why it read nothing.
func (h *Host) BarcodeRead(id string, b addonapi.Barcode) { h.srv.BarcodeRead(id, b) }
