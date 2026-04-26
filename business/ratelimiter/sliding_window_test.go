package ratelimiter_test

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"promo-engine/business/ratelimiter"
)

func TestAllow_BelowLimit(t *testing.T) {
	rl := ratelimiter.New(5, time.Minute)

	for i := range 4 {
		assert.True(t, rl.Allow("user:code"), "request %d should be allowed", i+1)
	}
}

func TestAllow_AtLimit(t *testing.T) {
	rl := ratelimiter.New(5, time.Minute)

	for range 5 {
		rl.Allow("user:code")
	}

	assert.False(t, rl.Allow("user:code"), "6th request should be rejected")
}

func TestAllow_DifferentKeys(t *testing.T) {
	rl := ratelimiter.New(2, time.Minute)

	assert.True(t, rl.Allow("user1:code"))
	assert.True(t, rl.Allow("user1:code"))
	assert.False(t, rl.Allow("user1:code"))

	assert.True(t, rl.Allow("user2:code"), "different key should have its own counter")
}

func TestAllow_ResetsAfterWindow(t *testing.T) {
	rl := ratelimiter.New(2, 100*time.Millisecond)

	rl.Allow("user:code")
	rl.Allow("user:code")
	assert.False(t, rl.Allow("user:code"))

	time.Sleep(150 * time.Millisecond)

	assert.True(t, rl.Allow("user:code"), "should be allowed after window resets")
}

func TestAllow_Concurrent(t *testing.T) {
	const limit = 5
	const goroutines = 50

	rl := ratelimiter.New(limit, time.Minute)

	var wg sync.WaitGroup
	allowed := make(chan bool, goroutines)
	start := make(chan struct{})

	for range goroutines {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			allowed <- rl.Allow("user:code")
		}()
	}

	close(start)
	wg.Wait()
	close(allowed)

	var count int
	for v := range allowed {
		if v {
			count++
		}
	}

	assert.Equal(t, limit, count, "exactly %d goroutines should be allowed", limit)
}
