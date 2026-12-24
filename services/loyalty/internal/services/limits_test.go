package services

import (
	"net/netip"
	"testing"
	"testing/synctest"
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

// The privacy page says that an address is kept for an hour, so it must be gone
// then, also when nobody comes after it.
func TestLimiterForgets(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := newLimiter(3, time.Hour)
		kept := func(want ...string) {
			t.Helper()
			synctest.Wait()
			l.mu.Lock()
			defer l.mu.Unlock()
			for _, key := range want {
				if len(l.hits[key]) == 0 {
					t.Errorf("%s is forgotten", key)
				}
			}
			if len(l.hits) != len(want) {
				t.Errorf("%d keys are kept, want %v", len(l.hits), want)
			}
		}
		l.hit("a", time.Now())
		l.hit("b", time.Now())
		time.Sleep(30 * time.Minute)
		l.hit("b", time.Now())
		time.Sleep(30*time.Minute - time.Second)
		kept("a", "b")
		time.Sleep(time.Second)
		kept("b")
		time.Sleep(30 * time.Minute)
		kept()
	})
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
