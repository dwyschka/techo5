package main

import (
	"bytes"
	"image/jpeg"
	"io"
	"testing"
	"time"

	"github.com/HuskerMinion/techo5/echod/pkg/addonapi"
	"github.com/HuskerMinion/techo5/echod/pkg/addonapi/serve"
)

// The fake's viewer refuses as a device does: no view nobody asked for, no still without one.
func TestFakeCamera(t *testing.T) {
	d := &fake{out: io.Discard, srv: serve.New(t.TempDir(), nil, nil)}
	c := fakeCamera{d: d}
	id := c.CameraList("x")[0].ID
	if err := c.CameraOpen("x", id, 0, time.Time{}); addonapi.CodeOf(err) != addonapi.CodeBusy {
		t.Errorf("with nobody asking: %v", err)
	}
	if _, err := c.CameraStill("x", false); addonapi.CodeOf(err) != addonapi.CodeUnavailable {
		t.Errorf("a still with no view: %v", err)
	}
	if err := c.CameraOpen("x", id, 0, time.Now()); err != nil {
		t.Fatal(err)
	}
	s, err := c.CameraStill("x", false)
	if err != nil || s.Camera != id {
		t.Fatalf("a still: %+v, %v", s.Camera, err)
	}
	// The whole picture is the own camera's only; another's is the one shown.
	if full, err := c.CameraStill("x", true); err != nil || full.Width != s.Width {
		t.Errorf("a whole still of another camera: %dx%d, %v", full.Width, full.Height, err)
	}
	own := c.CameraList("x")[2].ID
	if err := c.CameraOpen("x", own, 0, time.Now()); err != nil {
		t.Fatal(err)
	}
	if full, err := c.CameraStill("x", true); err != nil || full.Width != 1280 || full.Height != 720 {
		t.Errorf("a whole still of the own camera: %dx%d, %v", full.Width, full.Height, err)
	}
	if cfg, err := jpeg.DecodeConfig(bytes.NewReader(s.JPEG)); err != nil || cfg.Width != s.Width {
		t.Errorf("reads as %+v: %v", cfg, err)
	}
	if !d.cameraEnd(addonapi.CameraWhyClosed) || d.cameraEnd(addonapi.CameraWhyClosed) {
		t.Error("closing it")
	}
}
