package httpapi

import (
	"net/http"
	"net/netip"
	"strconv"
	"testing"
	"time"
)

func TestRateLimiterAllowsBurstThenRefusesWithWait(t *testing.T) {
	clock := &fakeClock{now: testEpoch}
	limiter := newRateLimiter(clock)
	client := netip.MustParseAddr("192.0.2.10")

	for i := range rateBurst {
		if ok, _ := limiter.allow(client); !ok {
			t.Fatalf("call %d refused, want the first %d allowed", i+1, rateBurst)
		}
	}
	ok, wait := limiter.allow(client)

	if ok {
		t.Fatalf("call %d allowed, want refused", rateBurst+1)
	}
	if wait <= 0 || wait > rateRefillEvery {
		t.Fatalf("wait = %v, want within (0, %v]", wait, rateRefillEvery)
	}
}

func TestRateLimiterRefillsOneTokenPerRefillInterval(t *testing.T) {
	clock := &fakeClock{now: testEpoch}
	limiter := newRateLimiter(clock)
	client := netip.MustParseAddr("192.0.2.11")
	for range rateBurst {
		limiter.allow(client)
	}

	clock.advance(rateRefillEvery - time.Millisecond)
	tooSoon, _ := limiter.allow(client)
	clock.advance(time.Millisecond)
	afterRefill, _ := limiter.allow(client)

	if tooSoon {
		t.Fatal("call allowed before one refill interval had passed")
	}
	if !afterRefill {
		t.Fatal("call refused after one refill interval, want allowed")
	}
}

func TestRateLimiterCountsEachClientSeparately(t *testing.T) {
	clock := &fakeClock{now: testEpoch}
	limiter := newRateLimiter(clock)
	first := netip.MustParseAddr("192.0.2.20")
	second := netip.MustParseAddr("192.0.2.21")
	for range rateBurst {
		limiter.allow(first)
	}

	ok, _ := limiter.allow(second)

	if !ok {
		t.Fatal("a second client was refused because of the first client's burst")
	}
}

func TestRateLimiterEvictsBucketsIdleLongerThanTenMinutes(t *testing.T) {
	clock := &fakeClock{now: testEpoch}
	limiter := newRateLimiter(clock)
	idle := netip.MustParseAddr("192.0.2.30")
	busy := netip.MustParseAddr("192.0.2.31")
	limiter.allow(idle)

	clock.advance(rateIdleEviction + time.Minute)
	limiter.allow(busy)

	if _, present := limiter.buckets[idle]; present {
		t.Fatal("bucket idle for more than ten minutes was kept")
	}
	if _, present := limiter.buckets[busy]; !present {
		t.Fatal("bucket of the current client was evicted")
	}
}

func TestRateLimitedRouteAnswers429WithRetryAfterOnSixthCall(t *testing.T) {
	env := newTestServer(t)
	for range rateBurst {
		env.serve(loginStartRequest(t))
	}

	rec := env.serve(loginStartRequest(t))

	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("sixth call status = %d, want 429", rec.Code)
	}
	seconds, err := strconv.Atoi(rec.Header().Get("Retry-After"))
	if err != nil || seconds < 1 {
		t.Fatalf("Retry-After = %q, want a positive number of seconds", rec.Header().Get("Retry-After"))
	}
}

// loginStartRequest is a well-formed login start from one client address.
func loginStartRequest(t *testing.T) *http.Request {
	t.Helper()
	return unsafeRequest(t, http.MethodPost, "/api/v1/auth/login/start", map[string]string{
		"username": "alice", "ke1": b64("ke1"),
	})
}
