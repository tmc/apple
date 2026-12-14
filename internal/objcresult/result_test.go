package objcresult

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
)

func TestWait(t *testing.T) {
	failure := errors.New("start failed")
	for _, tc := range []struct {
		name     string
		startErr error
		cancel   bool
		want     error
	}{{"inline", nil, false, nil}, {"rejection", failure, false, failure}, {"late", nil, true, context.Canceled}} {
		t.Run(tc.name, func(t *testing.T) {
			var released int
			r := New(func(v *int) { released += *v })
			a, b := 1, 2
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			if tc.cancel {
				cancel()
			} else {
				r.Deliver(&a)
			}
			got, err := r.Wait(ctx, tc.startErr)
			if err != tc.want {
				t.Fatalf("error = %v, want %v", err, tc.want)
			}
			if tc.cancel {
				r.Deliver(&a)
			}
			r.Deliver(&b)
			if err == nil {
				if got != &a || released != 2 {
					t.Fatalf("value=%v, released=%d", got, released)
				}
			} else if got != nil || released != 3 {
				t.Fatalf("value=%v, released=%d", got, released)
			}
		})
	}
}
func TestConcurrentDelivery(t *testing.T) {
	for range 100 {
		var released atomic.Int32
		r := New(func(*int) { released.Add(1) })
		ctx, cancel := context.WithCancel(t.Context())
		var wg sync.WaitGroup
		for i := range 8 {
			wg.Go(func() { r.Deliver(&i) })
		}
		wg.Go(cancel)
		v, err := r.Wait(ctx, nil)
		wg.Wait()
		if err == nil && v != nil {
			released.Add(1)
		} else if err != context.Canceled || v != nil {
			t.Fatal(v, err)
		}
		if released.Load() != 8 {
			t.Fatal("lost or double release", released.Load())
		}
	}
}
