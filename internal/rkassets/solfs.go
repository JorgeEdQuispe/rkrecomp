package rkassets

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
)

// Layout observed in the Steam Rakion.xfs. The other .xfs files in the same
// installation need not use this format.
const solfsPageSize = 4096

type ArchiveInfo struct {
	Pages          int64
	DataPages      int64
	DirectoryPages []int64
}

// InspectArchive reads the volume header and allocation tables, not the data
// blocks. A page count is not a count of files or models.
func InspectArchive(path string) (ArchiveInfo, error) {
	f, err := os.Open(path)
	if err != nil {
		return ArchiveInfo{}, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return ArchiveInfo{}, err
	}
	if !st.Mode().IsRegular() {
		return ArchiveInfo{}, errors.New("se requiere un archivo normal")
	}
	return inspectSolFS(f, st.Size())
}

func inspectSolFS(r io.ReaderAt, size int64) (ArchiveInfo, error) {
	const entriesPerTable = solfsPageSize / 2
	if size < 2*solfsPageSize || size%solfsPageSize != 0 {
		return ArchiveInfo{}, errors.New("tamaño incompatible con el SolFS de Rakion")
	}
	var page [solfsPageSize]byte
	if _, err := r.ReadAt(page[:], solfsPageSize); err != nil {
		return ArchiveInfo{}, err
	}
	if string(page[:2]) != "NW" || !bytes.HasPrefix(page[18:], []byte("S\x00o\x00l\x00F\x00S\x00")) {
		return ArchiveInfo{}, errors.New("cabecera SolFS no reconocida")
	}
	info := ArchiveInfo{Pages: size / solfsPageSize}
	for base := int64(0); base < info.Pages; base += entriesPerTable {
		if _, err := r.ReadAt(page[:], base*solfsPageSize); err != nil {
			return ArchiveInfo{}, err
		}
		if binary.LittleEndian.Uint16(page[:2]) != 12 || (base == 0 && string(page[2:4]) != "NW") {
			return ArchiveInfo{}, fmt.Errorf("tabla SolFS no reconocida en la página %d", base)
		}
		for i := int64(0); i < min(info.Pages-base, int64(entriesPerTable)); i++ {
			switch binary.LittleEndian.Uint16(page[2*i:]) {
			case 33:
				info.DirectoryPages = append(info.DirectoryPages, base+i)
			case 34:
				info.DataPages++
			}
		}
	}
	return info, nil
}
