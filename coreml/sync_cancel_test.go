//go:build darwin

package coreml

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objc/objcbridge"
	"github.com/tmc/apple/objectivec"
)

func retainCountOf(id objc.ID) uintptr {
	return objc.Send[uintptr](id, objc.Sel("retainCount"))
}

func newTrackedNSObject(t *testing.T) objc.ID {
	t.Helper()
	id := objc.Send[objc.ID](objc.ID(objc.GetClass("NSObject")), objc.Sel("new"))
	if id == 0 {
		t.Fatal("NSObject new returned 0")
	}
	t.Cleanup(func() {
		objc.Send[struct{}](id, objc.Sel("release"))
	})
	if rc := retainCountOf(id); rc != 1 {
		t.Fatalf("fresh NSObject retainCount = %d, want 1", rc)
	}
	return id
}

func newTrackedNSError(t *testing.T, code int) objc.ID {
	t.Helper()
	errObj := foundation.NewNSErrorWithDomainCodeUserInfo(
		foundation.NSErrorDomain("coreml.sync.cancel.test"),
		code,
		foundation.NSDictionary{},
	)
	if errObj.ID == 0 {
		t.Fatal("NewNSErrorWithDomainCodeUserInfo returned 0")
	}
	t.Cleanup(func() {
		errObj.Release()
	})
	if rc := retainCountOf(errObj.ID); rc != 1 {
		t.Fatalf("fresh NSError retainCount = %d, want 1", rc)
	}
	return errObj.ID
}

// copyBlock retains an Objective-C block so it can be invoked after the
// originating async method returns (and its defer _cleanup() runs).
func copyBlock(blockID objc.ID) objc.ID {
	return objc.Send[objc.ID](blockID, objc.Sel("copy"))
}

func releaseBlock(blockID objc.ID) {
	if blockID != 0 {
		objc.Send[struct{}](blockID, objc.Sel("release"))
	}
}

type mockAsyncDispatch struct {
	mu           sync.Mutex
	onLoadModel  func(blockID objc.ID)
	onPredict    func(blockID objc.ID)
	onMultiArray func(blockID objc.ID)
}

var (
	mockAsyncOnce   sync.Once
	mockAsyncClass  objc.Class
	mockAsyncErr    error
	mockAsyncMu     sync.Mutex
	mockAsyncActive = map[objc.ID]*mockAsyncDispatch{}
)

func getMockAsyncInstance(t *testing.T, d *mockAsyncDispatch) objc.ID {
	t.Helper()
	mockAsyncOnce.Do(func() {
		mockAsyncClass, mockAsyncErr = objc.RegisterClass(
			"CoreMLSyncCancelMock",
			objc.GetClass("NSObject"),
			nil,
			nil,
			[]objc.MethodDef{
				{
					Cmd: objc.Sel("loadContentsOfURL:configuration:completionHandler:"),
					Fn: func(self objc.ID, _cmd objc.SEL, _url objc.ID, _cfg objc.ID, blockID objc.ID) {
						mockAsyncMu.Lock()
						h := mockAsyncActive[self]
						mockAsyncMu.Unlock()
						if h != nil {
							h.mu.Lock()
							fn := h.onLoadModel
							h.mu.Unlock()
							if fn != nil {
								fn(blockID)
							}
						}
					},
				},
				{
					Cmd: objc.Sel("predictionFromFeatures:completionHandler:"),
					Fn: func(self objc.ID, _cmd objc.SEL, _input objc.ID, blockID objc.ID) {
						mockAsyncMu.Lock()
						h := mockAsyncActive[self]
						mockAsyncMu.Unlock()
						if h != nil {
							h.mu.Lock()
							fn := h.onPredict
							h.mu.Unlock()
							if fn != nil {
								fn(blockID)
							}
						}
					},
				},
				{
					Cmd: objc.Sel("getMultiArrayForStateNamed:handler:"),
					Fn: func(self objc.ID, _cmd objc.SEL, _name objc.ID, blockID objc.ID) {
						mockAsyncMu.Lock()
						h := mockAsyncActive[self]
						mockAsyncMu.Unlock()
						if h != nil {
							h.mu.Lock()
							fn := h.onMultiArray
							h.mu.Unlock()
							if fn != nil {
								fn(blockID)
							}
						}
					},
				},
			},
		)
	})
	if mockAsyncErr != nil {
		t.Fatalf("RegisterClass(CoreMLSyncCancelMock): %v", mockAsyncErr)
	}
	inst := objc.Send[objc.ID](objc.ID(mockAsyncClass), objc.Sel("new"))
	if inst == 0 {
		t.Fatal("CoreMLSyncCancelMock new returned 0")
	}
	mockAsyncMu.Lock()
	mockAsyncActive[inst] = d
	mockAsyncMu.Unlock()
	t.Cleanup(func() {
		mockAsyncMu.Lock()
		delete(mockAsyncActive, inst)
		mockAsyncMu.Unlock()
		objc.Send[struct{}](inst, objc.Sel("release"))
	})
	return inst
}

func TestSyncWrapperImmediateCallbackPreservesOwnership(t *testing.T) {
	invoker := objcbridge.NewBlockInvoker()

	t.Run("result_object", func(t *testing.T) {
		objID := newTrackedNSObject(t)
		inst := getMockAsyncInstance(t, &mockAsyncDispatch{
			onLoadModel: func(blockID objc.ID) {
				if err := invoker.ObjectError(blockID, objID, 0); err != nil {
					t.Errorf("ObjectError: %v", err)
				}
			},
		})
		mc := MLModelClass{class: objc.Class(inst)}
		got, err := mc.LoadContentsOfURLConfiguration(t.Context(), foundation.NSURL{}, MLModelConfiguration{})
		if err != nil {
			t.Fatalf("LoadContentsOfURLConfiguration error = %v, want nil", err)
		}
		if got == nil || got.ID != objID {
			t.Fatalf("got = %v, want ID %#x", got, objID)
		}
		// Caller owns the retained result: test ref (1) + caller ref (1) = 2.
		if rc := retainCountOf(objID); rc != 2 {
			t.Fatalf("retainCount before caller Release = %d, want 2", rc)
		}
		got.Release()
		if rc := retainCountOf(objID); rc != 1 {
			t.Fatalf("retainCount after caller Release = %d, want 1", rc)
		}
	})

	t.Run("error_object", func(t *testing.T) {
		errID := newTrackedNSError(t, 7)
		inst := getMockAsyncInstance(t, &mockAsyncDispatch{
			onLoadModel: func(blockID objc.ID) {
				if err := invoker.ObjectError(blockID, 0, errID); err != nil {
					t.Errorf("ObjectError: %v", err)
				}
			},
		})
		mc := MLModelClass{class: objc.Class(inst)}
		got, err := mc.LoadContentsOfURLConfiguration(t.Context(), foundation.NSURL{}, MLModelConfiguration{})
		if got != nil {
			t.Fatalf("got = %v, want nil", got)
		}
		nsErr, ok := err.(*foundation.NSError)
		if !ok || nsErr.ID != errID {
			t.Fatalf("err = %T (%v), want *foundation.NSError with ID %#x", err, err, errID)
		}
		if rc := retainCountOf(errID); rc != 2 {
			t.Fatalf("error retainCount before caller Release = %d, want 2", rc)
		}
		nsErr.Release()
		if rc := retainCountOf(errID); rc != 1 {
			t.Fatalf("error retainCount after caller Release = %d, want 1", rc)
		}
	})

	t.Run("protocol_result", func(t *testing.T) {
		objID := newTrackedNSObject(t)
		inst := getMockAsyncInstance(t, &mockAsyncDispatch{
			onPredict: func(blockID objc.ID) {
				if err := invoker.ObjectError(blockID, objID, 0); err != nil {
					t.Errorf("ObjectError: %v", err)
				}
			},
		})
		m := MLModel{objectivec.Object{ID: inst}}
		got, err := m.PredictionFromFeatures(t.Context(), MLFeatureProviderObject{})
		if err != nil {
			t.Fatalf("PredictionFromFeatures error = %v, want nil", err)
		}
		if got == nil || got.GetID() != objID {
			t.Fatalf("got = %v, want ID %#x", got, objID)
		}
		if rc := retainCountOf(objID); rc != 2 {
			t.Fatalf("retainCount before caller Release = %d, want 2", rc)
		}
		got.(interface{ Release() }).Release()
		if rc := retainCountOf(objID); rc != 1 {
			t.Fatalf("retainCount after caller Release = %d, want 1", rc)
		}
	})

	t.Run("result_only_no_error", func(t *testing.T) {
		objID := newTrackedNSObject(t)
		inst := getMockAsyncInstance(t, &mockAsyncDispatch{
			onMultiArray: func(blockID objc.ID) {
				if err := invoker.Object(blockID, objID); err != nil {
					t.Errorf("Object: %v", err)
				}
			},
		})
		s := MLState{objectivec.Object{ID: inst}}
		got, err := s.GetMultiArrayForStateNamedHandlerSync(t.Context(), "x")
		if err != nil {
			t.Fatalf("GetMultiArrayForStateNamedHandlerSync error = %v, want nil", err)
		}
		if got == nil || got.ID != objID {
			t.Fatalf("got = %v, want ID %#x", got, objID)
		}
		if rc := retainCountOf(objID); rc != 2 {
			t.Fatalf("retainCount before caller Release = %d, want 2", rc)
		}
		got.Release()
		if rc := retainCountOf(objID); rc != 1 {
			t.Fatalf("retainCount after caller Release = %d, want 1", rc)
		}
	})
}

func TestSyncWrapperLateCallbackReleasesExactlyOnce(t *testing.T) {
	invoker := objcbridge.NewBlockInvoker()

	t.Run("result_and_error", func(t *testing.T) {
		objID := newTrackedNSObject(t)
		errID := newTrackedNSError(t, 11)
		var captured objc.ID
		inst := getMockAsyncInstance(t, &mockAsyncDispatch{
			onLoadModel: func(blockID objc.ID) {
				captured = copyBlock(blockID)
			},
		})
		defer func() { releaseBlock(captured) }()

		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		mc := MLModelClass{class: objc.Class(inst)}
		got, err := mc.LoadContentsOfURLConfiguration(ctx, foundation.NSURL{}, MLModelConfiguration{})
		if !errors.Is(err, context.Canceled) || got != nil {
			t.Fatalf("LoadContentsOfURLConfiguration = (%v, %v), want (nil, context.Canceled)", got, err)
		}
		if captured == 0 {
			t.Fatal("completion block was not captured")
		}

		// Deliver late after abandonment: both retained result and retained NSError
		// must be released exactly once, returning retainCount to 1.
		if err := invoker.ObjectError(captured, objID, errID); err != nil {
			t.Fatalf("late ObjectError: %v", err)
		}
		if rc := retainCountOf(objID); rc != 1 {
			t.Fatalf("late result retainCount = %d, want 1 (leaked or double-released)", rc)
		}
		if rc := retainCountOf(errID); rc != 1 {
			t.Fatalf("late error retainCount = %d, want 1 (leaked or double-released)", rc)
		}
	})

	t.Run("protocol_result", func(t *testing.T) {
		objID := newTrackedNSObject(t)
		var captured objc.ID
		inst := getMockAsyncInstance(t, &mockAsyncDispatch{
			onPredict: func(blockID objc.ID) {
				captured = copyBlock(blockID)
			},
		})
		defer func() { releaseBlock(captured) }()

		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		m := MLModel{objectivec.Object{ID: inst}}
		got, err := m.PredictionFromFeatures(ctx, MLFeatureProviderObject{})
		if !errors.Is(err, context.Canceled) || got != nil {
			t.Fatalf("PredictionFromFeatures = (%v, %v), want (nil, context.Canceled)", got, err)
		}
		if err := invoker.ObjectError(captured, objID, 0); err != nil {
			t.Fatalf("late ObjectError: %v", err)
		}
		if rc := retainCountOf(objID); rc != 1 {
			t.Fatalf("late protocol result retainCount = %d, want 1", rc)
		}
	})

	t.Run("result_only_no_error", func(t *testing.T) {
		objID := newTrackedNSObject(t)
		var captured objc.ID
		inst := getMockAsyncInstance(t, &mockAsyncDispatch{
			onMultiArray: func(blockID objc.ID) {
				captured = copyBlock(blockID)
			},
		})
		defer func() { releaseBlock(captured) }()

		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		s := MLState{objectivec.Object{ID: inst}}
		got, err := s.GetMultiArrayForStateNamedHandlerSync(ctx, "x")
		if !errors.Is(err, context.Canceled) || got != nil {
			t.Fatalf("GetMultiArrayForStateNamedHandlerSync = (%v, %v), want (nil, context.Canceled)", got, err)
		}
		if err := invoker.Object(captured, objID); err != nil {
			t.Fatalf("late Object: %v", err)
		}
		if rc := retainCountOf(objID); rc != 1 {
			t.Fatalf("late result-only retainCount = %d, want 1", rc)
		}
	})
}

func TestSyncWrapperConcurrentCancelAndDelivery(t *testing.T) {
	invoker := objcbridge.NewBlockInvoker()
	const iterations = 64

	t.Run("result_error_race", func(t *testing.T) {
		var sawSuccess, sawCancel int
		for i := range iterations {
			objID := newTrackedNSObject(t)
			errID := newTrackedNSError(t, i)

			var wg sync.WaitGroup
			ctx, cancel := context.WithCancel(t.Context())
			inst := getMockAsyncInstance(t, &mockAsyncDispatch{
				onLoadModel: func(blockID objc.ID) {
					copied := copyBlock(blockID)
					wg.Add(2)
					go func() {
						defer wg.Done()
						defer releaseBlock(copied)
						if err := invoker.ObjectError(copied, objID, errID); err != nil {
							t.Errorf("iter %d: ObjectError: %v", i, err)
						}
					}()
					go func() {
						defer wg.Done()
						cancel()
					}()
				},
			})

			mc := MLModelClass{class: objc.Class(inst)}
			got, err := mc.LoadContentsOfURLConfiguration(ctx, foundation.NSURL{}, MLModelConfiguration{})
			wg.Wait()
			cancel()

			if errors.Is(err, context.Canceled) {
				sawCancel++
				if got != nil {
					t.Fatalf("iter %d: canceled with non-nil model %v", i, got)
				}
			} else {
				sawSuccess++
				if got == nil || got.ID != objID {
					t.Fatalf("iter %d: got = %v, want ID %#x", i, got, objID)
				}
				got.Release()
				if nsErr, ok := err.(*foundation.NSError); ok {
					nsErr.Release()
				} else {
					t.Fatalf("iter %d: err = %T (%v), want *foundation.NSError", i, err, err)
				}
			}

			if rc := retainCountOf(objID); rc != 1 {
				t.Fatalf("iter %d: obj retainCount = %d, want 1", i, rc)
			}
			if rc := retainCountOf(errID); rc != 1 {
				t.Fatalf("iter %d: err retainCount = %d, want 1", i, rc)
			}
		}
		t.Logf("concurrent race outcomes over %d iters: success=%d cancel=%d", iterations, sawSuccess, sawCancel)
	})

	t.Run("protocol_race", func(t *testing.T) {
		for i := range iterations {
			objID := newTrackedNSObject(t)
			var wg sync.WaitGroup
			ctx, cancel := context.WithCancel(t.Context())
			inst := getMockAsyncInstance(t, &mockAsyncDispatch{
				onPredict: func(blockID objc.ID) {
					copied := copyBlock(blockID)
					wg.Add(2)
					go func() {
						defer wg.Done()
						defer releaseBlock(copied)
						if err := invoker.ObjectError(copied, objID, 0); err != nil {
							t.Errorf("iter %d: ObjectError: %v", i, err)
						}
					}()
					go func() {
						defer wg.Done()
						cancel()
					}()
				},
			})

			m := MLModel{objectivec.Object{ID: inst}}
			got, err := m.PredictionFromFeatures(ctx, MLFeatureProviderObject{})
			wg.Wait()
			cancel()

			if err == nil {
				if got == nil || got.GetID() != objID {
					t.Fatalf("iter %d: got = %v, want ID %#x", i, got, objID)
				}
				got.(interface{ Release() }).Release()
			} else if !errors.Is(err, context.Canceled) || got != nil {
				t.Fatalf("iter %d: unexpected (%v, %v)", i, got, err)
			}
			if rc := retainCountOf(objID); rc != 1 {
				t.Fatalf("iter %d: protocol obj retainCount = %d, want 1", i, rc)
			}
		}
	})
}

func TestSyncWrapperDuplicateCallbacks(t *testing.T) {
	invoker := objcbridge.NewBlockInvoker()

	t.Run("duplicate_on_success", func(t *testing.T) {
		objs := []objc.ID{newTrackedNSObject(t), newTrackedNSObject(t), newTrackedNSObject(t)}
		var captured objc.ID
		inst := getMockAsyncInstance(t, &mockAsyncDispatch{
			onLoadModel: func(blockID objc.ID) {
				captured = copyBlock(blockID)
				// Deliver first result inline, then duplicate inline (must not block).
				if err := invoker.ObjectError(blockID, objs[0], 0); err != nil {
					t.Errorf("first ObjectError: %v", err)
				}
				if err := invoker.ObjectError(blockID, objs[1], 0); err != nil {
					t.Errorf("second ObjectError: %v", err)
				}
			},
		})
		defer func() { releaseBlock(captured) }()

		mc := MLModelClass{class: objc.Class(inst)}
		got, err := mc.LoadContentsOfURLConfiguration(t.Context(), foundation.NSURL{}, MLModelConfiguration{})
		if err != nil {
			t.Fatalf("LoadContentsOfURLConfiguration error = %v", err)
		}
		if got == nil || got.ID != objs[0] {
			t.Fatalf("got = %v, want first obj %#x", got, objs[0])
		}

		// Deliver a third duplicate after Wait returned.
		if err := invoker.ObjectError(captured, objs[2], 0); err != nil {
			t.Fatalf("third ObjectError: %v", err)
		}

		// First is owned by caller (rc=2); second and third were released once (rc=1).
		if rc := retainCountOf(objs[0]); rc != 2 {
			t.Fatalf("objs[0] retainCount = %d, want 2", rc)
		}
		if rc := retainCountOf(objs[1]); rc != 1 {
			t.Fatalf("objs[1] retainCount = %d, want 1", rc)
		}
		if rc := retainCountOf(objs[2]); rc != 1 {
			t.Fatalf("objs[2] retainCount = %d, want 1", rc)
		}

		got.Release()
		if rc := retainCountOf(objs[0]); rc != 1 {
			t.Fatalf("objs[0] retainCount after Release = %d, want 1", rc)
		}
	})

	t.Run("concurrent_duplicates_on_abandonment", func(t *testing.T) {
		const n = 6
		objs := make([]objc.ID, n)
		errs := make([]objc.ID, n)
		for i := range n {
			objs[i] = newTrackedNSObject(t)
			errs[i] = newTrackedNSError(t, 100+i)
		}

		var captured objc.ID
		inst := getMockAsyncInstance(t, &mockAsyncDispatch{
			onLoadModel: func(blockID objc.ID) {
				captured = copyBlock(blockID)
			},
		})
		defer func() { releaseBlock(captured) }()

		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		mc := MLModelClass{class: objc.Class(inst)}
		got, err := mc.LoadContentsOfURLConfiguration(ctx, foundation.NSURL{}, MLModelConfiguration{})
		if !errors.Is(err, context.Canceled) || got != nil {
			t.Fatalf("LoadContentsOfURLConfiguration = (%v, %v), want (nil, context.Canceled)", got, err)
		}

		var wg sync.WaitGroup
		for i := range n {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				if err := invoker.ObjectError(captured, objs[idx], errs[idx]); err != nil {
					t.Errorf("dup %d ObjectError: %v", idx, err)
				}
			}(i)
		}
		wg.Wait()

		for i := range n {
			if rc := retainCountOf(objs[i]); rc != 1 {
				t.Fatalf("objs[%d] retainCount = %d, want 1", i, rc)
			}
			if rc := retainCountOf(errs[i]); rc != 1 {
				t.Fatalf("errs[%d] retainCount = %d, want 1", i, rc)
			}
		}
	})
}

func TestSyncWrapperNeverDeliveredCallback(t *testing.T) {
	var blocks []objc.ID
	var mu sync.Mutex
	capture := func(blockID objc.ID) {
		c := copyBlock(blockID)
		mu.Lock()
		blocks = append(blocks, c)
		mu.Unlock()
	}
	defer func() {
		mu.Lock()
		for _, b := range blocks {
			releaseBlock(b)
		}
		mu.Unlock()
	}()

	inst := getMockAsyncInstance(t, &mockAsyncDispatch{
		onLoadModel:  capture,
		onPredict:    capture,
		onMultiArray: capture,
	})

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Millisecond)
	defer cancel()

	mc := MLModelClass{class: objc.Class(inst)}
	if got, err := mc.LoadContentsOfURLConfiguration(ctx, foundation.NSURL{}, MLModelConfiguration{}); !errors.Is(err, context.DeadlineExceeded) || got != nil {
		t.Fatalf("LoadContentsOfURLConfiguration = (%v, %v), want (nil, DeadlineExceeded)", got, err)
	}

	ctx2, cancel2 := context.WithTimeout(t.Context(), 10*time.Millisecond)
	defer cancel2()
	m := MLModel{objectivec.Object{ID: inst}}
	if got, err := m.PredictionFromFeatures(ctx2, MLFeatureProviderObject{}); !errors.Is(err, context.DeadlineExceeded) || got != nil {
		t.Fatalf("PredictionFromFeatures = (%v, %v), want (nil, DeadlineExceeded)", got, err)
	}

	ctx3, cancel3 := context.WithTimeout(t.Context(), 10*time.Millisecond)
	defer cancel3()
	s := MLState{objectivec.Object{ID: inst}}
	if got, err := s.GetMultiArrayForStateNamedHandlerSync(ctx3, "x"); !errors.Is(err, context.DeadlineExceeded) || got != nil {
		t.Fatalf("GetMultiArrayForStateNamedHandlerSync = (%v, %v), want (nil, DeadlineExceeded)", got, err)
	}
}
