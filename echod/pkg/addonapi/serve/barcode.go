package serve

import (
	"time"

	"github.com/HuskerMinion/techo5/echod/pkg/addonapi"
)

// The barcode scan (barcode1, addonapi/barcode.go): who may put the scan page up and when. The page, the
// camera and the reading are the device's (Barcode); only the code reaches the add-on. A device without
// a camera never registers one and answers barcode.scan unavailable.

// Barcode is the device's side of the barcode scan. Its methods are called outside the server's lock.
type Barcode interface {
	// BarcodeScan puts the scan page up for the add-on, reading a code of kind for d at most. It returns
	// once the page is up, or why it cannot be (busy when a scan or something else has the screen); what
	// it read, or why nothing, is told with Server.BarcodeRead.
	BarcodeScan(id, kind string, d time.Duration) error
	// BarcodeCancel takes the add-on's scan page down, if it is up.
	BarcodeCancel(id string)
}

var errNoBarcode = addonapi.Errorf(addonapi.CodeUnavailable, "this device has no camera to scan with")

// SetBarcode connects the server to the device's scan page. Passing nil detaches it.
func (s *Server) SetBarcode(b Barcode) {
	s.mu.Lock()
	s.barcode = b
	s.mu.Unlock()
}

func (s *Server) barcodeSink() Barcode {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.barcode
}

// BarcodeRead is what the add-on's scan read, or why it read nothing: sent to it as a barcode event.
func (s *Server) BarcodeRead(id string, b addonapi.Barcode) {
	s.mu.Lock()
	a := s.addons[id]
	if a != nil {
		a.scanning = false
	}
	s.mu.Unlock()
	if g, ok := s.Grant(id); ok && g.Has(addonapi.CapBarcodeScan) {
		s.Emit(id, addonapi.EventBarcode, b)
	}
}

// barcodeDrop takes the add-on's scan page down as its last connection goes, or as it stops.
func (s *Server) barcodeDrop(a *addon) {
	s.mu.Lock()
	scanning := a.scanning
	a.scanning = false
	s.mu.Unlock()
	if sink := s.barcodeSink(); sink != nil && scanning {
		sink.BarcodeCancel(a.grant.ID)
	}
}

// barcodeOp answers barcode.scan. Like camera.open, it is in answer to a person: the same ask allows one
// of them, and is used up by it.
func (s *Server) barcodeOp(a *addon, req addonapi.Request) (any, error) {
	var scan addonapi.BarcodeScan
	if err := args(req, &scan); err != nil {
		return nil, err
	}
	switch {
	case scan.Kind != addonapi.BarcodeProduct && scan.Kind != addonapi.BarcodeQR:
		return nil, bad("barcode.scan reads %q or %q", addonapi.BarcodeProduct, addonapi.BarcodeQR)
	case scan.Seconds != 0 && (scan.Seconds < addonapi.MinBarcodeSeconds || scan.Seconds > addonapi.MaxBarcodeSeconds):
		return nil, bad("barcode.scan's seconds are %d to %d, or left out for %d",
			addonapi.MinBarcodeSeconds, addonapi.MaxBarcodeSeconds, addonapi.DefaultBarcodeSeconds)
	}
	sink := s.barcodeSink()
	if sink == nil {
		return nil, errNoBarcode
	}
	seconds := scan.Seconds
	if seconds == 0 {
		seconds = addonapi.DefaultBarcodeSeconds
	}
	inVoice := s.voiceActive()
	s.mu.Lock()
	now := s.Now()
	if !a.barcodeScans.take(now) {
		s.mu.Unlock()
		s.strike(a)
		return nil, addonapi.Errorf(addonapi.CodeRateLimited, "barcode.scan %d at once, then once every %v",
			addonapi.CameraOpenBurst, addonapi.CameraOpenEvery)
	}
	if err := s.cameraHiddenLocked(); err != nil {
		s.mu.Unlock()
		return nil, err
	}
	if a.scanning {
		s.mu.Unlock()
		return nil, addonapi.Errorf(addonapi.CodeBusy, "the add-on's scan is up already")
	}
	if !a.screen.cameraAskedOpen(now, inVoice) {
		s.mu.Unlock()
		return nil, addonapi.Errorf(addonapi.CodeBusy, "nobody asked: barcode.scan answers a tap on the add-on's card or page, its command or the assistant")
	}
	askedAt, askedInVoice := a.screen.cameraAskedAt, a.screen.cameraAskedInVoice
	a.screen.cameraAsked(time.Time{}, false)
	a.scanning = true
	s.mu.Unlock()
	if err := sink.BarcodeScan(a.grant.ID, scan.Kind, time.Duration(seconds)*time.Second); err != nil {
		s.mu.Lock()
		a.scanning = false
		if a.screen.cameraAskedAt.IsZero() {
			a.screen.cameraAsked(askedAt, askedInVoice) // nothing went up for it
		}
		s.mu.Unlock()
		return nil, err
	}
	return nil, nil
}
