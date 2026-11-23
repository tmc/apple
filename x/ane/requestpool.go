//go:build darwin

package ane

import (
	"fmt"
	"sync/atomic"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/iosurface"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/private/appleneuralengine"
)

// maxPoolDepth bounds the number of requests a pool may pre-allocate. It is a
// limit on ring capacity, not on execution concurrency: it says nothing about
// how many evaluations the driver or firmware will run at once.
//
// TODO(unverified): the value 127 is inherited from earlier code in this
// package and has not been traced to a documented or measured driver limit.
const maxPoolDepth = 127

// RequestPool pre-allocates a fixed ring of ANERequest objects for a model, so
// that a hot loop can reuse validated requests instead of building one per
// evaluation. It saves the per-call cost of constructing the request object
// graph (the NSArrays of ANEIOSurfaceObject wrappers and index NSNumbers) and
// of mapping each new request's surfaces into the model.
//
// The pool does not provide concurrency. Every request in the pool references
// the same IOSurfaces as the model (see NewRequestPool, which builds each slot
// from the model's own input and output bindings), so two evaluations running
// at the same time would read and write the same operand memory and clobber
// each other. Callers must therefore keep evaluation serialized: acquire, eval,
// and consume the outputs before the next Eval. Round-robin Acquire only
// spreads reuse across slots; it does not make overlapping use safe.
//
// Whether concurrent submissions would serialize below us on the _ANEClient
// path is not determined by this code: Eval makes a blocking evaluate call and
// this package does not observe the driver's queueing. Bryngelson (arXiv
// 2606.22283, section 2.4) reports, for an M1 reached through the e5rt/IOKit
// route rather than _ANEClient, that the driver keeps at most one firmware
// command in flight and that two concurrent submission threads serialized at
// 1.04x. That is the paper's measurement on a different route, not ours.
//
// A related hazard for future work, from the same paper (section 6.4) and again
// on the e5rt route: pipelining several operations within a single stream is
// sound, but overlapping two or more streams is not, as the completion event of
// the second and later streams never notifies and the waiter blocks. This
// package does not use that stream API today.
type RequestPool struct {
	model    *Model
	requests []appleneuralengine.ANERequest
	unmaps   []func()
	retained []objectivec.IObject
	depth    int
	next     atomic.Uint64
}

// NewRequestPool creates a pool of depth requests for the model. Slot 0 reuses
// the model's existing request; the remaining slots are new ANERequest objects
// built from the model's input and output bindings, so all slots reference the
// same IOSurfaces and must not be evaluated concurrently. depth must be between
// 1 and maxPoolDepth.
func NewRequestPool(m *Model, depth int) (*RequestPool, error) {
	if depth < 1 {
		return nil, fmt.Errorf("ane: pool depth must be >= 1")
	}
	if depth > maxPoolDepth {
		return nil, fmt.Errorf("ane: pool depth %d exceeds maximum %d", depth, maxPoolDepth)
	}
	if !m.mapped {
		return nil, &ANEError{Op: "pool", Err: fmt.Errorf("kernel not mapped")}
	}

	requests := make([]appleneuralengine.ANERequest, depth)
	unmaps := make([]func(), depth)
	var retained []objectivec.IObject

	cleanup := func() {
		for j := 1; j < depth; j++ {
			if unmaps[j] != nil {
				unmaps[j]()
				unmaps[j] = nil
			}
		}
		for _, obj := range retained {
			if obj != nil && obj.GetID() != 0 {
				objectivec.ObjectFromID(obj.GetID()).Release()
			}
		}
	}

	// First slot reuses the model's existing request.
	requests[0] = m.request

	// Create additional requests referencing the same IOSurfaces.
	inputBindings := m.inputBindings()
	outputBindings := m.outputBindings()
	for i := 1; i < depth; i++ {
		req, keepAlive, err := createRequestFromBindingsWithSharedEvents(inputBindings, outputBindings, 0, nil)
		if err != nil {
			cleanup()
			return nil, fmt.Errorf("ane: pool request[%d]: %w", i, err)
		}
		objectivec.ObjectFromID(req.ID).Retain()
		retained = append(retained, req)
		retained = append(retained, keepAlive...)

		unmap, err := m.mapRequestWithFallback(req)
		if err != nil {
			cleanup()
			return nil, &ANEError{Op: "pool", Err: fmt.Errorf("map request[%d] failed: %w", i, err)}
		}

		requests[i] = req
		unmaps[i] = unmap
	}

	return &RequestPool{
		model:    m,
		requests: requests,
		unmaps:   unmaps,
		retained: retained,
		depth:    depth,
	}, nil
}

// createRequestFromBindingsWithSharedEvents builds an ANERequest from explicit
// surface bindings. Callers must supply each binding's compiled symbol index;
// a surface's position in the input or output list is not usable as its symbol
// index, because the ANE numbers symbols by their position in the compiled
// model's symbol array, not by argument order. See [Model.inputBindings], which
// carries the indices parsed from the model attributes.
//
// Every object returned in keepAlive has a +1 retain count that the caller must
// release when the request is no longer needed.
func createRequestFromBindingsWithSharedEvents(inputs, outputs []SurfaceBinding, procedureIndex int, sharedEvents objectivec.IObject) (appleneuralengine.ANERequest, []objectivec.IObject, error) {
	for i, binding := range inputs {
		if binding.Surface == 0 {
			return appleneuralengine.ANERequest{}, nil, &ANEError{Op: "pool", Err: fmt.Errorf("input[%d] has nil IOSurface", i)}
		}
		if binding.SymbolIndex < 0 {
			return appleneuralengine.ANERequest{}, nil, &ANEError{Op: "pool", Err: fmt.Errorf("input[%d] has invalid symbol index %d", i, binding.SymbolIndex)}
		}
	}
	for i, binding := range outputs {
		if binding.Surface == 0 {
			return appleneuralengine.ANERequest{}, nil, &ANEError{Op: "pool", Err: fmt.Errorf("output[%d] has nil IOSurface", i)}
		}
		if binding.SymbolIndex < 0 {
			return appleneuralengine.ANERequest{}, nil, &ANEError{Op: "pool", Err: fmt.Errorf("output[%d] has invalid symbol index %d", i, binding.SymbolIndex)}
		}
	}

	ioClass := appleneuralengine.GetANEIOSurfaceObjectClass()

	inputArr := foundation.NewNSMutableArray()
	inputIdxArr := foundation.NewNSMutableArray()
	outputArr := foundation.NewNSMutableArray()
	outputIdxArr := foundation.NewNSMutableArray()

	succeeded := false
	defer func() {
		if succeeded {
			return
		}
		inputArr.Release()
		inputIdxArr.Release()
		outputArr.Release()
		outputIdxArr.Release()
	}()

	for _, binding := range inputs {
		wrapped := ioClass.ObjectWithIOSurface(iosurface.IOSurfaceRef(binding.Surface))
		inputArr.AddObject(wrapped)
		inputIdxArr.AddObject(foundation.GetNSNumberClass().NumberWithInt(int32(binding.SymbolIndex)))
	}

	for _, binding := range outputs {
		wrapped := ioClass.ObjectWithIOSurface(iosurface.IOSurfaceRef(binding.Surface))
		outputArr.AddObject(wrapped)
		outputIdxArr.AddObject(foundation.GetNSNumberClass().NumberWithInt(int32(binding.SymbolIndex)))
	}

	procIdx := foundation.GetNSNumberClass().NumberWithInt(int32(procedureIndex))
	txnHandle := foundation.GetNSNumberClass().NumberWithUnsignedLongLong(1)

	reqClass := appleneuralengine.GetANERequestClass()
	reqObj := reqClass.RequestWithInputsInputIndicesOutputsOutputIndicesWeightsBufferPerfStatsProcedureIndexSharedEventsTransactionHandle(
		inputArr, inputIdxArr, outputArr, outputIdxArr, nil, nil, procIdx, sharedEvents, txnHandle,
	)
	if reqObj == nil || reqObj.GetID() == 0 {
		if sharedEvents != nil {
			return appleneuralengine.ANERequest{}, nil, &ANEError{Op: "pool", Err: fmt.Errorf("failed to create request with shared events")}
		}
		reqObj = reqClass.RequestWithInputsInputIndicesOutputsOutputIndicesWeightsBufferPerfStatsProcedureIndex(
			inputArr, inputIdxArr, outputArr, outputIdxArr, nil, nil, procIdx,
		)
	}
	if reqObj == nil || reqObj.GetID() == 0 {
		return appleneuralengine.ANERequest{}, nil, &ANEError{Op: "pool", Err: fmt.Errorf("failed to create request")}
	}
	req := appleneuralengine.ANERequestFromID(reqObj.GetID())
	if req.TransactionHandle().GetID() == 0 {
		req.SetTransactionHandle(txnHandle)
	}
	keepAlive := []objectivec.IObject{inputArr, inputIdxArr, outputArr, outputIdxArr}
	if sharedEvents != nil && sharedEvents.GetID() != 0 {
		objectivec.ObjectFromID(sharedEvents.GetID()).Retain()
		keepAlive = append(keepAlive, sharedEvents)
	}
	succeeded = true
	return req, keepAlive, nil
}

// PooledRequest is a request checked out from a pool.
type PooledRequest struct {
	Request appleneuralengine.ANERequest
	pool    *RequestPool
	idx     int
}

// Acquire returns the next request from the pool in round-robin order. The
// index advance is atomic, but the returned request shares IOSurfaces with
// every other slot, so the caller must still evaluate one request at a time.
func (p *RequestPool) Acquire() *PooledRequest {
	idx := int(p.next.Add(1)-1) % p.depth
	return &PooledRequest{
		Request: p.requests[idx],
		pool:    p,
		idx:     idx,
	}
}

// Eval evaluates this request on the ANE, blocking until the underlying
// evaluate call returns. The request's operands are the model's IOSurfaces, so
// the caller must read the outputs before evaluating another pooled request.
func (pr *PooledRequest) Eval() error {
	mdl := pr.pool.model
	if !pr.Request.Validate() {
		return &ANEError{Op: "eval", Err: fmt.Errorf("pooled request validation failed")}
	}

	switch mdl.modelType {
	case ModelTypeMIL:
		return mdl.evaluateRequestWithOptions(pr.Request, nil, true)
	case ModelTypePackage:
		return mdl.evaluateRequestWithOptions(pr.Request, nil, true)
	default:
		return &ANEError{Op: "eval", Err: fmt.Errorf("unknown model type %d", mdl.modelType)}
	}
}

// Release is a no-op. Slots are handed out round-robin by Acquire and are never
// checked back in; it exists so callers can defer a symmetric call.
func (pr *PooledRequest) Release() {}

// Close unmaps all pooled requests except the model's original request and
// releases retained Objective-C objects.
func (p *RequestPool) Close() error {
	if p == nil {
		return nil
	}
	for i := 1; i < p.depth; i++ {
		if i < len(p.unmaps) && p.unmaps[i] != nil {
			p.unmaps[i]()
			p.unmaps[i] = nil
		}
	}
	for _, obj := range p.retained {
		if obj != nil && obj.GetID() != 0 {
			objectivec.ObjectFromID(obj.GetID()).Release()
		}
	}
	p.retained = nil
	return nil
}
