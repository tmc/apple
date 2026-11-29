//go:build darwin

package metalio

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objectivec"
)

func releaseObject(obj objectivec.IObject) {
	if obj != nil && obj.GetID() != 0 {
		objectivec.ObjectFromID(obj.GetID()).Release()
	}
}

var (
	// ErrClosed is returned when an operation is attempted on a closed [Queue] or [File].
	ErrClosed = errors.New("metalio: closed")

	// ErrCancelled is wrapped by [StatusError] when an I/O command buffer
	// finishes with [metal.MTLIOStatusCancelled].
	ErrCancelled = errors.New("metalio: command buffer cancelled")
)

// StatusError reports a non-complete [metal.MTLIOStatus] returned by an
// [metal.MTLIOCommandBuffer] after execution finishes.
type StatusError struct {
	Status metal.MTLIOStatus
	Err    error
}

func (e *StatusError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("metalio: command buffer status %s: %v", e.Status, e.Err)
	}
	return fmt.Sprintf("metalio: command buffer status %s", e.Status)
}

func (e *StatusError) Unwrap() error {
	if e.Err != nil {
		return e.Err
	}
	if e.Status == metal.MTLIOStatusCancelled {
		return ErrCancelled
	}
	return nil
}

func (e *StatusError) Is(target error) bool {
	return target == ErrCancelled && e.Status == metal.MTLIOStatusCancelled
}

// Options configures an [MTLIOCommandQueue] created by [NewQueue].
// The zero value selects [metal.MTLIOPriorityHigh],
// [metal.MTLIOCommandQueueTypeConcurrent], and Metal's default buffer and
// in-flight command limits.
type Options struct {
	// Priority sets the queue scheduling priority.
	// Zero is [metal.MTLIOPriorityHigh].
	Priority metal.MTLIOPriority

	// Type selects concurrent or serial command execution.
	// Zero is [metal.MTLIOCommandQueueTypeConcurrent].
	Type metal.MTLIOCommandQueueType

	// MaxCommandBufferCount limits outstanding command buffers on the queue.
	// Zero uses Metal's default.
	MaxCommandBufferCount uint

	// MaxCommandsInFlight limits concurrent I/O commands executed by the queue.
	// Zero lets Metal choose based on available memory.
	MaxCommandsInFlight uint

	// Label is an optional debug label attached to the queue.
	Label string
}

// Queue manages a Metal [metal.MTLIOCommandQueue] for streaming file regions
// into GPU buffers. A Queue is safe for concurrent use by multiple goroutines.
type Queue struct {
	mu     sync.RWMutex
	queue  metal.MTLIOCommandQueue
	closed bool
}

// NewQueue creates an [MTLIOCommandQueue] on dev using opts.
func NewQueue(dev metal.MTLDevice, opts Options) (*Queue, error) {
	if dev == nil || dev.GetID() == 0 {
		return nil, errors.New("metalio: nil device")
	}

	desc := metal.NewMTLIOCommandQueueDescriptor()
	if desc.GetID() == 0 {
		return nil, errors.New("metalio: create MTLIOCommandQueueDescriptor failed")
	}
	defer desc.Release()

	desc.SetPriority(opts.Priority)
	desc.SetType(opts.Type)
	if opts.MaxCommandBufferCount > 0 {
		desc.SetMaxCommandBufferCount(opts.MaxCommandBufferCount)
	}
	if opts.MaxCommandsInFlight > 0 {
		desc.SetMaxCommandsInFlight(opts.MaxCommandsInFlight)
	}

	q, err := dev.NewIOCommandQueueWithDescriptorError(desc)
	if err != nil {
		return nil, fmt.Errorf("metalio: create IO command queue: %w", err)
	}
	if q == nil || q.GetID() == 0 {
		return nil, errors.New("metalio: create IO command queue returned nil")
	}
	if opts.Label != "" {
		q.SetLabel(opts.Label)
	}

	return &Queue{queue: q}, nil
}

// Raw returns the underlying [metal.MTLIOCommandQueue], or nil if closed.
func (q *Queue) Raw() metal.MTLIOCommandQueue {
	if q == nil {
		return nil
	}
	q.mu.RLock()
	defer q.mu.RUnlock()
	if q.closed {
		return nil
	}
	return q.queue
}

// EnqueueBarrier appends a queue-level barrier so subsequent command buffers
// wait for all previously submitted command buffers to finish.
func (q *Queue) EnqueueBarrier() error {
	if q == nil {
		return ErrClosed
	}
	q.mu.RLock()
	defer q.mu.RUnlock()
	if q.closed || q.queue == nil {
		return ErrClosed
	}
	q.queue.EnqueueBarrier()
	return nil
}

// Close releases the underlying [metal.MTLIOCommandQueue]. Close is idempotent.
func (q *Queue) Close() error {
	if q == nil {
		return nil
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.closed {
		return nil
	}
	q.closed = true
	if q.queue != nil {
		releaseObject(q.queue)
		q.queue = nil
	}
	return nil
}

// File wraps an [metal.MTLIOFileHandle] opened on a Metal device.
// A File is safe for concurrent read operations by multiple goroutines.
type File struct {
	mu     sync.RWMutex
	handle metal.MTLIOFileHandle
	path   string
	size   int64
	closed bool
}

// OpenFile opens an uncompressed file at path for Metal I/O on dev.
func OpenFile(dev metal.MTLDevice, path string) (*File, error) {
	return openFile(dev, path, false, 0)
}

// OpenCompressedFile opens a compressed file at path for Metal I/O on dev
// using the given [metal.MTLIOCompressionMethod].
func OpenCompressedFile(dev metal.MTLDevice, path string, method metal.MTLIOCompressionMethod) (*File, error) {
	return openFile(dev, path, true, method)
}

func openFile(dev metal.MTLDevice, path string, compressed bool, method metal.MTLIOCompressionMethod) (*File, error) {
	if dev == nil || dev.GetID() == 0 {
		return nil, errors.New("metalio: nil device")
	}
	if path == "" {
		return nil, errors.New("metalio: empty file path")
	}
	fi, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("metalio: stat %q: %w", path, err)
	}
	if fi.IsDir() {
		return nil, fmt.Errorf("metalio: %q is a directory", path)
	}
	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("metalio: resolve path %q: %w", path, err)
	}

	u := foundation.NewURLFileURLWithPath(absPath)
	if u.GetID() == 0 {
		return nil, fmt.Errorf("metalio: create file URL for %q failed", absPath)
	}
	defer u.Release()

	var h metal.MTLIOFileHandle
	if compressed {
		h, err = dev.NewIOFileHandleWithURLCompressionMethodError(u, method)
	} else {
		h, err = dev.NewIOFileHandleWithURLError(u)
	}
	if err != nil {
		return nil, fmt.Errorf("metalio: open %q: %w", absPath, err)
	}
	if h == nil || h.GetID() == 0 {
		return nil, fmt.Errorf("metalio: open %q returned nil handle", absPath)
	}

	return &File{
		handle: h,
		path:   absPath,
		size:   fi.Size(),
	}, nil
}

// Path returns the resolved absolute path of the file.
func (f *File) Path() string {
	if f == nil {
		return ""
	}
	return f.path
}

// Size returns the file size in bytes observed when the file was opened.
func (f *File) Size() int64 {
	if f == nil {
		return 0
	}
	return f.size
}

// SetLabel sets the optional debug label on the underlying [metal.MTLIOFileHandle].
func (f *File) SetLabel(label string) {
	if f == nil {
		return
	}
	f.mu.RLock()
	defer f.mu.RUnlock()
	if !f.closed && f.handle != nil && f.handle.GetID() != 0 {
		f.handle.SetLabel(label)
	}
}

// Raw returns the underlying [metal.MTLIOFileHandle], or nil if closed.
func (f *File) Raw() metal.MTLIOFileHandle {
	if f == nil {
		return nil
	}
	f.mu.RLock()
	defer f.mu.RUnlock()
	if f.closed {
		return nil
	}
	return f.handle
}

// Close releases the underlying [metal.MTLIOFileHandle]. Close is idempotent.
func (f *File) Close() error {
	if f == nil {
		return nil
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.closed {
		return nil
	}
	f.closed = true
	if f.handle != nil {
		releaseObject(f.handle)
		f.handle = nil
	}
	return nil
}

// LoadRequest describes a single file-to-buffer copy encoded into an
// [metal.MTLIOCommandBuffer] by [Queue.LoadBatch].
type LoadRequest struct {
	// File is the open source file handle.
	File *File

	// FileOffset is the byte offset in File to read from.
	FileOffset uint64

	// Buffer is the destination Metal buffer.
	Buffer metal.MTLBuffer

	// BufferOffset is the byte offset in Buffer to write into.
	BufferOffset uint64

	// Size is the number of bytes to copy. A zero size is a no-op.
	Size uint64

	// BarrierAfter encodes an intra-command-buffer barrier after this load so
	// subsequent commands in the same batch wait for it to complete.
	BarrierAfter bool
}

// LoadBuffer streams size bytes from file starting at fileOffset into dstBuf
// starting at dstOffset and waits until the transfer completes.
func (q *Queue) LoadBuffer(ctx context.Context, file *File, fileOffset uint64, dstBuf metal.MTLBuffer, dstOffset uint64, size uint64) error {
	return q.LoadBatch(ctx, []LoadRequest{{
		File:         file,
		FileOffset:   fileOffset,
		Buffer:       dstBuf,
		BufferOffset: dstOffset,
		Size:         size,
	}})
}

// LoadBatch encodes all reqs into a single [metal.MTLIOCommandBuffer], commits
// it, and waits until completion. If ctx is canceled before completion,
// LoadBatch requests cancellation via TryCancel and returns either ctx.Err()
// or a [*StatusError].
func (q *Queue) LoadBatch(ctx context.Context, reqs []LoadRequest) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("metalio: load batch: %w", err)
	}
	if q == nil {
		return ErrClosed
	}

	q.mu.RLock()
	defer q.mu.RUnlock()
	if q.closed || q.queue == nil || q.queue.GetID() == 0 {
		return ErrClosed
	}
	if len(reqs) == 0 {
		return nil
	}

	type resolvedReq struct {
		handle       metal.MTLIOFileHandle
		fileOffset   uint
		buf          metal.MTLBuffer
		bufOffset    uint
		size         uint
		barrierAfter bool
	}

	resolved := make([]resolvedReq, 0, len(reqs))
	// Acquire read locks on each distinct File for the duration of the command
	// buffer so a concurrent File.Close cannot release the handle mid-transfer.
	lockedFiles := make([]*File, 0, len(reqs))
	seen := make(map[*File]struct{}, len(reqs))
	defer func() {
		for _, f := range lockedFiles {
			f.mu.RUnlock()
		}
	}()

	for i, req := range reqs {
		if req.File == nil {
			return fmt.Errorf("metalio: request %d: nil file", i)
		}
		if _, ok := seen[req.File]; !ok {
			req.File.mu.RLock()
			lockedFiles = append(lockedFiles, req.File)
			seen[req.File] = struct{}{}
		}
		if req.File.closed || req.File.handle == nil || req.File.handle.GetID() == 0 {
			return fmt.Errorf("metalio: request %d: %w", i, ErrClosed)
		}
		if req.Buffer == nil || req.Buffer.GetID() == 0 {
			return fmt.Errorf("metalio: request %d: nil buffer", i)
		}
		bufLen := uint64(req.Buffer.Length())
		if req.BufferOffset > bufLen || req.Size > bufLen-req.BufferOffset {
			return fmt.Errorf("metalio: request %d: buffer range [%d, %d) exceeds buffer length %d",
				i, req.BufferOffset, req.BufferOffset+req.Size, bufLen)
		}
		if req.Size == 0 {
			continue
		}
		resolved = append(resolved, resolvedReq{
			handle:       req.File.handle,
			fileOffset:   uint(req.FileOffset),
			buf:          req.Buffer,
			bufOffset:    uint(req.BufferOffset),
			size:         uint(req.Size),
			barrierAfter: req.BarrierAfter,
		})
	}

	if len(resolved) == 0 {
		return nil
	}

	cb := q.queue.CommandBuffer()
	if cb == nil || cb.GetID() == 0 {
		return errors.New("metalio: create IO command buffer failed")
	}

	for _, r := range resolved {
		cb.LoadBufferOffsetSizeSourceHandleSourceHandleOffset(
			r.buf,
			r.bufOffset,
			r.size,
			r.handle,
			r.fileOffset,
		)
		if r.barrierAfter {
			cb.AddBarrier()
		}
	}

	var stopCancel func() bool
	if ctx.Done() != nil {
		stopCancel = context.AfterFunc(ctx, func() {
			cb.TryCancel()
		})
	}

	cb.Commit()
	cb.WaitUntilCompleted()

	if stopCancel != nil {
		stopCancel()
	}

	status := cb.Status()
	if status == metal.MTLIOStatusComplete {
		return nil
	}

	var detail error
	if nsErr := cb.Error(); nsErr.GetID() != 0 {
		detail = fmt.Errorf("%s (%d): %s", nsErr.Domain(), nsErr.Code(), nsErr.LocalizedDescription())
	} else if status == metal.MTLIOStatusCancelled && ctx.Err() != nil {
		detail = ctx.Err()
	}
	return &StatusError{
		Status: status,
		Err:    detail,
	}
}
