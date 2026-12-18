package main

import (
	"fmt"
	"math"
	"sort"
)

// Rubber Rumble: a free-for-all around one golden rubber duck. Hold the duck to score; any hit
// knocks it loose. Nobody is out for good: an eliminated player is back in rumbleRespawn
// seconds. The first to duckGoal points wins, or whoever leads when the clock runs out.

const (
	duckGoal      = 60.0
	duckRate      = 5.0  // points per second while holding the duck
	duckPickRange = 24.0 // how close a player must be to grab a loose duck
	duckFriction  = 2.5  // how fast a loose duck slows, per second
	duckPopSpeed  = 280.0
	duckGrabCool  = 0.4 // after a drop, nobody can grab for this long
	duckRegrab    = 1.2 // and the player who dropped it waits this long
	rumbleRespawn = 3.0
	rumbleTime    = 180.0
	rumbleZoneR   = 650.0 // the arena: a fixed ring, small enough to keep everyone close
)

type duckState struct {
	X, Y, vx, vy float64
	carrier      *Player
	cool         float64 // nobody may grab while this is above zero
	dropper      *Player
	dropperCool  float64
}

// startRumble sets up the duck, the clock and a fixed arena, and puts everyone inside it.
func (m *Match) startRumble() {
	m.duck = &duckState{X: center, Y: center}
	m.rumbleLeft = rumbleTime
	m.zoneX, m.zoneY, m.zoneR = center, center, rumbleZoneR
	m.zoneLeft = math.Inf(1) // the ring never shrinks
	for _, p := range m.players {
		p.X, p.Y = m.rumbleSpawn()
	}
}

// rumbleSpawn picks a free spot inside the arena, away from the duck.
func (m *Match) rumbleSpawn() (float64, float64) {
	for try := 0; try < 60; try++ {
		a := m.random().Float64() * 2 * math.Pi
		r := rumbleZoneR * (0.45 + 0.4*m.random().Float64())
		x, y := m.zoneX+math.Cos(a)*r, m.zoneY+math.Sin(a)*r
		if !m.blocked(x, y) && !m.inWater(x, y) {
			return x, y
		}
	}
	return m.zoneX, m.zoneY - rumbleZoneR/2
}

// eliminateRumble takes a player out briefly instead of for good.
func (m *Match) eliminateRumble(p *Player, by string, killer *Player, headshot bool) {
	p.HP = 0
	p.Alive = false
	p.downed = false
	p.respawn = rumbleRespawn
	p.kbX, p.kbY = 0, 0
	if m.duck.carrier == p {
		m.dropDuck(p, killer)
	}
	how := ""
	if headshot {
		how = " (headshot)"
	}
	m.logEvent(fmt.Sprintf("%s eliminated by %s%s", p.Name, by, how))
	if killer != nil {
		killer.kills++
		killer.ensureAmmo()
	}
}

// dropDuck knocks the duck out of the carrier's hands, away from whoever hit them.
func (m *Match) dropDuck(carrier, by *Player) {
	d := m.duck
	d.carrier = nil
	d.X, d.Y = carrier.X, carrier.Y
	dx, dy := math.Cos(m.random().Float64()*2*math.Pi), math.Sin(m.random().Float64()*2*math.Pi)
	if by != nil && by != carrier {
		dx, dy = carrier.X-by.X, carrier.Y-by.Y
	}
	if l := math.Hypot(dx, dy); l > 1e-6 {
		dx, dy = dx/l, dy/l
	}
	speed := duckPopSpeed * (0.8 + 0.4*m.random().Float64())
	d.vx, d.vy = dx*speed, dy*speed
	d.cool, d.dropper, d.dropperCool = duckGrabCool, carrier, duckRegrab
	m.logEvent(fmt.Sprintf("%s dropped the duck", carrier.Name))
}

// stepRumble moves the duck, scores the carrier, brings players back and ends the match.
func (m *Match) stepRumble(dt float64) {
	if m.over {
		return
	}
	m.rumbleLeft -= dt
	m.stepChaos(dt)
	for _, p := range m.players {
		if p.Alive || p.respawn <= 0 {
			continue
		}
		if p.respawn -= dt; p.respawn <= 0 {
			p.respawn = 0
			p.Alive, p.HP = true, 100
			p.X, p.Y = m.rumbleSpawn()
			p.bleed = 0
			p.ensureAmmo()
		}
	}

	d := m.duck
	d.cool = math.Max(0, d.cool-dt)
	d.dropperCool = math.Max(0, d.dropperCool-dt)
	if c := d.carrier; c != nil {
		d.X, d.Y = c.X, c.Y
		c.duckScore += duckRate * dt
	} else {
		// A loose duck slides, slows, bounces off walls and stays inside the ring.
		nx, ny := d.X+d.vx*dt, d.Y+d.vy*dt
		if m.blocked(nx, d.Y) {
			d.vx = -d.vx * 0.5
		} else {
			d.X = nx
		}
		if m.blocked(d.X, ny) {
			d.vy = -d.vy * 0.5
		} else {
			d.Y = ny
		}
		if dx, dy := d.X-m.zoneX, d.Y-m.zoneY; math.Hypot(dx, dy) > m.zoneR-30 {
			l := math.Hypot(dx, dy)
			d.X, d.Y = m.zoneX+dx/l*(m.zoneR-30), m.zoneY+dy/l*(m.zoneR-30)
			if dot := d.vx*dx/l + d.vy*dy/l; dot > 0 {
				d.vx -= 1.6 * dot * dx / l
				d.vy -= 1.6 * dot * dy / l
			}
		}
		fade := math.Exp(-duckFriction * dt)
		d.vx, d.vy = d.vx*fade, d.vy*fade
		if d.cool == 0 {
			var best *Player
			bestD := duckPickRange
			for _, p := range m.players {
				if !p.Alive || p.downed || (p == d.dropper && d.dropperCool > 0) {
					continue
				}
				if dist := math.Hypot(p.X-d.X, p.Y-d.Y); dist < bestD {
					best, bestD = p, dist
				}
			}
			if best != nil {
				d.carrier = best
				d.vx, d.vy = 0, 0
				if best.bot != nil {
					m.honkLocked(best) // bots celebrate a grab
				}
				m.logEvent(fmt.Sprintf("%s grabbed the duck", best.Name))
			}
		}
	}

	leader := m.rumbleLeader()
	if leader != nil && (leader.duckScore >= duckGoal || m.rumbleLeft <= 0) {
		ranked := m.rumbleRanking()
		for i, p := range ranked {
			p.Place = i + 1
		}
		m.finish(leader.Name, len(m.players))
	} else if m.rumbleLeft <= 0 {
		m.finish("nobody", len(m.players))
	}
}

// rumbleRanking orders players by points, then kills, then name.
func (m *Match) rumbleRanking() []*Player {
	ps := make([]*Player, 0, len(m.players))
	for _, p := range m.players {
		ps = append(ps, p)
	}
	sort.Slice(ps, func(i, j int) bool {
		if ps[i].duckScore != ps[j].duckScore {
			return ps[i].duckScore > ps[j].duckScore
		}
		if ps[i].kills != ps[j].kills {
			return ps[i].kills > ps[j].kills
		}
		return ps[i].Name < ps[j].Name
	})
	return ps
}

// rumbleLeader is the player with the most points, or nil if nobody has scored.
func (m *Match) rumbleLeader() *Player {
	r := m.rumbleRanking()
	if len(r) == 0 || r[0].duckScore <= 0 {
		return nil
	}
	return r[0]
}

// RumbleScore is one line of the scoreboard.
type RumbleScore struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Score int    `json:"score"`
}

// RumbleView is what a player sees of the duck and the scores.
type RumbleView struct {
	DuckX   float64       `json:"duckX"`
	DuckY   float64       `json:"duckY"`
	Carrier int           `json:"carrier"` // player ID holding the duck, 0 when loose
	Left    float64       `json:"left"`
	Goal    int           `json:"goal"`
	Top     []RumbleScore `json:"top"`
	Me      int           `json:"me"`
	Respawn float64       `json:"respawn,omitempty"`
	Chaos   string        `json:"chaos,omitempty"`      // the chaos event on now, by key
	Title   string        `json:"chaosTitle,omitempty"` // its name to show
	ChaosIn float64       `json:"chaosIn"`              // seconds left in it, or until the next one
}

func (m *Match) rumbleView(me *Player) *RumbleView {
	if m.duck == nil {
		return nil
	}
	v := &RumbleView{DuckX: m.duck.X, DuckY: m.duck.Y, Left: math.Max(0, m.rumbleLeft), Goal: int(duckGoal),
		Me: int(me.duckScore), Respawn: me.respawn, Chaos: m.chaos, Title: m.chaosTitle, ChaosIn: m.chaosNext}
	if m.chaos != "" {
		v.ChaosIn = m.chaosLeft
	}
	if m.duck.carrier != nil {
		v.Carrier = m.duck.carrier.ID
	}
	for i, p := range m.rumbleRanking() {
		if i == 5 {
			break
		}
		v.Top = append(v.Top, RumbleScore{ID: p.ID, Name: p.Name, Score: int(p.duckScore)})
	}
	return v
}
