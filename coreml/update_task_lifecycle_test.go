//go:build darwin

package coreml_test

import (
	"context"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"unsafe"

	"github.com/tmc/apple/coreml"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// Minimal protobuf wire-format helpers for constructing a self-contained
// Core ML specification v4 updatable NeuralNetwork (.mlmodel) fixture.

func pbVarint(buf []byte, v uint64) []byte {
	for v >= 0x80 {
		buf = append(buf, byte(v)|0x80)
		v >>= 7
	}
	return append(buf, byte(v))
}

func pbTag(buf []byte, field int, wire int) []byte {
	return pbVarint(buf, uint64(field)<<3|uint64(wire))
}

func pbBytes(buf []byte, field int, b []byte) []byte {
	buf = pbTag(buf, field, 2)
	buf = pbVarint(buf, uint64(len(b)))
	return append(buf, b...)
}

func pbString(buf []byte, field int, s string) []byte {
	return pbBytes(buf, field, []byte(s))
}

func pbInt(buf []byte, field int, v uint64) []byte {
	buf = pbTag(buf, field, 0)
	return pbVarint(buf, v)
}

func pbDouble(buf []byte, field int, v float64) []byte {
	buf = pbTag(buf, field, 1)
	var b [8]byte
	binary.LittleEndian.PutUint64(b[:], math.Float64bits(v))
	return append(buf, b[:]...)
}

func pbPackedInt64(buf []byte, field int, vals []int64) []byte {
	var inner []byte
	for _, v := range vals {
		inner = pbVarint(inner, uint64(v))
	}
	return pbBytes(buf, field, inner)
}

func pbPackedFloat32(buf []byte, field int, vals []float32) []byte {
	inner := make([]byte, 0, 4*len(vals))
	for _, v := range vals {
		var b [4]byte
		binary.LittleEndian.PutUint32(b[:], math.Float32bits(v))
		inner = append(inner, b[:]...)
	}
	return pbBytes(buf, field, inner)
}

func pbMultiArrayFeature(name string, shape []int64) []byte {
	// ArrayFeatureType: shape=1 (packed int64), dataType=2 (FLOAT32 = 0x10020 = 65568)
	var arr []byte
	arr = pbPackedInt64(arr, 1, shape)
	arr = pbInt(arr, 2, 65568)

	// FeatureType: multiArrayType=5
	var ft []byte
	ft = pbBytes(ft, 5, arr)

	// FeatureDescription: name=1, type=3
	var fd []byte
	fd = pbString(fd, 1, name)
	fd = pbBytes(fd, 3, ft)
	return fd
}

// buildUpdatableLinearModelBytes builds a Core ML spec v4 updatable NeuralNetwork
// computing y = W*x + b where W = [[2, 0], [0, 3]], b = [0.5, -0.5] over float32[2].
func buildUpdatableLinearModelBytes(epochs int64) []byte {
	// ModelDescription: input=1, output=10, trainingInput=50
	var desc []byte
	desc = pbBytes(desc, 1, pbMultiArrayFeature("x", []int64{2}))
	desc = pbBytes(desc, 10, pbMultiArrayFeature("y", []int64{2}))
	desc = pbBytes(desc, 50, pbMultiArrayFeature("x", []int64{2}))
	desc = pbBytes(desc, 50, pbMultiArrayFeature("y_true", []int64{2}))

	// WeightParams: floatValue=1, isUpdatable=50
	var weights []byte
	weights = pbPackedFloat32(weights, 1, []float32{2.0, 0.0, 0.0, 3.0})
	weights = pbInt(weights, 50, 1)

	var bias []byte
	bias = pbPackedFloat32(bias, 1, []float32{0.5, -0.5})
	bias = pbInt(bias, 50, 1)

	// InnerProductLayerParams: inputChannels=1, outputChannels=2, hasBias=10, weights=20, bias=21
	var ip []byte
	ip = pbInt(ip, 1, 2)
	ip = pbInt(ip, 2, 2)
	ip = pbInt(ip, 10, 1)
	ip = pbBytes(ip, 20, weights)
	ip = pbBytes(ip, 21, bias)

	// NeuralNetworkLayer: name=1, input=2, output=3, isUpdatable=10, innerProduct=140
	var layer []byte
	layer = pbString(layer, 1, "fc")
	layer = pbString(layer, 2, "x")
	layer = pbString(layer, 3, "y")
	layer = pbInt(layer, 10, 1)
	layer = pbBytes(layer, 140, ip)

	// MeanSquaredErrorLossLayer: input=1, target=2
	var mse []byte
	mse = pbString(mse, 1, "y")
	mse = pbString(mse, 2, "y_true")

	// LossLayer: name=1, meanSquaredErrorLossLayer=11
	var loss []byte
	loss = pbString(loss, 1, "mse_loss")
	loss = pbBytes(loss, 11, mse)

	// SGDOptimizer: learningRate=1 (DoubleParameter), miniBatchSize=2 (Int64Parameter), momentum=3 (DoubleParameter)
	var lrParam []byte
	lrParam = pbDouble(lrParam, 1, 0.05)

	var batchParam []byte
	batchParam = pbInt(batchParam, 1, 1)

	var momParam []byte
	momParam = pbDouble(momParam, 1, 0.0)

	var sgd []byte
	sgd = pbBytes(sgd, 1, lrParam)
	sgd = pbBytes(sgd, 2, batchParam)
	sgd = pbBytes(sgd, 3, momParam)

	// Optimizer: sgdOptimizer=10
	var opt []byte
	opt = pbBytes(opt, 10, sgd)

	// Int64Parameter for epochs, BoolParameter for shuffle
	var epochsParam []byte
	epochsParam = pbInt(epochsParam, 1, uint64(epochs))

	var shuffleParam []byte
	shuffleParam = pbInt(shuffleParam, 1, 0)

	// NetworkUpdateParameters: lossLayers=1, optimizer=2, epochs=3, shuffle=10
	var updateParams []byte
	updateParams = pbBytes(updateParams, 1, loss)
	updateParams = pbBytes(updateParams, 2, opt)
	updateParams = pbBytes(updateParams, 3, epochsParam)
	updateParams = pbBytes(updateParams, 10, shuffleParam)

	// NeuralNetwork: layers=1, updateParams=10
	var nn []byte
	nn = pbBytes(nn, 1, layer)
	nn = pbBytes(nn, 10, updateParams)

	// Model: specificationVersion=1 (4), description=2, isUpdatable=10, neuralNetwork=500
	var model []byte
	model = pbInt(model, 1, 4)
	model = pbBytes(model, 2, desc)
	model = pbInt(model, 10, 1)
	model = pbBytes(model, 500, nn)
	return model
}

func compileUpdatableLinearModel(t *testing.T, epochs int64) *foundation.NSURL {
	t.Helper()
	srcPath := filepath.Join(t.TempDir(), "linear_updatable.mlmodel")
	if err := os.WriteFile(srcPath, buildUpdatableLinearModelBytes(epochs), 0o600); err != nil {
		t.Fatalf("write mlmodel: %v", err)
	}
	srcURL := foundation.NewNSURLFileURLWithPath(srcPath)
	defer srcURL.Release()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	compiledURL, err := coreml.GetMLModelClass().CompileModelAtURL(ctx, srcURL)
	if err != nil {
		t.Fatalf("CompileModelAtURL: %v", err)
	}
	if compiledURL == nil || compiledURL.ID == 0 {
		t.Fatal("CompileModelAtURL returned nil URL")
	}
	compiledPath := compiledURL.Path()
	t.Cleanup(func() {
		compiledURL.Release()
		if compiledPath != "" {
			_ = os.RemoveAll(compiledPath)
		}
	})
	return compiledURL
}

func newFloat32MultiArray(t *testing.T, vals []float32) coreml.MLMultiArray {
	t.Helper()
	n := foundation.NewNSNumberWithInt(int32(len(vals)))
	defer n.Release()
	arr, err := coreml.NewMLMultiArrayWithShapeDataTypeError(
		[]foundation.NSNumber{n},
		coreml.MLMultiArrayDataTypeFloat32,
	)
	if err != nil {
		t.Fatalf("NewMLMultiArrayWithShapeDataTypeError: %v", err)
	}
	arr.GetMutableBytesWithHandler(func(ptr unsafe.Pointer, size int, strides *foundation.NSArray) {
		if strides != nil {
			defer strides.Release()
		}
		if ptr == nil || size < len(vals)*4 {
			return
		}
		dst := unsafe.Slice((*float32)(ptr), len(vals))
		copy(dst, vals)
	})
	return arr
}

func readFloat32MultiArrayErr(arr coreml.IMLMultiArray, count int) ([]float32, error) {
	if arr == nil || arr.GetID() == 0 {
		return nil, fmt.Errorf("nil MLMultiArray")
	}
	out := make([]float32, count)
	var gotSize int
	arr.GetBytesWithHandler(func(ptr unsafe.Pointer, size int) {
		gotSize = size
		if ptr == nil || size < count*4 {
			return
		}
		src := unsafe.Slice((*float32)(ptr), count)
		copy(out, src)
	})
	if gotSize < count*4 {
		return nil, fmt.Errorf("MLMultiArray byte size = %d, want >= %d", gotSize, count*4)
	}
	return out, nil
}

func readFloat32MultiArray(t *testing.T, arr coreml.IMLMultiArray, count int) []float32 {
	t.Helper()
	out, err := readFloat32MultiArrayErr(arr, count)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func releaseObject(obj objectivec.IObject) {
	if obj != nil && obj.GetID() != 0 {
		objectivec.Object{ID: obj.GetID()}.Release()
	}
}

func makeTrainingBatch(t *testing.T, samples int) (coreml.MLArrayBatchProvider, func()) {
	t.Helper()
	var owned []objectivec.IObject
	providers := make([]objectivec.IObject, 0, samples)
	for i := range samples {
		x0 := float32(i+1) * 0.5
		x1 := float32(i+1) * -0.25
		xArr := newFloat32MultiArray(t, []float32{x0, x1})
		yArr := newFloat32MultiArray(t, []float32{2.0*x0 + 1.0, 3.0*x1 - 1.0})
		owned = append(owned, xArr, yArr)

		dict := foundation.NewNSMutableDictionary()
		xKey := foundation.NewNSStringWithString("x")
		yKey := foundation.NewNSStringWithString("y_true")
		dict.SetObjectForKey(coreml.NewMLFeatureValueWithMultiArray(xArr), xKey)
		dict.SetObjectForKey(coreml.NewMLFeatureValueWithMultiArray(yArr), yKey)
		xKey.Release()
		yKey.Release()

		fp, err := coreml.NewMLDictionaryFeatureProviderWithDictionaryError(dict)
		dict.Release()
		if err != nil {
			for _, obj := range owned {
				releaseObject(obj)
			}
			t.Fatalf("NewMLDictionaryFeatureProviderWithDictionaryError[%d]: %v", i, err)
		}
		owned = append(owned, fp)
		providers = append(providers, fp)
	}
	batch := coreml.NewMLArrayBatchProviderWithFeatureProviderArray(providers)
	owned = append(owned, batch)
	cleanup := func() {
		for i := len(owned) - 1; i >= 0; i-- {
			releaseObject(owned[i])
		}
	}
	return batch, cleanup
}

func TestUpdateTaskProgressAndCompletionLifecycle(t *testing.T) {
	compiledURL := compileUpdatableLinearModel(t, 2)

	objc.AutoreleasePool(func() {
		batch, cleanupBatch := makeTrainingBatch(t, 4)
		defer cleanupBatch()

		cfg := coreml.NewMLModelConfiguration()
		defer cfg.Release()
		cfg.SetComputeUnits(coreml.MLComputeUnitsCPUOnly)

		var (
			progressCount   atomic.Int64
			completionCount atomic.Int64
			mu              sync.Mutex
			seenEvents      []coreml.MLUpdateProgressEvent
			doneOnce        sync.Once
		)
		type completionResult struct {
			state    coreml.MLTaskState
			hasModel bool
			errDesc  string
		}
		done := make(chan completionResult, 1)

		interested := coreml.MLUpdateProgressEventTrainingBegin |
			coreml.MLUpdateProgressEventEpochEnd |
			coreml.MLUpdateProgressEventMiniBatchEnd

		handlers := coreml.GetMLUpdateProgressHandlersClass().Alloc().InitForEventsProgressHandlerCompletionHandler(
			interested,
			func(ctx *coreml.MLUpdateContext) {
				if ctx == nil || ctx.ID == 0 {
					return
				}
				defer ctx.Release()
				progressCount.Add(1)
				mu.Lock()
				seenEvents = append(seenEvents, ctx.Event())
				mu.Unlock()
			},
			func(ctx *coreml.MLUpdateContext) {
				completionCount.Add(1)
				var res completionResult
				if ctx != nil && ctx.ID != 0 {
					defer ctx.Release()
					task := ctx.Task()
					if task != nil && task.GetID() != 0 {
						res.state = task.State()
						if taskErr := task.Error(); taskErr.ID != 0 {
							res.errDesc = taskErr.LocalizedDescription()
						}
					}
					if m := ctx.Model(); m != nil && m.GetID() != 0 {
						res.hasModel = true
					}
				}
				doneOnce.Do(func() {
					done <- res
				})
			},
		)

		// Neither callback may run during initialization.
		if progressCount.Load() != 0 || completionCount.Load() != 0 {
			handlers.Release()
			t.Fatalf("callbacks fired before task creation: progress=%d completion=%d",
				progressCount.Load(), completionCount.Load())
		}

		// Force GC before passing handlers to MLUpdateTask to verify block retention.
		runtime.GC()

		task, err := coreml.NewMLUpdateTaskForModelAtURLTrainingDataConfigurationProgressHandlersError(
			*compiledURL, batch, cfg, handlers,
		)
		// Release caller's reference to handlers; MLUpdateTask retains it.
		handlers.Release()
		if err != nil {
			t.Fatalf("NewMLUpdateTaskForModelAtURLTrainingDataConfigurationProgressHandlersError: %v", err)
		}
		if task.ID == 0 {
			t.Fatal("MLUpdateTask has zero ID")
		}

		runtime.GC()
		task.Resume()

		select {
		case res := <-done:
			if res.errDesc != "" {
				t.Fatalf("update task failed (state=%v): %s", res.state, res.errDesc)
			}
			if res.state != coreml.MLTaskStateCompleted {
				t.Fatalf("update task state = %v, want %v", res.state, coreml.MLTaskStateCompleted)
			}
			if !res.hasModel {
				t.Fatal("update completion context has nil model")
			}
		case <-time.After(15 * time.Second):
			t.Fatal("timed out waiting for MLUpdateTask completion callback")
		}

		// Wait briefly and force GC to verify no duplicate terminal callback fires.
		time.Sleep(100 * time.Millisecond)
		runtime.GC()

		if got := completionCount.Load(); got != 1 {
			t.Fatalf("completion callback count = %d, want 1", got)
		}
		if got := progressCount.Load(); got == 0 {
			t.Fatal("expected at least one progress callback during 2-epoch update")
		}
		mu.Lock()
		t.Logf("update task completed: progress callbacks=%d, events=%v", len(seenEvents), seenEvents)
		mu.Unlock()
	})
}

func TestUpdateTaskCancelLifecycle(t *testing.T) {
	// 20 epochs * 16 samples would emit 1 (TrainingBegin) + 320 (MiniBatchEnd) + 20 (EpochEnd) = 341
	// progress callbacks if allowed to run to completion.
	const (
		epochs              = 20
		samples             = 16
		fullProgressEvents  = 1 + epochs*samples + epochs
	)
	compiledURL := compileUpdatableLinearModel(t, epochs)

	interested := coreml.MLUpdateProgressEventTrainingBegin |
		coreml.MLUpdateProgressEventEpochEnd |
		coreml.MLUpdateProgressEventMiniBatchEnd

	t.Run("CancelInProgressHandler", func(t *testing.T) {
		objc.AutoreleasePool(func() {
			batch, cleanupBatch := makeTrainingBatch(t, samples)
			defer cleanupBatch()

			cfg := coreml.NewMLModelConfiguration()
			defer cfg.Release()
			cfg.SetComputeUnits(coreml.MLComputeUnitsCPUOnly)

			var (
				progressCount   atomic.Int64
				completionCount atomic.Int64
				cancelOnce      sync.Once
			)
			cancelled := make(chan coreml.MLTaskState, 1)

			handlers := coreml.GetMLUpdateProgressHandlersClass().Alloc().InitForEventsProgressHandlerCompletionHandler(
				interested,
				func(ctx *coreml.MLUpdateContext) {
					if ctx == nil || ctx.ID == 0 {
						return
					}
					defer ctx.Release()
					progressCount.Add(1)
					cancelOnce.Do(func() {
						task := ctx.Task()
						if task != nil && task.GetID() != 0 {
							task.Cancel()
							cancelled <- task.State()
						} else {
							cancelled <- 0
						}
					})
				},
				func(ctx *coreml.MLUpdateContext) {
					completionCount.Add(1)
					if ctx != nil && ctx.ID != 0 {
						defer ctx.Release()
					}
				},
			)

			runtime.GC()

			task, err := coreml.NewMLUpdateTaskForModelAtURLTrainingDataConfigurationProgressHandlersError(
				*compiledURL, batch, cfg, handlers,
			)
			handlers.Release()
			if err != nil {
				t.Fatalf("NewMLUpdateTaskForModelAtURLTrainingDataConfigurationProgressHandlersError: %v", err)
			}

			runtime.GC()
			task.Resume()

			select {
			case stateAfterCancel := <-cancelled:
				t.Logf("sync Cancel() in progressHandler returned immediately; state=%v", stateAfterCancel)
			case <-time.After(10 * time.Second):
				t.Fatal("timed out waiting for progressHandler to invoke Cancel()")
			}

			// Core ML transitions a cancelled MLUpdateTask to MLTaskStateCompleted (without
			// invoking completionHandler) and halts further training progress.
			deadline := time.Now().Add(5 * time.Second)
			for time.Now().Before(deadline) {
				st := task.State()
				if st == coreml.MLTaskStateCompleted || st == coreml.MLTaskStateFailed {
					break
				}
				time.Sleep(10 * time.Millisecond)
			}
			finalState := task.State()
			if finalState != coreml.MLTaskStateCompleted && finalState != coreml.MLTaskStateFailed {
				t.Fatalf("task state after sync Cancel() = %v, want terminal state (Completed or Failed)", finalState)
			}

			snapshot := progressCount.Load()
			time.Sleep(150 * time.Millisecond)
			runtime.GC()

			afterSettle := progressCount.Load()
			if afterSettle != snapshot {
				t.Fatalf("progress callbacks continued after cancel settled: before=%d after=%d", snapshot, afterSettle)
			}
			if afterSettle >= fullProgressEvents {
				t.Fatalf("cancel did not stop training early: progress callbacks=%d (full=%d)", afterSettle, fullProgressEvents)
			}
			if got := completionCount.Load(); got > 1 {
				t.Fatalf("cancelled task completion callback count = %d, want <= 1", got)
			}
			t.Logf("sync cancel verified: state=%v progress=%d/%d completions=%d",
				finalState, afterSettle, fullProgressEvents, completionCount.Load())
		})
	})

	t.Run("CancelFromGoroutine", func(t *testing.T) {
		objc.AutoreleasePool(func() {
			batch, cleanupBatch := makeTrainingBatch(t, samples)
			defer cleanupBatch()

			cfg := coreml.NewMLModelConfiguration()
			defer cfg.Release()
			cfg.SetComputeUnits(coreml.MLComputeUnitsCPUOnly)

			var (
				progressCount   atomic.Int64
				completionCount atomic.Int64
				cancelOnce      sync.Once
			)
			cancelDone := make(chan coreml.MLTaskState, 1)

			handlers := coreml.GetMLUpdateProgressHandlersClass().Alloc().InitForEventsProgressHandlerCompletionHandler(
				interested,
				func(ctx *coreml.MLUpdateContext) {
					if ctx == nil || ctx.ID == 0 {
						return
					}
					defer ctx.Release()
					progressCount.Add(1)
					cancelOnce.Do(func() {
						task := ctx.Task()
						if task == nil || task.GetID() == 0 {
							cancelDone <- 0
							return
						}
						taskID := task.GetID()
						objc.Send[objc.ID](taskID, objc.Sel("retain"))
						go func() {
							tObj := coreml.MLUpdateTaskFromID(taskID)
							defer tObj.Release()
							tObj.Cancel()
							cancelDone <- tObj.State()
						}()
					})
				},
				func(ctx *coreml.MLUpdateContext) {
					completionCount.Add(1)
					if ctx != nil && ctx.ID != 0 {
						defer ctx.Release()
					}
				},
			)

			runtime.GC()

			task, err := coreml.NewMLUpdateTaskForModelAtURLTrainingDataConfigurationProgressHandlersError(
				*compiledURL, batch, cfg, handlers,
			)
			handlers.Release()
			if err != nil {
				t.Fatalf("NewMLUpdateTaskForModelAtURLTrainingDataConfigurationProgressHandlersError: %v", err)
			}

			runtime.GC()
			task.Resume()

			select {
			case stateAfterCancel := <-cancelDone:
				t.Logf("async goroutine Cancel() returned; state=%v", stateAfterCancel)
			case <-time.After(10 * time.Second):
				t.Fatal("timed out waiting for goroutine Cancel()")
			}

			deadline := time.Now().Add(5 * time.Second)
			for time.Now().Before(deadline) {
				st := task.State()
				if st == coreml.MLTaskStateCompleted || st == coreml.MLTaskStateFailed {
					break
				}
				time.Sleep(10 * time.Millisecond)
			}
			finalState := task.State()
			if finalState != coreml.MLTaskStateCompleted && finalState != coreml.MLTaskStateFailed {
				t.Fatalf("task state after goroutine Cancel() = %v, want terminal state (Completed or Failed)", finalState)
			}

			snapshot := progressCount.Load()
			time.Sleep(150 * time.Millisecond)
			runtime.GC()

			afterSettle := progressCount.Load()
			if afterSettle != snapshot {
				t.Fatalf("progress callbacks continued after cancel settled: before=%d after=%d", snapshot, afterSettle)
			}
			if afterSettle >= fullProgressEvents {
				t.Fatalf("cancel did not stop training early: progress callbacks=%d (full=%d)", afterSettle, fullProgressEvents)
			}
			if got := completionCount.Load(); got > 1 {
				t.Fatalf("cancelled task completion callback count = %d, want <= 1", got)
			}
			t.Logf("goroutine cancel verified: state=%v progress=%d/%d completions=%d",
				finalState, afterSettle, fullProgressEvents, completionCount.Load())
		})
	})
}
