package main

import "testing"

func rumbleArena() *Match {
	m := newArena()
	m.Mode = "rumble"
	m.started = true
	return m
}

// A loose duck is grabbed by the nearest player, who then scores while holding it.
func TestDuckGrabAndScore(t *testing.T) {
	m := rumbleArena()
	a := &Player{ID: 1, Name: "a", Team: 1, X: center + 10, Y: center, Alive: true, HP: 100}
	m.players[1] = a
	m.startRumble()
	a.X, a.Y = center+10, center
	m.step(1.0 / 30)
	if m.duck.carrier != a {
		t.Fatal("the nearby player should grab the duck")
	}
	for i := 0; i < 30*2; i++ {
		m.step(1.0 / 30)
	}
	if a.duckScore < 9 || a.duckScore > 11 {
		t.Fatalf("two seconds of holding scored %.1f, want about 10", a.duckScore)
	}
}

// Any hit knocks the duck loose, away from the attacker, and the carrier cannot grab it straight back.
func TestHitDropsDuck(t *testing.T) {
	m := rumbleArena()
	a := &Player{ID: 1, Name: "a", Team: 1, X: center, Y: center, Alive: true, HP: 100}
	b := &Player{ID: 2, Name: "b", Team: 2, X: center - 200, Y: center, Alive: true, HP: 100}
	m.players[1], m.players[2] = a, b
	m.startRumble()
	a.X, a.Y, b.X, b.Y = center, center, center-200, center
	m.step(1.0 / 30)
	m.hurt(a, b, 10, false)
	if m.duck.carrier != nil {
		t.Fatal("a hit should knock the duck loose")
	}
	if m.duck.vx <= 0 {
		t.Fatalf("the duck should fly away from the attacker (+x), vx=%.1f", m.duck.vx)
	}
	m.step(1.0 / 30)
	if m.duck.carrier == a {
		t.Fatal("the player who dropped the duck should not grab it straight back")
	}
}

// An eliminated player comes back after rumbleRespawn seconds with full health, inside the ring.
func TestRumbleRespawn(t *testing.T) {
	m := rumbleArena()
	a := &Player{ID: 1, Name: "a", Team: 1, X: center, Y: center, Alive: true, HP: 100}
	b := &Player{ID: 2, Name: "b", Team: 2, X: center + 300, Y: center, Alive: true, HP: 100}
	m.players[1], m.players[2] = a, b
	m.startRumble()
	m.eliminate(a, "b", b, false)
	if a.Alive || m.over {
		t.Fatal("the player should be out for now, and the match should go on")
	}
	for i := 0; i < int(30*rumbleRespawn)+2; i++ {
		m.step(1.0 / 30)
	}
	if !a.Alive || a.HP != 100 {
		t.Fatalf("the player should be back with full health, alive=%v hp=%.0f", a.Alive, a.HP)
	}
	if d := dist2(a.X, a.Y, m.zoneX, m.zoneY); d > rumbleZoneR*rumbleZoneR {
		t.Fatal("the player should come back inside the ring")
	}
	if b.kills != 1 {
		t.Fatalf("the eliminator should get the kill, kills=%d", b.kills)
	}
}

// The first to the goal wins and everyone is placed by points.
func TestRumbleWinner(t *testing.T) {
	m := rumbleArena()
	a := &Player{ID: 1, Name: "a", Team: 1, X: center, Y: center, Alive: true, HP: 100}
	b := &Player{ID: 2, Name: "b", Team: 2, X: center + 300, Y: center, Alive: true, HP: 100}
	m.players[1], m.players[2] = a, b
	m.startRumble()
	a.duckScore, b.duckScore = duckGoal-1, 40
	a.X, a.Y = center, center
	for i := 0; i < 30 && !m.over; i++ {
		m.step(1.0 / 30)
	}
	if !m.over || m.winner != "a" || a.Place != 1 || b.Place != 2 {
		t.Fatalf("over=%v winner=%q places a=%d b=%d", m.over, m.winner, a.Place, b.Place)
	}
}

func dist2(x1, y1, x2, y2 float64) float64 { return (x1-x2)*(x1-x2) + (y1-y2)*(y1-y2) }
