//go:build darwin

// Package metalcache provides a zero-cgo wrapper around Metal's pipeline binary
// caching APIs ([metal.MTLBinaryArchive] and, on Metal 4 devices,
// [metal.MTL4PipelineDataSetSerializer] and [metal.MTL4Archive]).
//
// Cache entries are keyed by [Key], computed by [CacheKey] from the GPU device
// name, macOS build version, SHA-256 of the Metal Shading Language (MSL) source,
// and any specialization constants or compile options. When an on-disk archive
// does not match the requested key or fails to load, [Open] automatically
// invalidates the stale files and starts a fresh archive. Serialization writes
// through a temporary file and atomic rename so concurrent readers never observe
// a partial archive.
//
// Basic usage:
//
//	dev := metal.MTLCreateSystemDefaultDevice()
//	key, err := metalcache.CacheKey(dev, mslSource, metalcache.KeyOptions{Label: "kernels"})
//	if err != nil {
//		return err
//	}
//	arch, err := metalcache.Open(dev, cacheDir, key)
//	if err != nil {
//		return err
//	}
//	defer arch.Close()
//
//	if !arch.Loaded() {
//		if err := arch.AddComputePipeline(desc); err != nil {
//			return err
//		}
//		if err := arch.Serialize(); err != nil {
//			return err
//		}
//	}
//	pso, err := arch.NewComputePipeline(desc)
//
// The zero values of [Archive] and [Metal4Archive] are not usable; create them
// with [Open] or [OpenMetal4] and release the underlying Metal handles with Close.
package metalcache
