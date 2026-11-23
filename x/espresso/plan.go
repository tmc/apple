//go:build darwin

package espresso

import (
	"fmt"
	"runtime"
	"sync"
	"unsafe"

	pe "github.com/tmc/apple/private/espresso"
)

const (
	// Espresso C-API buffer bind mode_flags, mode, and storage flags.
	espressoBufferModeInput  = 0x10000
	espressoBufferModeOutput = 0x20000
	espressoBufferModeBind   = 0x10000
	espressoBufferStorageCPU = 0x10000
)

// Plan manages an Espresso C-API execution plan and its backing C context.
//
// Use OpenPlan to create a plan, AddNetwork to load one or more .espresso.net
// files, Build to compile the plan, PlanNetwork.BindBuffer to bind input and
// output tensors, and ExecuteSync to run inference.
type Plan struct {
	ctx      pe.EspressoContextRef
	plan     pe.EspressoPlanRef
	platform int32

	mu          sync.Mutex
	built       bool
	closed      bool
	lastPhase   int32
	lastStatus  int32
	lastErrDesc string
}

// PlanNetwork identifies a network added to a [Plan].
type PlanNetwork struct {
	plan *Plan
	cnet pe.EspressoNetworkCStruct
}

// Buffer wraps a bound Espresso C-API tensor buffer (espresso_buffer_t).
// It retains a reference to its owning [Plan] so the plan is not finalized
// while the buffer is live; once the plan is closed, Float32 and Bytes return nil.
type Buffer struct {
	plan  *Plan
	raw   pe.EspressoBuffer
	count int
}

// OpenPlan creates a new Espresso C-API execution plan for the selected
// platform. If no [WithPlatform] option is provided, [PlatformAuto] is used,
// which prefers ANE first, then GPU, then CPU.
func OpenPlan(opts ...ContextOption) (*Plan, error) {
	var cfg contextConfig
	for _, o := range opts {
		o(&cfg)
	}

	var (
		ctx  pe.EspressoContextRef
		plat int32
	)
	for _, cand := range espressoPlatformCandidates(cfg.platform) {
		c, err := pe.EspressoCreateContext(cand, -1)
		if err != nil {
			return nil, fmt.Errorf("%w: create C context: %v", ErrFramework, err)
		}
		if c != 0 {
			ctx = c
			plat = cand
			break
		}
	}
	if ctx == 0 {
		return nil, fmt.Errorf("%w: failed to create C context for platform %s", ErrFramework, cfg.platform)
	}

	return newPlanFromContext(ctx, plat)
}

func openPlanForPlatform(plat int32) (*Plan, error) {
	ctx, err := pe.EspressoCreateContext(plat, -1)
	if err != nil {
		return nil, fmt.Errorf("%w: create C context: %v", ErrFramework, err)
	}
	if ctx == 0 {
		return nil, fmt.Errorf("%w: failed to create C context for platform %d", ErrFramework, plat)
	}
	return newPlanFromContext(ctx, plat)
}

func newPlanFromContext(ctx pe.EspressoContextRef, plat int32) (*Plan, error) {
	plan, err := pe.EspressoCreatePlan(ctx, 0)
	if err != nil || plan == 0 {
		_ = pe.EspressoContextDestroy(ctx)
		if err != nil {
			return nil, fmt.Errorf("%w: create plan: %v", ErrFramework, err)
		}
		return nil, fmt.Errorf("%w: espresso_create_plan returned nil", ErrFramework)
	}

	p := &Plan{
		ctx:      ctx,
		plan:     plan,
		platform: plat,
	}
	runtime.SetFinalizer(p, (*Plan).Close)
	return p, nil
}

func (p *Plan) isClosed() bool {
	if p == nil {
		return true
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.closed
}

// Platform returns the resolved macOS Espresso::platform code used by the plan.
func (p *Plan) Platform() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return 0
	}
	return int(p.platform)
}

// AddNetwork loads an Espresso network (.espresso.net path) into the plan
// using the given storage type. If storage is 0, [StorageFP32] is used.
func (p *Plan) AddNetwork(path string, storage StorageType) (*PlanNetwork, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return nil, ErrClosed
	}
	if storage == 0 {
		storage = StorageFP32
	}

	cPath := append([]byte(path), 0)
	var cnet pe.EspressoNetworkCStruct
	rc, err := pe.EspressoPlanAddNetwork(uintptr(p.plan), &cPath[0], uint64(storage), &cnet)
	runtime.KeepAlive(cPath)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrLoad, err)
	}
	if rc != 0 {
		return nil, p.formatError(ErrLoad, "add network", rc)
	}

	return &PlanNetwork{
		plan: p,
		cnet: cnet,
	}, nil
}

// Build compiles and finalizes all networks added to the plan.
func (p *Plan) Build() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return ErrClosed
	}

	rc, err := pe.EspressoPlanBuild(p.plan)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrLoad, err)
	}
	if rc != 0 {
		return p.formatError(ErrLoad, "plan build", rc)
	}
	p.built = true
	return nil
}

// ExecuteSync executes the built plan synchronously.
func (p *Plan) ExecuteSync() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return ErrClosed
	}
	if !p.built {
		return fmt.Errorf("%w: plan has not been built", ErrEval)
	}

	rc, err := pe.EspressoPlanExecuteSync(p.plan)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrEval, err)
	}
	if rc != 0 {
		return p.formatError(ErrEval, "execute sync", rc)
	}
	return nil
}

// ErrorInfo returns the plan's last Espresso error phase, status, and message.
func (p *Plan) ErrorInfo() (phase, status int32, desc string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed || p.plan == 0 {
		return p.lastPhase, p.lastStatus, p.lastErrDesc
	}
	info, err := pe.EspressoPlanGetErrorInfo(uintptr(p.plan))
	if err == nil {
		d := info.DescriptionString()
		if info.Status != 0 {
			p.lastPhase = info.PlanPhase
			p.lastStatus = info.Status
			if d != "" {
				p.lastErrDesc = d
			}
		} else if p.lastStatus == 0 && d != "" {
			p.lastPhase = info.PlanPhase
			p.lastErrDesc = d
		}
	}
	return p.lastPhase, p.lastStatus, p.lastErrDesc
}

func (p *Plan) formatError(sentinel error, op string, rc int32) error {
	info, err := pe.EspressoPlanGetErrorInfo(uintptr(p.plan))
	if err == nil {
		desc := info.DescriptionString()
		p.lastPhase = info.PlanPhase
		p.lastStatus = info.Status
		if p.lastStatus == 0 {
			p.lastStatus = rc
		}
		p.lastErrDesc = desc
		if desc != "" {
			return fmt.Errorf("%w: %s (rc=%d, phase=%d, status=%d): %s", sentinel, op, rc, info.PlanPhase, info.Status, desc)
		}
	}
	return fmt.Errorf("%w: %s (rc=%d)", sentinel, op, rc)
}

// Close destroys the Espresso plan and its backing C context.
func (p *Plan) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return nil
	}
	p.closed = true
	p.built = false
	var firstErr error
	if p.plan != 0 {
		if err := pe.EspressoPlanDestroy(p.plan); err != nil {
			firstErr = err
		}
		p.plan = 0
	}
	if p.ctx != 0 {
		if err := pe.EspressoContextDestroy(p.ctx); err != nil && firstErr == nil {
			firstErr = err
		}
		p.ctx = 0
	}
	runtime.SetFinalizer(p, nil)
	return firstErr
}

// RawStruct returns the underlying 16-byte espresso_network_t handle.
func (n *PlanNetwork) RawStruct() pe.EspressoNetworkCStruct {
	return n.cnet
}

// QueryBlobDimensions returns the 4D dimensions (width, height, channels, batch)
// of the named tensor blob in the network.
func (n *PlanNetwork) QueryBlobDimensions(name string) ([4]uint64, error) {
	n.plan.mu.Lock()
	defer n.plan.mu.Unlock()
	if n.plan.closed {
		return [4]uint64{}, ErrClosed
	}

	cName := append([]byte(name), 0)
	var dims [4]uint64
	rc, err := pe.EspressoNetworkQueryBlobDimensions(
		n.cnet.Field0,
		uintptr(uint32(n.cnet.Field1)),
		uintptr(unsafe.Pointer(&cName[0])),
		&dims,
	)
	runtime.KeepAlive(cName)
	if err != nil {
		return [4]uint64{}, fmt.Errorf("espresso query blob %q: %w", name, err)
	}
	if rc != 0 {
		return [4]uint64{}, fmt.Errorf("espresso query blob %q: rc=%d", name, rc)
	}
	return dims, nil
}

// BindInputBuffer binds a named input blob to an Espresso-managed CPU buffer.
func (n *PlanNetwork) BindInputBuffer(name string) (*Buffer, error) {
	return n.bindBuffer(name, espressoBufferModeInput, ErrBindInput)
}

// BindOutputBuffer binds a named output blob to an Espresso-managed CPU buffer.
func (n *PlanNetwork) BindOutputBuffer(name string) (*Buffer, error) {
	return n.bindBuffer(name, espressoBufferModeOutput, ErrBindOutput)
}

// BindBuffer binds a named input or output blob to an Espresso-managed CPU
// buffer and returns the bound [Buffer]. Callers may write float32 input data
// into Buffer.Float32() before [Plan.ExecuteSync] and read outputs after.
func (n *PlanNetwork) BindBuffer(name string) (*Buffer, error) {
	buf, err := n.bindBuffer(name, espressoBufferModeInput, ErrBindInput)
	if err == nil {
		return buf, nil
	}
	return n.bindBuffer(name, espressoBufferModeOutput, ErrBindOutput)
}

func (n *PlanNetwork) bindBuffer(name string, modeFlags uintptr, sentinel error) (*Buffer, error) {
	n.plan.mu.Lock()
	defer n.plan.mu.Unlock()
	if n.plan.closed {
		return nil, ErrClosed
	}

	cName := append([]byte(name), 0)
	buf := &Buffer{plan: n.plan}
	rc, err := pe.EspressoNetworkBindBuffer(
		n.cnet.Field0,
		uintptr(uint32(n.cnet.Field1)),
		uintptr(unsafe.Pointer(&cName[0])),
		uintptr(unsafe.Pointer(&buf.raw)),
		modeFlags,
		espressoBufferModeBind,
		espressoBufferStorageCPU,
	)
	runtime.KeepAlive(cName)
	if err != nil {
		return nil, fmt.Errorf("%w: %q: %v", sentinel, name, err)
	}
	if rc != 0 {
		return nil, n.plan.formatError(sentinel, fmt.Sprintf("bind %q", name), rc)
	}

	buf.count = bufferElementCount(&buf.raw)
	return buf, nil
}

func bufferElementCount(b *pe.EspressoBuffer) int {
	n := uint64(1)
	anyDim := false
	for _, d := range b.Dim {
		if d > 0 {
			n *= d
			anyDim = true
		}
	}
	if anyDim {
		return int(n)
	}
	w, h, c, bn := b.Width, b.Height, b.Channels, b.BatchNumber
	if w == 0 && h == 0 && c == 0 && bn == 0 {
		return 0
	}
	if w == 0 {
		w = 1
	}
	if h == 0 {
		h = 1
	}
	if c == 0 {
		c = 1
	}
	if bn == 0 {
		bn = 1
	}
	return int(w * h * c * bn)
}

// Dimensions returns the 4D dimensions (width, height, channels, batch) of the buffer.
func (b *Buffer) Dimensions() [4]uint64 {
	return b.raw.Dim
}

// Count returns the total number of elements in the buffer.
func (b *Buffer) Count() int {
	return b.count
}

// Float32 returns a float32 slice backed by the Espresso buffer's memory,
// or nil if the buffer has no data pointer, zero elements, or its owning
// [Plan] has been closed.
func (b *Buffer) Float32() []float32 {
	if b == nil || b.raw.Data == nil || b.count <= 0 {
		return nil
	}
	if b.plan != nil && b.plan.isClosed() {
		return nil
	}
	return unsafe.Slice((*float32)(b.raw.Data), b.count)
}

// Bytes returns a byte slice backed by the Espresso buffer's memory,
// or nil if the buffer has no data pointer, zero size, or its owning
// [Plan] has been closed.
func (b *Buffer) Bytes() []byte {
	if b == nil || b.raw.Data == nil || b.count <= 0 {
		return nil
	}
	if b.plan != nil && b.plan.isClosed() {
		return nil
	}
	var sz uint64
	if rc, err := pe.EspressoBufferGetSize(&b.raw, &sz); err == nil && rc == 0 && sz > 0 {
		return unsafe.Slice((*byte)(b.raw.Data), int(sz))
	}
	return unsafe.Slice((*byte)(b.raw.Data), b.count*4)
}
