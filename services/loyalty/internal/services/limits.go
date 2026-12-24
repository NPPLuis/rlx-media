package services

import (
	"net/netip"
	"sync"
	"time"
)

const (
	// maxNewCards is how many cards of one program can be made from one
	// address in newCardsPeriod. Everyone on a shop's Wi-Fi shares one.
	maxNewCards    = 30
	newCardsPeriod = time.Hour
	// maxLookups is how many codes that name no card a member can try in
	// lookupsPeriod.
	maxLookups    = 20
	lookupsPeriod = 15 * time.Minute
	// maxGoogleSaves is how often one card can be put into Google Wallet in
	// googleSavesPeriod. Google allows so many requests for all brands
	// together, and anyone with a card could use them up.
	maxGoogleSaves    = 10
	googleSavesPeriod = 10 * time.Minute
	// maxAppleLogs is how many messages from Apple Wallet are logged in
	// appleLogsPeriod. Anyone can send them.
	maxAppleLogs    = 60
	appleLogsPeriod = time.Hour
)

// limiter counts hits per key over a sliding period. The counts are in this
// process's memory: they start over when the service restarts. A key can be the
// address of a customer, so it is forgotten when its last hit stops counting.
type limiter struct {
	max    int
	period time.Duration

	mu   sync.Mutex
	hits map[string][]time.Time
}

func newLimiter(max int, period time.Duration) *limiter {
	return &limiter{max: max, period: period, hits: map[string][]time.Time{}}
}

// full reports whether key has no hits left at now.
func (l *limiter) full(key string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.recent(key, now)) >= l.max
}

// hit counts one for key and reports whether there was room for it. When
// there was none, nothing is counted.
func (l *limiter) hit(key string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	hits := l.recent(key, now)
	if len(hits) >= l.max {
		return false
	}
	l.hits[key] = append(hits, now)
	time.AfterFunc(l.period, func() { l.forget(key, now.Add(l.period)) })
	return true
}

// recent returns the hits of key that still count at now.
func (l *limiter) recent(key string, now time.Time) []time.Time {
	hits := l.hits[key]
	for len(hits) > 0 && now.Sub(hits[0]) >= l.period {
		hits = hits[1:]
	}
	return hits
}

// forget drops the hits of key that no longer count at now, and key with the
// last of them.
func (l *limiter) forget(key string, now time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if hits := l.recent(key, now); len(hits) > 0 {
		l.hits[key] = hits
	} else {
		delete(l.hits, key)
	}
}

// connectionKey names the connection an address belongs to. An IPv6
// subscriber has a whole /64 to pick addresses from, so those count as one.
func connectionKey(ip netip.Addr) string {
	ip = ip.Unmap().WithZone("")
	if ip.Is6() {
		if network, err := ip.Prefix(64); err == nil {
			return network.String()
		}
	}
	return ip.String()
}
