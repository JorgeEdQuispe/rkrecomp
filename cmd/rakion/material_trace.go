package main

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"image"
	"io"
	"log"
	"math"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
)

const smithPrefix = "modelssv/players/blacksmith/"

var errNoContours = errors.New("no se detectaron contornos de relieve en la superficie visible")

// Bake just the derived bevel layers, scanning the local costume meshes once.
// The separately editable shoulder 06 has its own go:generate directive.
func traceSmithSet(dir string, out io.Writer) error {
	f, pack, err := openPack(filepath.Join(dir, "ModelsSV.xfs"))
	if err != nil {
		return err
	}
	defer f.Close()
	entries, err := scanAtlasUsage(pack, smithPrefix, "")
	if err != nil {
		return err
	}
	layers := zip.NewWriter(out)
	for _, ref := range pack.Files(smithPrefix, ".tex") {
		e := entries[ref]
		if ref == smithShoulder06 || e == nil || !e.physical {
			continue
		}
		img, err := pack.TextureImage(ref)
		if err != nil {
			return err
		}
		if !e.opaque {
			maskCutouts(e.mask, img)
		}
		var svg bytes.Buffer
		if err := writeTraceSVG(&svg, img, e.mask); err != nil {
			if errors.Is(err, errNoContours) {
				log.Printf("Relieve base sin contornos: %s", ref)
				continue
			}
			return fmt.Errorf("%s: %w", ref, err)
		}
		cmd := exec.Command("inkscape", "--pipe", "--export-type=png", "--export-filename=-")
		cmd.Stdin = &svg
		raster, err := cmd.Output()
		if err != nil {
			return fmt.Errorf("inkscape %s: %w", ref, err)
		}
		name := strings.TrimSuffix(strings.TrimPrefix(ref, smithPrefix), ".tex") + ".png"
		w, err := layers.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Store})
		if err != nil {
			return err
		}
		if _, err = w.Write(raster); err != nil {
			return err
		}
	}
	return layers.Close()
}

func traceMaterial(dir, ref string, out io.Writer) error {
	ref = path.Clean(strings.ToLower(strings.ReplaceAll(ref, `\`, "/")))
	parts := strings.SplitN(ref, "/", 4)
	if len(parts) != 4 || parts[0] != "modelssv" || parts[1] != "players" || path.Ext(ref) != ".tex" {
		return fmt.Errorf("se esperaba una ruta .tex bajo modelssv/players/<clase>/, se recibió %q", ref)
	}
	f, pack, err := openPack(filepath.Join(dir, "ModelsSV.xfs"))
	if err != nil {
		return err
	}
	defer f.Close()
	img, err := pack.TextureImage(ref)
	if err != nil {
		return err
	}
	entries, err := scanAtlasUsage(pack, strings.Join(parts[:3], "/")+"/", ref)
	if err != nil {
		return err
	}
	e := entries[ref]
	if e == nil || !e.physical {
		return fmt.Errorf("%s no tiene superficie física en LOD 0", ref)
	}
	if !e.opaque {
		maskCutouts(e.mask, img)
	}
	return writeTraceSVG(out, img, e.mask)
}

// Group saturated paint by hue rather than brightness: a cast shadow across
// a brass band should not cut the band in half. Neutral bright features form
// a separate, shallower layer. These are shape candidates, not material IDs.
func traceHue(r, g, b int) byte {
	hi, lo := max(r, g, b), min(r, g, b)
	chroma := hi - lo
	if chroma < 26 || 4*chroma < hi {
		return 0
	}
	var h float64
	switch hi {
	case r:
		h = float64(g-b) / float64(chroma)
	case g:
		h = 2 + float64(b-r)/float64(chroma)
	default:
		h = 4 + float64(r-g)/float64(chroma)
	}
	return 1 + byte(int(math.Floor((h+6)*8/6+.5))%8)
}

const (
	neutralHighlight = 9
	compactHighlight = 10
)

func traceLabels(src *image.NRGBA, mask *image.Gray) ([]byte, []byte) {
	w, h := mask.Rect.Dx(), mask.Rect.Dy()
	labels, luma := make([]byte, w*h), make([]byte, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := y*w + x
			if mask.Pix[i] == 0 {
				continue
			}
			var r, g, b, n int
			for sy := y * src.Rect.Dy() / h; sy < max(y*src.Rect.Dy()/h+1, (y+1)*src.Rect.Dy()/h); sy++ {
				for sx := x * src.Rect.Dx() / w; sx < max(x*src.Rect.Dx()/w+1, (x+1)*src.Rect.Dx()/w); sx++ {
					c := src.NRGBAAt(src.Rect.Min.X+sx, src.Rect.Min.Y+sy)
					r += int(c.R)
					g += int(c.G)
					b += int(c.B)
					n++
				}
			}
			r, g, b = r/n, g/n, b/n
			labels[i] = traceHue(r, g, b)
			luma[i] = byte((54*r + 183*g + 19*b) >> 8)
		}
	}
	// A bright region alone could just be painted light. Keep narrow
	// highlights that fall off on opposing sides, and distinguish compact
	// peaks that fall off in both axes from strips that continue along one.
	for y := 3; y < h-3; y++ {
		for x := 3; x < w-3; x++ {
			i := y*w + x
			if luma[i] < 125 || mask.Pix[i] == 0 || mask.Pix[i-3] == 0 || mask.Pix[i+3] == 0 || mask.Pix[i-3*w] == 0 || mask.Pix[i+3*w] == 0 {
				continue
			}
			dx := int(luma[i]) - int(max(luma[i-3], luma[i+3]))
			dy := int(luma[i]) - int(max(luma[i-3*w], luma[i+3*w]))
			switch {
			case min(dx, dy) > 30:
				labels[i] = compactHighlight
			case labels[i] == 0 && max(dx, dy) > 20:
				labels[i] = neutralHighlight
			}
		}
	}
	return labels, luma
}

// Potrace fits Bézier contours to a binary mask, retaining holes. Only the
// paths and their coordinate transform are carried into the layered SVG.
func traceLayer(labels []byte, size image.Point, layer byte) (string, []string, error) {
	var bitmap bytes.Buffer
	fmt.Fprintf(&bitmap, "P4\n%d %d\n", size.X, size.Y)
	stride := (size.X + 7) / 8
	pixels := make([]byte, stride*size.Y)
	for i, label := range labels {
		if label == layer {
			x, y := i%size.X, i/size.X
			pixels[y*stride+x/8] |= 1 << (7 - x%8)
		}
	}
	bitmap.Write(pixels)
	cmd := exec.Command("potrace", "--svg", "--unit", "10", "--turdsize", "4", "--opttolerance", "0.45", "--output", "-", "-")
	cmd.Stdin = &bitmap
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	data, err := cmd.Output()
	if err != nil {
		return "", nil, fmt.Errorf("potrace: %w %s", err, strings.TrimSpace(stderr.String()))
	}
	var svg struct {
		Group struct {
			Transform string `xml:"transform,attr"`
			Paths     []struct {
				D string `xml:"d,attr"`
			} `xml:"path"`
		} `xml:"g"`
	}
	if err := xml.Unmarshal(data, &svg); err != nil {
		return "", nil, err
	}
	var paths []string
	for _, p := range svg.Group.Paths {
		paths = append(paths, p.D)
	}
	return svg.Group.Transform, paths, nil
}

func writeTraceSVG(out io.Writer, img *image.NRGBA, mask *image.Gray) error {
	size := mask.Rect.Size()
	labels, luma := traceLabels(img, mask)
	var doc bytes.Buffer
	fmt.Fprintf(&doc, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n", size.X*2, size.Y*2, size.X, size.Y)
	doc.WriteString(`<title>Relieve automático · contornos del atlas</title>
<defs><filter id="bevel" x="-10%" y="-10%" width="120%" height="120%" color-interpolation-filters="sRGB"><feGaussianBlur stdDeviation=".7"/></filter></defs>
<g filter="url(#bevel)">
`)
	var pathCount int
	for layer := byte(1); layer <= compactHighlight; layer++ {
		var sum, count int
		for i, id := range labels {
			if id == layer {
				sum += int(luma[i])
				count++
			}
		}
		if count < 5 {
			continue
		}
		transform, paths, err := traceLayer(labels, size, layer)
		if err != nil {
			return err
		}
		if len(paths) == 0 {
			continue
		}
		height := traceHeight(layer, sum, count)
		// A lower lip gives each vector face a bevel. Potrace coordinates
		// are in tenths of a grid texel (--unit 10).
		lip := height * 2 / 3
		fmt.Fprintf(&doc, "<g id=\"region-%d\" fill=\"#%02x%02x%02x\" stroke=\"#%02x%02x%02x\" stroke-width=\"12\" stroke-linejoin=\"round\" transform=\"%s\">\n", layer, height, height, height, lip, lip, lip, transform)
		for _, d := range paths {
			fmt.Fprintf(&doc, "<path d=\"%s\"/>\n", d)
		}
		pathCount += len(paths)
		doc.WriteString("</g>\n")
	}
	doc.WriteString("</g>\n</svg>\n")
	if pathCount == 0 {
		return errNoContours
	}
	_, err := out.Write(doc.Bytes())
	return err
}

func traceHeight(layer byte, sum, count int) int {
	switch layer {
	case neutralHighlight:
		return 105
	case compactHighlight:
		return 180
	default:
		return min(160, max(65, 3*sum/(2*count)-60))
	}
}
