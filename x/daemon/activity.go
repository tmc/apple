//go:build darwin

package daemon

import (
	"errors"
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// ActivityOptions is a bitmask of options passed to [BeginActivity].
// Values correspond to Foundation's NSActivityOptions.
type ActivityOptions uint64

const (
	// UserInitiated indicates the process is performing a user-requested
	// action and should not be throttled by App Nap.
	UserInitiated ActivityOptions = ActivityOptions(foundation.NSActivityUserInitiated)

	// LatencyCritical indicates the activity requires the highest timer
	// and I/O precision available, disabling timer coalescing.
	LatencyCritical ActivityOptions = ActivityOptions(foundation.NSActivityLatencyCritical)

	// IdleSystemSleepDisabled prevents the system from entering idle sleep
	// while the activity is active.
	IdleSystemSleepDisabled ActivityOptions = ActivityOptions(foundation.NSActivityIdleSystemSleepDisabled)

	// AutomaticTerminationDisabled prevents macOS automatic termination
	// while the activity is active.
	AutomaticTerminationDisabled ActivityOptions = ActivityOptions(foundation.NSActivityAutomaticTerminationDisabled)
)

// Activity represents an active NSProcessInfo activity token.
// Call [Activity.End] when the protected work finishes.
// A zero Activity is not usable; construct one with [BeginActivity].
type Activity struct {
	mu     sync.Mutex
	token  objc.ID
	opts   ActivityOptions
	reason string
	ended  bool
}

// BeginActivity starts an NSProcessInfo activity with the given options and
// human-readable reason. The returned [Activity] holds a retained Objective-C
// token until [Activity.End] is called.
func BeginActivity(opts ActivityOptions, reason string) (*Activity, error) {
	if reason == "" {
		return nil, errors.New("daemon: activity reason must not be empty")
	}
	pi := foundation.GetProcessInfoClass().ProcessInfo()
	obj := pi.BeginActivityWithOptionsReason(foundation.NSActivityOptions(opts), reason)
	if obj.ID == 0 {
		return nil, errors.New("daemon: NSProcessInfo returned nil activity token")
	}
	obj.Retain()
	return &Activity{
		token:  obj.ID,
		opts:   opts,
		reason: reason,
	}, nil
}

// Options returns the options used to begin the activity.
func (a *Activity) Options() ActivityOptions {
	if a == nil {
		return 0
	}
	return a.opts
}

// Reason returns the reason string passed to [BeginActivity].
func (a *Activity) Reason() string {
	if a == nil {
		return ""
	}
	return a.reason
}

// End ends the NSProcessInfo activity and releases its underlying token.
// End is safe to call multiple times or concurrently.
func (a *Activity) End() error {
	if a == nil {
		return nil
	}
	a.mu.Lock()
	if a.ended || a.token == 0 {
		a.ended = true
		a.mu.Unlock()
		return nil
	}
	tok := a.token
	a.token = 0
	a.ended = true
	a.mu.Unlock()

	pi := foundation.GetProcessInfoClass().ProcessInfo()
	pi.EndActivity(objectivec.NSObjectObjectFromID(tok))
	objectivec.ObjectFromID(tok).Release()
	return nil
}
