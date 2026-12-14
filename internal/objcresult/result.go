// Package objcresult transfers the first retained callback value to a waiter.
package objcresult

import (
	"context"
	"sync"
)

// Result accepts callbacks before, during or after a single Wait.
type Result[T any] struct {
	once    sync.Once
	ready   chan struct{}
	value   *T
	release func(*T)
}

// New creates a result that releases unclaimed non-nil values.
func New[T any](release func(*T)) *Result[T] {
	return &Result[T]{ready: make(chan struct{}), release: release}
}

// Deliver takes ownership of v. It never waits for the receiver.
func (r *Result[T]) Deliver(v *T) {
	r.once.Do(func() {
		r.value = v
		v = nil
		close(r.ready)
	})
	if v != nil {
		r.release(v)
	}
}

// Wait returns the first value or the error that prevented delivery.
// A synchronous failure takes precedence over any inline callback.
func (r *Result[T]) Wait(ctx context.Context, startErr error) (*T, error) {
	if startErr == nil {
		select {
		case <-r.ready:
			return r.value, nil
		case <-ctx.Done():
			startErr = ctx.Err()
		}
	}
	// Stop future deliveries and wait for an in-flight transfer to finish.
	r.once.Do(func() {})
	if r.value != nil {
		r.release(r.value)
	}
	return nil, startErr
}
