package main

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"os"
	"testing"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestPCDuelHitAndRematch(t *testing.T) {
	level := &geometry{collisionMeshes: []collisionMesh{}}
	actor := &geometry{class: &classes[1]}
	r := pcRound{duration: .5, impact: .25}
	r.bodies = [2]scene{{level: level, actor: actor}, {level: level, actor: actor}}
	r.starts[1] = duelFighter{Pos: rl.Vector3{Z: -1.45}, Facing: 180}
	r.reset()
	attack := [2]duelControls{{Attack: true}, {}}
	r.step(attack, .1)
	// Move out of reach between the click and the impact.
	r.bodies[1].pos.Z = -4
	for range 5 {
		r.step([2]duelControls{}, .1)
	}
	if r.state.Fighters[1].HP != 150 || r.state.Fighters[1].HitLeft != 0 || r.state.Chains[0].Hits != 0 {
		t.Fatal("impact used the position at button press")
	}
	r.reset()
	for range 10 {
		// Repeated clicks during the swing must not shorten the cooldown.
		before := r.state.Fighters[1]
		r.step(attack, .05)
		f := r.state.Fighters[1]
		if f.HP < before.HP {
			if f.HitLeft != contactFlashLife || f.HitPoint != rl.Vector3Add(f.Pos, up) || r.state.Fighters[0].HitLeft != 0 {
				t.Fatal("missing flash on the struck fighter", r.state)
			}
		} else if f.HitLeft != max(0, before.HitLeft-.05) {
			t.Fatal("flash refreshed without damage", f)
		}
	}
	if f := r.state.Fighters[1]; f.HP != 134 || f.Armor != 134 {
		t.Fatalf("one basic sword hit: %+v", f)
	}
	if h := r.state.Chains[0]; h.Hits != 1 || h.Damage != 32 {
		t.Fatalf("expected one confirmed hit including armor: %+v", h)
	}
	for range 200 {
		r.step(attack, .05)
	}
	if r.state.Fighters[1].HP != 0 || r.state.Fighters[0].HP != 150 {
		t.Fatal("unexpected result", r.state)
	}
	r.step([2]duelControls{{}, {Rematch: true}}, .05)
	if r.state.Chains != ([2]hitChain{}) {
		t.Fatal("rematch retained hit counters")
	}
	for i, f := range r.state.Fighters {
		if f.HP != 150 || f.Armor != 150 || f.Pos != r.starts[i].Pos || r.bodies[i].level.duel.playerWait != 0 || f.HitLeft != 0 {
			t.Fatal("rematch carried state over", f)
		}
	}
}

func TestPCDuelRoomRejoin(t *testing.T) {
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	r := &pcRound{duration: .18, impact: .1}
	r.starts[1] = duelFighter{Pos: rl.Vector3{Z: -1.45}, Facing: 180}
	level := &geometry{collisionMeshes: []collisionMesh{}}
	for i := range r.bodies {
		r.bodies[i] = scene{actor: &geometry{class: &classes[1]}, level: level}
	}
	room := duelRoom{round: r, rtt: 100}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- room.serve(ctx, ln, nil, 0) }()
	defer func() {
		cancel()
		if err := <-done; err != nil {
			t.Error(err)
		}
	}()
	join := func(seat int) net.Conn {
		t.Helper()
		c, w, err := joinDuel(addr)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { c.Close() })
		if int(w.Seat) != seat || w.RTT != 100 {
			t.Fatalf("unexpected seat: %+v", w)
		}
		return c
	}
	exchange := func(c net.Conn, packet duelPacket) duelSnapshot {
		t.Helper()
		c.SetDeadline(time.Now().Add(time.Second))
		if err := binary.Write(c, binary.LittleEndian, packet); err != nil {
			t.Fatal(err)
		}
		var s duelSnapshot
		if err := binary.Read(c, binary.LittleEndian, &s); err != nil {
			t.Fatal(err)
		}
		return s
	}
	await := func(c net.Conn, check func(duelSnapshot) bool) duelSnapshot {
		t.Helper()
		until := time.Now().Add(2 * time.Second)
		for {
			s := exchange(c, duelPacket{})
			if check(s) {
				return s
			}
			if time.Now().After(until) {
				t.Fatalf("unexpected room state %+v", s)
			}
			time.Sleep(5 * time.Millisecond)
		}
	}
	j1 := join(0)
	if s := exchange(j1, duelPacket{}); s.Ready {
		t.Fatal("started with one player")
	}
	j2 := join(1)
	s := exchange(j1, duelPacket{})
	if !s.Ready {
		t.Fatal("second player did not start the round")
	}
	if c, _, err := joinDuel(addr); err == nil {
		c.Close()
		t.Fatal("accepted third player")
	}
	message := duelPacket{Epoch: s.Epoch}
	copy(message.Chat[:], "¡Hola desde J2!")
	exchange(j2, message)
	var chat fieldChat
	var seen uint64
	reply := exchange(j1, duelPacket{})
	reply.Chat.receive(&chat, &seen, 0)
	reply.Chat.receive(&chat, &seen, 1)
	if len(chat.history) != 1 || chat.history[0] != "J2  ·  ¡Hola desde J2!" {
		t.Fatalf("chat en J1: %v", chat.history)
	}
	old := duelPacket{Epoch: s.Epoch, Own: duelControls{Attack: true}}
	exchange(j1, old)
	await(j2, func(s duelSnapshot) bool { return s.Fighters[1].HP == 134 })
	j1.Close()
	waiting := await(j2, func(s duelSnapshot) bool { return !s.Ready })
	if waiting.Fighters[1].HP != 150 || waiting.Chains != ([2]hitChain{}) {
		t.Fatal("stale round in lobby", waiting)
	}
	replacement := join(0)
	fresh := exchange(replacement, duelPacket{})
	if !fresh.Ready || fresh.Epoch == s.Epoch || fresh.Epoch == waiting.Epoch {
		t.Fatal("missing new round", fresh)
	}
	exchange(j2, old)
	room.mu.Lock()
	buffered := room.inputs[1]
	room.mu.Unlock()
	if buffered != (duelPacket{}) {
		t.Fatal("stale input survived replacement", buffered)
	}
	exchange(j2, duelPacket{Epoch: fresh.Epoch, Own: duelControls{Attack: true}})
	await(replacement, func(s duelSnapshot) bool { return s.Fighters[0].HP == 134 })
	replacement.Close()
	j2.Close()
	// A standalone server also survives an empty room.
	until := time.Now().Add(time.Second)
	for {
		room.mu.Lock()
		empty := room.occupied == [2]bool{}
		room.mu.Unlock()
		if empty {
			break
		}
		if time.Now().After(until) {
			t.Fatal("seats were not released")
		}
		time.Sleep(time.Millisecond)
	}
	join(0)
}

func TestPCDuelDelayedDodge(t *testing.T) {
	// Only the clock and the flat floor are synthetic. Use the actual
	// movement input, collision, swing, armor, hit flash and counters.
	floor := appendFace(nil, rl.Vector3{X: -30, Z: -30}, rl.Vector3{Z: 30}, rl.Vector3{X: 30, Z: -30})
	level := &geometry{collisionMeshes: []collisionMesh{}, staticCollision: buildCollisionTree(floor)}
	actor := &geometry{class: &classes[1]}
	for _, fps := range []int{30, 60, 120} {
		for _, tc := range []struct {
			rtt, dodgeMS int
			hit          bool
		}{
			{0, 20, false}, {100, 20, false}, {100, 240, true}, {100, 1000, true}, {500, 20, true},
		} {
			t.Run(fmt.Sprintf("%dHz/%dms/retreat%d", fps, tc.rtt, tc.dodgeMS), func(t *testing.T) {
				r := pcRound{duration: .5, impact: .25}
				r.bodies = [2]scene{{level: level, actor: actor}, {level: level, actor: actor}}
				r.starts[1] = duelFighter{Pos: rl.Vector3{Z: -1.45}, Facing: 180}
				r.reset()
				var inputs duelInputDelay
				var snapshots duelTimeline[duelSnapshot]
				var guest duelSnapshot
				delay := time.Duration(tc.rtt) * time.Millisecond / 2
				start := time.Now()
				for i := 0; i <= fps; i++ {
					elapsed := time.Second * time.Duration(i) / time.Duration(fps)
					now := start.Add(elapsed)
					cmd := duelControls{}
					if elapsed >= time.Duration(tc.dodgeMS)*time.Millisecond && elapsed < 550*time.Millisecond {
						cmd.Forward = -1
					}
					in := inputs.advance(now, delay, cmd)
					r.step([2]duelControls{{Attack: i == 0}, in}, 1/float32(fps))
					snapshots.add(now.Add(delay), r.state)
					snapshots.deliver(now, func(s duelSnapshot) { guest = s })
				}
				want := int32(150)
				if tc.hit {
					want = 134
				}
				// Compare the final state after its return trip, not against
				// a snapshot which is legitimately still in flight.
				snapshots.deliver(start.Add(time.Second+delay), func(s duelSnapshot) { guest = s })
				f := r.state.Fighters[1]
				if f.HP != want || f.Armor != want || guest != r.state {
					t.Fatalf("host %+v, guest %+v, want HP and armor %d", r.state, guest, want)
				}
			})
		}
	}
}

func TestPCDuelGuestStreamsBeforeFirstReply(t *testing.T) {
	host, guest := net.Pipe()
	defer host.Close()
	link := newDuelGuestLink(guest, 50*time.Millisecond)
	defer link.close()
	received := make(chan duelPacket)
	stop := make(chan struct{})
	defer close(stop)
	go func() {
		for range 4 {
			var in duelPacket
			if binary.Read(host, binary.LittleEndian, &in) != nil {
				return
			}
			select {
			case received <- in:
			case <-stop:
				return
			}
		}
		binary.Write(host, binary.LittleEndian, duelSnapshot{Ready: true})
	}()
	start := time.Now()
	for i := range 4 {
		input := duelPacket{Epoch: 1, Own: duelControls{Side: int8(i % 2), Attack: i == 0}}
		state, err := link.frame(start, input)
		if err != nil || state.Ready {
			t.Fatalf("early reply %v, %v", state, err)
		}
		select {
		case got := <-received:
			if got != input {
				t.Fatal(got, input)
			}
		case <-time.After(time.Second):
			t.Fatal("client waited for the previous reply before sending input")
		}
	}
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		now := time.Now()
		state, err := link.frame(now, duelPacket{})
		if err != nil {
			t.Fatal(err)
		}
		if state.Ready {
			if now.Sub(start) < link.delay {
				t.Fatal("snapshot skipped the return delay")
			}
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("first snapshot never appeared")
}

func TestPCDuelInputDelayKeepsClickBetweenFrames(t *testing.T) {
	const delay = 50 * time.Millisecond
	start := time.Now()
	var line duelInputDelay
	move := duelControls{Forward: -1}
	press := move
	press.Attack = true
	for _, tick := range []struct {
		ms       int
		in, want duelControls
	}{
		{0, press, duelControls{}},
		{4, move, duelControls{}},
		{49, move, duelControls{}},
		{56, duelControls{}, press}, // press and release arrived during one long frame
		{90, duelControls{}, move},  // hold the direction, do not repeat the edge
		{106, duelControls{}, duelControls{}},
		{160, press, duelControls{}},
		{1160, duelControls{}, duelControls{}}, // discard a click left queued across a stall
	} {
		if got := line.advance(start.Add(time.Duration(tick.ms)*time.Millisecond), delay, tick.in); got != tick.want {
			t.Fatalf("at %d ms got %+v, want %+v", tick.ms, got, tick.want)
		}
	}
}

func TestPCDuelGuestPausedWindow(t *testing.T) {
	host, guest := net.Pipe()
	defer host.Close()
	host.SetDeadline(time.Now().Add(6 * time.Second))
	link := newDuelGuestLink(guest, 0)
	defer link.close()
	action := duelPacket{Epoch: 7, Own: duelControls{Forward: -1, Attack: true, Hold: true},
		Shared: duelControls{Jump: true, Side: 1}}
	copy(action.Chat[:], "hola")
	if _, err := link.frame(time.Now(), action); err != nil {
		t.Fatal(err)
	}
	// Simulate a render thread stalled on its first scene. Neither seat
	// should keep moving, repeat a click or resend the chat message.
	for i := range 4 {
		var input duelPacket
		if err := binary.Read(host, binary.LittleEndian, &input); err != nil {
			t.Fatal(err)
		}
		want := duelPacket{Epoch: 7}
		if i == 0 {
			want = action
		}
		if input != want {
			t.Fatalf("packet %d: got %+v, want %+v", i, input, want)
		}
		if err := binary.Write(host, binary.LittleEndian, duelSnapshot{Epoch: 7, Ready: true, Taken: uint64(i)}); err != nil {
			t.Fatal(err)
		}
	}
	deadline := time.Now().Add(time.Second)
	for {
		link.mu.Lock()
		n := len(link.states)
		latest := n > 0 && link.states[n-1].value.Taken == 3
		link.mu.Unlock()
		if n > 2 {
			t.Fatalf("%d obsolete snapshots accumulated during pause", n)
		}
		if latest {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("paused window stopped receiving room state")
		}
		time.Sleep(time.Millisecond)
	}
	link.pending = action
	fresh := duelPacket{Epoch: 7, Own: duelControls{Guard: true}}
	state, err := link.frame(time.Now(), fresh)
	if err != nil || !state.Ready || state.Taken != 3 {
		t.Fatalf("resume dropped the latest state: %v, %v", state.Taken, err)
	}
	var resumed duelPacket
	if err := binary.Read(host, binary.LittleEndian, &resumed); err != nil || resumed != fresh {
		t.Fatalf("stale input after resume: %+v, %v", resumed, err)
	}
}

func TestPCDuelGuestSilentPeer(t *testing.T) {
	host, guest := net.Pipe()
	defer host.Close()
	link := newDuelGuestLink(guest, 0)
	defer link.close()
	start := time.Now()
	for frame := range 4 {
		if _, err := link.frame(start.Add(time.Duration(frame)*time.Second), duelPacket{}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := link.frame(start.Add(4*time.Second), duelPacket{}); !errors.Is(err, os.ErrDeadlineExceeded) {
		t.Fatal("missing silent-peer timeout", err)
	}
}
