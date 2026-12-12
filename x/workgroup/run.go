//go:build darwin

package workgroup

import (
	"context"
	"runtime"
)

// RunPinned executes fn on a locked OS thread ([runtime.LockOSThread]) with
// the requested QoS class and optional [Group] membership.
//
// If qos is [Unspecified], the thread's QoS class is left unchanged. If group
// is nil, no workgroup is joined. Before returning — including if fn panics —
// RunPinned leaves the workgroup, restores the thread's prior QoS class, and
// calls [runtime.UnlockOSThread].
//
// If ctx is already canceled, RunPinned returns ctx.Err() without locking the
// OS thread.
func RunPinned(ctx context.Context, qos QoSClass, group *Group, fn func(context.Context) error) error {
	return RunPinnedPriority(ctx, qos, 0, group, fn)
}

// RunPinnedPriority is like [RunPinned] but also sets a relative priority
// offset within qos (in [[MinRelativePriority], 0]).
func RunPinnedPriority(ctx context.Context, qos QoSClass, relPriority int, group *Group, fn func(context.Context) error) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if fn == nil {
		return nil
	}

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if qos != Unspecified {
		prevClass, prevRel, prevErr := CurrentThreadQoS()
		if err := SetThreadQoS(qos, relPriority); err != nil {
			return err
		}
		restoreClass := prevClass
		restoreRel := prevRel
		if prevErr != nil || restoreClass == Unspecified {
			restoreClass = Default
			restoreRel = 0
		}
		defer func() {
			_ = SetThreadQoS(restoreClass, restoreRel)
		}()
	}

	if group != nil {
		tok, err := group.Join()
		if err != nil {
			return err
		}
		defer func() {
			_ = group.Leave(tok)
		}()
	}

	return fn(ctx)
}

// RunTimeConstrained executes fn on a dedicated locked OS thread
// ([runtime.LockOSThread]) with a Mach THREAD_TIME_CONSTRAINT_POLICY and
// optional [Group] membership.
//
// Because macOS does not allow pthread QoS transitions on an OS thread after it
// has entered real-time mode, RunTimeConstrained runs fn on a fresh goroutine
// that exits without unlocking its OS thread so the Go runtime terminates the
// thread rather than returning it to the general pool. Any panic in fn is
// propagated to the caller after leaving group and clearing the policy.
//
// If ctx is already canceled, RunTimeConstrained returns ctx.Err() without
// spawning a thread.
func RunTimeConstrained(ctx context.Context, tc TimeConstraint, group *Group, fn func(context.Context) error) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if fn == nil {
		return nil
	}

	type result struct {
		err      error
		panicked bool
		panicVal any
	}
	done := make(chan result, 1)

	go func() {
		// Intentionally do not call runtime.UnlockOSThread: letting this
		// goroutine exit while locked causes the Go runtime to terminate the
		// OS thread rather than returning an RT-tainted thread to the M pool.
		runtime.LockOSThread()

		var res result
		defer func() {
			if r := recover(); r != nil {
				res.panicked = true
				res.panicVal = r
			}
			done <- res
		}()

		if err := SetThreadTimeConstraint(tc); err != nil {
			res.err = err
			return
		}
		defer func() {
			_ = ClearThreadTimeConstraint()
		}()

		if group != nil {
			tok, err := group.Join()
			if err != nil {
				res.err = err
				return
			}
			defer func() {
				_ = group.Leave(tok)
			}()
		}

		res.err = fn(ctx)
	}()

	res := <-done
	if res.panicked {
		panic(res.panicVal)
	}
	return res.err
}
