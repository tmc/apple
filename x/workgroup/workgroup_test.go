//go:build darwin

package workgroup_test

import (
	"context"
	"errors"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/tmc/apple/x/workgroup"
)

func TestQoSClassString(t *testing.T) {
	tests := []struct {
		class workgroup.QoSClass
		want  string
	}{
		{workgroup.UserInteractive, "UserInteractive"},
		{workgroup.UserInitiated, "UserInitiated"},
		{workgroup.Default, "Default"},
		{workgroup.Utility, "Utility"},
		{workgroup.Background, "Background"},
		{workgroup.Unspecified, "Unspecified"},
		{workgroup.QoSClass(0x99), "QoSClass(0x99)"},
	}
	for _, tt := range tests {
		if got := tt.class.String(); got != tt.want {
			t.Errorf("QoSClass(0x%x).String() = %q, want %q", uint32(tt.class), got, tt.want)
		}
	}
}

func TestSetAndCurrentThreadQoS(t *testing.T) {
	tests := []struct {
		name  string
		class workgroup.QoSClass
		rel   int
	}{
		{"UserInteractive", workgroup.UserInteractive, 0},
		{"UserInitiated", workgroup.UserInitiated, -3},
		{"Default", workgroup.Default, 0},
		{"Utility", workgroup.Utility, -7},
		{"Background", workgroup.Background, workgroup.MinRelativePriority},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runtime.LockOSThread()
			defer runtime.UnlockOSThread()

			origClass, origRel, err := workgroup.CurrentThreadQoS()
			if err != nil {
				t.Fatalf("CurrentThreadQoS() failed: %v", err)
			}
			if origClass == workgroup.Unspecified {
				origClass = workgroup.Default
				origRel = 0
			}
			defer func() {
				if err := workgroup.SetThreadQoS(origClass, origRel); err != nil {
					t.Errorf("restore SetThreadQoS(%s, %d): %v", origClass, origRel, err)
				}
			}()

			if err := workgroup.SetThreadQoS(tt.class, tt.rel); err != nil {
				if errors.Is(err, workgroup.ErrBackgroundQoSUnavailable) {
					t.Skip(err)
				}
				t.Fatalf("SetThreadQoS(%s, %d) failed: %v", tt.class, tt.rel, err)
			}
			gotClass, gotRel, err := workgroup.CurrentThreadQoS()
			if err != nil {
				t.Fatalf("CurrentThreadQoS() failed: %v", err)
			}
			if gotClass != tt.class || gotRel != tt.rel {
				t.Errorf("CurrentThreadQoS() = (%s, %d), want (%s, %d)", gotClass, gotRel, tt.class, tt.rel)
			}
		})
	}
}

func TestSetThreadQoSErrors(t *testing.T) {
	tests := []struct {
		name  string
		class workgroup.QoSClass
		rel   int
	}{
		{"Unspecified", workgroup.Unspecified, 0},
		{"InvalidClass", workgroup.QoSClass(0xff), 0},
		{"RelTooHigh", workgroup.UserInteractive, 1},
		{"RelTooLow", workgroup.UserInteractive, workgroup.MinRelativePriority - 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runtime.LockOSThread()
			defer runtime.UnlockOSThread()

			if err := workgroup.SetThreadQoS(tt.class, tt.rel); err == nil {
				t.Errorf("SetThreadQoS(%s, %d) succeeded, want error", tt.class, tt.rel)
			}
		})
	}
}

func TestGroupLifecycle(t *testing.T) {
	g, err := workgroup.New("test.workgroup.lifecycle")
	if err != nil {
		t.Fatalf("New() failed: %v", err)
	}
	defer g.Close()

	if g.Name() != "test.workgroup.lifecycle" {
		t.Errorf("Name() = %q, want %q", g.Name(), "test.workgroup.lifecycle")
	}
	if n := g.MaxParallelThreads(); n <= 0 {
		t.Errorf("MaxParallelThreads() = %d, want > 0", n)
	}
	if g.Canceled() {
		t.Error("Canceled() = true on new group, want false")
	}

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	tok, err := g.Join()
	if err != nil {
		t.Fatalf("Join() failed: %v", err)
	}
	if err := g.Leave(tok); err != nil {
		t.Fatalf("Leave() failed: %v", err)
	}
	// Idempotent second leave must not abort or error.
	if err := g.Leave(tok); err != nil {
		t.Fatalf("second Leave() failed: %v", err)
	}

	// Token-method Leave.
	tok2, err := g.Join()
	if err != nil {
		t.Fatalf("second Join() failed: %v", err)
	}
	if err := tok2.Leave(); err != nil {
		t.Fatalf("tok2.Leave() failed: %v", err)
	}

	// Nil token returns error.
	if err := g.Leave(nil); err == nil {
		t.Error("Leave(nil) succeeded, want error")
	}

	// Cancel prevents new joins.
	g.Cancel()
	if !g.Canceled() {
		t.Error("Canceled() = false after Cancel(), want true")
	}
	if _, err := g.Join(); err == nil {
		t.Error("Join() after Cancel() succeeded, want error")
	}

	// Close is idempotent and causes Join to return ErrClosed.
	if err := g.Close(); err != nil {
		t.Fatalf("Close() failed: %v", err)
	}
	if err := g.Close(); err != nil {
		t.Fatalf("second Close() failed: %v", err)
	}
	if _, err := g.Join(); !errors.Is(err, workgroup.ErrClosed) {
		t.Errorf("Join() after Close() = %v, want ErrClosed", err)
	}
	if n := g.MaxParallelThreads(); n != 0 {
		t.Errorf("MaxParallelThreads() after Close() = %d, want 0", n)
	}
}

func TestGroupConcurrentJoinAndClose(t *testing.T) {
	g, err := workgroup.New("test.workgroup.concurrent")
	if err != nil {
		t.Fatalf("New() failed: %v", err)
	}

	const workers = 4
	joined := make(chan struct{}, workers)
	release := make(chan struct{})
	var wg sync.WaitGroup

	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			runtime.LockOSThread()
			defer runtime.UnlockOSThread()

			tok, err := g.Join()
			if err != nil {
				t.Errorf("Join() failed: %v", err)
				return
			}
			joined <- struct{}{}
			<-release
			if err := g.Leave(tok); err != nil {
				t.Errorf("Leave() failed: %v", err)
			}
		}()
	}

	for range workers {
		<-joined
	}
	// Closing while threads are joined must still allow them to Leave safely.
	if err := g.Close(); err != nil {
		t.Fatalf("Close() failed: %v", err)
	}
	close(release)
	wg.Wait()
}

func TestRunPinned(t *testing.T) {
	g, err := workgroup.New("test.workgroup.runpinned")
	if err != nil {
		t.Fatalf("New() failed: %v", err)
	}
	defer g.Close()

	// Verify QoS is set inside RunPinned and restored afterward.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if err := workgroup.SetThreadQoS(workgroup.Default, 0); err != nil {
		t.Fatalf("SetThreadQoS(Default) failed: %v", err)
	}

	var insideClass workgroup.QoSClass
	err = workgroup.RunPinned(context.Background(), workgroup.UserInteractive, g, func(ctx context.Context) error {
		cls, _, err := workgroup.CurrentThreadQoS()
		if err != nil {
			return err
		}
		insideClass = cls
		return nil
	})
	if err != nil {
		t.Fatalf("RunPinned() failed: %v", err)
	}
	if insideClass != workgroup.UserInteractive {
		t.Errorf("inside RunPinned QoS = %s, want UserInteractive", insideClass)
	}
	afterClass, _, err := workgroup.CurrentThreadQoS()
	if err != nil {
		t.Fatalf("CurrentThreadQoS() after RunPinned failed: %v", err)
	}
	if afterClass != workgroup.Default {
		t.Errorf("after RunPinned QoS = %s, want Default", afterClass)
	}
}

func TestRunPinnedNilGroupAndCanceledContext(t *testing.T) {
	// nil group works.
	err := workgroup.RunPinned(context.Background(), workgroup.Utility, nil, func(ctx context.Context) error {
		cls, _, err := workgroup.CurrentThreadQoS()
		if err != nil {
			return err
		}
		if cls != workgroup.Utility {
			t.Errorf("inside RunPinned(nil group) QoS = %s, want Utility", cls)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("RunPinned(nil group) failed: %v", err)
	}

	// Canceled context short-circuits without invoking fn.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	called := false
	err = workgroup.RunPinned(ctx, workgroup.UserInteractive, nil, func(ctx context.Context) error {
		called = true
		return nil
	})
	if !errors.Is(err, context.Canceled) {
		t.Errorf("RunPinned(canceled) = %v, want context.Canceled", err)
	}
	if called {
		t.Error("fn was called with canceled context")
	}
}

func TestRunPinnedPanicCleanup(t *testing.T) {
	g, err := workgroup.New("test.workgroup.panic")
	if err != nil {
		t.Fatalf("New() failed: %v", err)
	}
	defer g.Close()

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if err := workgroup.SetThreadQoS(workgroup.Default, 0); err != nil {
		t.Fatalf("SetThreadQoS(Default) failed: %v", err)
	}

	var recovered any
	func() {
		defer func() {
			recovered = recover()
		}()
		_ = workgroup.RunPinned(context.Background(), workgroup.UserInteractive, g, func(ctx context.Context) error {
			panic("boom")
		})
	}()
	if recovered != "boom" {
		t.Fatalf("recovered = %v, want %q", recovered, "boom")
	}

	// QoS must be restored after panic.
	afterClass, _, err := workgroup.CurrentThreadQoS()
	if err != nil {
		t.Fatalf("CurrentThreadQoS() after panic failed: %v", err)
	}
	if afterClass != workgroup.Default {
		t.Errorf("after panic QoS = %s, want Default", afterClass)
	}

	// Thread must have left g, so joining again must succeed cleanly.
	tok, err := g.Join()
	if err != nil {
		t.Fatalf("Join() after panic recovery failed (thread did not leave?): %v", err)
	}
	if err := g.Leave(tok); err != nil {
		t.Fatalf("Leave() failed: %v", err)
	}
}

func TestPerfLevels(t *testing.T) {
	levels := workgroup.PerfLevels()
	if len(levels) == 0 {
		t.Fatal("PerfLevels() returned empty slice")
	}
	var totalLogical int
	for _, l := range levels {
		if l.PhysicalCPU <= 0 || l.LogicalCPU <= 0 {
			t.Errorf("invalid perf level %+v", l)
		}
		totalLogical += l.LogicalCPU
	}
	if totalLogical != runtime.NumCPU() {
		t.Errorf("sum of LogicalCPU = %d, want runtime.NumCPU() = %d", totalLogical, runtime.NumCPU())
	}

	pCores := workgroup.PerformanceCores()
	if pCores <= 0 {
		t.Errorf("PerformanceCores() = %d, want > 0", pCores)
	}
	eCores := workgroup.EfficiencyCores()
	if runtime.GOARCH == "arm64" && eCores < 0 {
		t.Errorf("EfficiencyCores() = %d, want >= 0", eCores)
	}
	t.Logf("perf levels: %+v (P=%d, E=%d)", levels, pCores, eCores)
}

func TestRunPinnedPriority(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if err := workgroup.SetThreadQoS(workgroup.Default, 0); err != nil {
		t.Fatalf("SetThreadQoS(Default) failed: %v", err)
	}

	var insideClass workgroup.QoSClass
	var insideRel int
	err := workgroup.RunPinnedPriority(context.Background(), workgroup.UserInitiated, -5, nil, func(ctx context.Context) error {
		var err error
		insideClass, insideRel, err = workgroup.CurrentThreadQoS()
		return err
	})
	if err != nil {
		t.Fatalf("RunPinnedPriority() failed: %v", err)
	}
	if insideClass != workgroup.UserInitiated || insideRel != -5 {
		t.Errorf("inside RunPinnedPriority = (%s, %d), want (UserInitiated, -5)", insideClass, insideRel)
	}

	afterClass, afterRel, err := workgroup.CurrentThreadQoS()
	if err != nil {
		t.Fatalf("CurrentThreadQoS() after RunPinnedPriority failed: %v", err)
	}
	if afterClass != workgroup.Default || afterRel != 0 {
		t.Errorf("after RunPinnedPriority = (%s, %d), want (Default, 0)", afterClass, afterRel)
	}

	if err := workgroup.RunPinnedPriority(context.Background(), workgroup.UserInitiated, 1, nil, func(context.Context) error {
		return nil
	}); err == nil {
		t.Error("RunPinnedPriority with relPriority=1 succeeded, want error")
	}
}

func TestThreadTimeConstraint(t *testing.T) {
	t.Run("ValidationErrors", func(t *testing.T) {
		tests := []struct {
			name string
			tc   workgroup.TimeConstraint
		}{
			{"NegativePeriod", workgroup.TimeConstraint{Period: -time.Millisecond, Computation: time.Millisecond, Constraint: 2 * time.Millisecond}},
			{"ZeroComputation", workgroup.TimeConstraint{Period: 10 * time.Millisecond, Computation: 0, Constraint: 5 * time.Millisecond}},
			{"ConstraintLessThanComputation", workgroup.TimeConstraint{Period: 10 * time.Millisecond, Computation: 5 * time.Millisecond, Constraint: 2 * time.Millisecond}},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				if err := workgroup.SetThreadTimeConstraint(tt.tc); err == nil {
					t.Errorf("SetThreadTimeConstraint(%+v) succeeded, want error", tt.tc)
				}
			})
		}
	})

	t.Run("RunTimeConstrained", func(t *testing.T) {
		g, err := workgroup.New("test.workgroup.rt")
		if err != nil {
			t.Fatalf("New() failed: %v", err)
		}
		defer g.Close()

		tc := workgroup.TimeConstraint{
			Period:      10 * time.Millisecond,
			Computation: 1 * time.Millisecond,
			Constraint:  5 * time.Millisecond,
			Preemptible: true,
		}
		ran := false
		err = workgroup.RunTimeConstrained(context.Background(), tc, g, func(ctx context.Context) error {
			ran = true
			return nil
		})
		if err != nil {
			t.Fatalf("RunTimeConstrained() failed: %v", err)
		}
		if !ran {
			t.Error("RunTimeConstrained did not invoke fn")
		}
	})

	t.Run("CanceledContext", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		err := workgroup.RunTimeConstrained(ctx, workgroup.TimeConstraint{
			Computation: time.Millisecond,
			Constraint:  2 * time.Millisecond,
		}, nil, func(context.Context) error {
			t.Error("fn should not run on canceled context")
			return nil
		})
		if !errors.Is(err, context.Canceled) {
			t.Errorf("RunTimeConstrained(canceled) = %v, want context.Canceled", err)
		}
	})
}
