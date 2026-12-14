//go:build darwin && arm64

package foundationmodels

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftasync"
)

// ErrSessionBusy means the previous response is still in progress.
var ErrSessionBusy = errors.New("foundationmodels: session is responding")

// ErrUnavailable means the selected model cannot currently process prompts.
// Use [Available] to check the default model's reason.
var ErrUnavailable = errors.New("foundationmodels: model unavailable")

// A Session holds one conversation. Create it with [NewSession] and call
// [Session.Close] when done. The zero value is closed. Do not copy a Session.
// Only one request may run at a time. Concurrent requests return [ErrSessionBusy].
type Session struct {
	mu     sync.Mutex
	native *LanguageModelSession
	cancel context.CancelFunc
	tools  []sessionTool
}

// NewSession starts a conversation with the default on-device model unless
// [WithModel] selects another. It checks availability before creating the session.
func NewSession(opts ...SessionOption) (*Session, error) {
	var o sessionOptions
	for _, apply := range opts {
		if apply == nil {
			return nil, errors.New("foundationmodels: nil session option")
		}
		if err := apply(&o); err != nil {
			return nil, err
		}
	}
	if err := o.checkToolNames(); err != nil {
		return nil, err
	}
	m := o.model
	if m == nil {
		var err error
		m, err = Default().SystemLanguageModel().swiftgenCallDefault()
		if err != nil {
			return nil, err
		}
		defer m.Close()
	}
	ok, reason, err := modelAvailability(m)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrUnavailable, reason)
	}
	for i := range o.goTools {
		t := &o.goTools[i]
		v, err := t.value()
		if err != nil {
			return nil, fmt.Errorf("foundationmodels: register tool %q: %w", t.name, err)
		}
		defer v.Close()
		o.tools = append(o.tools, nativeGoTool{v})
	}
	n, err := m.lib.LanguageModelSession().swiftgenCallNewModelToolsInstructions(m, o.tools, o.instructions)
	if err != nil {
		return nil, fmt.Errorf("foundationmodels: new session: %w", err)
	}
	return &Session{native: n, tools: o.goTools}, nil
}

// Close revokes the session's Go tools, cancels an active request and
// prevents new ones. An active request releases the native session as it
// returns, so Close is safe in a tool callback or stream loop.
// Close is idempotent and accepts a nil receiver.
func (s *Session) Close() error {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	n, cancel := s.native, s.cancel
	s.native = nil
	s.revokeTools()
	s.tools = nil
	s.mu.Unlock()
	if cancel != nil {
		cancel()
		return nil
	}
	return n.Close()
}

type request struct {
	ctx     context.Context
	session *Session
	native  *LanguageModelSession
	options *GenerationOptions
	toolErr error // guarded by session.mu
}

func (s *Session) begin(ctx context.Context, prompt string, opts []RespondOption) (*request, error) {
	if s == nil {
		return nil, swiftgo.ErrClosed
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	n := s.native
	if n == nil || n.val.Closed() {
		return nil, swiftgo.ErrClosed
	}
	if ctx == nil {
		return nil, swiftasync.ErrNilContext
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !utf8.ValidString(prompt) || strings.TrimSpace(prompt) == "" {
		return nil, errors.New("foundationmodels: prompt must be nonempty UTF-8")
	}
	if s.cancel != nil {
		return nil, ErrSessionBusy
	}
	// Swift can still be finishing a cancelled stream. Sending a second
	// prompt before it finishes violates LanguageModelSession's precondition.
	busy, err := n.lib.lib.CallScalar(planLanguageModelSessionIsResponding, n.val, true)
	if err != nil {
		return nil, err
	}
	if busy.R1&1 != 0 {
		return nil, ErrSessionBusy
	}
	options, err := generationOptions(n.lib, opts)
	if err != nil {
		return nil, err
	}
	ctx, s.cancel = context.WithCancel(ctx)
	r := &request{ctx: ctx, session: s, native: n, options: options}
	for _, t := range s.tools {
		activeTools.Store(t.id, toolCall{t, r})
	}
	return r, nil
}

func (r *request) end() {
	r.options.Close()
	s := r.session
	s.mu.Lock()
	closed, cancel := s.native == nil, s.cancel
	s.revokeTools()
	s.cancel = nil
	s.mu.Unlock()
	cancel()
	if closed {
		r.native.Close()
	}
}

// Swift may throw a native cancellation error or finish after cancellation.
// Keep the native error available to errors.As in either case.
func (r *request) result(err error) error {
	if err != nil {
		r.session.mu.Lock()
		if r.toolErr != nil {
			err = errors.Join(r.toolErr, err)
		}
		r.session.mu.Unlock()
	}
	if cause := r.ctx.Err(); cause != nil {
		if err == nil {
			return cause
		}
		return errors.Join(cause, err)
	}
	return err
}

// Respond sends prompt and returns the text of the complete response.
// Cancellation is cooperative. A Swift generation error, including a
// guardrail refusal, is available through errors.As as a *swiftasync.Error.
func (s *Session) Respond(ctx context.Context, prompt string, opts ...RespondOption) (string, error) {
	r, err := s.begin(ctx, prompt, opts)
	if err != nil {
		return "", err
	}
	defer r.end()
	v, err := r.native.RespondToOptionsStringGenerationOptions(r.ctx, prompt, r.options)
	if err != nil {
		return "", r.result(err)
	}
	defer v.Close()
	if err := r.ctx.Err(); err != nil {
		return "", err
	}
	return responseText(v.lib, v.val, responseContent)
}
