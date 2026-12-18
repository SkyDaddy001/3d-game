package main

import "fmt"

// Chaos events: in Rubber Rumble, every so often a short twist takes over the whole match.
// Each lasts chaosLength seconds, with chaosGap seconds of normal play between them.

const (
	chaosFirst  = 25.0 // seconds into a match before the first event
	chaosLength = 10.0
	chaosGap    = 20.0
)

// chaosEvents are the twists, by key. Giant heads only changes how players look, so it is
// drawn by the client; the server just announces it.
var chaosEvents = []struct{ key, title string }{
	{"lowgrav", "LOW GRAVITY"},
	{"bouncy", "BOUNCY CASTLE"},
	{"shotguns", "SHOTGUN PARTY"},
	{"speedy", "SPEEDY LEGS"},
	{"giant", "GIANT HEADS"},
}

const shotgunSlot = 3 // index of the shotgun in weapons

// stepChaos counts down to the next event, starts and ends events, and applies their effects.
func (m *Match) stepChaos(dt float64) {
	if m.chaos != "" {
		if m.chaosLeft -= dt; m.chaosLeft <= 0 {
			m.endChaos()
		}
	} else {
		if m.chaosNext == 0 {
			m.chaosNext = chaosFirst
		}
		if m.chaosNext -= dt; m.chaosNext <= 0 {
			m.startChaos()
		}
	}
	for _, p := range m.players {
		p.lowGrav = m.chaos == "lowgrav"
		if m.chaos == "shotguns" && p.Alive {
			m.armShotgun(p) // also arms players who come back during the party
		}
	}
}

func (m *Match) startChaos() {
	pick := m.random().Intn(len(chaosEvents))
	if chaosEvents[pick].key == m.chaosLast { // never the same twist twice in a row
		pick = (pick + 1) % len(chaosEvents)
	}
	e := chaosEvents[pick]
	m.chaos, m.chaosTitle, m.chaosLeft, m.chaosLast = e.key, e.title, chaosLength, e.key
	m.logEvent(fmt.Sprintf("Chaos: %s!", e.title))
}

func (m *Match) endChaos() {
	if m.chaos == "shotguns" {
		for _, p := range m.players {
			if p.partyGun {
				p.partyGun = false
				if !p.ownedShotgun {
					p.owned[shotgunSlot] = false
				}
				if p.weapon == shotgunSlot && p.partyPrev != shotgunSlot && p.owned[p.partyPrev] {
					p.weapon = p.partyPrev
				}
			}
		}
	}
	m.chaos, m.chaosTitle = "", ""
	m.chaosNext = chaosGap
}

// armShotgun hands p a loaded shotgun for the party, once, remembering what they held.
func (m *Match) armShotgun(p *Player) {
	if p.partyGun {
		return
	}
	p.ensureAmmo()
	p.partyGun, p.partyPrev, p.ownedShotgun = true, p.weapon, p.owned[shotgunSlot]
	p.owned[shotgunSlot] = true
	p.mags[shotgunSlot] = weapons[shotgunSlot].Mag
	p.reserves[shotgunSlot] = max(p.reserves[shotgunSlot], weapons[shotgunSlot].Reserve)
	p.weapon = shotgunSlot
}

// chaosSpeed is the move speed multiplier from the current event.
func (m *Match) chaosSpeed() float64 {
	if m.chaos == "speedy" {
		return 1.6
	}
	return 1
}

// chaosKnock is the knockback multiplier from the current event.
func (m *Match) chaosKnock() float64 {
	switch m.chaos {
	case "bouncy":
		return 3
	case "lowgrav":
		return 1.6
	}
	return 1
}

// push knocks p away along (dx, dy), scaled and capped for the current chaos event.
func (m *Match) push(p *Player, dx, dy, speed float64) {
	k := m.chaosKnock()
	p.knockCapped(dx, dy, speed*k, knockMax*k)
}
