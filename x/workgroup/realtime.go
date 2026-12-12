//go:build darwin

package workgroup

import (
	"errors"
	"fmt"
	"math"
	"sync"
	"time"
	"unsafe"
)

const (
	threadExtendedPolicy            = 1
	threadExtendedPolicyCount       = 1 // sizeof(thread_extended_policy) / sizeof(integer_t)
	threadTimeConstraintPolicy      = 2
	threadTimeConstraintPolicyCount = 4 // sizeof(thread_time_constraint_policy) / sizeof(integer_t)
)

// machTimebaseInfo matches struct mach_timebase_info from <mach/mach_time.h>.
type machTimebaseInfo struct {
	numer uint32
	denom uint32
}

// threadTimeConstraintPolicyData matches struct thread_time_constraint_policy
// from <mach/thread_policy.h>.
type threadTimeConstraintPolicyData struct {
	period      uint32
	computation uint32
	constraint  uint32
	preemptible uint32
}

// TimeConstraint describes a Mach THREAD_TIME_CONSTRAINT_POLICY for real-time
// deadline-driven scheduling (such as audio or frame processing).
type TimeConstraint struct {
	// Period is the nominal cycle period, or 0 for aperiodic work.
	Period time.Duration
	// Computation is the expected CPU time needed per cycle. Must be > 0.
	Computation time.Duration
	// Constraint is the maximum wall time from start to finish of Computation.
	// Must be >= Computation.
	Constraint time.Duration
	// Preemptible reports whether Computation may be split across preemptions.
	Preemptible bool
}

var (
	timebaseOnce sync.Once
	timebase     machTimebaseInfo
	timebaseErr  error
)

func getMachTimebase() (machTimebaseInfo, error) {
	if err := loadSymbols(); err != nil {
		return machTimebaseInfo{}, err
	}
	if fnMachTimebaseInfo == nil {
		return machTimebaseInfo{}, ErrUnsupported
	}
	timebaseOnce.Do(func() {
		if kr := fnMachTimebaseInfo(unsafe.Pointer(&timebase)); kr != 0 {
			timebaseErr = fmt.Errorf("workgroup: mach_timebase_info failed: kern_return=%d", kr)
			return
		}
		if timebase.numer == 0 || timebase.denom == 0 {
			timebaseErr = errors.New("workgroup: mach_timebase_info returned zero ratio")
		}
	})
	return timebase, timebaseErr
}

func durationToMachTicks(d time.Duration, tb machTimebaseInfo) (uint32, error) {
	if d < 0 {
		return 0, fmt.Errorf("workgroup: negative duration %v", d)
	}
	if d == 0 {
		return 0, nil
	}
	// ticks = ns * denom / numer; compute in float64/uint64 without overflow.
	ns := uint64(d.Nanoseconds())
	var ticks uint64
	if tb.numer == tb.denom {
		ticks = ns
	} else {
		// Divide first when possible, or use floating-point with bounds check.
		ticks = uint64(math.Round(float64(ns) * float64(tb.denom) / float64(tb.numer)))
	}
	if ticks == 0 {
		ticks = 1
	}
	if ticks > math.MaxUint32 {
		return 0, fmt.Errorf("workgroup: duration %v exceeds uint32 mach time ticks", d)
	}
	return uint32(ticks), nil
}

// SetThreadTimeConstraint applies a Mach THREAD_TIME_CONSTRAINT_POLICY to the
// calling OS thread for deadline-driven real-time scheduling.
//
// Callers must hold [runtime.LockOSThread] for the duration of the real-time
// policy. On macOS, once an OS thread enters real-time mode, subsequent
// [SetThreadQoS] calls on that thread fail with EPERM even after
// [ClearThreadTimeConstraint]. Prefer [RunTimeConstrained], which runs fn on a
// dedicated locked OS thread that exits cleanly instead of returning to the Go
// runtime thread pool.
func SetThreadTimeConstraint(tc TimeConstraint) error {
	if tc.Period < 0 {
		return fmt.Errorf("workgroup: period must be >= 0 (got %v)", tc.Period)
	}
	if tc.Computation <= 0 {
		return fmt.Errorf("workgroup: computation must be > 0 (got %v)", tc.Computation)
	}
	if tc.Constraint < tc.Computation {
		return fmt.Errorf("workgroup: constraint %v must be >= computation %v", tc.Constraint, tc.Computation)
	}

	tb, err := getMachTimebase()
	if err != nil {
		return err
	}
	if fnPthreadMachThreadNP == nil || fnThreadPolicySet == nil {
		return ErrUnsupported
	}

	period, err := durationToMachTicks(tc.Period, tb)
	if err != nil {
		return err
	}
	computation, err := durationToMachTicks(tc.Computation, tb)
	if err != nil {
		return err
	}
	constraint, err := durationToMachTicks(tc.Constraint, tb)
	if err != nil {
		return err
	}

	policy := threadTimeConstraintPolicyData{
		period:      period,
		computation: computation,
		constraint:  constraint,
	}
	if tc.Preemptible {
		policy.preemptible = 1
	}

	thread := fnPthreadMachThreadNP(fnPthreadSelf())
	if kr := fnThreadPolicySet(thread, threadTimeConstraintPolicy, unsafe.Pointer(&policy), threadTimeConstraintPolicyCount); kr != 0 {
		return fmt.Errorf("workgroup: thread_policy_set(THREAD_TIME_CONSTRAINT_POLICY): kern_return=%d", kr)
	}
	return nil
}

// ClearThreadTimeConstraint restores the calling OS thread to standard
// timesharing scheduling via THREAD_EXTENDED_POLICY (timeshare = true).
func ClearThreadTimeConstraint() error {
	if err := loadSymbols(); err != nil {
		return err
	}
	if fnPthreadMachThreadNP == nil || fnThreadPolicySet == nil {
		return ErrUnsupported
	}
	timeshare := uint32(1)
	thread := fnPthreadMachThreadNP(fnPthreadSelf())
	if kr := fnThreadPolicySet(thread, threadExtendedPolicy, unsafe.Pointer(&timeshare), threadExtendedPolicyCount); kr != 0 {
		return fmt.Errorf("workgroup: thread_policy_set(THREAD_EXTENDED_POLICY): kern_return=%d", kr)
	}
	return nil
}
