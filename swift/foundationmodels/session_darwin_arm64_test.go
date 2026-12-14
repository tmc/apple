//go:build darwin && arm64

package foundationmodels_test

import (
	"context"
	"errors"
	"math"
	"strings"
	"testing"
	"time"

	fm "github.com/tmc/apple/swift/foundationmodels"
	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftasync"
	"github.com/tmc/swiftgo/swiftruntime"
)

func newSession(t *testing.T, opts ...fm.SessionOption) *fm.Session {
	t.Helper()
	requireModel(t)
	s, err := fm.NewSession(opts...)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Error(err)
		}
	})
	return s
}

func TestSessionRespond(t *testing.T) {
	m := fm.SystemLanguageModelDefault()
	if m == nil {
		t.Fatal("nil model")
	}
	defer m.Close()
	s := newSession(t, fm.WithModel(m), fm.WithInstructions("Respond in one sentence."), fm.WithTools())
	if err := m.Close(); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
	defer cancel()
	got, err := s.Respond(ctx, "What color is the sky on a clear day?", fm.WithMaxTokens(48), fm.WithDeterministic())
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(got) == "" {
		t.Fatal("empty model response")
	}
	t.Logf("inference executed, %d UTF-8 bytes", len(got))
}

func TestSessionInvalid(t *testing.T) {
	for _, opt := range []fm.SessionOption{nil, fm.WithInstructions("\xff"), fm.WithModel(nil), fm.WithModel(new(fm.SystemLanguageModel)), fm.WithTools(nil)} {
		if s, err := fm.NewSession(opt); err == nil || s != nil {
			s.Close()
			t.Errorf("invalid option: got %v, %v", s, err)
		}
	}
	ctx := t.Context()
	for _, s := range []*fm.Session{nil, {}} {
		if err := s.Close(); err != nil {
			t.Error(err)
		}
		if _, err := s.Respond(ctx, "test"); !errors.Is(err, swiftgo.ErrClosed) {
			t.Errorf("zero session: %v", err)
		}
	}
}

func TestSessionErrors(t *testing.T) {
	s := newSession(t)
	ctx := t.Context()
	for _, opt := range []fm.RespondOption{nil, fm.WithMaxTokens(-1), fm.WithMaxTokens(0), fm.WithTemperature(-1), fm.WithTemperature(1.1), fm.WithTemperature(math.NaN()), fm.WithTemperature(math.Inf(1))} {
		if got, err := s.Respond(ctx, "test", opt); err == nil || got != "" {
			t.Errorf("invalid option: %q, %v", got, err)
		}
	}
	for _, prompt := range []string{"", "  \t", "\xff"} {
		if got, err := s.Respond(ctx, prompt); err == nil || got != "" {
			t.Errorf("prompt %q: %q, %v", prompt, got, err)
		}
	}
	if _, err := s.Respond(nil, "test"); !errors.Is(err, swiftasync.ErrNilContext) {
		t.Errorf("nil context: %v", err)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := s.Respond(cancelled, "test"); !errors.Is(err, context.Canceled) {
		t.Errorf("cancel: %v", err)
	}
	expired, stop := context.WithDeadline(ctx, time.Now().Add(-time.Second))
	defer stop()
	if _, err := s.Respond(expired, "test"); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("timeout: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Respond(ctx, "test"); !errors.Is(err, swiftgo.ErrClosed) {
		t.Errorf("closed: %v", err)
	}
}

func TestSessionGenerationError(t *testing.T) {
	s := newSession(t)
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	// Exceed the on-device context with ordinary text. Exercise the same
	// throwing entry point used for guardrails without depending on a policy.
	got, err := s.Respond(ctx, strings.Repeat("green blue ", 24576), fm.WithMaxTokens(8))
	var native *swiftasync.Error
	var cause *swiftruntime.SwiftError
	if got != "" || ctx.Err() != nil || !errors.As(err, &native) || !errors.As(err, &cause) ||
		native.Description == "" || native.Description != cause.Description ||
		!(strings.HasPrefix(cause.Domain, "FoundationModels.") || strings.HasPrefix(native.TypeName, "FoundationModels.")) {
		t.Fatalf("response %q, error %v, want a Swift generation error", got, err)
	}
	t.Logf("native error %s (%s %d): %s", native.TypeName, cause.Domain, cause.Code, native.Description)
}

func TestWithToolsRequiresConformance(t *testing.T) {
	requireModel(t)
	model := fm.SystemLanguageModelDefault()
	if model == nil {
		t.Fatal("nil system model")
	}
	defer model.Close()
	// The model provides a Swift value but does not conform to Tool.
	s, err := fm.NewSession(fm.WithTools(model))
	if err == nil || s != nil || !strings.Contains(err.Error(), "existential array element 0") {
		s.Close()
		t.Fatalf("accepted a non-tool: %v", err)
	}
	t.Log(err)
}
