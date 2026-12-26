package data_test

import (
	"testing"

	"github.com/nathancmiguel/Bangboo/internal/data"
)

func TestLoad(t *testing.T) {
	d, err := data.Load("../../data")
	if err != nil {
		t.Fatalf("Load returned unexpected error: %v", err)
	}

	if d.Colors.Default != 0x2B2D31 {
		t.Errorf("Colors.Default = %#x, want 0x2b2d31", d.Colors.Default)
	}
	if d.Colors.Primary != 0x3b82f6 {
		t.Errorf("Colors.Primary = %#x, want 0x3b82f6", d.Colors.Primary)
	}
	if d.Colors.Royal != 0x1447E6 {
		t.Errorf("Colors.Royal = %#x, want 0x1447e6", d.Colors.Royal)
	}

	check, ok := d.Emojis.Get("check")
	if !ok {
		t.Fatalf("expected static emoji 'check' to exist")
	}
	if check.String() != "<:check:1374026394589331478>" {
		t.Errorf("check.String() = %q, want %q", check.String(), "<:check:1374026394589331478>")
	}
	if check.Animated {
		t.Errorf("check.Animated = true, want false")
	}

	boost, ok := d.Emojis.Get("boost")
	if !ok {
		t.Fatalf("expected animated emoji 'boost' to exist")
	}
	if boost.String() != "<a:boost:1374026379531915264>" {
		t.Errorf("boost.String() = %q, want %q", boost.String(), "<a:boost:1374026379531915264>")
	}
	if !boost.Animated {
		t.Errorf("boost.Animated = false, want true")
	}
	comp := boost.Component()
	if comp.ID != boost.ID || comp.Name != "boost" || !comp.Animated {
		t.Errorf("unexpected ComponentEmoji: %+v", comp)
	}

	if d.Guild.Channels.Announcement == 0 || d.Guild.Channels.Mousetrap == 0 {
		t.Errorf("expected guild channels to be parsed: %+v", d.Guild.Channels)
	}
	if d.Guild.Roles.Kernel == 0 || d.Guild.Roles.Stf == 0 || d.Guild.Roles.Boosters == 0 || d.Guild.Roles.Apps == 0 {
		t.Errorf("expected guild roles to be parsed: %+v", d.Guild.Roles)
	}

	if len(d.Fab) < 2 {
		t.Errorf("expected at least 2 fab products, got %d", len(d.Fab))
	}
	if d.Socials.GitHub == "" || d.Socials.Fab == "" {
		t.Errorf("expected socials to be populated: %+v", d.Socials)
	}
}
