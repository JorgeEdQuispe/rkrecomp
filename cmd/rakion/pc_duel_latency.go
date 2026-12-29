package main

import (
	"encoding/binary"
	"net"
	"os"
	"sync"
	"time"
)

type timedDuelValue[T any] struct {
	due   time.Time
	value T
}

// Values are appended in arrival order with a constant one-way delay.
type duelTimeline[T any] []timedDuelValue[T]

func (q *duelTimeline[T]) add(due time.Time, value T) {
	*q = append(*q, timedDuelValue[T]{due, value})
}

func (q *duelTimeline[T]) deliver(now time.Time, apply func(T)) {
	n := 0
	for n < len(*q) && !(*q)[n].due.After(now) {
		apply((*q)[n].value)
		n++
	}
	if n > 0 {
		remaining := copy(*q, (*q)[n:])
		*q = (*q)[:remaining]
	}
}

func (in duelControls) withEdges(older duelControls) duelControls {
	in.Map = in.Map || older.Map
	in.Radar = in.Radar || older.Radar
	in.MouseX = int16(max(-32767, min(32767, int(in.MouseX)+int(older.MouseX))))
	in.MouseY = int16(max(-32767, min(32767, int(in.MouseY)+int(older.MouseY))))
	in.Attack = in.Attack || older.Attack
	in.HeavyPress = in.HeavyPress || older.HeavyPress
	in.ForwardPress = in.ForwardPress || older.ForwardPress
	in.Jump = in.Jump || older.Jump
	in.Roll = in.Roll || older.Roll
	in.Grip = in.Grip || older.Grip
	in.Change = in.Change || older.Change
	in.Swap = in.Swap || older.Swap
	in.Rematch = in.Rematch || older.Rematch
	in.Chaos = in.Chaos || older.Chaos
	in.FullStart = in.FullStart || older.FullStart
	return in
}

func (in *duelControls) clearEdges() {
	in.Map, in.Radar = false, false
	in.MouseX, in.MouseY = 0, 0
	in.Swap, in.HeavyPress, in.ForwardPress = false, false, false
	in.Chaos, in.FullStart = false, false
	in.Attack, in.Jump, in.Roll, in.Grip, in.Change, in.Rematch = false, false, false, false, false, false
}

type duelInputDelay struct {
	queue duelTimeline[duelControls]
	held  duelControls
}

// The first draw can spend several seconds compiling shaders. A stalled
// window should keep its seat without holding either player's controls.
const duelIdle = 500 * time.Millisecond

func (d *duelInputDelay) advance(now time.Time, delay time.Duration, in duelControls) duelControls {
	if delay == 0 {
		return in
	}
	due := now.Add(delay)
	if n := len(d.queue); n > 0 && due.Sub(d.queue[n-1].due) >= duelIdle {
		*d = duelInputDelay{}
	}
	d.queue.add(due, in)
	d.held.clearEdges()
	d.queue.deliver(now, func(next duelControls) { d.held = next.withEdges(d.held) })
	return d.held
}

// The guest streams inputs without waiting for the previous snapshot to
// arrive. No socket operation or latency timer runs on the render thread.
type duelGuestLink struct {
	conn                 net.Conn
	writes               chan duelPacket
	done                 chan struct{}
	failed               chan error
	pending              duelPacket
	delay                time.Duration
	worker               sync.WaitGroup
	mu                   sync.Mutex
	states               duelTimeline[duelSnapshot]
	view                 duelSnapshot
	lastFrame, lastReply time.Time
}

func newDuelGuestLink(conn net.Conn, delay time.Duration) *duelGuestLink {
	g := &duelGuestLink{conn: conn, writes: make(chan duelPacket, 1), done: make(chan struct{}), failed: make(chan error, 2), delay: delay}
	g.worker.Add(2)
	go g.writeInputs()
	go g.readStates()
	return g
}

func (g *duelGuestLink) writeInputs() {
	defer g.worker.Done()
	timer := time.NewTimer(duelIdle)
	defer timer.Stop()
	var neutral duelPacket
	for {
		var input duelPacket
		select {
		case <-g.done:
			return
		case input = <-g.writes:
			neutral.Epoch = input.Epoch
		case <-timer.C:
			input = neutral
		}
		g.conn.SetWriteDeadline(time.Now().Add(3 * time.Second))
		if err := binary.Write(g.conn, binary.LittleEndian, input); err != nil {
			g.failed <- err
			return
		}
		timer.Reset(duelIdle)
	}
}

func (g *duelGuestLink) readStates() {
	defer g.worker.Done()
	for {
		var snapshot duelSnapshot
		if err := binary.Read(g.conn, binary.LittleEndian, &snapshot); err != nil {
			g.failed <- err
			return
		}
		now := time.Now()
		g.mu.Lock()
		// If every queued reply can already be shown, only the newest
		// matters until this one is due. Bound the queue during a pause.
		if n := len(g.states); n > 1 && !g.states[n-1].due.After(now) {
			g.states[0] = g.states[n-1]
			g.states = g.states[:1]
		}
		g.states.add(now.Add(g.delay), snapshot)
		g.mu.Unlock()
	}
}

func (g *duelGuestLink) frame(now time.Time, in duelPacket) (duelSnapshot, error) {
	const timeout = 3 * time.Second
	if now.Sub(g.lastFrame) >= duelIdle {
		g.pending = duelPacket{}
	}
	if g.lastFrame.IsZero() || now.Sub(g.lastFrame) > timeout {
		g.lastReply = now // Give a resumed window a fresh response deadline.
	}
	g.lastFrame = now
	select {
	case err := <-g.failed:
		return g.view, err
	default:
	}
	in = in.withEdges(g.pending)
	select {
	case g.writes <- in:
		g.pending = duelPacket{}
	default:
		g.pending = in // Keep the latest axes and any click while the writer is busy.
	}
	g.mu.Lock()
	g.states.deliver(now, func(s duelSnapshot) {
		g.view, g.lastReply = s, now
	})
	g.mu.Unlock()
	if now.Sub(g.lastReply) > timeout {
		return g.view, os.ErrDeadlineExceeded
	}
	return g.view, nil
}

func (g *duelGuestLink) close() {
	close(g.done)
	g.conn.Close()
	g.worker.Wait()
}
