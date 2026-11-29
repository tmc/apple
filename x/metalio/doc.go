//go:build darwin

// Package metalio provides a zero-cgo wrapper around Metal's asynchronous
// storage I/O APIs ([metal.MTLIOCommandQueue], [metal.MTLIOFileHandle], and
// [metal.MTLIOCommandBuffer]) for streaming data directly from storage into
// GPU-accessible [metal.MTLBuffer] memory.
//
// Construct a [Queue] with [NewQueue] and open files with [OpenFile] (or
// [OpenCompressedFile]), then stream single regions with [Queue.LoadBuffer] or
// multi-tensor batches with [Queue.LoadBatch]:
//
//	dev := metal.MTLCreateSystemDefaultDevice()
//	q, err := metalio.NewQueue(dev, metalio.Options{Label: "weights"})
//	if err != nil {
//		return err
//	}
//	defer q.Close()
//
//	f, err := metalio.OpenFile(dev, "model.bin")
//	if err != nil {
//		return err
//	}
//	defer f.Close()
//
//	buf := dev.NewBufferWithLengthOptions(uint(f.Size()), metal.MTLResourceStorageModeShared)
//	if err := q.LoadBuffer(ctx, f, 0, buf, 0, uint64(f.Size())); err != nil {
//		return err
//	}
//
// The zero values of [Queue] and [File] are not usable; create them with
// [NewQueue] and [OpenFile] and release the underlying Metal handles with Close.
package metalio
