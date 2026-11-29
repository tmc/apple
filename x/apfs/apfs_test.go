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

func TestCloneFileDirectoryTree(t *testing.T) {
	dir := t.TempDir()
	srcTree := filepath.Join(dir, "src-tree")
	dstTree := filepath.Join(dir, "dst-tree")

	if err := os.MkdirAll(filepath.Join(srcTree, "nested", "deep"), 0o755); err != nil {
		t.Fatal(err)
	}
	files := map[string][]byte{
		"root.txt":             []byte("root-contents"),
		"nested/layer.bin":     bytes.Repeat([]byte("LAYER"), 4096),
		"nested/deep/meta.txt": []byte("metadata-v1"),
	}
	for rel, data := range files {
		if err := os.WriteFile(filepath.Join(srcTree, rel), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	if err := apfs.CloneFile(srcTree, dstTree, apfs.WithNoOwnerCopy()); err != nil {
		if errors.Is(err, apfs.ErrUnsupported) {
			t.Skipf("filesystem does not support directory clonefile: %v", err)
		}
		t.Fatalf("CloneFile(dir): %v", err)
	}

	for rel, want := range files {
		got, err := os.ReadFile(filepath.Join(dstTree, rel))
		if err != nil {
			t.Fatalf("read cloned %s: %v", rel, err)
		}
		if !bytes.Equal(got, want) {
			t.Fatalf("cloned %s differs from source", rel)
		}
	}

	// Mutate a file inside the cloned tree and verify the source tree is isolated.
	mutPath := filepath.Join(dstTree, "nested", "deep", "meta.txt")
	if err := os.WriteFile(mutPath, []byte("metadata-v2-mutated"), 0o644); err != nil {
		t.Fatal(err)
	}
	srcGot, err := os.ReadFile(filepath.Join(srcTree, "nested", "deep", "meta.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if string(srcGot) != "metadata-v1" {
		t.Fatalf("mutating cloned tree modified source: got %q, want %q", srcGot, "metadata-v1")
	}
}

func TestExtentsAndSharedExtentBytes(t *testing.T) {
	if _, err := apfs.Extents(nil); err == nil {
		t.Fatal("Extents(nil) succeeded, want error")
	}

	dir := t.TempDir()

	// Empty file should return nil, nil.
	emptyPath := filepath.Join(dir, "empty.bin")
	ef, err := os.Create(emptyPath)
	if err != nil {
		t.Fatal(err)
	}
	emptyExt, err := apfs.Extents(ef)
	ef.Close()
	if err != nil {
		t.Fatalf("Extents(empty): %v", err)
	}
	if len(emptyExt) != 0 {
		t.Fatalf("Extents(empty) = %v, want empty", emptyExt)
	}

	// Create a 256 KiB file and clone it.
	const totalSize = 256 * 1024
	srcPath := filepath.Join(dir, "src.bin")
	dstPath := filepath.Join(dir, "clone.bin")
	payload := bytes.Repeat([]byte{0x5A, 0xA5, 0xC3, 0x3C}, totalSize/4)
	if err := os.WriteFile(srcPath, payload, 0o644); err != nil {
		t.Fatal(err)
	}

	srcFile, err := os.Open(srcPath)
	if err != nil {
		t.Fatal(err)
	}
	defer srcFile.Close()
	if err := apfs.BarrierSync(srcFile); err != nil {
		t.Fatalf("BarrierSync(src): %v", err)
	}

	if err := apfs.CloneFile(srcPath, dstPath, apfs.WithNoOwnerCopy()); err != nil {
		if errors.Is(err, apfs.ErrUnsupported) {
			t.Skipf("filesystem does not support clonefile: %v", err)
		}
		t.Fatalf("CloneFile: %v", err)
	}

	origExt, err := apfs.Extents(srcFile)
	if err != nil {
		if errors.Is(err, apfs.ErrUnsupported) {
			t.Skipf("filesystem does not support F_LOG2PHYS_EXT: %v", err)
		}
		t.Fatalf("Extents(src): %v", err)
	}
	if len(origExt) == 0 {
		t.Fatal("Extents(src) returned 0 extents for 256 KiB file")
	}

	cloneFile, err := os.OpenFile(dstPath, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer cloneFile.Close()

	cloneExt, err := apfs.Extents(cloneFile)
	if err != nil {
		t.Fatalf("Extents(clone): %v", err)
	}

	sharedBefore := apfs.SharedExtentBytes(origExt, cloneExt)
	if sharedBefore != totalSize {
		t.Fatalf("SharedExtentBytes before mutation = %d, want %d (orig=%+v clone=%+v)", sharedBefore, totalSize, origExt, cloneExt)
	}

	// Mutate a single 4 KiB page at offset 0 of the clone; only that page's
	// allocation unit should diverge on disk.
	page := bytes.Repeat([]byte{0xFF}, 4096)
	if _, err := cloneFile.WriteAt(page, 0); err != nil {
		t.Fatal(err)
	}
	if err := apfs.BarrierSync(cloneFile); err != nil {
		t.Fatalf("BarrierSync(clone): %v", err)
	}

	cloneExtAfter, err := apfs.Extents(cloneFile)
	if err != nil {
		t.Fatalf("Extents(clone after mutation): %v", err)
	}
	sharedAfter := apfs.SharedExtentBytes(origExt, cloneExtAfter)
	if sharedAfter >= totalSize {
		t.Fatalf("SharedExtentBytes after 1-page mutation = %d, want < %d", sharedAfter, totalSize)
	}
	// At most one VM page (up to 16 KiB on Apple Silicon) should have diverged.
	maxDiverged := int64(os.Getpagesize())
	if sharedAfter < totalSize-maxDiverged {
		t.Fatalf("SharedExtentBytes after 1-page mutation = %d, want >= %d (diverged %d bytes)", sharedAfter, totalSize-maxDiverged, totalSize-sharedAfter)
	}
	t.Logf("shared bytes: before=%d after=%d (diverged=%d)", sharedBefore, sharedAfter, totalSize-sharedAfter)
}

func TestSharedExtentBytesCases(t *testing.T) {
	tests := []struct {
		name string
		a, b []apfs.Extent
		want int64
	}{
		{
			name: "empty",
			want: 0,
		},
		{
			name: "disjoint",
			a:    []apfs.Extent{{PhysicalOffset: 0, Length: 4096}},
			b:    []apfs.Extent{{PhysicalOffset: 4096, Length: 4096}},
			want: 0,
		},
		{
			name: "partial overlap unsorted",
			a: []apfs.Extent{
				{PhysicalOffset: 8192, Length: 4096},
				{PhysicalOffset: 0, Length: 4096},
			},
			b: []apfs.Extent{
				{PhysicalOffset: 2048, Length: 8192},
			},
			want: 2048 + 2048,
		},
		{
			name: "overlapping within a and b not double counted",
			a: []apfs.Extent{
				{PhysicalOffset: 1000, Length: 4000},
				{PhysicalOffset: 2000, Length: 4000},
			},
			b: []apfs.Extent{
				{PhysicalOffset: 1500, Length: 3000},
				{PhysicalOffset: 3000, Length: 5000},
			},
			want: 4500, // [1000,6000) intersect [1500,8000) = [1500,6000)
		},
		{
			name: "ignores negative physical offset and non-positive length",
			a: []apfs.Extent{
				{PhysicalOffset: -1, Length: 4096},
				{PhysicalOffset: 100, Length: 0},
				{PhysicalOffset: 200, Length: -10},
				{PhysicalOffset: 4096, Length: 4096},
			},
			b: []apfs.Extent{
				{PhysicalOffset: -1, Length: 4096},
				{PhysicalOffset: 4096, Length: 2048},
			},
			want: 2048,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := apfs.SharedExtentBytes(tc.a, tc.b); got != tc.want {
				t.Fatalf("SharedExtentBytes = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestPunchHole(t *testing.T) {
	if err := apfs.PunchHole(nil, 0, 4096); err == nil {
		t.Fatal("PunchHole(nil) succeeded, want error")
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "sparse.bin")
	const fileSize = 512 * 1024
	const holeOffset = 64 * 1024
	const holeLen = 256 * 1024

	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	if err := apfs.PunchHole(f, -1, 4096); !errors.Is(err, syscall.EINVAL) {
		t.Fatalf("PunchHole(neg offset) = %v, want EINVAL", err)
	}
	if err := apfs.PunchHole(f, 0, -1); !errors.Is(err, syscall.EINVAL) {
		t.Fatalf("PunchHole(neg length) = %v, want EINVAL", err)
	}
	if err := apfs.PunchHole(f, 0, 0); err != nil {
		t.Fatalf("PunchHole(len=0) = %v, want nil", err)
	}

	if _, err := f.Write(bytes.Repeat([]byte{0x77}, fileSize)); err != nil {
		t.Fatal(err)
	}
	if err := apfs.BarrierSync(f); err != nil {
		t.Fatalf("BarrierSync before punch: %v", err)
	}

	var stBefore syscall.Stat_t
	if err := syscall.Fstat(int(f.Fd()), &stBefore); err != nil {
		t.Fatal(err)
	}

	if err := apfs.PunchHole(f, holeOffset, holeLen); err != nil {
		if errors.Is(err, apfs.ErrUnsupported) {
			t.Skipf("filesystem does not support F_PUNCHHOLE: %v", err)
		}
		t.Fatalf("PunchHole: %v", err)
	}
	if err := apfs.BarrierSync(f); err != nil {
		t.Fatalf("BarrierSync after punch: %v", err)
	}

	var stAfter syscall.Stat_t
	if err := syscall.Fstat(int(f.Fd()), &stAfter); err != nil {
		t.Fatal(err)
	}
	if stAfter.Size != fileSize {
		t.Fatalf("file size changed after PunchHole: got %d, want %d", stAfter.Size, fileSize)
	}
	if stAfter.Blocks >= stBefore.Blocks {
		t.Fatalf("allocated blocks did not shrink after PunchHole: before=%d after=%d", stBefore.Blocks, stAfter.Blocks)
	}
	t.Logf("blocks before=%d after=%d (freed %d 512B blocks)", stBefore.Blocks, stAfter.Blocks, stBefore.Blocks-stAfter.Blocks)

	// Punched region must read back as zeros.
	holeBuf := make([]byte, holeLen)
	if _, err := f.ReadAt(holeBuf, holeOffset); err != nil {
		t.Fatal(err)
	}
	for i, b := range holeBuf {
		if b != 0 {
			t.Fatalf("punched byte at offset %d = 0x%02x, want 0", holeOffset+i, b)
		}
	}
}

func TestBarrierSync(t *testing.T) {
	if err := apfs.BarrierSync(nil); err == nil {
		t.Fatal("BarrierSync(nil) succeeded, want error")
	}

	dir := t.TempDir()
	f, err := os.Create(filepath.Join(dir, "barrier.bin"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Write([]byte("barrier-payload")); err != nil {
		f.Close()
		t.Fatal(err)
	}
	if err := apfs.BarrierSync(f); err != nil {
		f.Close()
		t.Fatalf("BarrierSync: %v", err)
	}
	f.Close()

	// Closed file should fail.
	if err := apfs.BarrierSync(f); err == nil {
		t.Fatal("BarrierSync(closed) succeeded, want error")
	}
}

func TestListSnapshots(t *testing.T) {
	snaps, err := apfs.ListSnapshots("/")
	if err != nil {
		if errors.Is(err, apfs.ErrUnsupported) {
			t.Skipf("root volume does not support APFS snapshots: %v", err)
		}
		t.Fatalf("ListSnapshots(\"/\"): %v", err)
	}
	t.Logf("root volume snapshots (%d): %v", len(snaps), snaps)

	// Non-existent path should return ENOENT.
	if _, err := apfs.ListSnapshots("/nonexistent-apfs-mount-path"); !errors.Is(err, syscall.ENOENT) {
		t.Fatalf("ListSnapshots(missing) = %v, want ENOENT", err)
	}
	if err := apfs.CreateSnapshot("/nonexistent-apfs-mount-path", "snap"); !errors.Is(err, syscall.ENOENT) {
		t.Fatalf("CreateSnapshot(missing) = %v, want ENOENT", err)
	}
	if err := apfs.DeleteSnapshot("/nonexistent-apfs-mount-path", "snap"); !errors.Is(err, syscall.ENOENT) {
		t.Fatalf("DeleteSnapshot(missing) = %v, want ENOENT", err)
	}
}
