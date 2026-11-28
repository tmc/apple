//go:build darwin

// Package apfs provides zero-cgo Darwin APFS primitives for copy-on-write
// cloning, physical extent inspection, sparse hole punching, volume snapshots,
// buffer-cache fcntl controls, and virtual-memory madvise helpers.
//
// [CloneFile] wraps Darwin's clonefile(2) system call to create instant
// copy-on-write clones of files and entire directory trees atomically on APFS
// volumes, returning an error wrapping [ErrUnsupported] when the underlying
// filesystem does not support cloning.
//
// [Extents] inspects physical disk allocations via F_LOG2PHYS_EXT and
// [SharedExtentBytes] measures physical bytes shared between two extent lists.
//
// [PunchHole] deallocates byte ranges inside a file via F_PUNCHHOLE without
// changing its logical size.
//
// [ListSnapshots], [CreateSnapshot], and [DeleteSnapshot] manage APFS volume
// snapshots via fs_snapshot_list(2), fs_snapshot_create(2), and
// fs_snapshot_delete(2).
//
// [SetNoCache], [SetReadAhead], [FullSync], and [BarrierSync] control Darwin's
// F_NOCACHE, F_RDAHEAD, F_FULLFSYNC, and F_BARRIERFSYNC file-descriptor
// options without cgo.
//
// [Madvise] wraps madvise(2) with Darwin-specific hints including
// [FreeReusable] (MADV_FREE_REUSABLE) and [FreeReuse] (MADV_FREE_REUSE).
//
// [OpenMapped] combines mmap(2) with optional F_NOCACHE, F_RDAHEAD, and
// madvise(2) controls for streaming large read-only or writable files.
//
// Basic usage:
//
//	if err := apfs.CloneFile("weights.safetensors", "checkpoint.safetensors"); err != nil {
//		log.Fatal(err)
//	}
//
//	mf, err := apfs.OpenMapped("weights.safetensors", apfs.MapOptions{
//		NoCache: true,
//		Advice:  apfs.Sequential,
//	})
//	if err != nil {
//		log.Fatal(err)
//	}
//	defer mf.Close()
package apfs
