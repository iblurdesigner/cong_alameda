package services

import (
	"sync"
	"time"
)

const maxRateLimiterEntries = 10000

// RateLimiter provides in-memory rate limiting with per-key cooldown
type RateLimiter struct {
	mu       sync.Mutex
	requests map[string]time.Time
	cooldown time.Duration
	attempts map[string][]time.Time
}

// NewRateLimiter creates a new RateLimiter with the specified cooldown duration
func NewRateLimiter(cooldown time.Duration) *RateLimiter {
	return &RateLimiter{
		requests: make(map[string]time.Time),
		cooldown: cooldown,
		attempts: make(map[string][]time.Time),
	}
}

// Allow returns true if the key is allowed (not within cooldown period)
// It also cleans stale entries and bounds map growth.
func (rl *RateLimiter) Allow(key string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()

	// Clean stale entries (older than 2x cooldown)
	for k, t := range rl.requests {
		if now.Sub(t) > rl.cooldown*2 {
			delete(rl.requests, k)
		}
	}

	// Check if key is in cooldown
	if lastTime, exists := rl.requests[key]; exists {
		if now.Sub(lastTime) < rl.cooldown {
			return false
		}
	} else if len(rl.requests) >= maxRateLimiterEntries {
		// Evict oldest entry when at capacity to prevent unbounded memory growth.
		var oldestKey string
		var oldestTime time.Time
		first := true
		for k, t := range rl.requests {
			if first || t.Before(oldestTime) {
				oldestKey = k
				oldestTime = t
				first = false
			}
		}
		if !first {
			delete(rl.requests, oldestKey)
		}
	}

	// Record the request
	rl.requests[key] = now
	return true
}

// IsBlocked returns true when key has reached maxAttempts within window.
func (rl *RateLimiter) IsBlocked(key string, maxAttempts int, window time.Duration) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	rl.pruneAttemptsLocked(now, window)
	return len(rl.attempts[key]) >= maxAttempts
}

// RecordFailure records a failed attempt for key.
func (rl *RateLimiter) RecordFailure(key string, window time.Duration) {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	rl.pruneAttemptsLocked(now, window)
	if _, exists := rl.attempts[key]; !exists && len(rl.attempts) >= maxRateLimiterEntries {
		for k := range rl.attempts {
			delete(rl.attempts, k)
			break
		}
	}
	rl.attempts[key] = append(rl.attempts[key], now)
}

// Reset clears recorded failed attempts for key (for example after a successful login).
func (rl *RateLimiter) Reset(key string) {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	delete(rl.attempts, key)
}

func (rl *RateLimiter) pruneAttemptsLocked(now time.Time, window time.Duration) {
	if rl.attempts == nil {
		rl.attempts = make(map[string][]time.Time)
		return
	}
	cutoff := now.Add(-window)
	for k, times := range rl.attempts {
		kept := times[:0]
		for _, t := range times {
			if t.After(cutoff) {
				kept = append(kept, t)
			}
		}
		if len(kept) == 0 {
			delete(rl.attempts, k)
		} else {
			rl.attempts[k] = kept
		}
	}
}
