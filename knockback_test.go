package main

import (
	"math"
	"testing"
)

// A push carries the player away and fades out within about a second.
func TestKnockPushesAndFades(t *testing.T) {
	m := newArena()
	m.started = true
	p := &Player{ID: 1, Name: "p", Team: 1, X: 500, Y: 500, Alive: true, HP: 100}
	m.players[1] = p
	p.knock(1, 0, 200)
	for i := 0; i < 30; i++ {
		m.step(1.0 / 30)
	}
	moved := p.X - 500
	if moved < 14 || moved > 24 {
		t.Fatalf("a 200 u/s push moved the player %.1f units, want about 20", moved)
	}
	if p.Y != 500 {
		t.Fatalf("the push should not move the player sideways, Y=%.1f", p.Y)
	}
	if p.kbX != 0 || p.kbY != 0 {
		t.Fatalf("the push should have faded after a second, left %.2f,%.2f", p.kbX, p.kbY)
	}
}

// Pushes add up but never beyond knockMax.
func TestKnockIsCapped(t *testing.T) {
	p := &Player{}
	for i := 0; i < 10; i++ {
		p.knock(0, 1, 300)
	}
	if v := math.Hypot(p.kbX, p.kbY); v > knockMax+1e-9 {
		t.Fatalf("push speed %.1f, want at most %.1f", v, knockMax)
	}
}

// A push slides against a wall like walking does: it never carries a player through.
func TestKnockStopsAtWall(t *testing.T) {
	m := newArena()
	m.started = true
	m.obstacles = []Rect{{X: 530, Y: 400, W: 40, H: 200}}
	p := &Player{ID: 1, Name: "p", Team: 1, X: 500, Y: 500, Alive: true, HP: 100}
	m.players[1] = p
	p.knock(1, 0, knockMax)
	for i := 0; i < 30; i++ {
		m.step(1.0 / 30)
	}
	if p.X >= 530-playerRadius {
		t.Fatalf("the player was pushed into or through the wall, X=%.1f", p.X)
	}
}

// A grenade blast pushes players away from it, harder nearer the centre.
func TestBlastPushesAway(t *testing.T) {
	m := newArena()
	m.started = true
	thrower := &Player{ID: 1, Name: "t", Team: 1, X: 100, Y: 100, Alive: true, HP: 100}
	near := &Player{ID: 2, Name: "n", Team: 2, X: 530, Y: 500, Alive: true, HP: 200}
	far := &Player{ID: 3, Name: "f", Team: 2, X: 500, Y: 570, Alive: true, HP: 200}
	m.players[1], m.players[2], m.players[3] = thrower, near, far
	m.explode(&Grenade{X: 500, Y: 500, owner: thrower})
	if near.kbX <= 0 || math.Abs(near.kbY) > 1e-9 {
		t.Fatalf("near player should be pushed straight away (+x), got %.1f,%.1f", near.kbX, near.kbY)
	}
	if far.kbY <= 0 {
		t.Fatalf("far player should be pushed away (+y), got %.1f,%.1f", far.kbX, far.kbY)
	}
	if math.Hypot(near.kbX, near.kbY) <= math.Hypot(far.kbX, far.kbY) {
		t.Fatal("the nearer player should be pushed harder")
	}
}
