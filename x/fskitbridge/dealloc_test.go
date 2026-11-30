package fskitbridge

import (
	"sync/atomic"
	"syscall"
	"testing"

	"github.com/tmc/apple/fskit"
	"github.com/tmc/apple/objc"
)

func TestRegisteredClassesDealloc(t *testing.T) {
	var unloadCount atomic.Int32
	var reclaimCount atomic.Int32

	type testItem struct{ id int }
	vol := &deallocTestVolume{
		root:    &testItem{id: 1},
		reclaim: func(Item) { reclaimCount.Add(1) },
	}
	fsImpl := &deallocTestFileSystem{
		unload: func() error {
			unloadCount.Add(1)
			return nil
		},
	}

	s, err := NewServer(ServerConfig{
		FileSystemName: "FSKitBridgeDeallocTestFileSystem",
		VolumeName:     "FSKitBridgeDeallocTestVolume",
		ItemName:       "FSKitBridgeDeallocTestItem",
		FileSystem:     fsImpl,
		Logf:           t.Logf,
	})
	if err != nil {
		t.Skipf("no Objective-C runtime for this test: %v", err)
	}

	const cycles = 10

	t.Run("FileSystem", func(t *testing.T) {
		unloadCount.Store(0)
		objc.AutoreleasePool(func() {
			for range cycles {
				fs := s.NewFileSystem()
				if fs == 0 {
					t.Fatal("NewFileSystem returned 0")
				}
				s.loaded.Store(fs, objc.ID(0))
				objc.Send[struct{}](fs, objc.Sel("release"))
				if _, ok := s.loaded.Load(fs); ok {
					t.Fatal("file system entry remained in loaded map after release")
				}
			}
		})
		if got := unloadCount.Load(); got != cycles {
			t.Fatalf("Unload() called %d times, want %d", got, cycles)
		}
	})

	t.Run("Volume", func(t *testing.T) {
		objc.AutoreleasePool(func() {
			for range cycles {
				v, err := s.NewVolume(vol)
				if err != nil {
					t.Fatalf("NewVolume() error = %v", err)
				}
				if v == 0 {
					t.Fatal("NewVolume returned 0")
				}
				if _, ok := s.volumes.Load(v); !ok {
					t.Fatal("volume not stored in volumes map")
				}
				objc.Send[struct{}](v, objc.Sel("release"))
				if _, ok := s.volumes.Load(v); ok {
					t.Fatal("volume entry remained in volumes map after release")
				}
			}
		})
	})

	t.Run("Item", func(t *testing.T) {
		reclaimCount.Store(0)
		objc.AutoreleasePool(func() {
			for i := range cycles {
				it := &testItem{id: 100 + i}
				obj := s.newItem(vol, it)
				if obj == 0 {
					t.Fatal("newItem returned 0")
				}
				objc.Send[struct{}](obj, objc.Sel("release"))
				if _, ok := s.items.Load(obj); ok {
					t.Fatal("item entry remained in items map after release")
				}
				if _, ok := s.objs.Load(it); ok {
					t.Fatal("item entry remained in objs map after release")
				}
			}
		})
		if got := reclaimCount.Load(); got != cycles {
			t.Fatalf("Reclaim() called %d times, want %d", got, cycles)
		}
	})
}

type deallocTestFileSystem struct {
	unload func() error
}

func (f *deallocTestFileSystem) Probe(fskit.FSResource) (ProbeResult, error) {
	return ProbeResult{}, syscall.ENOSYS
}

func (f *deallocTestFileSystem) Load(fskit.FSResource) (Volume, error) {
	return nil, syscall.ENOSYS
}

func (f *deallocTestFileSystem) Unload() error {
	if f.unload != nil {
		return f.unload()
	}
	return nil
}

type deallocTestVolume struct {
	root    Item
	reclaim func(Item)
}

func (v *deallocTestVolume) VolumeName() string                { return "deallocTestVolume" }
func (v *deallocTestVolume) Root() (Item, error)               { return v.root, nil }
func (v *deallocTestVolume) Lookup(Item, string) (Item, error) { return nil, syscall.ENOSYS }
func (v *deallocTestVolume) Attributes(Item) (fskit.FSItemAttributes, error) {
	return fskit.NewFSItemAttributes(), nil
}
func (v *deallocTestVolume) Reclaim(it Item) {
	if v.reclaim != nil {
		v.reclaim(it)
	}
}
func (v *deallocTestVolume) ReadDir(Item) ([]DirEntry, error)      { return nil, syscall.ENOSYS }
func (v *deallocTestVolume) Read(Item, int64, []byte) (int, error) { return 0, syscall.ENOSYS }
