package main

import "bytes"

// Include a bounded tail in snapshots: the render thread may skip intermediate
// replies. Author identity comes from the server's seat, never from user text.
type roomChatLine struct {
	Seat uint8
	Text [chatBytes]byte
}
type roomChatLog struct {
	Count uint64
	Lines [4]roomChatLine
}

func (l *roomChatLog) add(seat int, wire [chatBytes]byte) {
	msg := cleanChat(string(bytes.TrimRight(wire[:], "\x00")))
	if msg == "" {
		return
	}
	line := roomChatLine{Seat: uint8(seat)}
	copy(line.Text[:], msg)
	l.Lines[l.Count%uint64(len(l.Lines))] = line
	l.Count++
}
func (l *roomChatLog) receive(c *fieldChat, seen *uint64, now float64) {
	if l.Count > *seen+uint64(len(l.Lines)) {
		*seen = l.Count - uint64(len(l.Lines))
	}
	for *seen < l.Count {
		line := &l.Lines[*seen%uint64(len(l.Lines))]
		author := "J1"
		if line.Seat == 1 {
			author = "J2"
		}
		c.record(author, string(bytes.TrimRight(line.Text[:], "\x00")), now)
		*seen++
	}
}
