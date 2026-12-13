package httpapi

import (
	"net/netip"
	"sync"
	"time"
)

const (
	// rateBurst is how many calls one client may make back to back.
	rateBurst = 5
	// rateRefillEvery is the spacing of the allowed calls once the burst is spent: ten a minute.
	rateRefillEvery = 6 * time.Second
	// rateIdleEviction is how long a client may stay unseen before its bucket is dropped.
	rateIdleEviction = 10 * time.Minute
	// rateSweepEvery spaces out the scans for idle buckets.
	rateSweepEvery = time.Minute
)

// bucket is one client's allowance, kept as the time its next call is due (GCRA).
type bucket struct {
	dueAt    time.Time
	lastSeen time.Time
}

// rateLimiter allows each client address a burst of calls, then one call per refill interval.
type rateLimiter struct {
	clock     Clock
	mu        sync.Mutex
	buckets   map[netip.Addr]*bucket
	lastSweep time.Time
}

// newRateLimiter returns a limiter that reads time from clock.
func newRateLimiter(clock Clock) *rateLimiter {
	return &rateLimiter{clock: clock, buckets: make(map[netip.Addr]*bucket), lastSweep: clock.Now()}
}

// allow spends one call for key. When the client is over its limit it returns false and how long to wait.
func (l *rateLimiter) allow(key netip.Addr) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.clock.Now()
	l.sweepIdle(now)
	b := l.bucketFor(key)
	b.lastSeen = now
	base := now
	if b.dueAt.After(now) {
		base = b.dueAt
	}
	next := base.Add(rateRefillEvery)
	earliest := next.Add(-rateBurst * rateRefillEvery)
	if now.Before(earliest) {
		return false, earliest.Sub(now)
	}
	b.dueAt = next
	return true, 0
}

// bucketFor returns the bucket of key, creating it when the client is new.
func (l *rateLimiter) bucketFor(key netip.Addr) *bucket {
	b, ok := l.buckets[key]
	if !ok {
		b = &bucket{}
		l.buckets[key] = b
	}
	return b
}

// sweepIdle drops buckets unseen for rateIdleEviction. Such a bucket has already refilled, so dropping it changes nothing.
func (l *rateLimiter) sweepIdle(now time.Time) {
	if now.Sub(l.lastSweep) < rateSweepEvery {
		return
	}
	l.lastSweep = now
	for key, b := range l.buckets {
		if now.Sub(b.lastSeen) > rateIdleEviction {
			delete(l.buckets, key)
		}
	}
}
