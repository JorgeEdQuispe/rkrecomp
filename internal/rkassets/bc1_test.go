package rkassets

import (
	"image/color"
	"testing"
)

func TestBC1Frame(t *testing.T) {
	// Red, blue and their two interpolants across a non-square mip.
	data := []byte{12, 0, 0, 0, 8, 0, 0, 0, 0, 248, 31, 0, 0xe4, 0, 0, 0}
	img, err := readBlockFrame(data, 4, 2, false)
	if err != nil {
		t.Fatal(err)
	}
	for x, want := range []color.NRGBA{{255, 0, 0, 255}, {0, 0, 255, 255}, {170, 0, 85, 255}, {85, 0, 170, 255}} {
		if got := img.NRGBAAt(x, 0); got != want {
			t.Fatalf("texel %d: %v != %v", x, got, want)
		}
	}
	if _, err := readBlockFrame(data[:len(data)-1], 4, 2, false); err == nil {
		t.Fatal("accepted truncated frame")
	}
}

func TestBC3Frame(t *testing.T) {
	// Codes 6 and 7 use explicit transparent and opaque alpha when a <= b.
	data := []byte{20, 0, 0, 0, 16, 0, 0, 0, 10, 90, 0x3e, 0, 0, 0, 0, 0, 0, 0, 0xff, 0xff, 0xff, 0, 0, 0}
	img, err := readBlockFrame(data, 4, 2, true)
	if err != nil {
		t.Fatal(err)
	}
	if img.NRGBAAt(0, 0) != (color.NRGBA{170, 170, 170, 0}) || img.NRGBAAt(1, 0) != (color.NRGBA{170, 170, 170, 255}) {
		t.Fatal(img.Pix[:8])
	}
}
