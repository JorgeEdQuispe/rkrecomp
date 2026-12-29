package rkassets

import (
	"encoding/binary"
	"errors"
	"image"
)

// FRMC stores a byte count for the whole compressed frame, then a byte
// count and BC1 (opaque) or BC3 (interpolated alpha) blocks for each mip.
func readBlockFrame(data []byte, w, h int, bc3 bool) (*image.NRGBA, error) {
	word := binary.LittleEndian.Uint32
	blockSize := 8
	if bc3 {
		blockSize = 16
	}
	size := ((w + 3) / 4) * ((h + 3) / 4) * blockSize
	if len(data) < 8 || int(word(data)) > len(data)-4 || int(word(data)) < 4+size || int(word(data[4:])) != size {
		return nil, errors.New("cuadro FRMC truncado o de tamaño incorrecto")
	}
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	blocks := data[8:]
	for y := 0; y < h; y += 4 {
		for x := 0; x < w; x += 4 {
			alpha := [8]byte{255}
			var alphaCodes uint64
			if bc3 {
				alpha = bc3Alpha(blocks[0], blocks[1])
				alphaCodes = binary.LittleEndian.Uint64(blocks) >> 16
				blocks = blocks[8:]
			}
			a, b := binary.LittleEndian.Uint16(blocks), binary.LittleEndian.Uint16(blocks[2:])
			var palette [4][3]byte
			palette[0], palette[1] = rgb565(a), rgb565(b)
			for k := range 3 {
				p, q := int(palette[0][k]), int(palette[1][k])
				if bc3 || a > b {
					palette[2][k], palette[3][k] = byte((2*p+q)/3), byte((p+2*q)/3)
				} else {
					palette[2][k] = byte((p + q) / 2)
				}
			}
			codes := word(blocks[4:])
			for j := 0; j < min(4, h-y); j++ {
				for i := 0; i < min(4, w-x); i++ {
					c := palette[(codes>>(2*(4*j+i)))&3]
					offset := (y+j)*img.Stride + 4*(x+i)
					copy(img.Pix[offset:], c[:])
					img.Pix[offset+3] = alpha[(alphaCodes>>(3*(4*j+i)))&7]
				}
			}
			blocks = blocks[8:]
		}
	}
	return img, nil
}

func bc3Alpha(a, b byte) [8]byte {
	p := [8]byte{a, b, 0, 0, 0, 0, 0, 255}
	steps := 5
	if a > b {
		steps = 7
	}
	for i := 1; i < steps; i++ {
		p[i+1] = byte(((steps-i)*int(a) + i*int(b)) / steps)
	}
	return p
}

func rgb565(v uint16) [3]byte {
	r, g, b := byte(v>>11), byte((v>>5)&63), byte(v&31)
	return [3]byte{r<<3 | r>>2, g<<2 | g>>4, b<<3 | b>>2}
}
