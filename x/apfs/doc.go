//go:build darwin

// Package apfs provides zero-cgo Darwin APFS copy-on-write cloning,
// buffer-cache fcntl controls, and virtual-memory madvise helpers for
// checkpointing and unified-memory weight streaming.
//
// [CloneFile] wraps Darwin's clonefile(2) system call to create instant
// copy-on-write file clones on APFS volumes, returning an error wrapping
// [ErrUnsupported] when the underlying filesystem does not support cloning.
//
// [SetNoCache], [SetReadAhead], and [FullSync] control Darwin's F_NOCACHE,
// F_RDAHEAD, and F_FULLFSYNC file-descriptor options without cgo.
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
