// Package clock supplies the current time.
//
// Nothing in this codebase calls time.Now(). Escrow releases at delivered+48h,
// the dispute window is 48h, OTP codes expire in five minutes and the resend
// cooldown is measured in seconds. An injected clock is the only thing that
// makes those rules testable without waiting.
package clock

import (
	"sync"
	"time"
)

type Clock interface {
	Now() time.Time
}

// System reads the wall clock. Always UTC: the database stores timestamptz and
// a local-zone value in a comparison is a bug that only shows up in April.
type System struct{}

func (System) Now() time.Time { return time.Now().UTC() }

// Fixed is the test clock. It is safe for concurrent use because journey tests
// advance it from one goroutine while handlers read it from another.
type Fixed struct {
	mu  sync.RWMutex
	now time.Time
}

func At(t time.Time) *Fixed { return &Fixed{now: t.UTC()} }

func (f *Fixed) Now() time.Time {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return f.now
}

func (f *Fixed) Advance(d time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.now = f.now.Add(d)
}
