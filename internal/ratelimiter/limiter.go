// Package ratelimiter provides a thread-safe, dynamically reconfigurable byte rate limiter.
package ratelimiter

import (
	"sync"
	"sync/atomic"
	"time"

	"github.com/juju/ratelimit"
)

// Limiter wraps a token bucket with a lock-free fast path when unlimited (limit <= 0).
type Limiter struct {
	limit  atomic.Int64 // bytes/sec; <= 0 means unlimited
	mu     sync.Mutex
	bucket *ratelimit.Bucket
}

// New creates a Limiter configured to bytesPerSec (<= 0 means unlimited).
func New(bytesPerSec int64) *Limiter {
	l := &Limiter{}
	l.SetLimit(bytesPerSec)
	return l
}

// SetLimit dynamically updates the rate limit in bytes/sec (<= 0 disables throttling).
func (l *Limiter) SetLimit(bytesPerSec int64) {
	if l == nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if bytesPerSec <= 0 {
		l.limit.Store(0)
		l.bucket = nil
		return
	}
	l.bucket = ratelimit.NewBucketWithRate(float64(bytesPerSec), bytesPerSec)
	l.limit.Store(bytesPerSec)
}

// Limit returns the active rate limit in bytes/sec (0 means unlimited).
func (l *Limiter) Limit() int64 {
	if l == nil {
		return 0
	}
	return l.limit.Load()
}

// Take consumes count tokens and returns the wait duration before proceeding.
func (l *Limiter) Take(count int64) time.Duration {
	if l == nil || l.limit.Load() <= 0 || count <= 0 {
		return 0
	}
	l.mu.Lock()
	b := l.bucket
	if b == nil {
		l.mu.Unlock()
		return 0
	}
	d := b.Take(count)
	l.mu.Unlock()
	return d
}

// TakeAvailable consumes up to count immediately available tokens without sleeping.
func (l *Limiter) TakeAvailable(count int64) int64 {
	if l == nil || l.limit.Load() <= 0 || count <= 0 {
		return count
	}
	l.mu.Lock()
	b := l.bucket
	if b == nil {
		l.mu.Unlock()
		return count
	}
	n := b.TakeAvailable(count)
	l.mu.Unlock()
	return n
}
