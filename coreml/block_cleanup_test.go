//go:build darwin

package coreml_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/tmc/apple/coreml"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// TestCoreMLNoDiscardedBlockCleanup verifies that no generated file in coreml
// discards the cleanup function returned by New*Block.
func TestCoreMLNoDiscardedBlockCleanup(t *testing.T) {
	files, err := filepath.Glob("*.gen.go")
	if err != nil || len(files) == 0 {
		t.Fatalf("Glob(*.gen.go): %v (count=%d)", err, len(files))
	}
	discardRe := regexp.MustCompile(`_block\d+,\s*_\s*:=\s*New[A-Za-z0-9_]+Block\(`)
	for _, fpath := range files {
		data, err := os.ReadFile(fpath)
		if err != nil {
			t.Fatalf("ReadFile(%s): %v", fpath, err)
		}
		for i, line := range strings.Split(string(data), "\n") {
			if discardRe.MatchString(line) {
				t.Errorf("%s:%d: discards block cleanup: %s", fpath, i+1, strings.TrimSpace(line))
			}
		}
	}
}

func waitForCollected(count *atomic.Int64, want int64, timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		runtime.GC()
		if count.Load() >= want {
			return true
		}
		time.Sleep(10 * time.Millisecond)
	}
	runtime.GC()
	return count.Load() >= want
}

// TestBlockOwnershipFailingBeforeControl proves that omitting cleanup() on a
// New*Block leaks the captured Go closure (failing-before control), while
// calling cleanup() allows the Go closure to be collected.
func TestBlockOwnershipFailingBeforeControl(t *testing.T) {
	var collected atomic.Int64

	var cleanup func()
	func() {
		sentinel := new(int)
		runtime.AddCleanup(sentinel, func(c *atomic.Int64) { c.Add(1) }, &collected)
		_, cleanup = coreml.NewMLModelErrorBlock(func(_ *coreml.MLModel, _ error) {
			_ = *sentinel
		})
	}()

	// Before cleanup is called (simulating discarded `_cleanup`), the block
	// registry holds a strong reference to the closure and sentinel cannot be
	// collected.
	for range 5 {
		runtime.GC()
		time.Sleep(5 * time.Millisecond)
	}
	if got := collected.Load(); got != 0 {
		t.Fatalf("control: sentinel collected before cleanup() (got %d, want 0)", got)
	}

	cleanup()
	if !waitForCollected(&collected, 1, 2*time.Second) {
		t.Fatalf("sentinel was not collected after cleanup() (got %d, want 1)", collected.Load())
	}
}

// TestAsyncBlockOwnershipLifecycle exercises non-init async Core ML APIs with
// nil handlers, GC before delivery, repeated calls, failure paths, cancellation,
// and measurable Go closure collection after delivery.
func TestAsyncBlockOwnershipLifecycle(t *testing.T) {
	compiledURL := compileUpdatableLinearModel(t, 1)

	t.Run("repeated_load_predict_and_closure_gc", func(t *testing.T) {
		const iters = 4
		var (
			loadDoneCount    atomic.Int64
			predictDoneCount atomic.Int64
			collected        atomic.Int64
		)

		for i := range iters {
			objc.AutoreleasePool(func() {
				cfg := coreml.NewMLModelConfiguration()
				defer cfg.Release()
				cfg.SetComputeUnits(coreml.MLComputeUnitsCPUOnly)

				loadCh := make(chan *coreml.MLModel, 1)
				func() {
					sentinel := new(int)
					*sentinel = i
					runtime.AddCleanup(sentinel, func(c *atomic.Int64) { c.Add(1) }, &collected)
					coreml.GetMLModelClass().LoadContentsOfURLConfigurationCompletionHandler(
						*compiledURL,
						cfg,
						func(m *coreml.MLModel, err error) {
							_ = *sentinel
							loadDoneCount.Add(1)
							if err != nil {
								loadCh <- nil
								return
							}
							loadCh <- m
						},
					)
				}()
				// Force GC before delivery to confirm Core ML copied/retained the block.
				runtime.GC()

				var model *coreml.MLModel
				select {
				case model = <-loadCh:
				case <-time.After(15 * time.Second):
					t.Fatalf("iter %d: timed out waiting for async load", i)
				}
				if model == nil || model.ID == 0 {
					t.Fatalf("iter %d: async load returned nil model", i)
				}
				defer model.Release()

				inFP, releaseIn := makeInputProvider(t, []float32{1.0, 2.0})
				defer releaseIn()
				opts := coreml.NewMLPredictionOptions()
				defer opts.Release()

				predCh := make(chan error, 1)
				func() {
					sentinel := new(int)
					*sentinel = i + 100
					runtime.AddCleanup(sentinel, func(c *atomic.Int64) { c.Add(1) }, &collected)
					model.PredictionFromFeaturesOptionsCompletionHandler(
						inFP,
						opts,
						func(out coreml.MLFeatureProvider, err error) {
							_ = *sentinel
							predictDoneCount.Add(1)
							if out != nil && out.GetID() != 0 {
								objc.Send[struct{}](out.GetID(), objc.Sel("release"))
							}
							predCh <- err
						},
					)
				}()
				runtime.GC()

				select {
				case err := <-predCh:
					if err != nil {
						t.Fatalf("iter %d: async predict error: %v", i, err)
					}
				case <-time.After(15 * time.Second):
					t.Fatalf("iter %d: timed out waiting for async predict", i)
				}
			})
		}

		if got := loadDoneCount.Load(); got != iters {
			t.Fatalf("load callback count = %d, want %d", got, iters)
		}
		if got := predictDoneCount.Load(); got != iters {
			t.Fatalf("predict callback count = %d, want %d", got, iters)
		}
		if !waitForCollected(&collected, 2*iters, 5*time.Second) {
			t.Fatalf("captured async closures collected = %d, want %d (possible block leak)", collected.Load(), 2*iters)
		}
	})

	t.Run("failure_paths_and_closure_gc", func(t *testing.T) {
		var (
			collected atomic.Int64
			errCount  atomic.Int64
		)
		missingURL := foundation.NewURLFileURLWithPath("/nonexistent/path/to/missing-model-ownership.mlmodelc")
		defer missingURL.Release()

		objc.AutoreleasePool(func() {
			cfg := coreml.NewMLModelConfiguration()
			defer cfg.Release()

			done := make(chan error, 1)
			func() {
				sentinel := new(int)
				runtime.AddCleanup(sentinel, func(c *atomic.Int64) { c.Add(1) }, &collected)
				coreml.GetMLModelClass().LoadContentsOfURLConfigurationCompletionHandler(
					missingURL,
					cfg,
					func(m *coreml.MLModel, err error) {
						_ = *sentinel
						if m != nil && m.ID != 0 {
							m.Release()
						}
						if err != nil {
							errCount.Add(1)
						}
						done <- err
					},
				)
			}()
			runtime.GC()

			select {
			case err := <-done:
				if err == nil {
					t.Fatal("expected error loading nonexistent URL")
				}
			case <-time.After(15 * time.Second):
				t.Fatal("timed out waiting for missing-URL load error")
			}

			// Immediate-error path on MLUpdateTask factory must release its block
			// exactly once without leaking or crashing.
			batch, releaseBatch := makeTrainingBatch(t, 1)
			defer releaseBatch()
			func() {
				sentinel := new(int)
				runtime.AddCleanup(sentinel, func(c *atomic.Int64) { c.Add(1) }, &collected)
				_, err := coreml.GetMLUpdateTaskClass().UpdateTaskForModelAtURLTrainingDataConfigurationCompletionHandlerError(
					missingURL,
					batch,
					cfg,
					func(_ *coreml.MLUpdateContext) {
						_ = *sentinel
					},
				)
				if err == nil {
					t.Fatal("expected immediate error from UpdateTaskForModelAtURL with nonexistent URL")
				}
			}()
		})

		if got := errCount.Load(); got != 1 {
			t.Fatalf("missing-URL callback error count = %d, want 1", got)
		}
		if !waitForCollected(&collected, 2, 5*time.Second) {
			t.Fatalf("failure-path closures collected = %d, want 2", collected.Load())
		}
	})

	t.Run("nil_handler_no_panic", func(t *testing.T) {
		missingURL := foundation.NewURLFileURLWithPath("/nonexistent/path/to/nil-handler.mlmodelc")
		defer missingURL.Release()

		objc.AutoreleasePool(func() {
			cfg := coreml.NewMLModelConfiguration()
			defer cfg.Release()
			batch, releaseBatch := makeTrainingBatch(t, 1)
			defer releaseBatch()

			_, err := coreml.GetMLUpdateTaskClass().UpdateTaskForModelAtURLTrainingDataCompletionHandlerError(
				missingURL,
				batch,
				nil,
			)
			if err == nil {
				t.Fatal("expected error from UpdateTaskForModelAtURL with nil handler and missing URL")
			}
		})
	})

	t.Run("update_task_cancel_and_sync_wrapper_cancel", func(t *testing.T) {
		var (
			collected   atomic.Int64
			completions atomic.Int64
			once        sync.Once
		)
		done := make(chan struct{})

		objc.AutoreleasePool(func() {
			cfg := coreml.NewMLModelConfiguration()
			defer cfg.Release()
			cfg.SetComputeUnits(coreml.MLComputeUnitsCPUOnly)

			batch, releaseBatch := makeTrainingBatch(t, 1)
			defer releaseBatch()

			var task coreml.MLUpdateTask
			var err error
			func() {
				sentinel := new(int)
				runtime.AddCleanup(sentinel, func(c *atomic.Int64) { c.Add(1) }, &collected)
				task, err = coreml.GetMLUpdateTaskClass().UpdateTaskForModelAtURLTrainingDataConfigurationCompletionHandlerError(
					*compiledURL,
					batch,
					cfg,
					func(ctx *coreml.MLUpdateContext) {
						// NewMLUpdateContextBlock retains the context; release it
						// so MLUpdateContext -> MLUpdateTask -> completion block
						// can deallocate once the callback returns.
						if ctx != nil && ctx.ID != 0 {
							ctx.Release()
						}
						_ = *sentinel
						completions.Add(1)
						once.Do(func() { close(done) })
					},
				)
			}()
			if err != nil {
				t.Fatalf("UpdateTaskForModelAtURL: %v", err)
			}
			task.Resume()
			select {
			case <-done:
			case <-time.After(15 * time.Second):
				t.Fatal("timed out waiting for MLUpdateTask completion")
			}

			// Verify nearby synchronous wrapper handles pre-cancelled context
			// without deadlocking on late reply.
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			_, syncErr := coreml.GetMLModelClass().LoadContentsOfURLConfiguration(ctx, *compiledURL, cfg)
			if !errors.Is(syncErr, context.Canceled) {
				t.Fatalf("LoadContentsOfURLConfiguration(cancelled) err = %v, want context.Canceled", syncErr)
			}
		})

		if got := completions.Load(); got != 1 {
			t.Fatalf("MLUpdateTask completion count = %d, want 1", got)
		}
		if !waitForCollected(&collected, 1, 5*time.Second) {
			t.Fatalf("MLUpdateTask closure collected = %d, want 1", collected.Load())
		}
	})
}
