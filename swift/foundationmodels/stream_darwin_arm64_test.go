//go:build darwin && arm64

package foundationmodels_test

import (
	"context"
	"errors"
	"log"
	"strings"
	"testing"
	"time"

	fm "github.com/tmc/apple/swift/foundationmodels"
	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftasync"
)

const colorPrompt = "List seven colors of the rainbow, each followed by its own short sentence."

func TestSessionStream(t *testing.T) {
	s := newSession(t)
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	var snapshots []string
	for text, err := range s.Stream(ctx, colorPrompt, fm.WithMaxTokens(140), fm.WithDeterministic()) {
		if err != nil {
			t.Fatal(err)
		}
		snapshots = append(snapshots, text)
	}
	if len(snapshots) < 2 || strings.TrimSpace(snapshots[len(snapshots)-1]) == "" || snapshots[0] == snapshots[len(snapshots)-1] {
		t.Fatalf("expected distinct snapshots, got %q", snapshots)
	}
	t.Logf("%d native snapshots, first %d bytes, last %d", len(snapshots), len(snapshots[0]), len(snapshots[len(snapshots)-1]))
}

func TestSessionStreamStop(t *testing.T) {
	for _, how := range []string{"cancel", "close", "break"} {
		t.Run(how, func(t *testing.T) {
			s := newSession(t)
			ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
			defer cancel()
			n := 0
			var terminal error
			for _, err := range s.Stream(ctx, colorPrompt, fm.WithMaxTokens(100)) {
				if err != nil {
					if terminal != nil {
						t.Fatal("more than one terminal error")
					}
					terminal = err
					continue
				}
				n++
				if n != 1 {
					t.Fatal("stream yielded after stop")
				}
				if _, err := s.Respond(ctx, "another prompt"); !errors.Is(err, fm.ErrSessionBusy) {
					t.Fatalf("overlapping response: %v", err)
				}
				if how == "break" {
					break
				}
				if how == "cancel" {
					cancel()
				} else if err := s.Close(); err != nil {
					t.Fatal(err)
				}
			}
			if n != 1 {
				t.Fatalf("received %d snapshots: %v", n, terminal)
			}
			if how == "break" {
				if terminal != nil {
					t.Fatal(terminal)
				}
				// Swift may still be finishing the interrupted request.
				// Once it is idle the same conversation must work again.
				for {
					got, err := s.Respond(ctx, "Name one primary color.", fm.WithMaxTokens(24))
					if errors.Is(err, fm.ErrSessionBusy) {
						select {
						case <-ctx.Done():
							t.Fatal(ctx.Err())
						case <-time.After(25 * time.Millisecond):
							continue
						}
					}
					if err != nil || strings.TrimSpace(got) == "" {
						t.Fatalf("response after break = %q, %v", got, err)
					}
					t.Logf("response after break: %d bytes", len(got))
					break
				}
			} else if !errors.Is(terminal, context.Canceled) {
				t.Fatalf("terminal error %v", terminal)
			}
			if err := s.Close(); err != nil {
				t.Fatal(err)
			}
			if _, err := s.Respond(t.Context(), "another prompt"); !errors.Is(err, swiftgo.ErrClosed) {
				t.Errorf("closed: %v", err)
			}
		})
	}
}

func TestSessionStreamErrors(t *testing.T) {
	s := newSession(t)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	for _, tc := range []struct {
		name string
		ctx  context.Context
		want error
	}{
		{"cancel", ctx, context.Canceled},
		{"closed", t.Context(), swiftgo.ErrClosed},
	} {
		seq := s.Stream(tc.ctx, "Hello!")
		if tc.name == "closed" {
			s.Close()
		}
		count := 0
		for text, err := range seq {
			count++
			if text != "" || !errors.Is(err, tc.want) {
				t.Errorf("%s: got %q, %v", tc.name, text, err)
			}
		}
		if count != 1 {
			t.Errorf("%s: got %d results", tc.name, count)
		}
	}
}

// duringSwiftCall runs action only after SwiftGo has registered a native
// async task, then waits for both the call and its cleanup to finish.
func duringSwiftCall(t *testing.T, ctx context.Context, call func() error, action func()) error {
	t.Helper()
	initial := swiftasync.RuntimeStats()
	done := make(chan error, 1)
	go func() { done <- call() }()
	ticker := time.NewTicker(time.Millisecond)
	defer ticker.Stop()
	for swiftasync.CallsLive() == initial.Live {
		select {
		case err := <-done:
			t.Fatalf("returned before observing a live Swift call: %v", err)
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		case <-ticker.C:
		}
	}
	action()
	select {
	case err := <-done:
		if got := swiftasync.RuntimeStats(); got != initial {
			t.Fatalf("Swift async registry = %+v, want %+v", got, initial)
		}
		return err
	case <-time.After(90 * time.Second):
		t.Fatal("Swift call did not finish")
	}
	return nil
}

func TestCancelInFlight(t *testing.T) {
	for _, op := range []string{"Respond", "Stream"} {
		t.Run(op, func(t *testing.T) {
			s := newSession(t)
			ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
			defer cancel()
			err := duringSwiftCall(t, ctx, func() error {
				if op == "Respond" {
					_, err := s.Respond(ctx, colorPrompt, fm.WithMaxTokens(120))
					return err
				}
				for _, err := range s.Stream(ctx, colorPrompt, fm.WithMaxTokens(120)) {
					if err != nil {
						return err
					}
				}
				return nil
			}, cancel)
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("cancellation: %v", err)
			}
		})
	}
}

func ExampleSession_Stream() {
	s, err := fm.NewSession()
	if errors.Is(err, fm.ErrUnavailable) {
		log.Println("NOT_RUN:", err)
		return
	}
	if err != nil {
		panic(err)
	}
	defer s.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	var latest string
	for text, err := range s.Stream(ctx, "Describe a sunrise.", fm.WithCreative(), fm.WithMaxTokens(40)) {
		if err != nil {
			panic(err)
		}
		latest = text // Each snapshot replaces the previous one.
	}
	log.Print(latest)
	// Output:
}
