package serve

import (
	"encoding/json"
	"sync"
	"testing"
	"time"

	"github.com/HuskerMinion/techo5/echod/pkg/addonapi"
)

// fakeBarcode is a scan page that records what was asked of it.
type fakeBarcode struct {
	mu       sync.Mutex
	scans    []string
	lasted   []time.Duration
	canceled int
}

func (f *fakeBarcode) BarcodeScan(_, kind string, d time.Duration) error {
	f.mu.Lock()
	f.scans, f.lasted = append(f.scans, kind), append(f.lasted, d)
	f.mu.Unlock()
	return nil
}

func (f *fakeBarcode) BarcodeCancel(string) {
	f.mu.Lock()
	f.canceled++
	f.mu.Unlock()
}

func (f *fakeBarcode) cancels() int { f.mu.Lock(); defer f.mu.Unlock(); return f.canceled }

// Without barcode.scan the op is denied, and without a scan page (a Dot, the Spot) it is unavailable.
func TestBarcodeNeedsCapabilityAndPage(t *testing.T) {
	for _, c := range []struct {
		caps []string
		sink bool
		want string
	}{
		{[]string{addonapi.CapScreen}, true, addonapi.CodeDenied},
		{[]string{addonapi.CapBarcodeScan}, false, addonapi.CodeUnavailable},
	} {
		r := newRig(t, func(dir string) Grant { g := everything(dir); g.Caps = c.caps; return g })
		if c.sink {
			r.s.SetBarcode(&fakeBarcode{})
		}
		r.s.Asked("meals")
		if err := r.dial().ScanBarcode(ctx(t), addonapi.BarcodeProduct, 0); code(err) != c.want {
			t.Errorf("barcode.scan with %v: %v, want %s", c.caps, err, c.want)
		}
	}
}

// A scan goes up only in answer to a person, once each time one asks, one at a time; what it read comes
// as a barcode event.
func TestBarcodeScanIsInAnswerToAPerson(t *testing.T) {
	r := newRig(t, everything)
	f := &fakeBarcode{}
	r.s.SetBarcode(f)
	r.freeze()
	c := r.dial()
	if err := c.ScanBarcode(ctx(t), addonapi.BarcodeProduct, 0); code(err) != addonapi.CodeBusy {
		t.Fatalf("with nobody asking: %v", err)
	}
	r.s.Asked("meals")
	for _, bad := range []addonapi.BarcodeScan{{Kind: "aztec"}, {Kind: addonapi.BarcodeQR, Seconds: 2}, {Kind: addonapi.BarcodeQR, Seconds: 61}} {
		if err := c.Call(ctx(t), addonapi.OpBarcodeScan, bad, nil); code(err) != addonapi.CodeBadRequest {
			t.Errorf("%+v: %v", bad, err)
		}
	}
	if err := c.ScanBarcode(ctx(t), addonapi.BarcodeProduct, 0); err != nil {
		t.Fatalf("after a tap: %v", err)
	}
	r.s.Asked("meals")
	if err := c.ScanBarcode(ctx(t), addonapi.BarcodeProduct, 0); code(err) != addonapi.CodeBusy {
		t.Errorf("a second scan while one is up: %v", err)
	}
	r.s.BarcodeRead("meals", addonapi.Barcode{Kind: addonapi.BarcodeProduct, Code: "4029764001906"})
	var b addonapi.Barcode
	if err := json.Unmarshal(nextEvent(t, c, addonapi.EventBarcode).Data, &b); err != nil || b.Code != "4029764001906" {
		t.Fatalf("barcode = %+v, %v", b, err)
	}
	// The ask a busy scan did not use is still there for the next one, and is used by it.
	if err := c.ScanBarcode(ctx(t), addonapi.BarcodeQR, 10); err != nil {
		t.Errorf("a scan after the last one ended, on the ask still unused: %v", err)
	}
	r.s.BarcodeRead("meals", addonapi.Barcode{Kind: addonapi.BarcodeQR, Why: addonapi.BarcodeWhyTime})
	nextEvent(t, c, addonapi.EventBarcode)
	if err := c.ScanBarcode(ctx(t), addonapi.BarcodeQR, 10); code(err) != addonapi.CodeBusy {
		t.Errorf("a third scan with no ask left: %v", err)
	}
	f.mu.Lock()
	lasted := f.lasted
	f.mu.Unlock()
	if len(lasted) != 2 || lasted[0] != addonapi.DefaultBarcodeSeconds*time.Second || lasted[1] != 10*time.Second {
		t.Errorf("scans lasted %v", lasted)
	}
}

// A scan up as the add-on's last connection goes is taken down.
func TestBarcodeScanDroppedWithTheAddon(t *testing.T) {
	r := newRig(t, everything)
	f := &fakeBarcode{}
	r.s.SetBarcode(f)
	c := r.dial()
	r.s.Asked("meals")
	if err := c.ScanBarcode(ctx(t), addonapi.BarcodeProduct, 0); err != nil {
		t.Fatal(err)
	}
	c.Close()
	deadline := time.Now().Add(5 * time.Second)
	for f.cancels() == 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if f.cancels() != 1 {
		t.Errorf("the scan was not taken down: %d", f.cancels())
	}
}
