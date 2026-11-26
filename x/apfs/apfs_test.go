//go:build darwin

package apfs_test

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/tmc/apple/x/apfs"
)

func TestCloneFileCoWIsolation(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "orig.bin")
	dst := filepath.Join(dir, "clone.bin")

	orig := bytes.Repeat([]byte("APFS-WEIGHT-PAGE"), 4096) // 64 KiB
	if err := os.WriteFile(src, orig, 0o644); err != nil {
		t.Fatal(err)
	}

	if err := apfs.CloneFile(src, dst, apfs.WithNoOwnerCopy()); err != nil {
		if errors.Is(err, apfs.ErrUnsupported) {
			t.Skipf("filesystem does not support clonefile: %v", err)
		}
		t.Fatalf("CloneFile: %v", err)
	}

	got, err := os.ReadFile(dst)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, orig) {
		t.Fatal("cloned file contents differ from source")
	}

	// Mutate clone and verify source is untouched (CoW isolation).
	f, err := os.OpenFile(dst, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	patch := []byte("MUTATED-CHECKPOINT")
	if _, err := f.WriteAt(patch, 0); err != nil {
		f.Close()
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	srcAfter, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(srcAfter, orig) {
		t.Fatal("mutating clone modified original file")
	}

	dstAfter, err := os.ReadFile(dst)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(dstAfter[:len(patch)], patch) {
		t.Fatalf("clone mutation not persisted: got %q, want %q", dstAfter[:len(patch)], patch)
	}
}

func TestCloneFileNoFollowSymlink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target.bin")
	link := filepath.Join(dir, "link.bin")
	dst := filepath.Join(dir, "cloned-link.bin")

	if err := os.WriteFile(target, []byte("target-data"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}

	if err := apfs.CloneFile(link, dst, apfs.WithNoFollow()); err != nil {
		if errors.Is(err, apfs.ErrUnsupported) {
			t.Skipf("filesystem does not support clonefile: %v", err)
		}
		t.Fatalf("CloneFile(WithNoFollow): %v", err)
	}

	fi, err := os.Lstat(dst)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("expected cloned symlink, got mode %v", fi.Mode())
	}
}

func TestCloneFileErrors(t *testing.T) {
	dir := t.TempDir()
	existing := filepath.Join(dir, "existing.bin")
	if err := os.WriteFile(existing, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		src     string
		dst     string
		wantErr error
	}{
		{
			name:    "missing source",
			src:     filepath.Join(dir, "does-not-exist"),
			dst:     filepath.Join(dir, "out"),
			wantErr: syscall.ENOENT,
		},
		{
			name:    "destination exists",
			src:     existing,
			dst:     existing,
			wantErr: syscall.EEXIST,
		},
		{
			name:    "nul byte in src",
			src:     "bad\x00path",
			dst:     filepath.Join(dir, "out2"),
			wantErr: syscall.EINVAL,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := apfs.CloneFile(tc.src, tc.dst)
			if err == nil {
				t.Fatalf("expected error %v, got nil", tc.wantErr)
			}
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("got error %v, want errors.Is(_, %v)", err, tc.wantErr)
			}
		})
	}
}

func TestFcntlHelpers(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "fcntl.bin")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	if _, err := f.Write([]byte("sync-payload")); err != nil {
		t.Fatal(err)
	}

	fd := f.Fd()
	for _, enable := range []bool{true, false} {
		if err := apfs.SetNoCache(fd, enable); err != nil {
			t.Fatalf("SetNoCache(%v): %v", enable, err)
		}
		if err := apfs.SetReadAhead(fd, enable); err != nil {
			t.Fatalf("SetReadAhead(%v): %v", enable, err)
		}
	}
	if err := apfs.FullSync(fd); err != nil {
		t.Fatalf("FullSync: %v", err)
	}

	// Bad fd must return EBADF.
	badFD := ^uintptr(0)
	if err := apfs.SetNoCache(badFD, true); !errors.Is(err, syscall.EBADF) {
		t.Fatalf("SetNoCache(badFD) = %v, want EBADF", err)
	}
	if err := apfs.SetReadAhead(badFD, false); !errors.Is(err, syscall.EBADF) {
		t.Fatalf("SetReadAhead(badFD) = %v, want EBADF", err)
	}
	if err := apfs.FullSync(badFD); !errors.Is(err, syscall.EBADF) {
		t.Fatalf("FullSync(badFD) = %v, want EBADF", err)
	}
}

func TestMadvise(t *testing.T) {
	// Empty slice is a no-op.
	if err := apfs.Madvise(nil, apfs.WillNeed); err != nil {
		t.Fatalf("Madvise(nil): %v", err)
	}

	pageSize := os.Getpagesize()
	buf, err := syscall.Mmap(-1, 0, 4*pageSize, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_ANON|syscall.MAP_PRIVATE)
	if err != nil {
		t.Fatalf("anonymous mmap: %v", err)
	}
	defer syscall.Munmap(buf)

	advices := []apfs.Advice{
		apfs.Normal,
		apfs.Random,
		apfs.Sequential,
		apfs.WillNeed,
		apfs.DontNeed,
		apfs.Free,
		apfs.FreeReusable,
		apfs.FreeReuse,
	}
	for _, adv := range advices {
		if err := apfs.Madvise(buf, adv); err != nil {
			t.Errorf("Madvise(%s): %v", adv, err)
		}
	}

	// Invalid advice value must fail with EINVAL.
	if err := apfs.Madvise(buf, apfs.Advice(999)); !errors.Is(err, syscall.EINVAL) {
		t.Fatalf("Madvise(999) = %v, want EINVAL", err)
	}
}

func TestMappedFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "mapped.bin")
	payload := bytes.Repeat([]byte{0xAB, 0xCD, 0xEF, 0x01}, 16384) // 64 KiB
	if err := os.WriteFile(path, payload, 0o644); err != nil {
		t.Fatal(err)
	}

	// Read-only with NoCache + DisableReadAhead + WillNeed.
	mf, err := apfs.OpenMapped(path, apfs.MapOptions{
		NoCache:          true,
		DisableReadAhead: true,
		Advice:           apfs.WillNeed,
	})
	if err != nil {
		t.Fatalf("OpenMapped read-only: %v", err)
	}
	if mf.Len() != len(payload) {
		t.Fatalf("Len() = %d, want %d", mf.Len(), len(payload))
	}
	if !bytes.Equal(mf.Bytes(), payload) {
		t.Fatal("mapped bytes do not match file payload")
	}
	if err := mf.MadviseRange(0, os.Getpagesize(), apfs.DontNeed); err != nil {
		t.Fatalf("MadviseRange(DontNeed): %v", err)
	}
	if err := mf.MadviseRange(-1, 10, apfs.WillNeed); err == nil {
		t.Fatal("expected error for negative MadviseRange offset")
	}
	if err := mf.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	// Idempotent close.
	if err := mf.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}

	// Writable mapping + FullSync.
	wm, err := apfs.OpenMapped(path, apfs.MapOptions{Writable: true})
	if err != nil {
		t.Fatalf("OpenMapped writable: %v", err)
	}
	copy(wm.Bytes()[:4], []byte("DONE"))
	if err := wm.FullSync(); err != nil {
		wm.Close()
		t.Fatalf("FullSync: %v", err)
	}
	if err := wm.Close(); err != nil {
		t.Fatalf("Close writable: %v", err)
	}

	updated, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(updated[:4]) != "DONE" {
		t.Fatalf("writable mapping did not persist: got %q, want %q", updated[:4], "DONE")
	}

	// Empty file mapping should succeed without calling mmap(len=0).
	emptyPath := filepath.Join(dir, "empty.bin")
	if err := os.WriteFile(emptyPath, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	em, err := apfs.OpenMapped(emptyPath, apfs.MapOptions{NoCache: true})
	if err != nil {
		t.Fatalf("OpenMapped empty: %v", err)
	}
	if em.Len() != 0 || em.Bytes() != nil {
		t.Fatalf("empty MappedFile: len=%d bytes=%v", em.Len(), em.Bytes())
	}
	if err := em.Close(); err != nil {
		t.Fatalf("Close empty: %v", err)
	}
}
