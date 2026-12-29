package rkassets

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"sort"
	"strings"
)

// XFS2 is the indexed Xenesis resource pack used by the early client.
// Offsets address chunk streams in the pack, not the outer Steam SolFS.
type XFS2 struct {
	data           io.ReaderAt
	entries        map[string]xfsEntry
	animationCache *animationCache
}

type xfsEntry struct{ offset, size, packed int64 }

func inflate(b []byte, limit int64) ([]byte, error) {
	r, err := zlib.NewReader(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	defer r.Close()
	out, err := io.ReadAll(io.LimitReader(r, limit+1))
	if int64(len(out)) > limit {
		return nil, errors.New("bloque XFS demasiado grande")
	}
	return out, err
}

func uint24(b []byte) int { return int(b[0]) | int(b[1])<<8 | int(b[2])<<16 }
func assetName(s string) string {
	return strings.ToLower(strings.ReplaceAll(s, `\`, "/"))
}

func OpenXFS2(data io.ReaderAt, size int64) (*XFS2, error) {
	var word [4]byte
	if _, err := data.ReadAt(word[:], 0); err != nil {
		return nil, err
	}
	offset := int64(binary.LittleEndian.Uint32(word[:]))
	if offset >= size {
		return nil, errors.New("índice XFS2 fuera del archivo")
	}
	r := io.NewSectionReader(data, offset, size-offset)
	if _, err := io.ReadFull(r, word[:1]); err != nil {
		return nil, err
	}
	packed := make([]byte, int(word[0]))
	if _, err := io.ReadFull(r, packed); err != nil {
		return nil, err
	}
	header, err := inflate(packed, 64)
	if err != nil || len(header) < 12 || string(header[:4]) != "XFS2" {
		return nil, errors.New("se requiere un paquete Xenesis XFS2 (ModelsSV.xfs)")
	}
	count := int64(binary.LittleEndian.Uint32(header[8:12]))
	if count > 500000 {
		return nil, errors.New("demasiadas entradas XFS2")
	}
	if _, err := io.ReadFull(r, word[:3]); err != nil {
		return nil, err
	}
	packed = make([]byte, uint24(word[:]))
	if _, err := io.ReadFull(r, packed); err != nil {
		return nil, err
	}
	table, err := inflate(packed, count*128)
	if err != nil || int64(len(table)) != count*128 {
		return nil, errors.New("tabla de nombres XFS2 inválida")
	}
	p := &XFS2{data: data, entries: make(map[string]xfsEntry, count)}
	for len(table) >= 128 {
		name := assetName(string(bytes.SplitN(table[:112], []byte{0}, 2)[0]))
		entry := xfsEntry{int64(binary.LittleEndian.Uint32(table[112:])), int64(binary.LittleEndian.Uint32(table[120:])), int64(binary.LittleEndian.Uint32(table[124:]))}
		if entry.offset+entry.packed > size {
			return nil, fmt.Errorf("entrada XFS2 fuera del archivo: %s", name)
		}
		p.entries[name] = entry
		table = table[128:]
	}
	return p, nil
}

func (p *XFS2) HasFile(name string) bool {
	_, ok := p.entries[assetName(name)]
	return ok
}

// Files returns matching archive paths in stable order for asset inspection.
func (p *XFS2) Files(prefix, suffix string) []string {
	prefix, suffix = assetName(prefix), assetName(suffix)
	var names []string
	for name := range p.entries {
		if strings.HasPrefix(name, prefix) && strings.HasSuffix(name, suffix) {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names
}

func (p *XFS2) ReadFile(name string) ([]byte, error) {
	e, ok := p.entries[assetName(name)]
	if !ok {
		return nil, &fs.PathError{Op: "XFS2", Path: name, Err: fs.ErrNotExist}
	}
	if e.size > 64<<20 || e.packed > 80<<20 {
		return nil, errors.New("recurso XFS2 demasiado grande")
	}
	b := make([]byte, e.packed)
	if _, err := p.data.ReadAt(b, e.offset); err != nil {
		return nil, err
	}
	var out bytes.Buffer
	// Animation keys may retain this buffer for the entire match.
	out.Grow(int(e.size))
	for len(b) >= 5 {
		tag := uint24(b)
		raw, flags := tag&0x3fffff, tag>>22
		packed := raw
		b = b[3:]
		if flags == 2 {
			if len(b) < 5 {
				return nil, io.ErrUnexpectedEOF
			}
			packed = uint24(b)
			b = b[3:]
		}
		b = b[2:] // chunk metadata
		if packed > len(b) {
			return nil, io.ErrUnexpectedEOF
		}
		chunk := b[:packed]
		b = b[packed:]
		if flags&1 == 0 {
			limit := int64(raw)
			if flags == 0 {
				limit = 65536
			}
			var err error
			chunk, err = inflate(chunk, min(limit, e.size-int64(out.Len())))
			if err != nil {
				return nil, err
			}
		}
		if int64(out.Len()+len(chunk)) > e.size {
			return nil, errors.New("tamaño XFS2 inconsistente")
		}
		out.Write(chunk)
	}
	if len(b) != 0 || int64(out.Len()) != e.size {
		return nil, io.ErrUnexpectedEOF
	}
	return out.Bytes(), nil
}
