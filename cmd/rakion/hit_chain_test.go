package main

import "testing"

func TestHitChainOnlyExtendsOnDamage(t *testing.T) {
	var h hitChain
	h.record(12)
	h.advance(.75)
	h.record(8)
	h.advance(1.5)
	h.record(0)
	if h.Hits != 2 || h.Damage != 20 || h.Left != .5 {
		t.Fatalf("two hits followed by a miss: %+v", h)
	}
	h.advance(.5)
	h.record(3)
	if h.Hits != 1 || h.Damage != 3 {
		t.Fatalf("damage carried over after the chain expired: %+v", h)
	}
}
