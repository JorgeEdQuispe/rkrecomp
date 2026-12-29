package rkassets

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func TestSolFSAllocationTables(t *testing.T) {
	// Include a partial final table with a stale entry beyond EOF.
	const pages = solfsPageSize/2 + 2
	data := make([]byte, pages*solfsPageSize)
	copy(data, "\x0c\x00NW")
	copy(data[solfsPageSize:], "NW")
	copy(data[solfsPageSize+18:], "S\x00o\x00l\x00F\x00S\x00")
	binary.LittleEndian.PutUint16(data[6:], 33)
	last := data[(pages-2)*solfsPageSize:]
	copy(last, "\x0c\x00\x22\x00\x22\x00")
	info, err := inspectSolFS(bytes.NewReader(data), int64(len(data)))
	if err != nil || info.Pages != pages || info.DataPages != 1 ||
		len(info.DirectoryPages) != 1 || info.DirectoryPages[0] != 3 {
		t.Fatalf("allocation tables: %+v, %v", info, err)
	}
	last[0] = 0
	if _, err := inspectSolFS(bytes.NewReader(data), int64(len(data))); err == nil {
		t.Fatal("accepted damaged final table")
	}
}
