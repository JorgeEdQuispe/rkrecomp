package main

import (
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"sync"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const duelAddress = "127.0.0.1:32920"
const duelProtocol = "RKD7"

type duelControls struct {
	Map, Radar bool
	// Sticks are held between messages. Mouse motion is a displacement
	// that must be included exactly once, even on a delayed connection.
	Sticks                                                  [4]int8
	MouseX, MouseY                                          int16
	Slow, Sprint                                            bool
	Side, Forward, Turn, Tilt                               int8
	Hold, Swap, HeavyPress, ForwardPress                    bool
	Attack, Rematch, Jump, Guard, Roll, Heavy, Grip, Change bool
	Chaos, FullStart, MixedButtons                          bool
}

type duelPacket struct {
	Epoch       uint64
	Own, Shared duelControls
	Chat        [chatBytes]byte
}

func (p duelPacket) withEdges(old duelPacket) duelPacket {
	if old.Epoch == p.Epoch {
		if p.Chat[0] == 0 {
			p.Chat = old.Chat
		}
		p.Own = p.Own.withEdges(old.Own)
		p.Shared = p.Shared.withEdges(old.Shared)
	}
	return p
}

type duelWelcome struct {
	Magic [4]byte
	Seat  uint8 // 0 or 1; 2 means the room is full.
	RTT   uint16
	Arena uint8
}

func joinDuel(addr string) (net.Conn, duelWelcome, error) {
	var welcome duelWelcome
	c, err := net.DialTimeout("tcp4", addr, 3*time.Second)
	if err != nil {
		return nil, welcome, fmt.Errorf("no hay sala disponible en esta PC: %w", err)
	}
	c.SetDeadline(time.Now().Add(3 * time.Second))
	if _, err = io.WriteString(c, duelProtocol); err == nil {
		err = binary.Read(c, binary.LittleEndian, &welcome)
	}
	if err == nil {
		switch {
		case string(welcome.Magic[:]) != duelProtocol || welcome.Seat > 2 || welcome.RTT > 500 || int(welcome.Arena) >= len(arenas):
			err = fmt.Errorf("el servidor no es compatible con esta versión del duelo")
		case welcome.Seat == 2:
			err = fmt.Errorf("la sala ya tiene dos jugadores")
		}
	}
	if err != nil {
		c.Close()
		return nil, welcome, err
	}
	c.SetDeadline(time.Time{})
	return c, welcome, nil
}

type duelRoom struct {
	mu       sync.Mutex
	round    *pcRound
	occupied [2]bool
	inputs   [2]duelPacket
	rtt      int
}

// Called under the room lock: a replacement starts a new fight. Inputs
// already in flight for a previous opponent cannot enter this round.
func (r *duelRoom) changeSeat(i int, present bool) {
	r.occupied[i] = present
	r.round.state.Wins = [2]uint32{}
	r.round.state.Beads = [2]uint8{}
	r.round.state.FullStart = false
	r.round.state.Next[i] = 1
	r.round.reset()
	r.round.state.Chat = roomChatLog{}
	r.inputs = [2]duelPacket{}
	r.round.state.Ready = r.occupied[0] && r.occupied[1]
}

func (r *duelRoom) handle(c net.Conn) {
	defer c.Close()
	c.SetDeadline(time.Now().Add(3 * time.Second))
	var hello [4]byte
	if _, err := io.ReadFull(c, hello[:]); err != nil || string(hello[:]) != duelProtocol {
		return
	}
	seat := 2
	r.mu.Lock()
	for i, taken := range r.occupied {
		if !taken {
			seat = i
			r.changeSeat(i, true)
			break
		}
	}
	r.mu.Unlock()
	if seat < 2 {
		log.Printf("Duelo: entró J%d", seat+1)
		defer func() {
			r.mu.Lock()
			r.changeSeat(seat, false)
			r.mu.Unlock()
			log.Printf("Duelo: salió J%d", seat+1)
		}()
	}
	welcome := duelWelcome{Magic: hello, Seat: uint8(seat), RTT: uint16(r.rtt), Arena: r.round.state.Arena}
	if err := binary.Write(c, binary.LittleEndian, welcome); err != nil || seat == 2 {
		return
	}
	for {
		c.SetDeadline(time.Now().Add(10 * time.Second))
		var p duelPacket
		if err := binary.Read(c, binary.LittleEndian, &p); err != nil {
			return
		}
		r.mu.Lock()
		if r.round.state.Ready && p.Epoch == r.round.state.Epoch {
			if p.Chat[0] != 0 {
				r.round.state.Chat.add(seat, p.Chat)
				p.Chat = [chatBytes]byte{}
			}
			r.inputs[seat] = p.withEdges(r.inputs[seat])
		}
		state := r.round.state
		r.mu.Unlock()
		if err := binary.Write(c, binary.LittleEndian, state); err != nil {
			return
		}
	}
}

func (r *duelRoom) tick() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.round.state.Ready {
		return
	}
	first, second := r.inputs[0], r.inputs[1].Own
	shared := first.Shared
	if shared.Sticks != ([4]int8{}) || shared.Side != 0 || shared.Forward != 0 || shared.Turn != 0 || shared.Tilt != 0 || shared.Guard || shared.Heavy || shared.Hold {
		second = shared.withEdges(second)
	} else {
		second = second.withEdges(shared)
	}
	before := r.round.state
	impacts := r.round.step([2]duelControls{first.Own, second}, 1./60)
	if r.round.state.Epoch != before.Epoch {
		r.inputs = [2]duelPacket{}
	} else {
		for i := range r.inputs {
			p := &r.inputs[i]
			p.Own.clearEdges()
			p.Shared.clearEdges()
		}
	}
	if r.rtt > 0 {
		for i, impact := range impacts {
			if impact {
				f := r.round.state.Fighters
				log.Printf("Impacto J%d | distancia %.2f m | vida rival %d -> %d", i+1, rl.Vector3Distance(f[0].Pos, f[1].Pos), before.Fighters[1-i].HP, f[1-i].HP)
			}
		}
	}
}

// The listener and simulation belong to this process, never to either
// client. A standalone room also keeps listening when both seats are empty.
func (r *duelRoom) serve(ctx context.Context, ln net.Listener, children <-chan error, pending int) error {
	ctx, cancel := context.WithCancel(ctx)
	accepted := make(chan net.Conn)
	acceptErr := make(chan error, 1)
	var workers sync.WaitGroup
	defer func() { cancel(); ln.Close(); workers.Wait() }()
	workers.Add(1)
	go func() {
		defer workers.Done()
		for {
			c, err := ln.Accept()
			if err != nil {
				acceptErr <- err
				return
			}
			select {
			case accepted <- c:
			case <-ctx.Done():
				c.Close()
				return
			}
		}
	}()
	ticks := time.NewTicker(time.Second / 60)
	defer ticks.Stop()
	var childErr error
	for {
		select {
		case <-ctx.Done():
			return nil
		case err := <-acceptErr:
			return err
		case c := <-accepted:
			workers.Add(1)
			go func() {
				defer workers.Done()
				stop := context.AfterFunc(ctx, func() { c.Close() })
				defer stop()
				r.handle(c)
			}()
		case err := <-children:
			pending--
			if err != nil {
				childErr = err
				log.Printf("Ventana de duelo: %v", err)
			}
		case <-ticks.C:
			r.tick()
			if children != nil && pending == 0 {
				r.mu.Lock()
				empty := r.occupied == [2]bool{}
				r.mu.Unlock()
				if empty {
					return childErr
				}
			}
		}
	}
}

func runDuelServer(ln net.Listener, dir, gpu string, rtt, arenaID int, launch bool) error {
	defer ln.Close()
	round, err := loadDuelRound(dir, arenaID)
	if err != nil {
		return fmt.Errorf("no se pudo preparar %s: %w", arenas[arenaID], err)
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	log.Printf("Servidor de duelo listo en %s | %s | RTT simulado %d ms", ln.Addr(), arenas[arenaID], rtt)
	room := duelRoom{round: round, rtt: rtt}
	if !launch {
		return room.serve(ctx, ln, nil, 0)
	}
	children := make(chan error, 2)
	for range 2 {
		if err := startDuelPlayer(ctx, dir, gpu, children); err != nil {
			return err
		}
	}
	return room.serve(ctx, ln, children, 2)
}

func startDuelPlayer(ctx context.Context, dir, gpu string, done chan<- error) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	child := exec.CommandContext(ctx, exe, "-duelo-entrar", "-game", dir, "-gpu", gpu)
	child.Stdout, child.Stderr = os.Stdout, os.Stderr
	if err := child.Start(); err != nil {
		return err
	}
	go func() { done <- child.Wait() }()
	return nil
}
