//go:build darwin

package espresso

import (
	"context"
	"fmt"
	"time"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/private/espresso"
)

// FrameStorage holds reusable multi-frame storage for batch or repeated evaluation.
type FrameStorage struct {
	storage espresso.EspressoDataFrameStorage
	frames  []*Frame
}

// NewFrameStorage creates reusable storage from the given frames.
func NewFrameStorage(frames ...*Frame) *FrameStorage {
	storage := espresso.NewEspressoDataFrameStorage()
	arr := foundation.NewMutableArrayWithCapacity(uint(len(frames)))
	for _, f := range frames {
		arr.AddObject(f.df)
	}
	storage.SetDataFrames(arr)
	copied := make([]*Frame, len(frames))
	copy(copied, frames)
	return &FrameStorage{storage: storage, frames: copied}
}

// Eval executes the network on the given frame synchronously.
// Inputs are bound from the frame, execution runs, and outputs are written back.
func (n *Network) Eval(f *Frame) error {
	return n.EvalWithOptions(f, EvalOptions{})
}

// EvalOptions configures execution behavior.
type EvalOptions struct {
	UseCVPixelBuffers bool          // use CoreVideo pixel buffers for I/O
	Timeout           time.Duration // execution timeout (0 = 30s default)
}

// EvalAsync executes the network asynchronously and returns a channel
// that receives the error (or nil) when execution completes.
func (n *Network) EvalAsync(f *Frame) <-chan error {
	ch := make(chan error, 1)
	go func() {
		ch <- n.Eval(f)
	}()
	return ch
}

// EvalAsyncWithCallback executes the network asynchronously and calls fn
// with the result when execution completes.
//
// Note: This uses a goroutine internally because the underlying ObjC
// completion block binding cleans up the block pointer on return,
// making a true async block callback unsafe. The goroutine runs the
// synchronous eval path and calls fn when done.
func (n *Network) EvalAsyncWithCallback(f *Frame, fn func(error)) {
	go func() {
		fn(n.Eval(f))
	}()
}

// EvalWithStorage executes the network using pre-allocated storage.
// Each frame in the storage has its inputs bound before execution and
// outputs bound after execution.
func (n *Network) EvalWithStorage(fs *FrameStorage, opts EvalOptions) error {
	n.mu.Lock()
	defer n.mu.Unlock()

	if n.closed {
		return ErrClosed
	}

	if n.plan != nil && n.pnet != nil {
		for i, f := range fs.frames {
			if f == nil {
				continue
			}
			if err := n.evalFramePlanLocked(f); err != nil {
				return fmt.Errorf("frame %d: %w", i, err)
			}
		}
		return nil
	}

	if opts.UseCVPixelBuffers {
		n.binder.SetUse_cvpixelbuffer(1)
	}
	net := n.cnet
	if net.Field0 == 0 {
		return fmt.Errorf("%w: network has no C plan handle (use OpenPlan)", ErrEval)
	}

	// Bind inputs for each frame in storage.
	nFrames := fs.storage.NumberOfDataFrames()
	for i := range nFrames {
		obj := fs.storage.DataFrameAtIndex(i)
		if obj == nil || obj.GetID() == 0 {
			continue
		}
		df := espresso.EspressoDataFrameFromID(obj.GetID())
		rc := n.binder.BindInputsFromFrameToNetwork(df, net)
		if rc != 0 {
			return fmt.Errorf("%w: bind returned %d for frame %d", ErrBindInput, rc, i)
		}
	}

	timeout := opts.Timeout
	if timeout == 0 {
		timeout = 30 * time.Second
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	err := n.storExec.ExecuteDataFrameStorageWithNetworkBlockSync(ctx, fs.storage, net)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrEval, err)
	}

	// Bind outputs for each frame in storage.
	for i := range nFrames {
		obj := fs.storage.DataFrameAtIndex(i)
		if obj == nil || obj.GetID() == 0 {
			continue
		}
		df := espresso.EspressoDataFrameFromID(obj.GetID())
		rc := n.binder.BindOutputsFromFrameToNetwork(df, net)
		if rc != 0 {
			return fmt.Errorf("%w: bind returned %d for frame %d", ErrBindOutput, rc, i)
		}
	}

	return nil
}

// EvalWithOptions executes with custom options.
func (n *Network) EvalWithOptions(f *Frame, opts EvalOptions) error {
	n.mu.Lock()
	defer n.mu.Unlock()

	if n.closed {
		return ErrClosed
	}

	if n.plan != nil && n.pnet != nil {
		return n.evalFramePlanLocked(f)
	}

	if opts.UseCVPixelBuffers {
		n.binder.SetUse_cvpixelbuffer(1)
	}
	net := n.cnet
	if net.Field0 == 0 {
		return fmt.Errorf("%w: network has no C plan handle (use OpenPlan)", ErrEval)
	}

	// Bind inputs from frame to network.
	rc := n.binder.BindInputsFromFrameToNetwork(f.df, net)
	if rc != 0 {
		return fmt.Errorf("%w: bind returned %d", ErrBindInput, rc)
	}

	// Create a single-frame storage for the storage executor.
	storage := espresso.NewEspressoDataFrameStorage()
	defer objc.Send[struct{}](storage.GetID(), objc.Sel("release"))
	// NewArrayWithObject wraps +[NSArray arrayWithObject:], which returns an
	// autoreleased (+0) array; do not release it.
	frames := foundation.NewArrayWithObject(f.df)
	storage.SetDataFrames(frames)

	// Execute with timeout.
	timeout := opts.Timeout
	if timeout == 0 {
		timeout = 30 * time.Second
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	err := n.storExec.ExecuteDataFrameStorageWithNetworkBlockSync(ctx, storage, net)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrEval, err)
	}

	// Bind outputs from frame to network after execution.
	rc = n.binder.BindOutputsFromFrameToNetwork(f.df, net)
	if rc != 0 {
		return fmt.Errorf("%w: bind returned %d", ErrBindOutput, rc)
	}

	return nil
}

// evalFramePlanLocked executes f against n.plan / n.pnet using the Espresso C
// buffer binding API, copying input attachments into bound input buffers,
// running Plan.ExecuteSync, and populating output attachments on f.
func (n *Network) evalFramePlanLocked(f *Frame) error {
	if f == nil {
		return fmt.Errorf("%w: nil frame", ErrEval)
	}

	// Bind and copy inputs from frame.
	for _, name := range f.InputNames() {
		key := objectivec.Object{ID: objc.String(name)}
		att := f.df.GetInputAttachment(key)
		if att == nil || att.GetID() == 0 {
			continue
		}
		dfa := espresso.EspressoDataFrameAttachmentFromID(att.GetID())
		ptr := dfa.RawPointer()
		size := int(dfa.Size())
		if ptr == nil || size <= 0 {
			return fmt.Errorf("%w: input %q has no data", ErrBindInput, name)
		}

		inBuf, err := n.pnet.BindInputBuffer(name)
		if err != nil {
			return err
		}
		dst := inBuf.Bytes()
		if len(dst) < size {
			return fmt.Errorf("%w: input %q size %d exceeds buffer size %d", ErrBindInput, name, size, len(dst))
		}
		copy(dst, unsafe.Slice((*byte)(ptr), size))
	}

	// Bind outputs: honor any pre-attached outputs on the frame first, then
	// bind terminal outputs discovered from the network IR.
	type boundOutput struct {
		name        string
		buf         *Buffer
		preAttached bool
	}
	seen := make(map[string]bool)
	var outputs []boundOutput

	for _, name := range f.OutputNames() {
		if seen[name] {
			continue
		}
		outBuf, err := n.pnet.BindOutputBuffer(name)
		if err != nil {
			return err
		}
		seen[name] = true
		outputs = append(outputs, boundOutput{name: name, buf: outBuf, preAttached: true})
	}
	for _, name := range n.outputNames() {
		if seen[name] {
			continue
		}
		outBuf, err := n.pnet.BindOutputBuffer(name)
		if err != nil {
			continue
		}
		seen[name] = true
		outputs = append(outputs, boundOutput{name: name, buf: outBuf})
	}

	if err := n.plan.ExecuteSync(); err != nil {
		return err
	}

	// Copy results back into the frame's output attachments.
	for _, o := range outputs {
		src := o.buf.Bytes()
		if len(src) == 0 {
			continue
		}
		if o.preAttached {
			key := objectivec.Object{ID: objc.String(o.name)}
			att := f.df.GetOutputAttachment(key)
			if att != nil && att.GetID() != 0 {
				dfa := espresso.EspressoDataFrameAttachmentFromID(att.GetID())
				if ptr := dfa.RawPointer(); ptr != nil && int(dfa.Size()) >= len(src) {
					copy(unsafe.Slice((*byte)(ptr), len(src)), src)
					continue
				}
			}
		}
		copied := make([]byte, len(src))
		copy(copied, src)
		f.setOutputBytes(o.name, copied)
	}
	return nil
}
