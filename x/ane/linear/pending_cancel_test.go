//go:build darwin

package linear

import (
	"context"
	"testing"
	"testing/synctest"
)

func TestCancelPendingCompile(t *testing.T) {
	for _, name := range []string{"static", "dynamic"} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				x, w := make([]float32, 15), make([]float32, 35)
				ready := make(chan struct{})
				done := make(chan error, 1)
				s, d := New(Options{}), NewDynamic(Options{})
				s.pending[kernelKey(w, 3, 5, 7)] = &pendingKernel{done: ready}
				d.pending[dynamicKernelKey(3, 5, 7)] = &pendingDynamicKernel{done: ready}
				call := s.Linear
				if name == "dynamic" {
					call = d.Linear
				}
				go func() { _, err := call(ctx, x, w, 3, 5, 7); done <- err }()
				synctest.Wait()
				cancel()
				synctest.Wait()
				select {
				case err := <-done:
					if err != context.Canceled {
						t.Errorf("got %v, want context.Canceled", err)
					}
					close(ready)
				default:
					close(ready)
					t.Errorf("waiter stayed blocked after cancel, returned %v only after compiler was released", <-done)
				}
			})
		})
	}
}
