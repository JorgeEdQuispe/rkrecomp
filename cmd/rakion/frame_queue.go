package main

import (
	"time"

	"github.com/ebitengine/purego"
	rl "github.com/gen2brain/raylib-go/raylib"
)

// Keep at most one previously submitted frame in flight. Without a flush,
// some drivers combine consecutive frames into one submission. One input
// sample then takes almost no time and the next waits for both draws.
type frameQueue struct {
	checked bool
	pending uintptr
	create  func(uint32, uint32) uintptr
	wait    func(uintptr, uint32, uint64) uint32
	release func(uintptr)
	flush   func()
}

func (q *frameQueue) init() {
	q.checked = true
	for _, call := range [...]struct {
		name string
		fn   any
	}{
		{"glDeleteSync", &q.release},
		{"glClientWaitSync", &q.wait},
		{"glFlush", &q.flush},
		{"glFenceSync", &q.create},
	} {
		ptr := uintptr(rl.GetProcAddress(call.name))
		// Some Windows drivers use a sentinel for an absent entry point.
		if ptr < 4096 || ptr == ^uintptr(0) {
			return
		}
		purego.RegisterFunc(call.fn, ptr)
	}
}

func (q *frameQueue) submit() {
	const (
		gpuCommandsComplete = 0x9117
		flushCommandsBit    = 1
		alreadySignaled     = 0x911a
		conditionSatisfied  = 0x911c
	)
	if q.create == nil {
		return
	}
	next := q.create(gpuCommandsComplete, 0)
	if next == 0 {
		q.close()
		return
	}
	q.flush()
	previous := q.pending
	q.pending = next
	if previous == 0 {
		return
	}
	// A stalled or lost context should not lock the window. Fall back to
	// normal swaps on error. OpenGL defers object destruction as needed.
	status := q.wait(previous, flushCommandsBit, 250_000_000)
	q.release(previous)
	if status != alreadySignaled && status != conditionSatisfied {
		q.close()
	}
}

func (q *frameQueue) close() {
	if q.pending != 0 {
		q.release(q.pending)
	}
	*q = frameQueue{checked: true}
}

func (r *sceneSurface) present() {
	if !r.queue.checked {
		r.queue.init()
	}
	if r.queue.create != nil {
		rl.DrawRenderBatchActive()
		r.queue.submit()
	}
	if c := &r.resolution; !c.started.IsZero() {
		c.measure(time.Since(c.started))
		c.started = time.Time{}
	}
	rl.EndDrawing()
}
