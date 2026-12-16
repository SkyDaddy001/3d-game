package main

import (
	"math"
	"time"
)

// Honk: a goofy horn anyone can press. Everyone within hearing range hears it and sees a
// "HONK!" pop over the player. There is nothing to say, so nothing to moderate.

const honkCooldown = time.Second

// HonkView is one honk as a nearby player sees it.
type HonkView struct {
	ID int     `json:"id"`
	X  float64 `json:"x"`
	Y  float64 `json:"y"`
}

// Honk queues a honk from p, at most one a second. It reports whether it was accepted.
func (m *Match) Honk(p *Player) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.honkLocked(p)
}

func (m *Match) honkLocked(p *Player) bool {
	if p.gone || !p.Alive {
		return false
	}
	now := time.Now()
	if !p.honkAt.IsZero() && now.Sub(p.honkAt) < honkCooldown {
		return false
	}
	p.honkAt = now
	m.honks = append(m.honks, p)
	return true
}

// honksFor returns the honks this player should hear in the next snapshot, their own included.
func (m *Match) honksFor(me *Player) []HonkView {
	var out []HonkView
	for _, p := range m.honks {
		if math.Hypot(p.X-me.X, p.Y-me.Y) <= hearRange {
			out = append(out, HonkView{ID: p.ID, X: p.X, Y: p.Y})
		}
	}
	return out
}
