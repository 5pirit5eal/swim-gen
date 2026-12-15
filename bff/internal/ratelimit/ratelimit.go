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
	// maxKeys bounds the memory held by the limiter. Once exceeded, expired keys
	// are dropped so that a long tail of one-off clients cannot grow it forever.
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
}

// Limiter is a fixed window limiter keyed by caller identity.
type Limiter struct {
	mu     sync.Mutex
	limit  int
	window time.Duration
	hits   map[string][]time.Time
	now    func() time.Time
}

// New returns a limiter allowing limit requests per window per key.
func New(limit int, window time.Duration) *Limiter {
	return &Limiter{
		limit:  limit,
		window: window,
		hits:   make(map[string][]time.Time),
		now:    time.Now,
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

	if len(l.hits) > maxKeys {
		l.prune(cutoff)
	}

	remaining := max(0, l.limit-len(hits))
	return Result{
		Allowed:    len(hits) <= l.limit,
		Remaining:  remaining,
		ResetAfter: hits[0].Add(l.window).Sub(now),
	}
}

// Reset drops every recorded request; used by tests and by configuration reloads.
func (l *Limiter) Reset() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.hits = make(map[string][]time.Time)
}

// prune drops keys whose recorded requests all left the window. Callers hold the lock.
func (l *Limiter) prune(cutoff time.Time) {
	for key, hits := range l.hits {
		active := false
		for _, hit := range hits {
			if hit.After(cutoff) {
				active = true
				break
			}
		}
		if !active {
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
		header.Set("RateLimit-Policy", limit+";w="+strconv.Itoa(int(limiter.window.Seconds())))
		header.Set("X-RateLimit-Limit", limit)
		header.Set("X-RateLimit-Remaining", remaining)
		header.Set("X-RateLimit-Reset", reset)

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
