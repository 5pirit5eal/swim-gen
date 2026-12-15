// Package ratelimit provides the fixed window request limiter used on the API.
package ratelimit

import (
	"net/http"
	"strconv"
	"sync"
	"time"
)

const (
	// Limit is the number of requests a single key may make per Window.
	Limit = 100
	// Window is the length of the rate limiting window.
	Window = 15 * time.Minute
	// maxKeys is the default number of keys the limiter tracks. A long tail of
	// rotated identities must not grow it without bound.
	maxKeys = 10000
)

// Result describes the outcome of recording one request.
type Result struct {
	// Allowed reports whether the request is within the limit.
	Allowed bool
	// Remaining is the number of requests left in the window.
	Remaining int
	// ResetAfter is the time until the oldest recorded request leaves the window.
	ResetAfter time.Duration
	// ResetsAt is the absolute time ResetAfter refers to.
	ResetsAt time.Time
}

// Limiter is a fixed window limiter keyed by caller identity.
type Limiter struct {
	mu        sync.Mutex
	limit     int
	window    time.Duration
	capacity  int
	hits      map[string][]time.Time
	now       func() time.Time
	lastSweep time.Time
}

// New returns a limiter allowing limit requests per window per key.
func New(limit int, window time.Duration) *Limiter {
	return &Limiter{
		limit:    limit,
		window:   window,
		capacity: maxKeys,
		hits:     make(map[string][]time.Time),
		now:      time.Now,
	}
}

// Allow records a request for key and reports whether it is within the limit.
func (l *Limiter) Allow(key string) Result {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	cutoff := now.Add(-l.window)

	hits := l.hits[key][:0]
	for _, hit := range l.hits[key] {
		if hit.After(cutoff) {
			hits = append(hits, hit)
		}
	}
	hits = append(hits, now)
	l.hits[key] = hits

	// Sweeping is amortized over the window, so a burst of distinct keys cannot
	// turn every request into a full scan. The capacity bound keeps memory flat
	// between sweeps even when no key has expired yet.
	if len(l.hits) > l.capacity {
		if now.Sub(l.lastSweep) >= l.window {
			l.sweep(cutoff, now)
		}
		// Evict in map order until the bound holds again, sparing key itself so a
		// caller cannot wipe its own budget by churning identities alongside it.
		for evicted := range l.hits {
			if len(l.hits) <= l.capacity {
				break
			}
			if evicted != key {
				delete(l.hits, evicted)
			}
		}
	}

	remaining := max(0, l.limit-len(hits))
	resetsAt := hits[0].Add(l.window)
	return Result{
		Allowed:    len(hits) <= l.limit,
		Remaining:  remaining,
		ResetAfter: resetsAt.Sub(now),
		ResetsAt:   resetsAt,
	}
}

// Reset drops every recorded request; used by tests and by configuration reloads.
func (l *Limiter) Reset() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.hits = make(map[string][]time.Time)
}

// sweep drops keys whose recorded requests all left the window. Callers hold the lock.
func (l *Limiter) sweep(cutoff, now time.Time) {
	l.lastSweep = now
	for key, hits := range l.hits {
		if len(hits) == 0 || !hits[len(hits)-1].After(cutoff) {
			delete(l.hits, key)
		}
	}
}

// Middleware rejects requests above the limit. key identifies the caller, either
// the authenticated user or the client IP.
func Middleware(limiter *Limiter, key func(*http.Request) string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		result := limiter.Allow(key(r))

		header := w.Header()
		limit := strconv.Itoa(limiter.limit)
		remaining := strconv.Itoa(result.Remaining)
		reset := strconv.Itoa(int(result.ResetAfter.Seconds()))
		header.Set("RateLimit-Limit", limit)
		header.Set("RateLimit-Remaining", remaining)
		header.Set("RateLimit-Reset", reset)
		// Legacy clients read an absolute Unix timestamp here, unlike the relative
		// seconds in RateLimit-Reset and Retry-After.
		header.Set("X-RateLimit-Reset", strconv.FormatInt(result.ResetsAt.Unix(), 10))
		header.Set("RateLimit-Policy", limit+";w="+strconv.Itoa(int(limiter.window.Seconds())))
		header.Set("X-RateLimit-Limit", limit)
		header.Set("X-RateLimit-Remaining", remaining)

		if !result.Allowed {
			header.Set("Retry-After", reset)
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte("Too many requests, please try again later."))
			return
		}

		next.ServeHTTP(w, r)
	})
}
