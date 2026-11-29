//go:build darwin

package metal4

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
	"time"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/metal"
)

// ErrToolNotFound is returned by [BuildMLPackage] when Xcode's
// metal-package-builder utility is not installed (for example, when the
// optional MetalToolchain component has not been downloaded).
var ErrToolNotFound = errors.New("metal4: metal-package-builder not found (install with: xcodebuild -downloadComponent MetalToolchain)")

// MLBinding describes an input or output tensor binding reported by
// [metal.MTL4MachineLearningPipelineReflection].
type MLBinding struct {
	Name   string
	Index  uint
	Access metal.MTLBindingAccess
	DType  metal.MTLTensorDataType
	// Shape is the logical row-major shape (outermost dimension first).
	Shape []int
}

// MLPipelineOptions configures compilation of an [MLPipeline].
type MLPipelineOptions struct {
	// FunctionName names the ML entry-point function inside the Metal library.
	// Empty defaults to the first function reported by the library, or "main".
	FunctionName string

	// InputShapes optionally specifies concrete logical row-major shapes
	// (outermost dimension first) for dynamic input tensors, keyed by buffer
	// binding index.
	InputShapes map[int][]int

	// Label assigns an optional Metal debug label to the pipeline and its
	// intermediates heap.
	Label string
}

// MLPipeline wraps a compiled [metal.MTL4MachineLearningPipelineState], its
// intermediates [metal.MTLHeap], and its reflected tensor bindings.
//
// Call [MLPipeline.Close] when finished to remove the pipeline and heap from
// the owning [CommandContext]'s residency set.
type MLPipeline struct {
	ctx      *CommandContext
	state    metal.MTL4MachineLearningPipelineState
	heap     metal.MTLHeap
	heapSize uint
	bindings []MLBinding
	closed   bool
}

// BuildMLPackage converts a Core ML model package (.mlpackage) into a Metal 4
// machine learning package (.mtlpackage) using Xcode's metal-package-builder.
//
// It searches the active xcrun toolchain first, then falls back to
// /Applications/Xcode.app and /Applications/Xcode-beta.app. If
// metal-package-builder is not installed in any developer directory, it
// returns [ErrToolNotFound].
//
// On macOS 26.6.2+, [metal.MTLDevice.NewLibraryWithURLError] loads .mtlpackage
// directories produced by metal-package-builder (containing
// library.mpsgraphpackage and manifest.json); it rejects raw .mlpackage and
// .mlmodelc directories.
func BuildMLPackage(mlpackagePath, mtlpackagePath string) error {
	if mlpackagePath == "" {
		return errors.New("metal4: empty mlpackage path")
	}
	if mtlpackagePath == "" {
		return errors.New("metal4: empty mtlpackage path")
	}
	tool, devDir, err := findMetalPackageBuilder()
	if err != nil {
		return err
	}
	cmd := exec.Command(tool, "-ml", mlpackagePath, "-o", mtlpackagePath)
	if devDir != "" {
		cmd.Env = withDeveloperDir(os.Environ(), devDir)
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg != "" {
			return fmt.Errorf("metal4: metal-package-builder: %w: %s", err, msg)
		}
		return fmt.Errorf("metal4: metal-package-builder: %w", err)
	}
	return nil
}

func findMetalPackageBuilder() (tool, devDir string, err error) {
	if _, err := exec.LookPath("xcrun"); err != nil {
		return "", "", ErrToolNotFound
	}
	devDirs := []string{
		"",
		"/Applications/Xcode.app/Contents/Developer",
		"/Applications/Xcode-beta.app/Contents/Developer",
	}
	for _, dir := range devDirs {
		if dir != "" {
			if _, statErr := os.Stat(dir); statErr != nil {
				continue
			}
		}
		cmd := exec.Command("xcrun", "--find", "metal-package-builder")
		if dir != "" {
			cmd.Env = withDeveloperDir(os.Environ(), dir)
		}
		out, findErr := cmd.Output()
		if findErr != nil {
			continue
		}
		if p := strings.TrimSpace(string(out)); p != "" {
			return p, dir, nil
		}
	}
	return "", "", ErrToolNotFound
}

func withDeveloperDir(env []string, dir string) []string {
	out := make([]string, 0, len(env)+1)
	for _, kv := range env {
		if !strings.HasPrefix(kv, "DEVELOPER_DIR=") {
			out = append(out, kv)
		}
	}
	return append(out, "DEVELOPER_DIR="+dir)
}

// NewMLPipelineFromURL loads a Metal ML library from path (typically a
// .mtlpackage directory built by [BuildMLPackage]) and compiles an [MLPipeline].
func (c *CommandContext) NewMLPipelineFromURL(path string, opts MLPipelineOptions) (*MLPipeline, error) {
	if c == nil || c.closed {
		return nil, ErrClosed
	}
	if path == "" {
		return nil, errors.New("metal4: empty ML package path")
	}
	u := foundation.NewNSURLFileURLWithPath(path)
	if u.GetID() == 0 {
		return nil, fmt.Errorf("metal4: invalid file URL %q", path)
	}
	lib, err := c.device.NewLibraryWithURLError(u)
	if err != nil {
		return nil, fmt.Errorf("metal4: load ML library %q: %w", path, err)
	}
	if lib == nil || lib.GetID() == 0 {
		return nil, fmt.Errorf("metal4: load ML library %q returned nil", path)
	}
	return c.NewMLPipeline(lib, opts)
}

// NewMLPipeline compiles a machine learning pipeline state from lib using the
// context's [metal.MTL4Compiler], allocates an intermediates [metal.MTLHeap]
// sized to [metal.MTL4MachineLearningPipelineState.IntermediatesHeapSize], and
// registers both in the context's residency set.
func (c *CommandContext) NewMLPipeline(lib metal.MTLLibrary, opts MLPipelineOptions) (*MLPipeline, error) {
	if c == nil || c.closed {
		return nil, ErrClosed
	}
	if lib == nil || lib.GetID() == 0 {
		return nil, errors.New("metal4: nil library")
	}

	fnName := opts.FunctionName
	if fnName == "" {
		if names := lib.FunctionNames(); len(names) > 0 {
			fnName = names[0]
		} else {
			fnName = "main"
		}
	}

	fnDesc := metal.NewMTL4LibraryFunctionDescriptor()
	if fnDesc.GetID() == 0 {
		return nil, errors.New("metal4: create MTL4LibraryFunctionDescriptor failed")
	}
	fnDesc.SetLibrary(lib)
	fnDesc.SetName(fnName)

	mlDesc := metal.NewMTL4MachineLearningPipelineDescriptor()
	if mlDesc.GetID() == 0 {
		return nil, errors.New("metal4: create MTL4MachineLearningPipelineDescriptor failed")
	}
	mlDesc.SetMachineLearningFunctionDescriptor(fnDesc)
	if opts.Label != "" {
		mlDesc.SetLabel(opts.Label)
	}

	pOpts := metal.NewMTL4PipelineOptions()
	if pOpts.GetID() != 0 {
		pOpts.SetShaderReflection(metal.MTL4ShaderReflectionBindingInfo)
		mlDesc.SetOptions(pOpts)
	}

	for idx, shape := range opts.InputShapes {
		if idx < 0 {
			return nil, fmt.Errorf("metal4: negative input buffer index %d", idx)
		}
		ext, err := makeMetalExtents(shape)
		if err != nil {
			return nil, fmt.Errorf("metal4: input shape at index %d: %w", idx, err)
		}
		mlDesc.SetInputDimensionsAtBufferIndex(ext, idx)
	}

	state, err := c.compiler.NewMachineLearningPipelineStateWithDescriptorError(mlDesc)
	if err != nil {
		return nil, fmt.Errorf("metal4: compile ML pipeline %q: %w", fnName, err)
	}
	if state == nil || state.GetID() == 0 {
		return nil, fmt.Errorf("metal4: compile ML pipeline %q returned nil", fnName)
	}

	reqHeapSize := state.IntermediatesHeapSize()
	allocHeapSize := reqHeapSize
	if allocHeapSize < 4096 {
		allocHeapSize = 4096
	}
	hDesc := metal.NewMTLHeapDescriptor()
	if hDesc.GetID() == 0 {
		return nil, errors.New("metal4: create MTLHeapDescriptor failed")
	}
	hDesc.SetSize(allocHeapSize)
	hDesc.SetStorageMode(metal.MTLStorageModePrivate)
	hDesc.SetType(metal.MTLHeapTypeAutomatic)
	heap := c.device.NewHeapWithDescriptor(hDesc)
	if heap == nil || heap.GetID() == 0 {
		return nil, fmt.Errorf("metal4: allocate ML intermediates heap (%d bytes) failed", allocHeapSize)
	}
	if opts.Label != "" {
		heap.SetLabel(opts.Label + "-intermediates")
	}

	if err := c.AddAllocations(state, heap); err != nil {
		return nil, err
	}

	var bindings []MLBinding
	if refl := state.Reflection(); refl != nil && refl.GetID() != 0 {
		rawBindings := refl.Bindings()
		bindings = make([]MLBinding, 0, len(rawBindings))
		for _, b := range rawBindings {
			if b == nil || b.GetID() == 0 {
				continue
			}
			tb := metal.MTLTensorBindingObjectFromID(b.GetID())
			bindings = append(bindings, MLBinding{
				Name:   tb.Name(),
				Index:  tb.Index(),
				Access: tb.Access(),
				DType:  tb.TensorDataType(),
				Shape:  extentsToLogicalShape(tb.Dimensions()),
			})
		}
	}

	return &MLPipeline{
		ctx:      c,
		state:    state,
		heap:     heap,
		heapSize: reqHeapSize,
		bindings: bindings,
	}, nil
}

// State returns the underlying [metal.MTL4MachineLearningPipelineState].
func (p *MLPipeline) State() metal.MTL4MachineLearningPipelineState {
	if p == nil {
		return nil
	}
	return p.state
}

// IntermediatesHeap returns the [metal.MTLHeap] allocated for network
// intermediates.
func (p *MLPipeline) IntermediatesHeap() metal.MTLHeap {
	if p == nil {
		return nil
	}
	return p.heap
}

// IntermediatesHeapSize returns the minimum intermediates heap size in bytes
// reported by the compiled pipeline state.
func (p *MLPipeline) IntermediatesHeapSize() uint {
	if p == nil {
		return 0
	}
	return p.heapSize
}

// Bindings returns a copy of the reflected tensor bindings for the pipeline.
func (p *MLPipeline) Bindings() []MLBinding {
	if p == nil || len(p.bindings) == 0 {
		return nil
	}
	out := make([]MLBinding, len(p.bindings))
	for i, b := range p.bindings {
		b.Shape = slices.Clone(b.Shape)
		out[i] = b
	}
	return out
}

// NewArgumentTable creates an [metal.MTL4ArgumentTable] and binds each tensor's
// GPU resource ID at its slice index (0, 1, ...).
func (p *MLPipeline) NewArgumentTable(label string, tensors ...*Tensor) (metal.MTL4ArgumentTable, error) {
	if p == nil || p.closed {
		return nil, ErrClosed
	}
	byIdx := make(map[uint]*Tensor, len(tensors))
	for i, t := range tensors {
		byIdx[uint(i)] = t
	}
	return p.NewArgumentTableByIndex(label, byIdx)
}

// NewArgumentTableByIndex creates an [metal.MTL4ArgumentTable] and binds each
// tensor's GPU resource ID at its specified buffer binding index.
func (p *MLPipeline) NewArgumentTableByIndex(label string, bindings map[uint]*Tensor) (metal.MTL4ArgumentTable, error) {
	if p == nil || p.closed || p.ctx == nil || p.ctx.closed {
		return nil, ErrClosed
	}
	var maxIdx uint
	for idx, t := range bindings {
		if t == nil || t.closed || t.raw == nil || t.raw.GetID() == 0 {
			return nil, fmt.Errorf("metal4: ML argument table %q: invalid tensor at index %d", label, idx)
		}
		if idx+1 > maxIdx {
			maxIdx = idx + 1
		}
	}
	if maxIdx == 0 {
		maxIdx = 1
	}

	atDesc := metal.NewMTL4ArgumentTableDescriptor()
	if atDesc.GetID() == 0 {
		return nil, errors.New("metal4: create MTL4ArgumentTableDescriptor failed")
	}
	atDesc.SetMaxBufferBindCount(maxIdx)
	if label != "" {
		atDesc.SetLabel(label)
	}
	table, err := p.ctx.device.NewArgumentTableWithDescriptorError(atDesc)
	if err != nil {
		return nil, fmt.Errorf("metal4: create ML argument table %q: %w", label, err)
	}
	if table == nil || table.GetID() == 0 {
		return nil, fmt.Errorf("metal4: create ML argument table %q returned nil", label)
	}
	for idx, t := range bindings {
		table.SetResourceAtBufferIndex(t.ResourceID(), idx)
	}
	return table, nil
}

// Close removes the pipeline state and intermediates heap from the owning
// [CommandContext]'s residency set. Close is idempotent and safe on nil.
func (p *MLPipeline) Close() error {
	if p == nil || p.closed {
		return nil
	}
	p.closed = true
	if p.ctx == nil || p.ctx.closed {
		return nil
	}
	return p.ctx.RemoveAllocations(p.state, p.heap)
}

// MLEncoder wraps an [metal.MTL4MachineLearningCommandEncoder] for encoding
// machine learning network dispatches into a [Slot]'s command buffer.
type MLEncoder struct {
	raw   metal.MTL4MachineLearningCommandEncoder
	ended bool
}

// NewMLEncoder begins a machine learning pass on the slot's command buffer.
// Call [Slot.Begin] before NewMLEncoder and [MLEncoder.End] before [Slot.End].
func (s *Slot) NewMLEncoder() (*MLEncoder, error) {
	if s == nil || s.CommandBuffer == nil || s.CommandBuffer.GetID() == 0 {
		return nil, errors.New("metal4: invalid slot")
	}
	raw := s.CommandBuffer.MachineLearningCommandEncoder()
	if raw == nil || raw.GetID() == 0 {
		return nil, errors.New("metal4: create MTL4MachineLearningCommandEncoder failed")
	}
	return &MLEncoder{raw: raw}, nil
}

// Raw returns the underlying [metal.MTL4MachineLearningCommandEncoder].
func (e *MLEncoder) Raw() metal.MTL4MachineLearningCommandEncoder {
	if e == nil {
		return nil
	}
	return e.raw
}

// Dispatch encodes a single network inference using pipeline p and argument
// table args.
func (e *MLEncoder) Dispatch(p *MLPipeline, args metal.MTL4ArgumentTable) error {
	if e == nil || e.ended || e.raw == nil || e.raw.GetID() == 0 {
		return ErrClosed
	}
	if p == nil || p.closed || p.state == nil || p.state.GetID() == 0 {
		return ErrClosed
	}
	if args == nil || args.GetID() == 0 {
		return errors.New("metal4: nil argument table")
	}
	e.raw.SetPipelineState(p.state)
	e.raw.SetArgumentTable(args)
	e.raw.DispatchNetworkWithIntermediatesHeap(p.heap)
	return nil
}

// Barrier inserts a device-visible intra-pass machine learning barrier so
// subsequent network dispatches observe writes from earlier dispatches.
func (e *MLEncoder) Barrier() {
	if e == nil || e.ended || e.raw == nil || e.raw.GetID() == 0 {
		return
	}
	e.raw.BarrierAfterEncoderStagesBeforeEncoderStagesVisibilityOptions(
		metal.MTLStageMachineLearning,
		metal.MTLStageMachineLearning,
		metal.MTL4VisibilityOptionDevice,
	)
}

// End finishes encoding commands into the machine learning pass. End is
// idempotent and safe on nil.
func (e *MLEncoder) End() {
	if e == nil || e.ended || e.raw == nil || e.raw.GetID() == 0 {
		return
	}
	e.ended = true
	e.raw.EndEncoding()
}

// DispatchML acquires a command slot, encodes a single ML network dispatch for
// pipeline p with args, commits it, and waits up to timeout for GPU completion.
func (c *CommandContext) DispatchML(p *MLPipeline, args metal.MTL4ArgumentTable, timeout time.Duration) error {
	if c == nil || c.closed {
		return ErrClosed
	}
	if p == nil || p.closed {
		return ErrClosed
	}
	slot, err := c.Acquire(timeout)
	if err != nil {
		return err
	}
	slot.Begin()
	enc, err := slot.NewMLEncoder()
	if err != nil {
		slot.End()
		return err
	}
	if err := enc.Dispatch(p, args); err != nil {
		enc.End()
		slot.End()
		return err
	}
	enc.End()
	slot.End()
	return c.CommitAndWait(slot, timeout)
}
