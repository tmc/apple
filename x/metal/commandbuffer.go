//go:build darwin

package metal

import (
	"errors"
	"fmt"

	apple "github.com/tmc/apple/metal"
	"github.com/tmc/apple/objc"
)

// CommandBufferFailure classifies an unsuccessful command buffer wait.
type CommandBufferFailure uint8

const (
	CommandBufferFailed CommandBufferFailure = iota + 1
	CommandBufferDeviceTimeout
	CommandBufferUnexpectedStatus
)

// String returns a human-readable name for f.
func (f CommandBufferFailure) String() string {
	switch f {
	case CommandBufferFailed:
		return "failed"
	case CommandBufferDeviceTimeout:
		return "device timeout"
	case CommandBufferUnexpectedStatus:
		return "unexpected status"
	default:
		return fmt.Sprintf("CommandBufferFailure(%d)", f)
	}
}

// CommandBufferError reports why a committed command buffer did not produce a
// usable result. DeviceTerminal is true once Metal has reached a terminal
// status (Completed or Error).
type CommandBufferError struct {
	Failure           CommandBufferFailure
	Status            apple.MTLCommandBufferStatus
	DeviceTerminal    bool
	DetailAvailable   bool
	DeviceErrorCode   int
	DeviceErrorDomain string
	DeviceErrorText   string
	cause             error
}

func (e *CommandBufferError) Error() string {
	switch e.Failure {
	case CommandBufferDeviceTimeout:
		return e.deviceError("metal: command buffer timed out")
	case CommandBufferUnexpectedStatus:
		return fmt.Sprintf("metal: command buffer wait ended with status %s", e.Status)
	default:
		return e.deviceError("metal: command buffer execution failed")
	}
}

func (e *CommandBufferError) deviceError(prefix string) string {
	if !e.DetailAvailable {
		return prefix + ": error detail unavailable"
	}
	return fmt.Sprintf("%s: domain=%s code=%d: %s", prefix, e.DeviceErrorDomain, e.DeviceErrorCode, e.DeviceErrorText)
}

// Unwrap returns the underlying error, if any, for use with [errors.Is] and [errors.As].
func (e *CommandBufferError) Unwrap() error { return e.cause }

type commandBufferDetail struct {
	available bool
	code      int
	domain    string
	text      string
}

// WaitCommandBuffer waits until Metal reaches a terminal status and returns an
// error if the command buffer did not complete successfully.
func WaitCommandBuffer(cb apple.MTLCommandBuffer) error {
	if cb == nil || cb.GetID() == 0 {
		return errors.New("metal: nil command buffer")
	}
	cb.WaitUntilCompleted()
	var (
		status apple.MTLCommandBufferStatus
		detail commandBufferDetail
	)
	objc.AutoreleasePool(func() {
		status = cb.Status()
		if nsErr := cb.Error(); nsErr.GetID() != 0 {
			detail = commandBufferDetail{
				available: true,
				code:      nsErr.Code(),
				domain:    string(nsErr.Domain()),
				text:      nsErr.LocalizedDescription(),
			}
		}
	})
	return commandBufferCompletion(status, detail)
}

func commandBufferCompletion(status apple.MTLCommandBufferStatus, detail commandBufferDetail) error {
	deviceTerminal := status == apple.MTLCommandBufferStatusCompleted || status == apple.MTLCommandBufferStatusError
	if status == apple.MTLCommandBufferStatusError {
		failure := CommandBufferFailed
		if detail.available && detail.domain == string(apple.MTLCommandBufferErrorDomain) && apple.MTLCommandBufferError(detail.code) == apple.MTLCommandBufferErrorTimeout {
			failure = CommandBufferDeviceTimeout
		}
		return &CommandBufferError{
			Failure:           failure,
			Status:            status,
			DeviceTerminal:    deviceTerminal,
			DetailAvailable:   detail.available,
			DeviceErrorCode:   detail.code,
			DeviceErrorDomain: detail.domain,
			DeviceErrorText:   detail.text,
		}
	}
	if status != apple.MTLCommandBufferStatusCompleted {
		return &CommandBufferError{
			Failure:        CommandBufferUnexpectedStatus,
			Status:         status,
			DeviceTerminal: deviceTerminal,
		}
	}
	return nil
}
