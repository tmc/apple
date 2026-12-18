//go:build darwin

package model

import (
	"container/list"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/coregraphics"
	"github.com/tmc/apple/foundation"
	appleiosurface "github.com/tmc/apple/iosurface"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/private/appleneuralengine"
	xane "github.com/tmc/apple/x/ane"
)

const defaultSharedMILCacheMaxEntries = 64

type sharedMILProgramCache struct {
	mu            sync.Mutex
	m             map[string]*sharedMILProgram
	p             map[string]*sharedMILPending
	lru           *list.List
	maxEntries    int
	maxEntriesSet bool
}

var sharedMILCache = sharedMILProgramCache{
	maxEntries: defaultSharedMILCacheMaxEntries,
}

func newSharedMILProgramCache(maxEntries int) *sharedMILProgramCache {
	c := &sharedMILProgramCache{
		m:   make(map[string]*sharedMILProgram),
		p:   make(map[string]*sharedMILPending),
		lru: list.New(),
	}
	if maxEntries >= 0 {
		c.maxEntries = maxEntries
		c.maxEntriesSet = true
	} else {
		c.maxEntries = defaultSharedMILCacheMaxEntries
	}
	return c
}

type sharedMILPending struct {
	done    chan struct{}
	prog    *sharedMILProgram
	err     error
	waiters int
}

type sharedMILProgram struct {
	key string

	inMemModel    appleneuralengine.ANEInMemoryModel
	inputLayouts  []xane.TensorLayout
	outputLayouts []xane.TensorLayout
	qos           uint32
	mapMu         sync.Mutex
	mapMode       atomic.Uint32

	owner     *xane.Model
	closeFn   func()
	closeOnce sync.Once

	cache   *sharedMILProgramCache
	lruElem *list.Element
	inCache bool
	refs    int
}

type sharedMILHandle struct {
	closeOnce sync.Once
	program   *sharedMILProgram
	request   appleneuralengine.ANERequest
	inputs    []coregraphics.IOSurfaceRef
	outputs   []coregraphics.IOSurfaceRef
	keepAlive []objectivec.IObject
	unmapFn   func()
}

func (h *sharedMILHandle) inputSurface(i int) coregraphics.IOSurfaceRef {
	if h == nil || i < 0 || i >= len(h.inputs) {
		return 0
	}
	return h.inputs[i]
}

func (h *sharedMILHandle) outputSurface(i int) coregraphics.IOSurfaceRef {
	if h == nil || i < 0 || i >= len(h.outputs) {
		return 0
	}
	return h.outputs[i]
}

func (c *sharedMILProgramCache) initLocked() {
	if c.m == nil {
		c.m = make(map[string]*sharedMILProgram)
	}
	if c.p == nil {
		c.p = make(map[string]*sharedMILPending)
	}
	if c.lru == nil {
		c.lru = list.New()
	}
}

func (c *sharedMILProgramCache) maxEntriesLocked() int {
	if c.maxEntriesSet {
		return c.maxEntries
	}
	if c.maxEntries > 0 {
		return c.maxEntries
	}
	return defaultSharedMILCacheMaxEntries
}

func (c *sharedMILProgramCache) touchLocked(prog *sharedMILProgram) {
	if prog == nil || c.lru == nil {
		return
	}
	if prog.lruElem != nil {
		c.lru.MoveToFront(prog.lruElem)
	} else {
		prog.lruElem = c.lru.PushFront(prog)
	}
}

func (c *sharedMILProgramCache) evictLocked() []*sharedMILProgram {
	limit := c.maxEntriesLocked()
	if limit < 0 {
		limit = defaultSharedMILCacheMaxEntries
	}
	if len(c.m) <= limit || c.lru == nil {
		return nil
	}
	var evicted []*sharedMILProgram
	for e := c.lru.Back(); e != nil && len(c.m) > limit; {
		prev := e.Prev()
		prog := e.Value.(*sharedMILProgram)
		if prog.refs == 0 && c.p[prog.key] == nil {
			delete(c.m, prog.key)
			c.lru.Remove(e)
			prog.lruElem = nil
			prog.inCache = false
			evicted = append(evicted, prog)
		}
		e = prev
	}
	return evicted
}

func (c *sharedMILProgramCache) acquire(
	key string,
	compile func() (*sharedMILProgram, CompileStats, error),
) (prog *sharedMILProgram, stats CompileStats, compiled bool, err error) {
	c.mu.Lock()
	c.initLocked()
	if existing := c.m[key]; existing != nil {
		existing.refs++
		c.touchLocked(existing)
		c.mu.Unlock()
		return existing, CompileStats{}, false, nil
	}
	if p := c.p[key]; p != nil {
		p.waiters++
		c.mu.Unlock()
		<-p.done
		if p.err != nil {
			return nil, CompileStats{}, false, p.err
		}
		return p.prog, CompileStats{}, false, nil
	}
	p := &sharedMILPending{done: make(chan struct{})}
	c.p[key] = p
	c.mu.Unlock()

	finished := false
	defer func() {
		if finished {
			return
		}
		c.mu.Lock()
		if c.p[key] == p {
			delete(c.p, key)
			p.err = fmt.Errorf("compile: panic during shared model compilation")
			close(p.done)
		}
		c.mu.Unlock()
	}()

	newProg, st, compileErr := compile()
	if compileErr != nil {
		c.mu.Lock()
		finished = true
		delete(c.p, key)
		p.err = compileErr
		close(p.done)
		c.mu.Unlock()
		return nil, CompileStats{}, false, compileErr
	}

	c.mu.Lock()
	finished = true
	delete(c.p, key)
	if existing := c.m[key]; existing != nil {
		existing.refs += 1 + p.waiters
		c.touchLocked(existing)
		p.prog = existing
		p.err = nil
		close(p.done)
		evicted := c.evictLocked()
		c.mu.Unlock()
		newProg.closeOwner()
		for _, ep := range evicted {
			ep.closeOwner()
		}
		return existing, CompileStats{}, false, nil
	}
	newProg.cache = c
	newProg.key = key
	newProg.refs = 1 + p.waiters
	newProg.inCache = true
	c.m[key] = newProg
	newProg.lruElem = c.lru.PushFront(newProg)
	p.prog = newProg
	p.err = nil
	close(p.done)
	evicted := c.evictLocked()
	c.mu.Unlock()

	for _, ep := range evicted {
		ep.closeOwner()
	}
	return newProg, st, true, nil
}

func (c *sharedMILProgramCache) release(prog *sharedMILProgram) {
	if prog == nil {
		return
	}
	c.mu.Lock()
	if prog.refs > 0 {
		prog.refs--
	}
	var evicted []*sharedMILProgram
	if prog.refs == 0 {
		if !prog.inCache {
			evicted = []*sharedMILProgram{prog}
		} else {
			evicted = c.evictLocked()
		}
	}
	c.mu.Unlock()
	for _, ep := range evicted {
		ep.closeOwner()
	}
}

func (c *sharedMILProgramCache) setMaxEntries(n int) func() {
	c.mu.Lock()
	prev, prevSet := c.maxEntries, c.maxEntriesSet
	c.maxEntries = n
	c.maxEntriesSet = true
	evicted := c.evictLocked()
	c.mu.Unlock()
	for _, ep := range evicted {
		ep.closeOwner()
	}
	return func() {
		c.mu.Lock()
		c.maxEntries = prev
		c.maxEntriesSet = prevSet
		evicted := c.evictLocked()
		c.mu.Unlock()
		for _, ep := range evicted {
			ep.closeOwner()
		}
	}
}

func (c *sharedMILProgramCache) drainIdle() int {
	c.mu.Lock()
	var evicted []*sharedMILProgram
	if c.lru != nil {
		for e := c.lru.Back(); e != nil; {
			prev := e.Prev()
			prog := e.Value.(*sharedMILProgram)
			if prog.refs == 0 && c.p[prog.key] == nil {
				delete(c.m, prog.key)
				c.lru.Remove(e)
				prog.lruElem = nil
				prog.inCache = false
				evicted = append(evicted, prog)
			}
			e = prev
		}
	}
	c.mu.Unlock()
	for _, ep := range evicted {
		ep.closeOwner()
	}
	return len(evicted)
}

func (c *sharedMILProgramCache) stats() (entries, active, idle, pending int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entries = len(c.m)
	pending = len(c.p)
	for _, prog := range c.m {
		if prog.refs > 0 {
			active++
		} else {
			idle++
		}
	}
	return entries, active, idle, pending
}

func setSharedMILCacheMaxEntries(n int) func() {
	return sharedMILCache.setMaxEntries(n)
}

func drainIdleSharedMILCache() int {
	return sharedMILCache.drainIdle()
}

func sharedMILCacheStats() (entries, active, idle, pending int) {
	return sharedMILCache.stats()
}

func compileSharedMILWithStats(opts CompileOptions) (*Kernel, CompileStats, error) {
	key := sharedMILCacheKey(opts)
	var compileRT *xane.Client
	prog, st, compiled, err := sharedMILCache.acquire(key, func() (*sharedMILProgram, CompileStats, error) {
		rt, err := acquireCompileRuntime()
		if err != nil {
			return nil, CompileStats{}, err
		}
		xk, xst, err := rt.CompileWithStats(xaneCompileOptions(opts))
		if err != nil {
			return nil, CompileStats{}, fmt.Errorf("compile: %w", err)
		}
		compileRT = rt
		return &sharedMILProgram{
			key:           key,
			inMemModel:    appleneuralengine.ANEInMemoryModelFromID(objc.ID(xk.InMemModelObjcID())),
			inputLayouts:  cloneLayoutsFromXANE(xk, true),
			outputLayouts: cloneLayoutsFromXANE(xk, false),
			qos:           opts.QoS,
			owner:         xk,
		}, adaptCompileStats(xst), nil
	})
	if err != nil {
		return nil, CompileStats{}, err
	}
	k, _, err := prog.newCloneKernel()
	if err != nil {
		return nil, CompileStats{}, err
	}
	if compiled {
		k.rt = compileRT
	}
	return k, st, nil
}

func (p *sharedMILProgram) newCloneKernel() (*Kernel, CompileStats, error) {
	request, inputs, outputs, keepAlive, err := createRequestAndSurfaces(p.inputLayouts, p.outputLayouts)
	if err != nil {
		p.release()
		return nil, CompileStats{}, err
	}
	if err := p.mapRequest(request); err != nil {
		releaseSurfaces(inputs)
		releaseSurfaces(outputs)
		releaseObjects(keepAlive)
		p.release()
		return nil, CompileStats{}, err
	}
	k := &Kernel{
		shared: &sharedMILHandle{
			program:   p,
			request:   request,
			inputs:    inputs,
			outputs:   outputs,
			keepAlive: keepAlive,
		},
		inputLayout:  append([]xane.TensorLayout(nil), p.inputLayouts...),
		outputLayout: append([]xane.TensorLayout(nil), p.outputLayouts...),
	}
	if err := k.initIO(); err != nil {
		k.Close()
		return nil, CompileStats{}, err
	}
	runtime.SetFinalizer(k, (*Kernel).Close)
	return k, CompileStats{}, nil
}

func (p *sharedMILProgram) mapRequest(request appleneuralengine.ANERequest) error {
	switch p.mapMode.Load() {
	case 1:
		if ok, err := p.inMemModel.MapIOSurfacesWithRequestCacheInferenceError(request, false); err == nil && ok {
			return nil
		}
	case 2:
		if ok, err := p.inMemModel.MapIOSurfacesWithRequestCacheInferenceError(request, true); err == nil && ok {
			return nil
		}
	}
	return p.mapRequestSlow(request)
}

func (p *sharedMILProgram) mapRequestSlow(request appleneuralengine.ANERequest) error {
	p.mapMu.Lock()
	defer p.mapMu.Unlock()

	mode := p.mapMode.Load()
	try := []bool{true, false}
	switch mode {
	case 1:
		try = []bool{false, true}
	case 2:
		try = []bool{true, false}
	}
	var lastErr error
	for _, cacheInference := range try {
		ok, err := p.inMemModel.MapIOSurfacesWithRequestCacheInferenceError(request, cacheInference)
		if err == nil && ok {
			if cacheInference {
				p.mapMode.Store(2)
			} else {
				p.mapMode.Store(1)
			}
			return nil
		}
		if err != nil {
			lastErr = err
		}
	}
	if lastErr != nil {
		return fmt.Errorf("map IOSurfaces failed: %w", lastErr)
	}
	return fmt.Errorf("map IOSurfaces failed")
}

func (h *sharedMILHandle) eval() error {
	if h == nil || h.program == nil {
		return fmt.Errorf("eval: kernel is closed")
	}
	ok, err := h.program.inMemModel.EvaluateWithQoSOptionsRequestError(h.program.qos, nil, h.request)
	if err == nil && ok {
		return nil
	}
	return fmt.Errorf("eval: %w", err)
}

func (h *sharedMILHandle) close() {
	if h == nil {
		return
	}
	h.closeOnce.Do(func() {
		prog := h.program
		if prog == nil {
			return
		}
		if h.unmapFn != nil {
			h.unmapFn()
		} else {
			prog.mapMu.Lock()
			prog.inMemModel.UnmapIOSurfacesWithRequest(h.request)
			prog.mapMu.Unlock()
		}
		releaseSurfaces(h.inputs)
		releaseSurfaces(h.outputs)
		releaseObjects(h.keepAlive)
		h.program = nil
		h.request = appleneuralengine.ANERequest{}
		h.inputs = nil
		h.outputs = nil
		h.keepAlive = nil
		prog.release()
	})
}

func (p *sharedMILProgram) closeOwner() {
	if p == nil {
		return
	}
	p.closeOnce.Do(func() {
		if p.closeFn != nil {
			p.closeFn()
			return
		}
		if p.owner != nil {
			_ = p.owner.Close()
		}
	})
}

func (p *sharedMILProgram) release() {
	if p == nil {
		return
	}
	cache := p.cache
	if cache == nil {
		cache = &sharedMILCache
	}
	cache.release(p)
}

func sharedMILCacheKey(opts CompileOptions) string {
	h := sha256.New()
	writeHashU32(h, opts.QoS)
	writeHashU32(h, opts.PerfStatsMask)
	h.Write([]byte(opts.MILText))
	if len(opts.WeightBlob) > 0 {
		h.Write([]byte{0})
		h.Write([]byte(opts.WeightPath))
		h.Write(opts.WeightBlob)
	}
	for _, wf := range opts.WeightFiles {
		h.Write([]byte{1})
		h.Write([]byte(wf.Path))
		h.Write(wf.Blob)
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

func writeHashU32(h interface{ Write([]byte) (int, error) }, v uint32) {
	var buf [4]byte
	binary.LittleEndian.PutUint32(buf[:], v)
	_, _ = h.Write(buf[:])
}

// symbolIndexAt reports the ANE symbol index to bind the i-th surface to. The
// ANE numbers symbols by their position in the compiled model's symbol array,
// which is not in general the order the surfaces appear in, so the index parsed
// from the model attributes is used when it resolved. A layout whose symbol was
// not found in the array carries -1, and position is the only remaining guess.
//
// No model reachable from this repository has been observed to need it: across
// the 13 input and output tensors of the 5 generators that compile without
// weight files, the symbol index equals the position every time. That includes
// GenSDPA, whose live input list is ordered K, Q, V while its MIL source
// declares Q, K, V, because the symbol array is reordered the same way. So this
// is a correctness measure against models that have not been seen here, not a
// fix for observed misbinding, and it agrees with the ane package rather than
// resting on its own judgement.
func symbolIndexAt(layouts []xane.TensorLayout, i int) int {
	if i < len(layouts) && layouts[i].SymbolIndex >= 0 {
		return layouts[i].SymbolIndex
	}
	return i
}

func cloneLayoutsFromXANE(k *xane.Model, inputs bool) []xane.TensorLayout {
	n := k.NumOutputs()
	if inputs {
		n = k.NumInputs()
	}
	out := make([]xane.TensorLayout, n)
	for i := range n {
		if inputs {
			out[i] = k.InputLayout(i)
		} else {
			out[i] = k.OutputLayout(i)
		}
	}
	return out
}

func runtimeNanoNow() int64 {
	return time.Now().UnixNano()
}

func (k *Kernel) sharedEval() error {
	if k == nil || k.shared == nil {
		return fmt.Errorf("eval: kernel is closed")
	}
	return k.shared.eval()
}

func (k *Kernel) sharedEvalWithStats() (EvalStats, error) {
	start := runtimeNanoNow()
	if err := k.sharedEval(); err != nil {
		return EvalStats{}, err
	}
	return EvalStats{HWExecutionNS: uint64(runtimeNanoNow() - start)}, nil
}

func createRequestAndSurfaces(inputLayouts, outputLayouts []xane.TensorLayout) (appleneuralengine.ANERequest, []coregraphics.IOSurfaceRef, []coregraphics.IOSurfaceRef, []objectivec.IObject, error) {
	if len(inputLayouts) == 0 || len(outputLayouts) == 0 {
		return appleneuralengine.ANERequest{}, nil, nil, nil, fmt.Errorf("input and output layouts must be specified")
	}

	ioClass := appleneuralengine.GetANEIOSurfaceObjectClass()
	inputs := make([]coregraphics.IOSurfaceRef, 0, len(inputLayouts))
	outputs := make([]coregraphics.IOSurfaceRef, 0, len(outputLayouts))
	inputArr := foundation.NewNSMutableArray()
	inputIdxArr := foundation.NewNSMutableArray()
	outputArr := foundation.NewNSMutableArray()
	outputIdxArr := foundation.NewNSMutableArray()
	keepAlive := []objectivec.IObject{inputArr, inputIdxArr, outputArr, outputIdxArr}

	succeeded := false
	defer func() {
		if succeeded {
			return
		}
		releaseSurfaces(inputs)
		releaseSurfaces(outputs)
		releaseObjects(keepAlive)
	}()

	for i, layout := range inputLayouts {
		ref, err := createSurfaceForLayout(layout)
		if err != nil {
			return appleneuralengine.ANERequest{}, nil, nil, nil, err
		}
		inputs = append(inputs, ref)
		inputArr.AddObject(ioClass.ObjectWithIOSurface(appleiosurface.IOSurfaceRef(ref)))
		inputIdxArr.AddObject(foundation.GetNSNumberClass().NumberWithInt(int32(symbolIndexAt(inputLayouts, i))))
	}

	for i, layout := range outputLayouts {
		ref, err := createSurfaceForLayout(layout)
		if err != nil {
			return appleneuralengine.ANERequest{}, nil, nil, nil, err
		}
		outputs = append(outputs, ref)
		outputArr.AddObject(ioClass.ObjectWithIOSurface(appleiosurface.IOSurfaceRef(ref)))
		outputIdxArr.AddObject(foundation.GetNSNumberClass().NumberWithInt(int32(symbolIndexAt(outputLayouts, i))))
	}

	procIdx := foundation.GetNSNumberClass().NumberWithInt(0)
	txnHandle := foundation.GetNSNumberClass().NumberWithUnsignedLongLong(1)
	reqClass := appleneuralengine.GetANERequestClass()
	reqObj := reqClass.RequestWithInputsInputIndicesOutputsOutputIndicesWeightsBufferPerfStatsProcedureIndexSharedEventsTransactionHandle(
		inputArr, inputIdxArr, outputArr, outputIdxArr, nil, nil, procIdx, nil, txnHandle,
	)
	if reqObj == nil || reqObj.GetID() == 0 {
		reqObj = reqClass.RequestWithInputsInputIndicesOutputsOutputIndicesWeightsBufferPerfStatsProcedureIndex(
			inputArr, inputIdxArr, outputArr, outputIdxArr, nil, nil, procIdx,
		)
	}
	if reqObj == nil || reqObj.GetID() == 0 {
		return appleneuralengine.ANERequest{}, nil, nil, nil, fmt.Errorf("failed to create request")
	}
	request := appleneuralengine.ANERequestFromID(reqObj.GetID())
	if request.TransactionHandle().GetID() == 0 {
		request.SetTransactionHandle(txnHandle)
	}
	objectivec.ObjectFromID(request.ID).Retain()
	keepAlive = append(keepAlive, request)
	succeeded = true
	return request, inputs, outputs, keepAlive, nil
}

func createSurfaceForLayout(layout xane.TensorLayout) (coregraphics.IOSurfaceRef, error) {
	if layout.RowStride%64 != 0 {
		return 0, fmt.Errorf("RowStride %d is not 64-byte aligned", layout.RowStride)
	}
	minStride := xane.RowStrideFor(layout.Width, layout.ElemSize)
	if layout.RowStride < minStride {
		return 0, fmt.Errorf("RowStride %d < minimum %d", layout.RowStride, minStride)
	}
	alloc := layout.AllocSize()
	surfHeight := layout.Channels * layout.Height
	keys := [6]corefoundation.CFStringRef{
		cfString("IOSurfaceWidth"),
		cfString("IOSurfaceHeight"),
		cfString("IOSurfaceBytesPerElement"),
		cfString("IOSurfaceBytesPerRow"),
		cfString("IOSurfaceAllocSize"),
		cfString("IOSurfacePixelFormat"),
	}
	values := [6]corefoundation.CFNumberRef{
		cfInt(layout.Width),
		cfInt(surfHeight),
		cfInt(layout.ElemSize),
		cfInt(layout.RowStride),
		cfInt(alloc),
		cfInt(0),
	}
	dict := corefoundation.CFDictionaryCreate(0, unsafe.Pointer(&keys[0]), unsafe.Pointer(&values[0]), 6, nil, nil)
	ref := appleiosurface.IOSurfaceCreate(corefoundation.CFDictionaryRef(dict))
	cfRelease(uintptr(dict))
	for i := range keys {
		cfRelease(uintptr(keys[i]))
		cfRelease(uintptr(values[i]))
	}
	if ref == 0 {
		return 0, fmt.Errorf("failed to create IOSurface")
	}
	return coregraphics.IOSurfaceRef(ref), nil
}

func writeSurface(ref coregraphics.IOSurfaceRef, src []byte) error {
	surfRef := appleiosurface.IOSurfaceRef(ref)
	appleiosurface.IOSurfaceLock(surfRef, 0, nil)
	base := appleiosurface.IOSurfaceGetBaseAddress(surfRef)
	if base == nil {
		appleiosurface.IOSurfaceUnlock(surfRef, 0, nil)
		return fmt.Errorf("IOSurface base address is nil")
	}
	dst := unsafe.Slice((*byte)(base), len(src))
	copy(dst, src)
	appleiosurface.IOSurfaceUnlock(surfRef, 0, nil)
	return nil
}

func readSurface(ref coregraphics.IOSurfaceRef, dst []byte) error {
	surfRef := appleiosurface.IOSurfaceRef(ref)
	appleiosurface.IOSurfaceLock(surfRef, appleiosurface.KIOSurfaceLockReadOnly, nil)
	base := appleiosurface.IOSurfaceGetBaseAddress(surfRef)
	if base == nil {
		appleiosurface.IOSurfaceUnlock(surfRef, appleiosurface.KIOSurfaceLockReadOnly, nil)
		return fmt.Errorf("IOSurface base address is nil")
	}
	src := unsafe.Slice((*byte)(base), len(dst))
	copy(dst, src)
	appleiosurface.IOSurfaceUnlock(surfRef, appleiosurface.KIOSurfaceLockReadOnly, nil)
	return nil
}

func writeStridedFP16WithLayout(ref coregraphics.IOSurfaceRef, data []float32, layout xane.TensorLayout) error {
	surfRef := appleiosurface.IOSurfaceRef(ref)
	appleiosurface.IOSurfaceLock(surfRef, 0, nil)
	base := appleiosurface.IOSurfaceGetBaseAddress(surfRef)
	if base == nil {
		appleiosurface.IOSurfaceUnlock(surfRef, 0, nil)
		return fmt.Errorf("IOSurface base address is nil")
	}
	dst := unsafe.Slice((*byte)(base), layout.AllocSize())
	writeStridedFP16Bytes(dst, data, layout)
	appleiosurface.IOSurfaceUnlock(surfRef, 0, nil)
	return nil
}

func writeStridedFP16ChannelsWithLayout(ref coregraphics.IOSurfaceRef, data []float32, layout xane.TensorLayout, channel int) error {
	channelElems := layout.Height * layout.Width
	if channelElems <= 0 {
		return fmt.Errorf("invalid fp16 layout channel elements %d", channelElems)
	}
	if len(data)%channelElems != 0 {
		return fmt.Errorf("fp16 channel data length %d is not a multiple of channel size %d", len(data), channelElems)
	}
	channels := len(data) / channelElems
	if channel < 0 || channel+channels > layout.Channels {
		return fmt.Errorf("fp16 channel range [%d,%d) out of bounds [0,%d)", channel, channel+channels, layout.Channels)
	}
	sub := layout
	sub.Channels = channels
	surfRef := appleiosurface.IOSurfaceRef(ref)
	appleiosurface.IOSurfaceLock(surfRef, 0, nil)
	base := appleiosurface.IOSurfaceGetBaseAddress(surfRef)
	if base == nil {
		appleiosurface.IOSurfaceUnlock(surfRef, 0, nil)
		return fmt.Errorf("IOSurface base address is nil")
	}
	dst := unsafe.Slice((*byte)(base), layout.AllocSize())
	writeStridedFP16Bytes(dst[channel*layout.PlaneStride:], data, sub)
	appleiosurface.IOSurfaceUnlock(surfRef, 0, nil)
	return nil
}

func readStridedFP16WithLayout(ref coregraphics.IOSurfaceRef, data []float32, layout xane.TensorLayout) error {
	surfRef := appleiosurface.IOSurfaceRef(ref)
	appleiosurface.IOSurfaceLock(surfRef, appleiosurface.KIOSurfaceLockReadOnly, nil)
	base := appleiosurface.IOSurfaceGetBaseAddress(surfRef)
	if base == nil {
		appleiosurface.IOSurfaceUnlock(surfRef, appleiosurface.KIOSurfaceLockReadOnly, nil)
		return fmt.Errorf("IOSurface base address is nil")
	}
	src := unsafe.Slice((*byte)(base), layout.AllocSize())
	readStridedFP16Bytes(data, src, layout)
	appleiosurface.IOSurfaceUnlock(surfRef, appleiosurface.KIOSurfaceLockReadOnly, nil)
	return nil
}

func readStridedFP16ChannelsWithLayout(ref coregraphics.IOSurfaceRef, data []float32, layout xane.TensorLayout, channel int) error {
	channelElems := layout.Height * layout.Width
	if channelElems <= 0 {
		return fmt.Errorf("invalid fp16 layout channel elements %d", channelElems)
	}
	if len(data)%channelElems != 0 {
		return fmt.Errorf("fp16 channel data length %d is not a multiple of channel size %d", len(data), channelElems)
	}
	channels := len(data) / channelElems
	if channel < 0 || channel+channels > layout.Channels {
		return fmt.Errorf("fp16 channel range [%d,%d) out of bounds [0,%d)", channel, channel+channels, layout.Channels)
	}
	sub := layout
	sub.Channels = channels
	surfRef := appleiosurface.IOSurfaceRef(ref)
	appleiosurface.IOSurfaceLock(surfRef, appleiosurface.KIOSurfaceLockReadOnly, nil)
	base := appleiosurface.IOSurfaceGetBaseAddress(surfRef)
	if base == nil {
		appleiosurface.IOSurfaceUnlock(surfRef, appleiosurface.KIOSurfaceLockReadOnly, nil)
		return fmt.Errorf("IOSurface base address is nil")
	}
	src := unsafe.Slice((*byte)(base), layout.AllocSize())
	readStridedFP16Bytes(data, src[channel*layout.PlaneStride:], sub)
	appleiosurface.IOSurfaceUnlock(surfRef, appleiosurface.KIOSurfaceLockReadOnly, nil)
	return nil
}

func writeStridedF32WithLayout(ref coregraphics.IOSurfaceRef, data []float32, layout xane.TensorLayout) error {
	surfRef := appleiosurface.IOSurfaceRef(ref)
	appleiosurface.IOSurfaceLock(surfRef, 0, nil)
	base := appleiosurface.IOSurfaceGetBaseAddress(surfRef)
	if base == nil {
		appleiosurface.IOSurfaceUnlock(surfRef, 0, nil)
		return fmt.Errorf("IOSurface base address is nil")
	}
	dst := unsafe.Slice((*byte)(base), layout.AllocSize())
	writeStridedF32Bytes(dst, data, layout)
	appleiosurface.IOSurfaceUnlock(surfRef, 0, nil)
	return nil
}

func readStridedF32WithLayout(ref coregraphics.IOSurfaceRef, data []float32, layout xane.TensorLayout) error {
	surfRef := appleiosurface.IOSurfaceRef(ref)
	appleiosurface.IOSurfaceLock(surfRef, appleiosurface.KIOSurfaceLockReadOnly, nil)
	base := appleiosurface.IOSurfaceGetBaseAddress(surfRef)
	if base == nil {
		appleiosurface.IOSurfaceUnlock(surfRef, appleiosurface.KIOSurfaceLockReadOnly, nil)
		return fmt.Errorf("IOSurface base address is nil")
	}
	src := unsafe.Slice((*byte)(base), layout.AllocSize())
	readStridedF32Bytes(data, src, layout)
	appleiosurface.IOSurfaceUnlock(surfRef, appleiosurface.KIOSurfaceLockReadOnly, nil)
	return nil
}

func logicalElementLimit(dataLen int, layout xane.TensorLayout) int {
	n := layout.LogicalElements()
	if dataLen < n {
		return dataLen
	}
	return n
}

func writeStridedF32Bytes(dst []byte, data []float32, layout xane.TensorLayout) {
	if layout.Width <= 0 || layout.Height <= 0 || layout.Channels <= 0 {
		return
	}
	limit := logicalElementLimit(len(data), layout)
	if limit == 0 {
		return
	}
	hw := layout.Height * layout.Width
	for c := range layout.Channels {
		for h := range layout.Height {
			srcIdx := c*hw + h*layout.Width
			if srcIdx >= limit {
				return
			}
			n := layout.Width
			if remain := limit - srcIdx; remain < n {
				n = remain
			}
			off := c*layout.PlaneStride + h*layout.RowStride
			if off+n*4 > len(dst) {
				return
			}
			row := unsafe.Slice((*float32)(unsafe.Pointer(&dst[off])), n)
			copy(row, data[srcIdx:srcIdx+n])
		}
	}
}

func readStridedF32Bytes(data []float32, src []byte, layout xane.TensorLayout) {
	if layout.Width <= 0 || layout.Height <= 0 || layout.Channels <= 0 {
		return
	}
	limit := logicalElementLimit(len(data), layout)
	if limit == 0 {
		return
	}
	hw := layout.Height * layout.Width
	for c := range layout.Channels {
		for h := range layout.Height {
			dstIdx := c*hw + h*layout.Width
			if dstIdx >= limit {
				return
			}
			n := layout.Width
			if remain := limit - dstIdx; remain < n {
				n = remain
			}
			off := c*layout.PlaneStride + h*layout.RowStride
			if off+n*4 > len(src) {
				return
			}
			row := unsafe.Slice((*float32)(unsafe.Pointer(&src[off])), n)
			copy(data[dstIdx:dstIdx+n], row)
		}
	}
}

func writeStridedFP16Bytes(dst []byte, data []float32, layout xane.TensorLayout) {
	if layout.Width <= 0 || layout.Height <= 0 || layout.Channels <= 0 {
		return
	}
	limit := logicalElementLimit(len(data), layout)
	if limit == 0 {
		return
	}
	hw := layout.Height * layout.Width
	for c := range layout.Channels {
		for h := range layout.Height {
			srcIdx := c*hw + h*layout.Width
			if srcIdx >= limit {
				return
			}
			n := layout.Width
			if remain := limit - srcIdx; remain < n {
				n = remain
			}
			off := c*layout.PlaneStride + h*layout.RowStride
			if off+n*2 > len(dst) {
				return
			}
			row := unsafe.Slice((*uint16)(unsafe.Pointer(&dst[off])), n)
			for i := range n {
				row[i] = float32ToFP16(data[srcIdx+i])
			}
		}
	}
}

func readStridedFP16Bytes(data []float32, src []byte, layout xane.TensorLayout) {
	if layout.Width <= 0 || layout.Height <= 0 || layout.Channels <= 0 {
		return
	}
	limit := logicalElementLimit(len(data), layout)
	if limit == 0 {
		return
	}
	hw := layout.Height * layout.Width
	for c := range layout.Channels {
		for h := range layout.Height {
			dstIdx := c*hw + h*layout.Width
			if dstIdx >= limit {
				return
			}
			n := layout.Width
			if remain := limit - dstIdx; remain < n {
				n = remain
			}
			off := c*layout.PlaneStride + h*layout.RowStride
			if off+n*2 > len(src) {
				return
			}
			row := unsafe.Slice((*uint16)(unsafe.Pointer(&src[off])), n)
			for i := range n {
				data[dstIdx+i] = fp16ToFloat32(row[i])
			}
		}
	}
}

func float32ToFP16(f float32) uint16 {
	b := math.Float32bits(f)
	sign := uint16(b>>16) & 0x8000
	exp := int32((b>>23)&0xFF) - 127
	frac := b & 0x7FFFFF
	switch {
	case exp == 128:
		if frac == 0 {
			return sign | 0x7C00
		}
		// Quiet NaN carrying the high payload bits. The 0x7E00 keeps the
		// mantissa nonzero so a payload that shifts away cannot turn the
		// result into an infinity.
		return sign | 0x7E00 | uint16(frac>>13)&0x01FF
	case exp >= 16:
		return sign | 0x7C00
	case exp >= -14:
		e := uint32(exp + 15)
		m := frac >> 13
		if r := frac & 0x1FFF; r > 0x1000 || (r == 0x1000 && m&1 == 1) {
			m++
			if m == 0x400 {
				// The mantissa carried out; the exponent absorbs it, and
				// may itself overflow to infinity.
				m = 0
				e++
				if e == 31 {
					return sign | 0x7C00
				}
			}
		}
		return sign | uint16(e<<10) | uint16(m)
	case exp >= -25:
		// Gradual underflow. Restore the implicit leading bit and shift
		// down to the fixed subnormal exponent, rounding to nearest even.
		// A mantissa that carries all the way up lands exactly on the
		// smallest normal, which is the correct encoding.
		m := frac | 0x800000
		shift := uint32(-exp - 1)
		q := m >> shift
		half := uint32(1) << (shift - 1)
		if r := m & (half<<1 - 1); r > half || (r == half && q&1 == 1) {
			q++
		}
		return sign | uint16(q)
	default:
		return sign
	}
}

func fp16ToFloat32(h uint16) float32 {
	sign := uint32(h>>15) & 1
	exp := uint32(h>>10) & 0x1F
	frac := uint32(h) & 0x3FF
	switch {
	case exp == 0:
		if frac == 0 {
			return math.Float32frombits(sign << 31)
		}
		for frac&0x400 == 0 {
			frac <<= 1
			exp--
		}
		exp++
		frac &= 0x3FF
		fallthrough
	case exp < 31:
		return math.Float32frombits(sign<<31 | (exp+127-15)<<23 | frac<<13)
	case frac == 0:
		return math.Float32frombits(sign<<31 | 0x7F800000)
	default:
		// Quiet the NaN, as the arm64 FCVTL instruction does.
		return math.Float32frombits(sign<<31 | 0x7FC00000 | frac<<13)
	}
}

var (
	cfOnce      sync.Once
	cfReleaseFn func(uintptr)
)

func cfRelease(ref uintptr) {
	if ref == 0 {
		return
	}
	cfOnce.Do(func() {
		lib, err := purego.Dlopen("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		if err != nil {
			return
		}
		purego.RegisterLibFunc(&cfReleaseFn, lib, "CFRelease")
	})
	if cfReleaseFn != nil {
		cfReleaseFn(ref)
	}
}

func releaseSurfaces(refs []coregraphics.IOSurfaceRef) {
	for _, ref := range refs {
		cfRelease(uintptr(ref))
	}
}

func releaseObjects(objs []objectivec.IObject) {
	for _, obj := range objs {
		if obj != nil && obj.GetID() != 0 {
			objectivec.ObjectFromID(obj.GetID()).Release()
		}
	}
}

func cfString(s string) corefoundation.CFStringRef {
	return corefoundation.CFStringCreateWithCString(0, s, 0x08000100)
}

func cfInt(v int) corefoundation.CFNumberRef {
	val := int64(v)
	return corefoundation.CFNumberCreate(0, corefoundation.KCFNumberSInt64Type, unsafe.Pointer(&val))
}
