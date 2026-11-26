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
		if err := SetThreadQoS(qos, 0); err != nil {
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
