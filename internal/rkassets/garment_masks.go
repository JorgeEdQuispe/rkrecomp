package rkassets

import (
	"archive/zip"
	"bytes"
	_ "embed"
	"image"
	"image/png"
	"strings"
	"sync"
)

// GarmentMasks maps each v292 torso atlas to its read-only skin/cloth
// distance field. Both displacement and Chaos tailoring use the same edge.
//
//go:embed garment_contacts.zip
var garmentContactsZIP []byte

var GarmentMasks = func() map[string]func() *image.Gray {
	z, err := zip.NewReader(bytes.NewReader(garmentContactsZIP), int64(len(garmentContactsZIP)))
	if err != nil {
		panic(err)
	}
	out := make(map[string]func() *image.Gray, len(z.File))
	for _, file := range z.File {
		class, number, _ := strings.Cut(strings.TrimSuffix(file.Name, ".png"), "/")
		ref := "modelssv/players/" + class + "/standard/01_body/body_" + number + "/" + class + "_body.tex"
		out[ref] = sync.OnceValue(func() *image.Gray {
			f, err := file.Open()
			if err != nil {
				panic(err)
			}
			defer f.Close()
			img, err := png.Decode(f)
			if err != nil {
				panic(err)
			}
			return img.(*image.Gray)
		})
	}
	return out
}()
