package main

import "testing"

// A honk reaches players in hearing range, not those beyond, and only one a second is accepted.
func TestHonkRangeAndCooldown(t *testing.T) {
	m := newArena()
	a := &Player{ID: 1, Name: "a", X: 100, Y: 100, Alive: true}
	near := &Player{ID: 2, Name: "n", X: 300, Y: 100, Alive: true}
	far := &Player{ID: 3, Name: "f", X: 100 + hearRange + 50, Y: 100, Alive: true}
	m.players[1], m.players[2], m.players[3] = a, near, far
	if !m.Honk(a) {
		t.Fatal("first honk should be accepted")
	}
	if m.Honk(a) {
		t.Fatal("a second honk within a second should be refused")
	}
	if got := m.honksFor(near); len(got) != 1 || got[0].ID != 1 {
		t.Fatalf("near player should hear one honk from a, got %+v", got)
	}
	if got := m.honksFor(far); len(got) != 0 {
		t.Fatalf("far player should hear nothing, got %+v", got)
	}
	if got := m.honksFor(a); len(got) != 1 {
		t.Fatal("the honker should see their own honk")
	}
	a.Alive = false
	a.honkAt = a.honkAt.Add(-2 * honkCooldown)
	if m.Honk(a) {
		t.Fatal("an eliminated player should not honk")
	}
}
