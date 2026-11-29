//go:build darwin

package daemon

import (
	"errors"
	"os"
	"os/signal"
	"sync"
)

// latencyCriticalOptions combines the NSProcessInfo flags required to keep
// background compute daemons out of App Nap, timer coalescing, idle sleep,
// and automatic termination.
const latencyCriticalOptions = UserInitiated | LatencyCritical | IdleSystemSleepDisabled | AutomaticTerminationDisabled

// Guard holds both an NSProcessInfo [Activity] and an IOKit sleep [Assertion].
// Call [Guard.Close] when finished; Close is idempotent and safe to call
// concurrently from signal handlers and deferred cleanup.
type Guard struct {
	activity  *Activity
	assertion *Assertion

	closeOnce sync.Once
	closeErr  error
}

// AcquireLatencyCritical begins a latency-critical NSProcessInfo activity and
// acquires a [PreventUserIdleSystemSleep] IOKit assertion under the given
// reason. If acquiring the assertion fails, the activity is ended before
// returning the error.
func AcquireLatencyCritical(reason string) (*Guard, error) {
	act, err := BeginActivity(latencyCriticalOptions, reason)
	if err != nil {
		return nil, err
	}
	assn, err := AcquireSleepAssertion(PreventUserIdleSystemSleep, reason)
	if err != nil {
		_ = act.End()
		return nil, err
	}
	return &Guard{
		activity:  act,
		assertion: assn,
	}, nil
}

// Activity returns the underlying NSProcessInfo [Activity], or nil if g is nil.
func (g *Guard) Activity() *Activity {
	if g == nil {
		return nil
	}
	return g.activity
}

// Assertion returns the underlying IOKit sleep [Assertion], or nil if g is nil.
func (g *Guard) Assertion() *Assertion {
	if g == nil {
		return nil
	}
	return g.assertion
}

// AssertionID returns the IOKit IOPMAssertionID held by the guard, or 0 if g is nil.
func (g *Guard) AssertionID() uint32 {
	if g == nil || g.assertion == nil {
		return 0
	}
	return g.assertion.ID()
}

// Close ends the NSProcessInfo activity and releases the IOKit power assertion.
// Close is idempotent and safe to call concurrently from signal handlers and
// deferred cleanup.
func (g *Guard) Close() error {
	if g == nil {
		return nil
	}
	g.closeOnce.Do(func() {
		var assnErr, actErr error
		if g.assertion != nil {
			assnErr = g.assertion.Release()
		}
		if g.activity != nil {
			actErr = g.activity.End()
		}
		g.closeErr = errors.Join(assnErr, actErr)
	})
	return g.closeErr
}

// CloseOnSignal arranges for g.Close to be called when any of the given
// signals are received. Call the returned stop function to unregister the
// signal handler and release the listener goroutine.
func (g *Guard) CloseOnSignal(sig ...os.Signal) (stop func()) {
	if g == nil || len(sig) == 0 {
		return func() {}
	}
	ch := make(chan os.Signal, 1)
	done := make(chan struct{})
	signal.Notify(ch, sig...)
	go func() {
		select {
		case <-ch:
			_ = g.Close()
		case <-done:
		}
	}()
	var once sync.Once
	return func() {
		once.Do(func() {
			signal.Stop(ch)
			close(done)
		})
	}
}
