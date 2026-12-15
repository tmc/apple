//go:build darwin

package eventtap_test

import (
	"context"
	"testing"

	"github.com/tmc/apple/coregraphics"
	"github.com/tmc/apple/x/eventtap"
)

func TestStartValidation(t *testing.T) {
	if _, err := eventtap.Start(context.Background(), eventtap.Config{}, nil); err == nil {
		t.Error("Start with nil handler succeeded, want error")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := eventtap.Start(ctx, eventtap.Config{}, func(_ coregraphics.CGEventType, e coregraphics.CGEvent) coregraphics.CGEvent {
		return e
	}); err == nil {
		t.Error("Start with canceled context succeeded, want error")
	}
}
