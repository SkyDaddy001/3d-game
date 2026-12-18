package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"net/http"
)

// Guests: someone opening an invite link can play Rubber Rumble straight away, without
// choosing a usertag or verifying an email. Guests get a name from their device, cannot send or
// hear voice, and their results are not recorded. Signing up keeps their stats from then on.
// Every other mode still needs a verified account.

// guestName is a stable name for a device that has no usertag yet. It has spaces, which a
// usertag never does, so it can never match or impersonate a real player.
func guestName(token string) string {
	sum := sha256.Sum256([]byte("guest:" + token))
	return fmt.Sprintf("Guest Duck %04d", binary.BigEndian.Uint32(sum[:4])%10000)
}

// playerName returns the name this request plays under, and whether it is a guest. ok is false
// when this request may not play in a room of the given mode.
func playerName(r *http.Request, mode string) (name string, guest, ok bool) {
	if ready(r) {
		return sessionFrom(r).acc.Name, false, true
	}
	if mode == "rumble" {
		return guestName(sessionFrom(r).token), true, true
	}
	return "", false, false
}

// MarkGuest flags p as a guest: no voice, and no recorded results.
func (m *Match) MarkGuest(p *Player) {
	m.mu.Lock()
	defer m.mu.Unlock()
	p.guest = true
}
