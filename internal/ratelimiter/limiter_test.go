package ratelimiter

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestLimiterUnlimitedAndDynamicUpdate(t *testing.T) {
	l := New(0)
	assert.Equal(t, int64(0), l.Limit())
	assert.Equal(t, time.Duration(0), l.Take(1<<20))

	l.SetLimit(100)
	assert.Equal(t, int64(100), l.Limit())
	assert.Equal(t, int64(100), l.TakeAvailable(100))
	d := l.Take(50)
	assert.Greater(t, d, time.Duration(0))

	// Disabling limit immediately returns zero wait.
	l.SetLimit(0)
	assert.Equal(t, int64(0), l.Limit())
	assert.Equal(t, time.Duration(0), l.Take(1<<20))

	// Nil limiter is safe.
	var nilLimiter *Limiter
	assert.Equal(t, int64(0), nilLimiter.Limit())
	assert.Equal(t, time.Duration(0), nilLimiter.Take(128))
}

func TestLimiterConcurrentAccess(t *testing.T) {
	l := New(1 << 20)
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := range 100 {
				if id == 0 && j%20 == 0 {
					if j%40 == 0 {
						l.SetLimit(0)
					} else {
						l.SetLimit(1 << 20)
					}
				}
				_ = l.Take(64)
				_ = l.Limit()
			}
		}(i)
	}
	wg.Wait()
}
