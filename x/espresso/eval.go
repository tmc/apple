//go:build darwin

package espresso

import (
	"errors"
	"fmt"
	"time"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/private/espresso"
)

// FrameStorage holds reusable multi-frame storage for batch or repeated evaluation.
type FrameStorage struct {
	storage espresso.EspressoDataFrameStorage
}

// NewFrameStorage creates reusable storage from the given frames.
func NewFrameStorage(frames ...*Frame) *FrameStorage {
	storage := espresso.NewEspressoDataFrameStorage()
	arr := foundation.NewMutableArrayWithCapacity(uint(len(frames)))
	for _, f := range frames {
		arr.AddObject(f.df)
	}
	storage.SetDataFrames(arr)
	return &FrameStorage{storage: storage}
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

// errNetworkByValue is why the evaluation paths fail. Espresso's
// -[EspressoDataFrameExecutor bindInputsFromFrame:toNetwork:], its
// bindOutputs counterpart and -[EspressoDataFrameStorageExecutor
// executeDataFrameStorage:withNetwork:block:] take an espresso_network_t
// -- a plan pointer and a network index, 16 bytes -- by value. The
// bindings passed the EspressoNetwork object pointer in its place, so the
// callee read an object as a plan and took the index from whatever the
// next register held. The generator now withholds those methods.
var errNetworkByValue = errors.New("espresso: executor methods take espresso_network_t by value, which the bindings cannot pass")

// EvalWithStorage executes the network using pre-allocated storage.
//
// It always fails; see errNetworkByValue.
func (n *Network) EvalWithStorage(fs *FrameStorage, opts EvalOptions) error {
	n.mu.Lock()
	defer n.mu.Unlock()

	if n.closed {
		return ErrClosed
	}
	return fmt.Errorf("%w: %w", ErrEval, errNetworkByValue)
}

// EvalWithOptions executes with custom options.
//
// It always fails; see errNetworkByValue.
func (n *Network) EvalWithOptions(f *Frame, opts EvalOptions) error {
	n.mu.Lock()
	defer n.mu.Unlock()

	if n.closed {
		return ErrClosed
	}
	return fmt.Errorf("%w: %w", ErrEval, errNetworkByValue)
}
