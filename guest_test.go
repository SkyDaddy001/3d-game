package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

// A guest name is stable for a device, different between devices, and never a valid usertag.
func TestGuestName(t *testing.T) {
	a, b := guestName("token-a"), guestName("token-b")
	if a != guestName("token-a") {
		t.Fatal("a device should always get the same guest name")
	}
	if a == b {
		t.Fatalf("two devices got the same guest name %q", a)
	}
	if !strings.HasPrefix(a, "Guest Duck ") || nameRE.MatchString(a) {
		t.Fatalf("guest name %q should start with Guest Duck and never be a valid usertag", a)
	}
}

// Guests may play Rubber Rumble only; verified players may play anything.
func TestGuestOnlyInRumble(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	if _, guest, ok := playerName(r, "rumble"); !ok || !guest {
		t.Fatalf("a visitor should play Rubber Rumble as a guest: ok=%v guest=%v", ok, guest)
	}
	for _, mode := range []string{"", "solo", "rounds", "bomb", "capture"} {
		if _, _, ok := playerName(r, mode); ok {
			t.Fatalf("a visitor should not play %q without an account", mode)
		}
	}
}

// Guests neither send nor hear voice, and their results are not recorded.
func TestGuestLimits(t *testing.T) {
	m := newArena()
	guest := &Player{ID: 1, Name: guestName("g"), Team: 1, X: 100, Y: 100, Alive: true, guest: true,
		send: make(chan []byte, 8), voice: make(chan []byte, 8)}
	member := &Player{ID: 2, Name: "member", Team: 2, X: 120, Y: 100, Alive: true,
		send: make(chan []byte, 8), voice: make(chan []byte, 8)}
	m.players[1], m.players[2] = guest, member
	frame := []byte{voiceNear, 1, 2, 3}
	if m.Voice(guest, frame) {
		t.Fatal("a guest should not be able to talk")
	}
	m.Voice(member, frame)
	if len(guest.voice) != 0 {
		t.Fatal("a guest should not hear voice")
	}
	done := make(chan []PlayerResult, 1)
	m.OnEnd = func(r []PlayerResult) { done <- r }
	m.started = true
	guest.Place, member.Place = 2, 1
	m.finish("member", 2)
	got := <-done
	if len(got) != 1 || got[0].Name != "member" {
		t.Fatalf("only the member's result should be recorded, got %+v", got)
	}
	for _, r := range got {
		if r.Name == guest.Name {
			t.Fatal("a guest's result should not be recorded")
		}
	}
}
