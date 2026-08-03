package alerting

import (
	"sync"
	"time"
)

// TokenBucket is a classic token-bucket rate limiter: capacity tokens
// available at once, refilled at refillRate tokens/sec. Used per
// notification channel so one flood-prone channel (typically a webhook —
// the one hitting a third party we don't want to hammer) can't be starved
// or, worse, starve the others.
type TokenBucket struct {
	mu         sync.Mutex
	capacity   float64
	tokens     float64
	refillRate float64 // tokens per second
	lastRefill time.Time
}

// NewTokenBucket builds a full bucket of the given capacity, refilling at
// refillRate tokens/sec.
func NewTokenBucket(capacity, refillRate float64) *TokenBucket {
	return &TokenBucket{
		capacity:   capacity,
		tokens:     capacity,
		refillRate: refillRate,
		lastRefill: time.Now(),
	}
}

// Allow consumes one token and reports whether there was one available. It
// never blocks: a caller out of tokens gets false back immediately and
// decides for itself whether to drop or queue the notification.
func (b *TokenBucket) Allow() bool {
	return b.AllowAt(time.Now())
}

// AllowAt is Allow with an explicit "now", for deterministic tests.
func (b *TokenBucket) AllowAt(now time.Time) bool {
	b.mu.Lock()
	defer b.mu.Unlock()

	elapsed := now.Sub(b.lastRefill).Seconds()
	if elapsed > 0 {
		b.tokens = min(b.capacity, b.tokens+elapsed*b.refillRate)
		b.lastRefill = now
	}

	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}
