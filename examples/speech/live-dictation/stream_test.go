//go:build darwin

package main

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/tmc/apple/x/ondeviceasr"
)

type testStream struct {
	writeErr, endErr error
	events           chan ondeviceasr.TranscriptEvent
}

func (s *testStream) WriteFloat32([]float32) error               { return s.writeErr }
func (s *testStream) EndAudio() error                            { return s.endErr }
func (s *testStream) Events() <-chan ondeviceasr.TranscriptEvent { return s.events }

func TestStreamAudio(t *testing.T) {
	fail := errors.New("recognition failed")
	for _, tc := range []struct {
		name string
		want error
	}{
		{"write", fail}, {"end", fail}, {"callback", fail},
		{"canceled", context.Canceled}, {"closed", nil}, {"final", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()
			s := &testStream{events: make(chan ondeviceasr.TranscriptEvent, 1)}
			var samples []float32
			switch tc.name {
			case "write":
				samples = []float32{1}
				s.writeErr = fail
			case "end":
				s.endErr = fail
			case "callback":
				s.events <- ondeviceasr.TranscriptEvent{Err: fail}
			case "canceled":
				cancel()
				close(s.events)
			case "closed":
				close(s.events)
			case "final":
				s.events <- ondeviceasr.TranscriptEvent{Final: true}
			}
			var final bool
			err := streamAudio(ctx, s, samples, func(ev ondeviceasr.TranscriptEvent) { final = ev.Final })
			if tc.name == "closed" {
				if err == nil || errors.Is(err, context.DeadlineExceeded) {
					t.Errorf("unexpected close: %v", err)
				}
				return
			}
			if !errors.Is(err, tc.want) || final != (tc.name == "final") {
				t.Errorf("got final=%v, err=%v, want %v", final, err, tc.want)
			}
		})
	}
}
