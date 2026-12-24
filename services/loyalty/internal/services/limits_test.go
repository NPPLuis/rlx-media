package services

import (
	"net/netip"
	"testing"
	"time"
)

func TestLimiter(t *testing.T) {
	start := time.Date(2026, 11, 4, 9, 0, 0, 0, time.UTC)
	l := newLimiter(3, time.Hour)
	for i := range 3 {
		if !l.hit("a", start.Add(time.Duration(i)*time.Minute)) {
			t.Fatalf("hit %d was refused", i+1)
		}
	}
	if l.hit("a", start.Add(59*time.Minute)) || !l.full("a", start.Add(59*time.Minute)) {
		t.Fatal("a fourth hit within the hour was allowed")
	}
	if l.full("b", start) || !l.hit("b", start) {
		t.Fatal("one key used up the hits of another")
	}
	// The period slides: an hour after the first hit there is room for one.
	at := start.Add(time.Hour)
	if l.full("a", at) || !l.hit("a", at) {
		t.Fatal("the first hit still counts after an hour")
	}
	if l.hit("a", at) {
		t.Fatal("the second hit no longer counts after 59 minutes")
	}
}

func TestLimiterForgets(t *testing.T) {
	start := time.Date(2026, 11, 4, 9, 0, 0, 0, time.UTC)
	l := newLimiter(3, time.Hour)
	for _, key := range []string{"a", "b", "c"} {
		l.hit(key, start)
	}
	l.hit("d", start.Add(2*time.Hour))
	if len(l.hits) != 1 {
		t.Fatalf("%d keys are kept, want only the recent one", len(l.hits))
	}
}

func TestConnectionKey(t *testing.T) {
	tests := []struct {
		a, b string
		same bool
	}{
		{"203.0.113.7", "203.0.113.7", true},
		{"203.0.113.7", "203.0.113.8", false},
		{"203.0.113.7", "::ffff:203.0.113.7", true},
		{"2001:db8:1:2::1", "2001:db8:1:2:ffff:ffff:ffff:ffff", true},
		{"2001:db8:1:2::1", "2001:db8:1:3::1", false},
		{"fe80::1", "fe80::1%eth0", true},
	}
	for _, tt := range tests {
		a, b := connectionKey(netip.MustParseAddr(tt.a)), connectionKey(netip.MustParseAddr(tt.b))
		if (a == b) != tt.same {
			t.Errorf("%s and %s: keys %q and %q", tt.a, tt.b, a, b)
		}
	}
	if connectionKey(netip.Addr{}) == "" {
		t.Error("an unknown address has no key")
	}
}
