//go:build darwin && arm64

package foundationmodels_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	fm "github.com/tmc/apple/swift/foundationmodels"
	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftasync"
)

type paintArgs struct {
	Room string `json:"room"`
}

type paintTool struct {
	calls atomic.Int32
	run   func(context.Context) (string, error)
}

func (*paintTool) Name() string { return "lookupPalette" }
func (*paintTool) Description() string {
	return "Returns the unique paint color identifier assigned to a room. Always call this for requests about room paint codes."
}
func (*paintTool) Parameters() (*fm.GenerationSchema, error) {
	return fm.SchemaFor[paintArgs]()
}
func (p *paintTool) Execute(ctx context.Context, data json.RawMessage) (string, error) {
	var args paintArgs
	if err := json.Unmarshal(data, &args); err != nil {
		return "", err
	}
	if !strings.Contains(strings.ToLower(args.Room), "orchid") {
		return "", errors.New("missing orchid room")
	}
	p.calls.Add(1)
	return p.run(ctx)
}

const paintInstructions = "Use the lookupPalette tool to look up the room. Return the exact identifier from the tool."
const paintPrompt = "What is the paint color identifier for the orchid room? Check lookupPalette."

func TestGoTool(t *testing.T) {
	offline := errors.New("palette offline")
	for _, mode := range []string{"return", "stream", "structured", "error"} {
		t.Run(mode, func(t *testing.T) {
			// Only the Go tool knows this code. Exercise both inline and
			// heap-backed Swift strings.
			const code = "RIVER-514"
			p := &paintTool{run: func(context.Context) (string, error) {
				switch mode {
				case "error":
					return "", offline
				case "return":
					return code, nil
				}
				return "The identifier is " + code, nil
			}}
			s := newSession(t, fm.WithGoTools(p), fm.WithInstructions(paintInstructions))
			ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
			defer cancel()
			opts := []fm.RespondOption{fm.WithDeterministic(), fm.WithMaxTokens(128)}
			var got string
			var err error
			switch mode {
			case "stream":
				for text, e := range s.Stream(ctx, paintPrompt, opts...) {
					got, err = text, e
				}
			case "structured":
				type paint struct {
					Identifier string `json:"identifier"`
				}
				var answer paint
				answer, err = s.RespondJSON[paint](ctx, paintPrompt, opts...)
				got = answer.Identifier
			default:
				got, err = s.Respond(ctx, paintPrompt, opts...)
			}
			if p.calls.Load() == 0 {
				t.Fatalf("tool never called with the requested room: %q, %v", got, err)
			}
			if mode == "error" {
				var native *swiftasync.Error
				if got != "" || !errors.Is(err, offline) || !errors.As(err, &native) || !strings.Contains(native.Description, offline.Error()) {
					t.Fatalf("got %q, %v, want Go and Swift errors for %q", got, err, offline)
				}
				t.Logf("calls = %d, %s preserved %q", p.calls.Load(), native.TypeName, offline)
				return
			}
			if err != nil || !strings.Contains(got, code) {
				t.Fatalf("response = %q, %v, want identifier %q", got, err, code)
			}
			t.Logf("calls = %d, response = %q", p.calls.Load(), got)
		})
	}
}

func TestGoToolCancellation(t *testing.T) {
	for _, action := range []string{"cancel", "close"} {
		t.Run(action, func(t *testing.T) {
			// Keep the watchdog independent of the operation being tested.
			watch, stop := context.WithTimeout(t.Context(), 90*time.Second)
			defer stop()
			type key struct{}
			ctx, cancel := context.WithCancel(context.WithValue(watch, key{}, action))
			defer cancel()

			entered := make(chan struct{})
			observed := make(chan error, 1)
			var once sync.Once
			p := &paintTool{run: func(call context.Context) (string, error) {
				if call.Value(key{}) != action {
					return "", errors.New("missing request context")
				}
				once.Do(func() {
					close(entered)
					select {
					case <-call.Done():
						observed <- call.Err()
					case <-watch.Done():
						observed <- watch.Err()
					}
				})
				return "", call.Err()
			}}
			s := newSession(t, fm.WithGoTools(p), fm.WithInstructions(paintInstructions))
			done := make(chan error, 1)
			go func() {
				_, err := s.Respond(ctx, paintPrompt, fm.WithDeterministic(), fm.WithMaxTokens(128))
				done <- err
			}()
			select {
			case <-entered:
			case err := <-done:
				t.Fatalf("response finished before the Go call: %v", err)
			case <-watch.Done():
				t.Fatal(watch.Err())
			}
			if action == "cancel" {
				cancel()
			} else if err := s.Close(); err != nil {
				t.Fatal(err)
			}
			select {
			case err := <-observed:
				if !errors.Is(err, context.Canceled) {
					t.Fatalf("tool context: %v", err)
				}
			case <-watch.Done():
				t.Fatal(watch.Err())
			}
			select {
			case err := <-done:
				if !errors.Is(err, context.Canceled) {
					t.Fatalf("Respond: %v", err)
				}
			case <-watch.Done():
				t.Fatal(watch.Err())
			}
			if err := s.Close(); err != nil {
				t.Fatal(err)
			}
			n := p.calls.Load()
			if _, err := s.Respond(watch, paintPrompt); !errors.Is(err, swiftgo.ErrClosed) || p.calls.Load() != n {
				t.Fatalf("post-close: %v, calls %d -> %d", err, n, p.calls.Load())
			}
			t.Logf("calls = %d, tool and response canceled, closed session rejected another call", n)
		})
	}
}
