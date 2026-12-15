package ratelimit

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"
)

func TestAllowEnforcesTheLimit(t *testing.T) {
	limiter := New(3, time.Minute)

	for i := 1; i <= 3; i++ {
		result := limiter.Allow("ip:192.0.2.1")
		if !result.Allowed {
			t.Fatalf("request %d rejected, want allowed", i)
		}
		if want := 3 - i; result.Remaining != want {
			t.Fatalf("request %d remaining = %d, want %d", i, result.Remaining, want)
		}
	}

	if limiter.Allow("ip:192.0.2.1").Allowed {
		t.Fatal("request above the limit was allowed")
	}
}

func TestAllowIsolatesKeys(t *testing.T) {
	limiter := New(1, time.Minute)
	limiter.Allow("user:user-111")

	if !limiter.Allow("user:user-222").Allowed {
		t.Fatal("a different user was rate limited")
	}
	if limiter.Allow("user:user-111").Allowed {
		t.Fatal("the exhausted user was not rate limited")
	}
}

func TestAllowForgetsRequestsOutsideTheWindow(t *testing.T) {
	limiter := New(1, time.Minute)
	now := time.Now()
	limiter.now = func() time.Time { return now }

	limiter.Allow("ip:198.51.100.1")
	if limiter.Allow("ip:198.51.100.1").Allowed {
		t.Fatal("second request in the window was allowed")
	}

	limiter.now = func() time.Time { return now.Add(2 * time.Minute) }
	if !limiter.Allow("ip:198.51.100.1").Allowed {
		t.Fatal("request after the window was still limited")
	}
}

func TestSweepDropsExpiredKeys(t *testing.T) {
	limiter := New(1, time.Minute)
	now := time.Now()
	limiter.now = func() time.Time { return now }

	limiter.Allow("ip:203.0.113.1")
	later := now.Add(2 * time.Minute)
	limiter.sweep(later.Add(-time.Minute), later)

	if len(limiter.hits) != 0 {
		t.Fatalf("expired keys left in the limiter: %v", limiter.hits)
	}
}

func TestCapacityIsBounded(t *testing.T) {
	limiter := New(1, time.Minute)
	limiter.capacity = 3
	now := time.Now()
	limiter.now = func() time.Time { return now }

	// A rotated caller identity must not grow the limiter without bound.
	for i := 0; i < 10; i++ {
		limiter.Allow("user:" + strconv.Itoa(i))
	}

	if got := len(limiter.hits); got > limiter.capacity {
		t.Fatalf("limiter holds %d keys, want at most %d", got, limiter.capacity)
	}
}

func TestEvictionSparesTheCurrentCaller(t *testing.T) {
	limiter := New(1, time.Minute)
	limiter.capacity = 1
	now := time.Now()
	limiter.now = func() time.Time { return now }

	limiter.Allow("user:other")

	if !limiter.Allow("user:current").Allowed {
		t.Fatal("the first request of the current caller was limited")
	}
	if limiter.Allow("user:current").Allowed {
		t.Fatal("eviction dropped the current caller's own budget")
	}
}

func TestSweepIsAmortized(t *testing.T) {
	limiter := New(1, time.Minute)
	limiter.capacity = 2
	now := time.Now()
	limiter.now = func() time.Time { return now }

	// The map is over capacity and every key is still live, so expiring them is
	// useless; the sweep must not scan the whole map on every request.
	for _, key := range []string{"user:a", "user:b", "user:c"} {
		limiter.hits[key] = []time.Time{now}
	}
	limiter.lastSweep = now

	limiter.Allow("user:d")

	if !limiter.lastSweep.Equal(now) {
		t.Fatalf("sweep ran again inside the window: %v", limiter.lastSweep)
	}
}

func TestSweepRunsOnceTheWindowElapsed(t *testing.T) {
	limiter := New(1, time.Minute)
	limiter.capacity = 1
	now := time.Now()
	limiter.now = func() time.Time { return now }

	limiter.hits["user:live"] = []time.Time{now}
	limiter.lastSweep = now.Add(-2 * time.Minute)

	limiter.Allow("user:new")

	// The counterpart of TestSweepIsAmortized: the same over-capacity request
	// sweeps once a full window has passed since the previous one.
	if !limiter.lastSweep.Equal(now) {
		t.Fatalf("sweep did not run after the window elapsed: %v", limiter.lastSweep)
	}
}

func TestMiddlewareRejectsAboveLimitAndSetsHeaders(t *testing.T) {
	limiter := New(1, 15*time.Minute)
	handler := Middleware(limiter, func(*http.Request) string { return "ip:192.0.2.9" },
		http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		}),
	)

	first := httptest.NewRecorder()
	handler.ServeHTTP(first, httptest.NewRequest(http.MethodGet, "/api/test", nil))
	if first.Code != http.StatusOK {
		t.Fatalf("first request status = %d, want 200", first.Code)
	}
	if got := first.Header().Get("RateLimit-Limit"); got != "1" {
		t.Errorf("RateLimit-Limit = %q, want 1", got)
	}
	if got := first.Header().Get("X-RateLimit-Remaining"); got != "0" {
		t.Errorf("X-RateLimit-Remaining = %q, want 0", got)
	}

	second := httptest.NewRecorder()
	handler.ServeHTTP(second, httptest.NewRequest(http.MethodGet, "/api/test", nil))
	if second.Code != http.StatusTooManyRequests {
		t.Fatalf("second request status = %d, want 429", second.Code)
	}
	if got := second.Header().Get("Retry-After"); got == "" {
		t.Error("Retry-After header missing on 429")
	}
	relativeReset, err := strconv.Atoi(second.Header().Get("RateLimit-Reset"))
	if err != nil {
		t.Fatalf("RateLimit-Reset is not a number of seconds: %v", err)
	}
	if relativeReset <= 0 || relativeReset > int(Window.Seconds()) {
		t.Errorf("RateLimit-Reset = %d, want seconds until the window ends", relativeReset)
	}
	legacyReset, err := strconv.ParseInt(second.Header().Get("X-RateLimit-Reset"), 10, 64)
	if err != nil {
		t.Fatalf("X-RateLimit-Reset is not a Unix timestamp: %v", err)
	}
	// The two headers must describe the same instant in different units.
	if want := time.Now().Unix() + int64(relativeReset); legacyReset < want-2 || legacyReset > want+2 {
		t.Errorf("X-RateLimit-Reset = %d, want the epoch equivalent of RateLimit-Reset (%d)", legacyReset, want)
	}
	if got := second.Body.String(); got != "Too many requests, please try again later." {
		t.Errorf("body = %q", got)
	}
}

func TestReset(t *testing.T) {
	limiter := New(1, time.Minute)
	limiter.Allow("ip:192.0.2.1")
	limiter.Reset()

	if !limiter.Allow("ip:192.0.2.1").Allowed {
		t.Fatal("request after Reset was limited")
	}
}
