package linear

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"testing/synctest"

	"github.com/tmc/apple/x/ane/dynamicmatmul"
	"github.com/tmc/apple/x/ane/model"
)

func TestCloseDuringInFlightCompile(t *testing.T) {
	t.Run("static", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			started := make(chan struct{})
			release := make(chan struct{})
			var closed atomic.Int32

			e := New(Options{})
			e.compileFn = func(_ []float32, _, _, _ int, _ uint32) (*model.Kernel, error) {
				close(started)
				<-release
				return new(model.Kernel), nil
			}
			e.closeFn = func(*model.Kernel) {
				closed.Add(1)
			}

			w := make([]float32, 35)
			x := make([]float32, 15)

			prepErr := make(chan error, 1)
			go func() {
				prepErr <- e.Prepare(w, 3, 5, 7)
			}()
			<-started

			waitErr := make(chan error, 1)
			go func() {
				_, err := e.Linear(context.Background(), x, w, 3, 5, 7)
				waitErr <- err
			}()
			synctest.Wait()

			e.Close()
			close(release)
			synctest.Wait()

			if err := <-prepErr; !errors.Is(err, errExecutorClosed) {
				t.Fatalf("Prepare err = %v, want %v", err, errExecutorClosed)
			}
			if err := <-waitErr; !errors.Is(err, errExecutorClosed) {
				t.Fatalf("waiter Linear err = %v, want %v", err, errExecutorClosed)
			}
			if st := e.Stats(); st.Kernels != 0 {
				t.Fatalf("Stats().Kernels = %d, want 0", st.Kernels)
			}
			if got := closed.Load(); got != 1 {
				t.Fatalf("closed orphaned kernels = %d, want 1", got)
			}
		})
	})

	t.Run("dynamic", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			started := make(chan struct{})
			release := make(chan struct{})
			var closed atomic.Int32

			e := NewDynamic(Options{})
			e.compileFn = func(_, _, _ int, _ dynamicmatmul.Options) (*dynamicmatmul.Executor, error) {
				close(started)
				<-release
				return new(dynamicmatmul.Executor), nil
			}
			e.closeFn = func(*dynamicmatmul.Executor) {
				closed.Add(1)
			}

			w := make([]float32, 35)
			x := make([]float32, 15)

			prepErr := make(chan error, 1)
			go func() {
				prepErr <- e.Prepare(3, 5, 7)
			}()
			<-started

			waitErr := make(chan error, 1)
			go func() {
				_, err := e.Linear(context.Background(), x, w, 3, 5, 7)
				waitErr <- err
			}()
			synctest.Wait()

			e.Close()
			close(release)
			synctest.Wait()

			if err := <-prepErr; !errors.Is(err, errExecutorClosed) {
				t.Fatalf("Prepare err = %v, want %v", err, errExecutorClosed)
			}
			if err := <-waitErr; !errors.Is(err, errExecutorClosed) {
				t.Fatalf("waiter Linear err = %v, want %v", err, errExecutorClosed)
			}
			if st := e.Stats(); st.Kernels != 0 {
				t.Fatalf("Stats().Kernels = %d, want 0", st.Kernels)
			}
			if got := closed.Load(); got != 1 {
				t.Fatalf("closed orphaned kernels = %d, want 1", got)
			}
		})
	})
}

func TestStaleCompileDoesNotCorruptReuse(t *testing.T) {
	t.Run("static", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			started0 := make(chan struct{})
			release0 := make(chan struct{})
			started1 := make(chan struct{})
			release1 := make(chan struct{})
			var compiles atomic.Int32
			var closed atomic.Int32

			e := New(Options{})
			e.compileFn = func(_ []float32, _, _, _ int, _ uint32) (*model.Kernel, error) {
				n := compiles.Add(1)
				switch n {
				case 1:
					close(started0)
					<-release0
					return new(model.Kernel), nil
				case 2:
					close(started1)
					<-release1
					return new(model.Kernel), nil
				default:
					return nil, errors.New("unexpected third compile")
				}
			}
			e.closeFn = func(*model.Kernel) {
				closed.Add(1)
			}

			w := make([]float32, 35)

			// Generation 0 starts compiling.
			err0 := make(chan error, 1)
			go func() {
				err0 <- e.Prepare(w, 3, 5, 7)
			}()
			<-started0

			// Close advances generation to 1 and clears pending.
			e.Close()

			// Generation 1 starts compiling the same key.
			err1 := make(chan error, 1)
			go func() {
				err1 <- e.Prepare(w, 3, 5, 7)
			}()
			<-started1

			// Generation 0 finishes now: must not delete gen-1's pending entry or populate cache.
			close(release0)
			synctest.Wait()
			if err := <-err0; !errors.Is(err, errExecutorClosed) {
				t.Fatalf("gen-0 Prepare err = %v, want %v", err, errExecutorClosed)
			}
			if got := closed.Load(); got != 1 {
				t.Fatalf("closed after gen-0 = %d, want 1", got)
			}

			// A second caller in generation 1 must join gen-1's pending compile (no 3rd compile).
			err1Waiter := make(chan error, 1)
			go func() {
				err1Waiter <- e.Prepare(w, 3, 5, 7)
			}()
			synctest.Wait()

			// Release generation 1.
			close(release1)
			synctest.Wait()
			if err := <-err1; err != nil {
				t.Fatalf("gen-1 Prepare err = %v, want nil", err)
			}
			if err := <-err1Waiter; err != nil {
				t.Fatalf("gen-1 waiter Prepare err = %v, want nil", err)
			}
			if got := compiles.Load(); got != 2 {
				t.Fatalf("compile count = %d, want 2", got)
			}
			if st := e.Stats(); st.Kernels != 1 {
				t.Fatalf("Stats().Kernels = %d, want 1", st.Kernels)
			}

			e.Close()
			if st := e.Stats(); st.Kernels != 0 {
				t.Fatalf("Stats().Kernels after final Close = %d, want 0", st.Kernels)
			}
			if got := closed.Load(); got != 2 {
				t.Fatalf("closed after final Close = %d, want 2", got)
			}
		})
	})

	t.Run("dynamic", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			started0 := make(chan struct{})
			release0 := make(chan struct{})
			started1 := make(chan struct{})
			release1 := make(chan struct{})
			var compiles atomic.Int32
			var closed atomic.Int32

			e := NewDynamic(Options{})
			e.compileFn = func(_, _, _ int, _ dynamicmatmul.Options) (*dynamicmatmul.Executor, error) {
				n := compiles.Add(1)
				switch n {
				case 1:
					close(started0)
					<-release0
					return new(dynamicmatmul.Executor), nil
				case 2:
					close(started1)
					<-release1
					return new(dynamicmatmul.Executor), nil
				default:
					return nil, errors.New("unexpected third compile")
				}
			}
			e.closeFn = func(*dynamicmatmul.Executor) {
				closed.Add(1)
			}

			// Generation 0 starts compiling.
			err0 := make(chan error, 1)
			go func() {
				err0 <- e.Prepare(3, 5, 7)
			}()
			<-started0

			// Close advances generation to 1 and clears pending.
			e.Close()

			// Generation 1 starts compiling the same key.
			err1 := make(chan error, 1)
			go func() {
				err1 <- e.Prepare(3, 5, 7)
			}()
			<-started1

			// Generation 0 finishes now: must not delete gen-1's pending entry or populate cache.
			close(release0)
			synctest.Wait()
			if err := <-err0; !errors.Is(err, errExecutorClosed) {
				t.Fatalf("gen-0 Prepare err = %v, want %v", err, errExecutorClosed)
			}
			if got := closed.Load(); got != 1 {
				t.Fatalf("closed after gen-0 = %d, want 1", got)
			}

			// A second caller in generation 1 must join gen-1's pending compile (no 3rd compile).
			err1Waiter := make(chan error, 1)
			go func() {
				err1Waiter <- e.Prepare(3, 5, 7)
			}()
			synctest.Wait()

			// Release generation 1.
			close(release1)
			synctest.Wait()
			if err := <-err1; err != nil {
				t.Fatalf("gen-1 Prepare err = %v, want nil", err)
			}
			if err := <-err1Waiter; err != nil {
				t.Fatalf("gen-1 waiter Prepare err = %v, want nil", err)
			}
			if got := compiles.Load(); got != 2 {
				t.Fatalf("compile count = %d, want 2", got)
			}
			if st := e.Stats(); st.Kernels != 1 {
				t.Fatalf("Stats().Kernels = %d, want 1", st.Kernels)
			}

			e.Close()
			if st := e.Stats(); st.Kernels != 0 {
				t.Fatalf("Stats().Kernels after final Close = %d, want 0", st.Kernels)
			}
			if got := closed.Load(); got != 2 {
				t.Fatalf("closed after final Close = %d, want 2", got)
			}
		})
	})
}
