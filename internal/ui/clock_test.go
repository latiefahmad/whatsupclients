package ui

import (
	"slices"
	"testing"
	"time"

	"github.com/latiefahmad/whatsupclients/internal/daytime"
	"github.com/latiefahmad/whatsupclients/internal/mock"
)

// Settings > Chats > Time format picks a clock whatever the system's is.
// Adapted from upstream's format test: this fork picks the clock on a
// settings radio page instead of a dialog.
func TestClockSetting(t *testing.T) {
	defer func(f func() bool) { systemTwelveHour = f; daytime.SetTwelve(false) }(systemTwelveHour)
	u := New(mock.New())
	at := time.Date(2026, 10, 2, 21, 5, 0, 0, time.UTC)
	for _, c := range []struct {
		clock     string
		system    bool // the system's clock is a 12-hour one
		want, row string
	}{
		{"12", false, "9:05 PM", "12-hour"},
		{"24", true, "21:05", "24-hour"},
		{"", true, "9:05 PM", "System default"},
		{"", false, "21:05", "System default"},
	} {
		systemTwelveHour = func() bool { return c.system }
		u.setClock(c.clock)
		if got := daytime.Format(at); got != c.want {
			t.Errorf("clock %q, system %v writes %q, want %q", c.clock, c.system, got, c.want)
		}
		u.readClock() // the window gets focus
		if got := daytime.Format(at); got != c.want {
			t.Errorf("clock %q after a focus writes %q, want %q", c.clock, got, c.want)
		}
		if got := clockNames[u.backend.Pref(prefClock)]; got != c.row {
			t.Errorf("the row says %q, want %q", got, c.row)
		}
	}
	if !slices.Contains(appPrefs, prefClock) {
		t.Error("the clock stays behind when another account opens")
	}
}
