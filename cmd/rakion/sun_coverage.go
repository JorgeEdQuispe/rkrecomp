package main

import (
	"image"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// At a silhouette, a single depth describes either the caster or the ground
// behind it. Keep the coverage of both layers. Work in bands so the 4x4
// subpixel bake needs only a few rows of scratch memory at full resolution.
func bakeDirectSunTile(atlas *image.NRGBA, triangles [][3]rl.Vector3, x, y, size int, slopeX, slopeZ float32) (rl.Vector4, float32) {
	const rows = 16
	region, height := shadowProjection(triangles, slopeX, slopeZ)
	step := height / 65535
	bands := make([][][3]rl.Vector3, (size+rows-1)/rows)
	for _, tri := range triangles {
		tri = projectShadowTriangle(tri, region, 4*size, slopeX, slopeZ)
		first := max(0, int(min(tri[0].Z, tri[1].Z, tri[2].Z))/(4*rows))
		last := min(len(bands)-1, int(max(tri[0].Z, tri[1].Z, tri[2].Z))/(4*rows))
		for band := first; band <= last; band++ {
			bands[band] = append(bands[band], tri)
		}
	}
	width := 4 * size
	bakeAtlasSlices(len(bands), func(jobs <-chan int) {
		scratch := image.NewNRGBA(image.Rect(0, 0, width, 4*rows))
		centers := make([]float32, width*4*rows)
		for band := range jobs {
			clear(scratch.Pix)
			clear(centers)
			for _, tri := range bands[band] {
				for i := range tri {
					tri[i].Z -= float32(band * 4 * rows)
				}
				writeSunTriangle(scratch, tri[0], tri[1], tri[2], centers)
			}
			for row := 0; row < min(rows, size-band*rows); row++ {
				dst := atlas.PixOffset(x, y+band*rows+row)
				for col := 0; col < size; col++ {
					resolveSunCoverage(atlas.Pix[dst:dst+4], centers[4*(row*width+col):], width, step)
					dst += 4
				}
			}
		}
	})
	return region, step
}

// RG always holds the majority depth. Air and distant actors can sample it
// directly. Edge texels also carry a 12-bit minority depth and its coverage.
func resolveSunCoverage(dst []byte, samples []float32, stride int, step float32) {
	low, high := samples[0], samples[0]
	for y := 0; y < 4; y++ {
		for _, h := range samples[y*stride : y*stride+4] {
			low, high = min(low, h), max(high, h)
		}
	}
	if high-low <= max(step, .005) {
		depth := min(65535, int((low+high)*.5/step+.5))
		dst[0], dst[1], dst[2], dst[3] = byte(depth>>8), byte(depth), 0, 0
		return
	}
	mid := (high + low) * .5
	low, high = 0, 0
	count := 0
	for y := 0; y < 4; y++ {
		for _, h := range samples[y*stride : y*stride+4] {
			if h > mid {
				high += h
				count++
			} else {
				low += h
			}
		}
	}
	high /= float32(count)
	low /= float32(16 - count)
	major, minor := low, high
	if count > 8 {
		major, minor = high, low
		count = 16 - count
	}
	a := min(65535, int(major/step+.5))
	// Round the minority layer down: limited precision must not push
	// the receiver's own surface in front of it.
	b := min(4095, int(minor/(16*step)))
	dst[0], dst[1] = byte(a>>8), byte(a)
	dst[2], dst[3] = byte(b>>4), byte(count<<4|b&15)
}
