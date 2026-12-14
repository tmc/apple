package foundation

import (
	"context"
	"testing"
	"time"

	"github.com/tmc/apple/objc"
)

func TestNotificationWait(t *testing.T) {
	for _, deliver := range []bool{false, true} {
		center := NewNotificationCenter()
		defer center.Release()
		const name = "NotificationWait"
		timeout := 50 * time.Millisecond
		if deliver {
			timeout = 3 * time.Second
		}
		ctx, cancel := context.WithTimeout(t.Context(), timeout)
		stopped := make(chan struct{})
		if deliver {
			go func() {
				defer close(stopped)
				ticker := time.NewTicker(time.Millisecond)
				defer ticker.Stop()
				for {
					select {
					case <-ctx.Done():
						return
					case <-ticker.C:
						objc.AutoreleasePool(func() { center.PostNotificationNameObject(name, nil) })
					}
				}
			}()
		}
		got, err := center.AddObserverForNameObjectQueueUsingBlockSync(ctx, name, nil, nil)
		cancel()
		if deliver {
			<-stopped
			if err != nil || got == nil {
				t.Fatalf("wait returned %v, %v", got, err)
			}
			got.Release()
		} else if err != context.DeadlineExceeded || got != nil {
			t.Fatalf("timeout returned %v, %v", got, err)
		}
		// A forgotten observer blocks the posting thread once its channel fills.
		posted := make(chan struct{})
		go func() {
			objc.AutoreleasePool(func() {
				for range 3 {
					center.PostNotificationNameObject(name, nil)
				}
			})
			close(posted)
		}()
		select {
		case <-posted:
		case <-time.After(3 * time.Second):
			t.Fatal("posting blocked after wait returned")
		}
	}
}
