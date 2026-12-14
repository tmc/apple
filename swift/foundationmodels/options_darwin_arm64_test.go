//go:build darwin && arm64

package foundationmodels

import (
	"context"
	"errors"
	"sync"
	"testing"
)

func TestSamplingOptions(t *testing.T) {
	l := Default()
	greedy := GenerationOptionsSamplingModeGreedy()
	if greedy == nil {
		t.Fatal("nil greedy mode")
	}
	defer greedy.Close()
	for _, tc := range []struct {
		name    string
		options []RespondOption
		greedy  bool
		temp    float64
	}{
		{"default", nil, false, -1},
		{"greedy", []RespondOption{WithCreative(), WithDeterministic()}, true, -1},
		{"balanced", []RespondOption{WithCreative(), WithBalanced()}, false, -1},
		{"creative", []RespondOption{WithDeterministic(), WithCreative()}, false, 1},
		{"zero", []RespondOption{WithTemperature(0)}, false, 0},
		{"custom", []RespondOption{WithTemperature(0.3)}, false, 0.3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			opts, err := generationOptions(l, append([]RespondOption{WithMaxTokens(23)}, tc.options...))
			if err != nil {
				t.Fatal(err)
			}
			defer opts.Close()
			if n, ok := opts.MaximumResponseTokens(); !ok || n != 23 {
				t.Errorf("limit = %d, %t", n, ok)
			}
			if temp, ok := opts.Temperature(); ok != (tc.temp >= 0) || (ok && temp != tc.temp) {
				t.Errorf("temperature = %v, %t", temp, ok)
			}
			mode := opts.Sampling()
			defer mode.Close()
			if (mode != nil) != tc.greedy {
				t.Fatalf("sampling present = %t, want %t", mode != nil, tc.greedy)
			}
			if mode != nil {
				if eq, err := mode.Equal(greedy); err != nil || !eq {
					t.Errorf("greedy = %v, %v", eq, err)
				}
			}
		})
	}
}

func TestSessionCloseDuringRequest(t *testing.T) {
	ok, why, err := Available()
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Skipf("NOT_RUN: %s", why)
	}
	s, err := NewSession()
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	req, err := s.begin(t.Context(), "test", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Respond(t.Context(), "second request"); !errors.Is(err, ErrSessionBusy) {
		t.Errorf("overlap: %v", err)
	}
	var group sync.WaitGroup
	for range 4 {
		group.Go(func() {
			if err := s.Close(); err != nil {
				t.Error(err)
			}
		})
	}
	group.Wait()
	if !errors.Is(req.ctx.Err(), context.Canceled) || req.native.val.Closed() {
		t.Error("Close must cancel the request and keep its receiver alive")
	}
	req.end()
	if !req.native.val.Closed() || !req.options.val.Closed() {
		t.Error("request retained Swift values")
	}
}
