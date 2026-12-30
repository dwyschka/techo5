//go:build !dot && !spot && !panel

package camera

import (
	"bytes"
	"image"
	"math"
	"math/rand"
	"testing"
	"time"
)

// grainy is a frame of a flat gray scene at level with the sensor's grain on it.
func grainy(rng *rand.Rand, level int) *Frame {
	return &Frame{At: time.Now(), raw: pack(func(x, y int) uint16 { return uint16(level + rng.Intn(81) - 40) })}
}

// spread is how much the green of the middle of a picture varies: its grain.
func spread(img *image.RGBA) float64 {
	b := img.Bounds()
	var sum, sq, n float64
	for y := b.Dy() / 4; y < b.Dy()*3/4; y++ {
		for x := b.Dx() / 4; x < b.Dx()*3/4; x++ {
			v := float64(img.Pix[y*img.Stride+x*4+1])
			sum, sq, n = sum+v, sq+v*v, n+1
		}
	}
	mean := sum / n
	return math.Sqrt(sq/n - mean*mean)
}

// Four frames of the same scene are averaged into one picture with about half the grain.
func TestFullSteadyAveragesFramesThatAgree(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	var c Camera
	var last *Frame
	for range steadyFrames {
		last = grainy(rng, 400)
		c.emit(last)
	}
	one, four := spread(last.Full()), spread(c.FullSteady(last))
	if four > one*0.65 {
		t.Errorf("grain %.2f averaged, %.2f alone: want about half", four, one)
	}
	if c.FullSteady(last) != c.FullSteady(last) {
		t.Error("developed twice")
	}
}

// A frame that differs from the one before it (something moved) is not averaged with it.
func TestFullSteadySkipsWhatMoved(t *testing.T) {
	rng := rand.New(rand.NewSource(2))
	var c Camera
	for range steadyFrames - 1 {
		c.emit(grainy(rng, 400))
	}
	moved := grainy(rng, 800)
	c.emit(moved)
	if !bytes.Equal(c.FullSteady(moved).Pix, moved.Full().Pix) {
		t.Error("a frame after movement was averaged with the ones before it")
	}
}

// The black frame of a mute starts again: nothing from before it is averaged in, and an old frame,
// no longer among the newest, is its own Full.
func TestFullSteadyStartsAgainAfterABlank(t *testing.T) {
	rng := rand.New(rand.NewSource(3))
	var c Camera
	old := grainy(rng, 400)
	c.emit(old)
	c.emit(grainy(rng, 400))
	c.emit(BlankFrame())
	if len(c.recent) != 0 {
		t.Errorf("%d frames kept past the blank", len(c.recent))
	}
	after := grainy(rng, 400)
	c.emit(after)
	if !bytes.Equal(c.FullSteady(after).Pix, after.Full().Pix) {
		t.Error("averaged with frames from before the blank")
	}
	if !bytes.Equal(c.FullSteady(old).Pix, old.Full().Pix) {
		t.Error("an old frame was averaged")
	}
	for range 2 * steadyFrames {
		c.emit(grainy(rng, 400))
	}
	if len(c.recent) != steadyFrames {
		t.Errorf("%d frames kept, want %d", len(c.recent), steadyFrames)
	}
}

// A pack moved in a corner of an otherwise still picture is movement too: the still background does not
// average it away.
func TestFullSteadySeesACornerMove(t *testing.T) {
	rng := rand.New(rand.NewSource(4))
	var c Camera
	for range steadyFrames - 1 {
		c.emit(grainy(rng, 400))
	}
	corner := &Frame{At: time.Now(), raw: pack(func(x, y int) uint16 {
		v := 400 + rng.Intn(81) - 40
		if x < sensorW/6 && y < sensorH/6 {
			v += 200
		}
		return uint16(v)
	})}
	c.emit(corner)
	if !bytes.Equal(c.FullSteady(corner).Pix, corner.Full().Pix) {
		t.Error("a frame whose corner moved was averaged with the ones before it")
	}
}
