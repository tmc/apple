//go:build darwin

package duplexaudio

import (
	"context"
	"errors"
	"sync"
	"testing"
)

func TestImmediateStopAndRestart(t *testing.T) {
	e, err := NewEngine(Config{Mode: ModeLoopback})
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	for range 10 {
		if err := e.Start(t.Context()); err != nil {
			t.Fatal(err)
		}
		if err := e.Stop(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestCloseDuringStart(t *testing.T) {
	e, err := NewEngine(Config{Mode: ModeLoopback})
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	wg.Go(func() {
		if err := e.Start(t.Context()); err != nil && !errors.Is(err, ErrClosed) {
			t.Error(err)
		}
	})
	if err := e.Close(); err != nil {
		t.Fatal(err)
	}
	wg.Wait()
	if e.runningFlag.Load() {
		t.Error("engine still running after close")
	}
	if err := e.Start(context.Background()); !errors.Is(err, ErrClosed) {
		t.Errorf("start after close: %v", err)
	}
}

func TestCanceledLoopbackStopsRendering(t *testing.T) {
	e, err := NewEngine(Config{Mode: ModeLoopback})
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	if err := e.Start(ctx); err != nil {
		t.Fatal(err)
	}
	cancel()
	<-e.loopDone
	if e.runningFlag.Load() {
		t.Error("barge-in still waiting for a stopped render loop")
	}
}
