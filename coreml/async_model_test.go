//go:build darwin

package coreml_test

import (
	"context"
	"math"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/tmc/apple/coreml"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

func makeInputProvider(t *testing.T, x []float32) (coreml.MLDictionaryFeatureProvider, func()) {
	t.Helper()
	xArr := newFloat32MultiArray(t, x)
	dict := foundation.NewNSMutableDictionary()
	xKey := foundation.NewNSStringWithString("x")
	dict.SetObjectForKey(coreml.NewMLFeatureValueWithMultiArray(xArr), xKey)
	xKey.Release()

	fp, err := coreml.NewMLDictionaryFeatureProviderWithDictionaryError(dict)
	dict.Release()
	if err != nil {
		xArr.Release()
		t.Fatalf("NewMLDictionaryFeatureProviderWithDictionaryError: %v", err)
	}
	return fp, func() {
		fp.Release()
		xArr.Release()
	}
}

func assertFloat32SliceClose(t *testing.T, got, want []float32, tol float64) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("len(got) = %d, want %d (%v vs %v)", len(got), len(want), got, want)
	}
	for i := range want {
		if math.Abs(float64(got[i]-want[i])) > tol {
			t.Fatalf("out[%d] = %v, want %v (tol %v)", i, got[i], want[i], tol)
		}
	}
}

func TestAsyncModelLoadAndPredict(t *testing.T) {
	compiledURL := compileUpdatableLinearModel(t, 1)

	objc.AutoreleasePool(func() {
		cfg := coreml.NewMLModelConfiguration()
		defer cfg.Release()
		cfg.SetComputeUnits(coreml.MLComputeUnitsCPUOnly)

		type loadResult struct {
			model *coreml.MLModel
			err   error
		}
		var (
			loadCallbacks atomic.Int64
			loadOnce      sync.Once
		)
		loadDone := make(chan loadResult, 1)

		runtime.GC()
		coreml.GetMLModelClass().LoadContentsOfURLConfigurationCompletionHandler(
			*compiledURL,
			cfg,
			func(m *coreml.MLModel, err error) {
				loadCallbacks.Add(1)
				loadOnce.Do(func() {
					loadDone <- loadResult{model: m, err: err}
				})
			},
		)

		var model *coreml.MLModel
		select {
		case res := <-loadDone:
			if res.err != nil {
				t.Fatalf("LoadContentsOfURLConfigurationCompletionHandler: %v", res.err)
			}
			if res.model == nil || res.model.ID == 0 {
				t.Fatal("async load returned nil MLModel")
			}
			model = res.model
		case <-time.After(15 * time.Second):
			t.Fatal("timed out waiting for async model load")
		}
		defer model.Release()

		if got := loadCallbacks.Load(); got != 1 {
			t.Fatalf("async load callback count = %d, want 1", got)
		}

		// Model computes y = [2*x0 + 0.5, 3*x1 - 0.5].
		// For x = [1.0, 2.0], y = [2.5, 5.5].
		input, cleanupInput := makeInputProvider(t, []float32{1.0, 2.0})
		defer cleanupInput()
		want := []float32{2.5, 5.5}

		// Synchronous prediction.
		syncOut, err := model.PredictionFromFeaturesError(input)
		if err != nil {
			t.Fatalf("PredictionFromFeaturesError: %v", err)
		}
		if syncOut == nil || syncOut.GetID() == 0 {
			t.Fatal("sync prediction returned nil provider")
		}
		syncFV := syncOut.FeatureValueForName("y")
		if syncFV == nil || syncFV.GetID() == 0 {
			t.Fatal("sync prediction missing output feature \"y\"")
		}
		assertFloat32SliceClose(t, readFloat32MultiArray(t, syncFV.MultiArrayValue(), 2), want, 1e-4)

		// Asynchronous prediction with options.
		opts := coreml.NewMLPredictionOptions()
		defer opts.Release()

		type predResult struct {
			vals []float32
			err  error
		}
		var (
			predCallbacks atomic.Int64
			predOnce      sync.Once
		)
		predDone := make(chan predResult, 1)

		runtime.GC()
		model.PredictionFromFeaturesOptionsCompletionHandler(
			input,
			opts,
			func(out coreml.MLFeatureProvider, err error) {
				predCallbacks.Add(1)
				var res predResult
				res.err = err
				if out != nil && out.GetID() != 0 {
					defer releaseObject(out)
					if fv := out.FeatureValueForName("y"); fv != nil && fv.GetID() != 0 {
						vals, readErr := readFloat32MultiArrayErr(fv.MultiArrayValue(), 2)
						if res.err == nil {
							res.err = readErr
						}
						res.vals = vals
					}
				}
				predOnce.Do(func() {
					predDone <- res
				})
			},
		)

		select {
		case res := <-predDone:
			if res.err != nil {
				t.Fatalf("PredictionFromFeaturesOptionsCompletionHandler: %v", res.err)
			}
			assertFloat32SliceClose(t, res.vals, want, 1e-4)
		case <-time.After(15 * time.Second):
			t.Fatal("timed out waiting for async prediction")
		}

		time.Sleep(50 * time.Millisecond)
		runtime.GC()
		if got := predCallbacks.Load(); got != 1 {
			t.Fatalf("async prediction callback count = %d, want 1", got)
		}

		// Verify error propagation on nonexistent model URL via sync wrapper.
		badURL := foundation.NewNSURLFileURLWithPath("/nonexistent/does_not_exist.mlmodelc")
		defer badURL.Release()
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if badModel, err := coreml.GetMLModelClass().LoadContentsOfURLConfiguration(ctx, badURL, cfg); err == nil {
			if badModel != nil {
				badModel.Release()
			}
			t.Fatal("LoadContentsOfURLConfiguration(nonexistent) succeeded, want error")
		}
	})
}

func TestPredictionOutputBackings(t *testing.T) {
	compiledURL := compileUpdatableLinearModel(t, 1)

	objc.AutoreleasePool(func() {
		cfg := coreml.NewMLModelConfiguration()
		defer cfg.Release()
		cfg.SetComputeUnits(coreml.MLComputeUnitsCPUOnly)

		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()

		model, err := coreml.GetMLModelClass().LoadContentsOfURLConfiguration(ctx, *compiledURL, cfg)
		if err != nil {
			t.Fatalf("LoadContentsOfURLConfiguration: %v", err)
		}
		if model == nil || model.ID == 0 {
			t.Fatal("LoadContentsOfURLConfiguration returned nil model")
		}
		defer model.Release()

		// Client-allocated MLMultiArray output backing initialized with sentinels.
		backing := newFloat32MultiArray(t, []float32{-999.0, -999.0})
		defer backing.Release()

		backingsDict := foundation.NewNSMutableDictionary()
		defer backingsDict.Release()
		yKey := foundation.NewNSStringWithString("y")
		backingsDict.SetObjectForKey(backing, yKey)
		yKey.Release()

		opts := coreml.NewMLPredictionOptions()
		defer opts.Release()
		opts.SetOutputBackings(backingsDict)
		if got := opts.OutputBackings().Count(); got != 1 {
			t.Fatalf("OutputBackings().Count() = %d, want 1", got)
		}

		// Sync prediction should write [2.5, 5.5] directly into backing.
		input1, cleanup1 := makeInputProvider(t, []float32{1.0, 2.0})
		defer cleanup1()
		out1, err := model.PredictionFromFeaturesOptionsError(input1, opts)
		if err != nil {
			t.Fatalf("PredictionFromFeaturesOptionsError(with backing): %v", err)
		}
		if out1 == nil || out1.GetID() == 0 {
			t.Fatal("sync prediction with output backing returned nil provider")
		}
		outFV := out1.FeatureValueForName("y")
		if outFV == nil || outFV.GetID() == 0 {
			t.Fatal("output provider missing feature \"y\"")
		}
		want1 := []float32{2.5, 5.5}
		assertFloat32SliceClose(t, readFloat32MultiArray(t, outFV.MultiArrayValue(), 2), want1, 1e-4)
		assertFloat32SliceClose(t, readFloat32MultiArray(t, backing, 2), want1, 1e-4)

		// Async prediction reusing the same output backing should overwrite with [6.5, -3.5].
		input2, cleanup2 := makeInputProvider(t, []float32{3.0, -1.0})
		defer cleanup2()
		want2 := []float32{6.5, -3.5}

		out2, err := model.PredictionFromFeaturesOptions(ctx, input2, opts)
		if err != nil {
			t.Fatalf("PredictionFromFeaturesOptions(with backing): %v", err)
		}
		if out2 == nil || out2.GetID() == 0 {
			t.Fatal("async prediction with output backing returned nil provider")
		}
		defer releaseObject(out2)

		outFV2 := out2.FeatureValueForName("y")
		if outFV2 == nil || outFV2.GetID() == 0 {
			t.Fatal("async output provider missing feature \"y\"")
		}
		assertFloat32SliceClose(t, readFloat32MultiArray(t, outFV2.MultiArrayValue(), 2), want2, 1e-4)
		assertFloat32SliceClose(t, readFloat32MultiArray(t, backing, 2), want2, 1e-4)

		runtime.GC()
	})
}
