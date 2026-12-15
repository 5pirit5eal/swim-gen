package ratelimit

import (
	"net/http"
	"net/http/httptest"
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

func TestPruneDropsExpiredKeys(t *testing.T) {
	limiter := New(1, time.Minute)
	now := time.Now()
	limiter.now = func() time.Time { return now }

	limiter.Allow("ip:203.0.113.1")
	limiter.now = func() time.Time { return now.Add(2 * time.Minute) }
	limiter.prune(now.Add(time.Minute))

	if len(limiter.hits) != 0 {
		t.Fatalf("expired keys left in the limiter: %v", limiter.hits)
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
