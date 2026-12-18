//go:build darwin

package coredata_test

import (
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"unsafe"

	"github.com/tmc/apple/coredata"
	"github.com/tmc/apple/objc"
)

// blockRefCount reads the real libclosure reference count from a heap block's
// Block_layout.flags (BLOCK_REFCOUNT_MASK = 0xfffe, stepped by 2 per retain).
// On macOS, -[__NSMallocBlock__ retainCount] always returns 1 regardless of
// the actual refcount, so inspecting flags is required to verify balanced
// Block_copy / Block_release.
func blockRefCount(block objc.ID) uint32 {
	type layout struct {
		isa   uintptr
		flags uint32
	}
	l := (*layout)(*(*unsafe.Pointer)(unsafe.Pointer(&block)))
	return (l.flags & 0xfffe) >> 1
}

func newTestModel() (coredata.NSManagedObjectModel, coredata.NSEntityDescription) {
	entity := coredata.NewNSEntityDescription()
	entity.SetName("Item")
	entity.SetManagedObjectClassName("NSManagedObject")

	model := coredata.NewNSManagedObjectModel()
	model.SetEntities([]coredata.NSEntityDescription{entity})
	return model, entity
}

func TestNSAsynchronousFetchRequestBlockCopyAndCleanup(t *testing.T) {
	objc.AutoreleasePool(func() {
		model, _ := newTestModel()
		defer model.Release()

		psc := coredata.NewNSPersistentStoreCoordinatorWithManagedObjectModel(model)
		defer psc.Release()

		desc := coredata.NewNSPersistentStoreDescription()
		defer desc.Release()
		desc.SetType(coredata.InMemoryStoreType)
		desc.SetShouldAddStoreAsynchronously(false)

		added := make(chan error, 1)
		psc.AddPersistentStoreWithDescriptionCompletionHandler(desc, func(d *coredata.NSPersistentStoreDescription, err error) {
			if d != nil {
				d.Release()
			}
			added <- err
		})
		select {
		case err := <-added:
			if err != nil {
				t.Fatalf("add persistent store: %v", err)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("timed out adding persistent store")
		}

		ctx := coredata.NewNSManagedObjectContextWithConcurrencyType(coredata.NSPrivateQueueConcurrencyType)
		defer ctx.Release()
		ctx.SetPersistentStoreCoordinator(psc)

		for i := range 8 {
			fetchReq := coredata.NewNSFetchRequestWithEntityName("Item")
			done := make(chan objc.ID, 1)

			asyncReq := coredata.GetNSAsynchronousFetchRequestClass().Alloc().InitWithFetchRequestCompletionBlock(
				fetchReq,
				func(res *coredata.NSAsynchronousFetchResult) {
					var id objc.ID
					if res != nil {
						id = res.ID
						res.Release()
					}
					done <- id
				},
			)

			// Validate native ObjC block copy semantics: after init returns and
			// defer _cleanup1() has released the caller's +1 reference, the
			// request must still hold a copied/retained block with refcount == 1.
			// Drain an inner autorelease pool so the getter's autoreleased return
			// does not inflate the refcount.
			var storedBlock objc.ID
			objc.AutoreleasePool(func() {
				storedBlock = objc.Send[objc.ID](asyncReq.ID, objc.Sel("completionBlock"))
			})
			if storedBlock == 0 {
				asyncReq.Release()
				fetchReq.Release()
				t.Fatalf("iter %d: completionBlock is nil after init", i)
			}
			if rc := blockRefCount(storedBlock); rc != 1 {
				asyncReq.Release()
				fetchReq.Release()
				t.Fatalf("iter %d: completionBlock refcount = %d, want 1 (unbalanced block cleanup)", i, rc)
			}

			runtime.GC()

			execErr := make(chan error, 1)
			ctx.PerformBlock(func() {
				_, err := ctx.ExecuteRequestError(asyncReq)
				execErr <- err
			})

			select {
			case err := <-execErr:
				if err != nil {
					asyncReq.Release()
					fetchReq.Release()
					t.Fatalf("iter %d: execute async fetch: %v", i, err)
				}
			case <-time.After(5 * time.Second):
				asyncReq.Release()
				fetchReq.Release()
				t.Fatalf("iter %d: timed out executing async fetch", i)
			}

			select {
			case resID := <-done:
				if resID == 0 {
					asyncReq.Release()
					fetchReq.Release()
					t.Fatalf("iter %d: completion block received nil result", i)
				}
			case <-time.After(5 * time.Second):
				asyncReq.Release()
				fetchReq.Release()
				t.Fatalf("iter %d: timed out waiting for completion block", i)
			}

			asyncReq.Release()
			fetchReq.Release()
		}
	})
}

func TestNSBatchInsertRequestBlockCopyAndCleanup(t *testing.T) {
	objc.AutoreleasePool(func() {
		model, entity := newTestModel()
		defer model.Release()

		t.Run("InitWithEntityNameManagedObjectHandler", func(t *testing.T) {
			req := coredata.GetNSBatchInsertRequestClass().Alloc().InitWithEntityNameManagedObjectHandler(
				"Item",
				func(mo *coredata.NSManagedObject) bool {
					if mo != nil {
						mo.Release()
					}
					return true
				},
			)
			defer req.Release()

			storedBlock := objc.Send[objc.ID](req.ID, objc.Sel("managedObjectHandler"))
			if storedBlock == 0 {
				t.Fatal("managedObjectHandler is nil after init")
			}
			if rc := blockRefCount(storedBlock); rc != 1 {
				t.Fatalf("managedObjectHandler refcount = %d, want 1", rc)
			}
		})

		t.Run("InitWithEntityManagedObjectHandler", func(t *testing.T) {
			req := coredata.GetNSBatchInsertRequestClass().Alloc().InitWithEntityManagedObjectHandler(
				entity,
				func(mo *coredata.NSManagedObject) bool {
					if mo != nil {
						mo.Release()
					}
					return true
				},
			)
			defer req.Release()

			storedBlock := objc.Send[objc.ID](req.ID, objc.Sel("managedObjectHandler"))
			if storedBlock == 0 {
				t.Fatal("managedObjectHandler is nil after init")
			}
			if rc := blockRefCount(storedBlock); rc != 1 {
				t.Fatalf("managedObjectHandler refcount = %d, want 1", rc)
			}
		})
	})
}

func TestPerformBlockAndPersistentContainerAsyncCleanup(t *testing.T) {
	objc.AutoreleasePool(func() {
		model, _ := newTestModel()
		defer model.Release()

		container := coredata.NewNSPersistentContainerWithNameManagedObjectModel("BlockCleanupTest", model)
		defer container.Release()

		desc := coredata.NewNSPersistentStoreDescription()
		defer desc.Release()
		desc.SetType(coredata.InMemoryStoreType)
		desc.SetShouldAddStoreAsynchronously(false)
		container.SetPersistentStoreDescriptions([]coredata.NSPersistentStoreDescription{desc})

		loaded := make(chan error, 1)
		container.LoadPersistentStoresWithCompletionHandler(func(d *coredata.NSPersistentStoreDescription, err error) {
			if d != nil {
				d.Release()
			}
			loaded <- err
		})
		runtime.GC()
		select {
		case err := <-loaded:
			if err != nil {
				t.Fatalf("load persistent stores: %v", err)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("timed out loading persistent stores")
		}

		// Exercise NSPersistentContainer.PerformBackgroundTask concurrently.
		const n = 8
		var bgCount atomic.Int32
		var wg sync.WaitGroup
		wg.Add(n)
		for range n {
			container.PerformBackgroundTask(func(bgCtx *coredata.NSManagedObjectContext) {
				if bgCtx != nil {
					bgCtx.Release()
				}
				bgCount.Add(1)
				wg.Done()
			})
		}
		runtime.GC()
		wg.Wait()
		if got := bgCount.Load(); got != n {
			t.Fatalf("PerformBackgroundTask ran %d times, want %d", got, n)
		}

		// Exercise NSPersistentStoreCoordinator.PerformBlock and NSManagedObjectContext.PerformBlock.
		psc := container.PersistentStoreCoordinator()
		ctx := coredata.NSManagedObjectContextFromID(container.NewBackgroundContext().GetID())
		defer ctx.Release()

		var pscCount, ctxCount atomic.Int32
		wg.Add(2 * n)
		for range n {
			psc.PerformBlock(func() {
				pscCount.Add(1)
				wg.Done()
			})
			ctx.PerformBlock(func() {
				ctxCount.Add(1)
				wg.Done()
			})
		}
		runtime.GC()
		wg.Wait()
		if got := pscCount.Load(); got != n {
			t.Fatalf("NSPersistentStoreCoordinator.PerformBlock ran %d times, want %d", got, n)
		}
		if got := ctxCount.Load(); got != n {
			t.Fatalf("NSManagedObjectContext.PerformBlock ran %d times, want %d", got, n)
		}
	})
}
