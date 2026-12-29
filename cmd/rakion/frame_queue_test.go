package main

import (
	"slices"
	"testing"
)

func TestFrameQueue(t *testing.T) {
	var created, flushed uintptr
	var waits, released []uintptr
	result := uint32(0x911a)
	q := frameQueue{
		create: func(condition, flags uint32) uintptr {
			if condition != 0x9117 || flags != 0 {
				t.Fatal("unsafe fence parameters", condition, flags)
			}
			created++
			return created
		},
		flush: func() { flushed++ },
		wait: func(id uintptr, flags uint32, timeout uint64) uint32 {
			if flushed != created || id+1 != created || flags != 1 || timeout > 250_000_000 {
				t.Fatal("incorrect frame wait", id, created, flushed, flags, timeout)
			}
			waits = append(waits, id)
			return result
		},
		release: func(id uintptr) { released = append(released, id) },
	}
	q.submit()
	if q.pending != 1 || len(waits) != 0 {
		t.Fatal("waited for the current frame")
	}
	q.submit()
	result = 0x911c
	q.submit()
	if !slices.Equal(waits, []uintptr{1, 2}) || !slices.Equal(waits, released) {
		t.Fatal(waits, released)
	}
	result = 0x911b // timeout
	q.submit()
	q.submit()
	q.close()
	if q.pending != 0 || !q.checked || q.create != nil || created != 4 || !slices.Equal(released, []uintptr{1, 2, 3, 4}) {
		t.Fatal("fallback leaked a fence or retried a stalled queue", created, released)
	}
	q = frameQueue{pending: 5, create: func(uint32, uint32) uintptr { return 0 }, release: func(id uintptr) { released = append(released, id) }}
	q.submit()
	if !slices.Equal(released, []uintptr{1, 2, 3, 4, 5}) || q.pending != 0 || q.create != nil {
		t.Fatal(released)
	}
}
