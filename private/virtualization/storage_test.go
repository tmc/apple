//go:build darwin

package virtualization_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	vz "github.com/tmc/apple/private/virtualization"
)

func TestSEPStorage(t *testing.T) {
	if vz.GetVZSEPStorageClass().Class() == 0 {
		t.Skip("SEP storage unavailable")
	}
	path := filepath.Join(t.TempDir(), "storage")
	objc.AutoreleasePool(func() {
		url := foundation.NewNSURLFileURLWithPath(path)
		defer url.Release()

		storage, err := vz.NewVZSEPStorageCreatingStorageAtURLError(url)
		if err != nil {
			t.Fatal(err)
		}
		defer storage.Release()
		if got := storage.URL().Path(); got != path {
			t.Errorf("created storage path = %q, want %q", got, path)
		}
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if storage.CanStorageSize() {
			size, err := storage.StorageSize()
			if err != nil || size == 0 || size != uint64(info.Size()) {
				t.Errorf("StorageSize = %d, %v, want %d, nil", size, err, info.Size())
			}
		}

		reopened := vz.NewVZSEPStorageWithURL(url)
		defer reopened.Release()
		if got := reopened.URL().Path(); got != path {
			t.Errorf("reopened storage path = %q, want %q", got, path)
		}
	})
}

func TestAbstractStorage(t *testing.T) {
	if vz.GetVZCoprocessorStorageClass().Class() == 0 {
		t.Skip("coprocessor storage unavailable")
	}
	path := filepath.Join(t.TempDir(), "storage")
	objc.AutoreleasePool(func() {
		url := foundation.NewNSURLFileURLWithPath(path)
		defer url.Release()
		base := vz.NewVZCoprocessorStorageWithURL(url)
		defer base.Release()
		if got := base.URL().Path(); got != path {
			t.Errorf("storage path = %q, want %q", got, path)
		}
		// The base advertises _storageSize but raises an exception when
		// called. Rewrapping the ID must not bypass the concrete check.
		v := vz.VZSEPStorageFromID(base.ID)
		if v.CanStorageSize() {
			t.Fatal("abstract storage accepted as concrete")
		}
		if _, err := v.StorageSize(); !errors.Is(err, objc.ErrUnrecognizedSelector) {
			t.Errorf("StorageSize on base = %v, want unrecognized selector", err)
		}
	})
}

func TestStorageErrorLifetime(t *testing.T) {
	if vz.GetVZSEPStorageClass().Class() == 0 {
		t.Skip("SEP storage unavailable")
	}
	path := filepath.Join(t.TempDir(), "missing", "storage")
	var err error
	objc.AutoreleasePool(func() {
		url := foundation.NewNSURLFileURLWithPath(path)
		defer url.Release()
		var storage vz.VZSEPStorage
		storage, err = vz.NewVZSEPStorageCreatingStorageAtURLError(url)
		if storage.ID != 0 {
			storage.Release()
			t.Fatal("created storage without its parent directory")
		}
	})

	var ns *foundation.NSError
	if !errors.As(err, &ns) {
		t.Fatalf("create storage = %v, want NSError", err)
	}
	defer ns.Release()
	objc.AutoreleasePool(func() {
		if ns.Domain() == "" || ns.Error() == "" {
			t.Error("empty storage error after draining the autorelease pool")
		}
	})
}
