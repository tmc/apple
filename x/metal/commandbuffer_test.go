//go:build darwin

package metal

import (
	"errors"
	"strings"
	"testing"

	apple "github.com/tmc/apple/metal"
)

func TestCommandBufferFailureString(t *testing.T) {
	tests := []struct {
		failure CommandBufferFailure
		want    string
	}{
		{CommandBufferFailed, "failed"},
		{CommandBufferDeviceTimeout, "device timeout"},
		{CommandBufferUnexpectedStatus, "unexpected status"},
		{CommandBufferFailure(99), "CommandBufferFailure(99)"},
	}
	for _, tt := range tests {
		if got := tt.failure.String(); got != tt.want {
			t.Errorf("%d.String() = %q, want %q", tt.failure, got, tt.want)
		}
	}
}

func TestCommandBufferCompletion(t *testing.T) {
	tests := []struct {
		name    string
		status  apple.MTLCommandBufferStatus
		detail  commandBufferDetail
		failure CommandBufferFailure
		text    string
	}{
		{name: "completed", status: apple.MTLCommandBufferStatusCompleted},
		{name: "error without detail", status: apple.MTLCommandBufferStatusError, failure: CommandBufferFailed, text: "detail unavailable"},
		{name: "error with detail", status: apple.MTLCommandBufferStatusError, detail: commandBufferDetail{available: true, code: 3, domain: "MTLCommandBufferErrorDomain", text: "page fault"}, failure: CommandBufferFailed, text: "page fault"},
		{name: "device timeout", status: apple.MTLCommandBufferStatusError, detail: commandBufferDetail{available: true, code: int(apple.MTLCommandBufferErrorTimeout), domain: string(apple.MTLCommandBufferErrorDomain), text: "timeout"}, failure: CommandBufferDeviceTimeout, text: "timed out"},
		{name: "nonterminal", status: apple.MTLCommandBufferStatusScheduled, failure: CommandBufferUnexpectedStatus, text: "Scheduled"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := commandBufferCompletion(test.status, test.detail)
			if test.failure == 0 {
				if err != nil {
					t.Fatalf("commandBufferCompletion: %v", err)
				}
				return
			}
			var got *CommandBufferError
			if !errors.As(err, &got) || got.Failure != test.failure {
				t.Fatalf("error = %#v, want failure %v", err, test.failure)
			}
			if test.text != "" && !strings.Contains(err.Error(), test.text) {
				t.Fatalf("error %q does not contain %q", err, test.text)
			}
		})
	}
}

func TestCommandBufferErrorUnwrap(t *testing.T) {
	sentinel := errors.New("underlying")
	err := &CommandBufferError{Failure: CommandBufferFailed, cause: sentinel}
	if !errors.Is(err, sentinel) {
		t.Fatal("errors.Is did not match wrapped cause")
	}
}

func TestWaitCommandBufferNil(t *testing.T) {
	if err := WaitCommandBuffer(nil); err == nil {
		t.Fatal("WaitCommandBuffer(nil) succeeded")
	}
	if err := WaitCommandBuffer(apple.MTLCommandBufferObject{}); err == nil {
		t.Fatal("WaitCommandBuffer(zero ID) succeeded")
	}
}

func TestWaitCommandBufferHardware(t *testing.T) {
	dev, err := NewDevice()
	if err != nil {
		t.Skipf("Metal device unavailable: %v", err)
	}
	defer dev.Close()

	cb := dev.Queue().CommandBuffer()
	cb.Commit()
	if err := WaitCommandBuffer(cb); err != nil {
		t.Fatalf("WaitCommandBuffer: %v", err)
	}
	if cb.Status() != apple.MTLCommandBufferStatusCompleted {
		t.Fatalf("status = %s, want completed", cb.Status())
	}
}
