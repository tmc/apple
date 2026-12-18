//go:build darwin

package localauthentication_test

import (
	"context"
	"testing"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/localauthentication"
)

type customWindow struct {
	appkit.NSWindow
}

var (
	_ localauthentication.NSWindowInput = nil
	_ localauthentication.NSWindowInput = (*appkit.NSWindow)(nil)
	_ localauthentication.NSWindowInput = appkit.NSWindow{}
	_ localauthentication.NSWindowInput = appkit.NSPanel{}
	_ localauthentication.NSWindowInput = (*appkit.NSPanel)(nil)
	_ localauthentication.NSWindowInput = customWindow{}
	_ localauthentication.NSWindowInput = (*customWindow)(nil)
)

func TestNSWindowInputCallersCompile(t *testing.T) {
	// Compile-only verification of nil, typed-nil, concrete, and subclass callers.
	_ = func(ctx context.Context, r localauthentication.LARight, w appkit.NSWindow, ptr *appkit.NSWindow, panel appkit.NSPanel, sub customWindow) {
		var typedNil *appkit.NSWindow
		r.AuthorizeWithLocalizedReasonInPresentationContextCompletion("reason", nil, nil)
		r.AuthorizeWithLocalizedReasonInPresentationContextCompletion("reason", typedNil, nil)
		r.AuthorizeWithLocalizedReasonInPresentationContextCompletion("reason", w, nil)
		r.AuthorizeWithLocalizedReasonInPresentationContextCompletion("reason", ptr, nil)
		r.AuthorizeWithLocalizedReasonInPresentationContextCompletion("reason", panel, nil)
		r.AuthorizeWithLocalizedReasonInPresentationContextCompletion("reason", sub, nil)

		_ = r.AuthorizeWithLocalizedReasonInPresentationContextCompletionSync(ctx, "reason", nil)
		_ = r.AuthorizeWithLocalizedReasonInPresentationContextCompletionSync(ctx, "reason", typedNil)
		_ = r.AuthorizeWithLocalizedReasonInPresentationContextCompletionSync(ctx, "reason", w)
		_ = r.AuthorizeWithLocalizedReasonInPresentationContextCompletionSync(ctx, "reason", ptr)
		_ = r.AuthorizeWithLocalizedReasonInPresentationContextCompletionSync(ctx, "reason", panel)
		_ = r.AuthorizeWithLocalizedReasonInPresentationContextCompletionSync(ctx, "reason", sub)
	}
}
