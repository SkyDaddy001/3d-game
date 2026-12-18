package main

import (
	"math"
	"testing"
)

func chaosArena() (*Match, *Player) {
	m := newArena()
	m.Mode = "rumble"
	m.started = true
	p := &Player{ID: 1, Name: "a", Team: 1, X: center + 200, Y: center, Alive: true, HP: 100}
	m.players[1] = p
	m.startRumble()
	p.X, p.Y = center+200, center
	return m, p
}

// The first event starts after chaosFirst seconds, lasts chaosLength, and the next one is a different twist.
func TestChaosTiming(t *testing.T) {
	m, _ := chaosArena()
	for i := 0; i < int(30*(chaosFirst-1)); i++ {
		m.step(1.0 / 30)
	}
	if m.chaos != "" {
		t.Fatalf("no event should start before %.0f s, got %q", chaosFirst, m.chaos)
	}
	for i := 0; i < 60; i++ {
		m.step(1.0 / 30)
	}
	first := m.chaos
	if first == "" {
		t.Fatal("an event should have started")
	}
	for i := 0; i < int(30*chaosLength)+2; i++ {
		m.step(1.0 / 30)
	}
	if m.chaos != "" {
		t.Fatalf("the event should end after %.0f s, still %q", chaosLength, m.chaos)
	}
	for i := 0; i < int(30*chaosGap)+2; i++ {
		m.step(1.0 / 30)
	}
	if m.chaos == "" || m.chaos == first {
		t.Fatalf("a different event should follow the gap: first %q, next %q", first, m.chaos)
	}
}

// Low gravity: a jump goes much higher.
func TestChaosLowGravity(t *testing.T) {
	peak := func(low bool) float64 {
		p := &Player{Alive: true, lowGrav: low, wantJump: true}
		top := 0.0
		for i := 0; i < 300; i++ {
			p.updateStance(1.0 / 60)
			top = math.Max(top, p.Z)
		}
		return top
	}
	if normal, low := peak(false), peak(true); low < normal*4 {
		t.Fatalf("a low-gravity jump peaked at %.1f, normal %.1f: want several times higher", low, normal)
	}
}

// Bouncy castle: knockback is three times as strong, with a higher cap.
func TestChaosBouncy(t *testing.T) {
	m, p := chaosArena()
	m.push(p, 1, 0, 100)
	normal := p.kbX
	p.kbX = 0
	m.chaos = "bouncy"
	m.push(p, 1, 0, 100)
	if math.Abs(p.kbX-3*normal) > 1e-9 {
		t.Fatalf("bouncy push %.1f, want 3 x %.1f", p.kbX, normal)
	}
	p.kbX = 0
	m.push(p, 1, 0, 10000)
	if p.kbX <= knockMax || p.kbX > 3*knockMax+1e-9 {
		t.Fatalf("bouncy cap should be 3 x knockMax, got %.1f", p.kbX)
	}
}

// Shotgun party: everyone gets a loaded shotgun, and it is taken back afterwards from those who did not own one.
func TestChaosShotgunParty(t *testing.T) {
	m, p := chaosArena()
	p.ensureAmmo()
	m.chaos, m.chaosLeft = "shotguns", 1
	m.stepChaos(1.0 / 30)
	if p.weapon != shotgunSlot || !p.owned[shotgunSlot] || p.mags[shotgunSlot] == 0 {
		t.Fatalf("the player should hold a loaded shotgun: weapon=%d owned=%v mag=%d", p.weapon, p.owned[shotgunSlot], p.mags[shotgunSlot])
	}
	m.chaosLeft = 0.01
	m.stepChaos(1.0 / 30)
	if p.owned[shotgunSlot] || p.weapon != 0 {
		t.Fatalf("after the party the borrowed shotgun should be gone and the pistol back: weapon=%d owned=%v", p.weapon, p.owned[shotgunSlot])
	}
}
