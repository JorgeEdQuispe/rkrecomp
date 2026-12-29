package main

import (
	"bytes"
	"image"
	"image/color"
	"os/exec"
	"testing"
)

func TestTraceFollowsTextureAndUVs(t *testing.T) {
	// The same band in two different positions must yield different curves.
	// Its darker half still belongs to the band; unused atlas space never does.
	render := func(offset int) (*image.NRGBA, *image.Gray) {
		bounds := image.Rect(0, 0, 48, 32)
		paint, mask := image.NewNRGBA(bounds), image.NewGray(bounds)
		for y := 0; y < 32; y++ {
			for x := 0; x < 48; x++ {
				c := color.NRGBA{R: 86, G: 83, B: 85, A: 255}
				if y >= offset && y < offset+8 {
					c = color.NRGBA{R: 184, G: 145, B: 86, A: 255}
					if x < 24 {
						c = color.NRGBA{R: 105, G: 82, B: 51, A: 255}
					}
				}
				paint.SetNRGBA(x, y, c)
				if x < 40 {
					mask.SetGray(x, y, color.Gray{Y: 255})
				}
			}
		}
		return paint, mask
	}
	img, mask := render(6)
	ids, _ := traceLabels(img, mask)
	band := ids[9*48+17]
	if band == 0 || ids[9*48+27] != band || ids[20*48+17] != 0 || ids[9*48+44] != 0 {
		t.Fatal("trace followed brightness or included unused UV space")
	}
	if _, err := exec.LookPath("potrace"); err != nil {
		t.Skip("Potrace not installed")
	}
	var first, second bytes.Buffer
	if err := writeTraceSVG(&first, img, mask); err != nil {
		t.Fatal(err)
	}
	img, mask = render(15)
	if err := writeTraceSVG(&second, img, mask); err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(first.Bytes(), []byte("<path ")) || bytes.Equal(first.Bytes(), second.Bytes()) {
		t.Fatal("vector contours did not follow the source band")
	}
}
