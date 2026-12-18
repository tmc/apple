//go:build darwin

package ane

import (
	"fmt"

	"github.com/tmc/apple/coregraphics"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/iosurface"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/private/appleneuralengine"
)

// ShareSurface binds dst's input[dstInput] to src's output[srcOutput],
// sharing the same IOSurface for zero-copy handoff between models.
// Both models must have compatible tensor layouts at the given indices.
//
// Rebinding the surface is not enough on its own. A Model's ANERequest holds
// ANEIOSurfaceObject wrappers built when the model was compiled, and the ANE
// driver maps those surfaces per request. This stages a candidate request with
// the shared surface, retains its IOSurface and ObjC request ownership, maps
// the candidate request before committing (rolling back only candidate
// ownership on failure), and then unmaps and releases the displaced request
// and input surface.
func ShareSurface(src *Model, srcOutput int, dst *Model, dstInput int) error {
	if src == nil || dst == nil {
		return fmt.Errorf("ane: nil model")
	}

	// Snapshot and retain the source output surface under src.mu before
	// acquiring dst.mu so concurrent closes cannot free the surface and
	// self-sharing (src == dst) cannot deadlock.
	src.mu.Lock()
	if src.closed {
		src.mu.Unlock()
		return fmt.Errorf("ane: source model closed")
	}
	if srcOutput < 0 || srcOutput >= len(src.outputs) || srcOutput >= len(src.outputLayouts) {
		n := len(src.outputs)
		src.mu.Unlock()
		return fmt.Errorf("ane: src output index %d out of range [0,%d)", srcOutput, n)
	}
	sharedSurf := src.outputs[srcOutput]
	srcLayout := src.outputLayouts[srcOutput]
	if sharedSurf == 0 {
		src.mu.Unlock()
		return fmt.Errorf("ane: src output[%d] surface is nil", srcOutput)
	}
	cfRetain(uintptr(sharedSurf))
	src.mu.Unlock()

	dst.mu.Lock()
	defer dst.mu.Unlock()

	committed := false
	var candidateReq appleneuralengine.ANERequest
	candidateRetained := false
	defer func() {
		if !committed {
			if candidateRetained && candidateReq.ID != 0 {
				objectivec.ObjectFromID(candidateReq.ID).Release()
			}
			cfRelease(uintptr(sharedSurf))
		}
	}()

	if dst.closed {
		return fmt.Errorf("ane: destination model closed")
	}
	if dstInput < 0 || dstInput >= len(dst.inputs) || dstInput >= len(dst.inputLayouts) {
		return fmt.Errorf("ane: dst input index %d out of range [0,%d)", dstInput, len(dst.inputs))
	}
	if err := validateSharedLayouts(srcLayout, dst.inputLayouts[dstInput]); err != nil {
		return fmt.Errorf("ane: incompatible tensor layouts: %w", err)
	}

	// Drain autoreleased ObjC wrappers created while building and mapping the
	// candidate request. Candidate ownership is retained before this pool drains.
	defer drainPool(newPool())

	candidateInputs := append([]coregraphics.IOSurfaceRef(nil), dst.inputs...)
	candidateInputs[dstInput] = sharedSurf

	req, err := buildRequest(candidateInputs, dst.outputs, dst.inputLayouts, dst.outputLayouts)
	if err != nil {
		return fmt.Errorf("ane: rebuild request after sharing surface: %w", err)
	}
	candidateReq = req
	if dst.objsRetained && candidateReq.ID != 0 {
		objectivec.ObjectFromID(candidateReq.ID).Retain()
		candidateRetained = true
	}

	// Map the candidate request before committing so a map failure leaves
	// dst's existing request and input surface mapped and intact.
	//
	// Calling this while an evaluation is in flight is not supported, here or
	// anywhere else in the type: Eval reads m.request without holding m.mu.
	if dst.mapped {
		if err := dst.mapModelRequest(candidateReq); err != nil {
			return fmt.Errorf("ane: remap request after sharing surface: %w", err)
		}
	}

	previousSurface := dst.inputs[dstInput]
	previousRequest := dst.request
	dst.inputs = candidateInputs
	dst.request = candidateReq
	committed = true

	if dst.mapped && previousRequest.ID != 0 {
		dst.unmapModelRequest(previousRequest)
	}
	if dst.objsRetained && previousRequest.ID != 0 {
		objectivec.ObjectFromID(previousRequest.ID).Release()
	}
	cfRelease(uintptr(previousSurface))
	return nil
}

func validateSharedLayouts(src, dst TensorLayout) error {
	if src.Channels != dst.Channels ||
		src.Height != dst.Height ||
		src.Width != dst.Width ||
		src.ElemSize != dst.ElemSize ||
		src.RowStride != dst.RowStride ||
		src.PlaneStride != dst.PlaneStride {
		return fmt.Errorf("src [%d,%d,%d] elem=%d row=%d plane=%d != dst [%d,%d,%d] elem=%d row=%d plane=%d",
			src.Channels, src.Height, src.Width, src.ElemSize, src.RowStride, src.PlaneStride,
			dst.Channels, dst.Height, dst.Width, dst.ElemSize, dst.RowStride, dst.PlaneStride)
	}
	return nil
}

// ChainLink describes one step in an intra-model procedure chain.
type ChainLink struct {
	ProcedureIndex    int
	LoopbackInputIdx  int
	LoopbackOutputIdx int
	EnqueueDelay      uint64
}

// PrepareChain sets up intra-model procedure chaining using ANEChainingRequest.
// This is for multi-procedure .mlmodelc packages where procedures feed into
// each other via loopback symbols. Package models only.
func (m *Model) PrepareChain(links []ChainLink) error {
	if m.modelType != ModelTypePackage {
		return &ANEError{Op: "chain", Err: fmt.Errorf("chaining requires package models")}
	}
	if len(links) == 0 {
		return nil
	}

	numClass := foundation.GetNSNumberClass()
	emptyOpts := foundation.NewNSMutableDictionary()

	for _, link := range links {
		inputArr := foundation.NewNSMutableArray()
		for _, surf := range m.inputs {
			ioClass := appleneuralengine.GetANEIOSurfaceObjectClass()
			inputArr.AddObject(ioClass.ObjectWithIOSurface(iosurface.IOSurfaceRef(surf)))
		}

		outputArr := foundation.NewNSMutableArray()
		for _, surf := range m.outputs {
			ioClass := appleneuralengine.GetANEIOSurfaceObjectClass()
			outputArr.AddObject(ioClass.ObjectWithIOSurface(iosurface.IOSurfaceRef(surf)))
		}

		lbInputIdx := foundation.NewNSMutableArray()
		lbInputIdx.AddObject(numClass.NumberWithInt(int32(link.LoopbackInputIdx)))

		lbOutputIdx := foundation.NewNSMutableArray()
		lbOutputIdx.AddObject(numClass.NumberWithInt(int32(link.LoopbackOutputIdx)))

		procIdx := numClass.NumberWithInt(int32(link.ProcedureIndex))
		txnHandle := numClass.NumberWithUnsignedLongLong(1)
		delay := numClass.NumberWithUnsignedLongLong(link.EnqueueDelay)
		memPoolId := numClass.NumberWithInt(0)

		reqClass := appleneuralengine.GetANEChainingRequestClass()
		reqObj := reqClass.ChainingRequestWithInputsOutputSetsLbInputSymbolIdLbOutputSymbolIdProcedureIndexSignalEventsTransactionHandleFwEnqueueDelayMemoryPoolId(
			inputArr, outputArr, lbInputIdx, lbOutputIdx, procIdx, nil, txnHandle, delay, memPoolId,
		)
		if reqObj == nil || reqObj.GetID() == 0 {
			return &ANEError{Op: "chain", Err: fmt.Errorf("failed to create chaining request for procedure %d", link.ProcedureIndex)}
		}

		ok, err := m.aneClient.PrepareChainingWithModelOptionsChainingReqQosError(
			m.aneModel, emptyOpts, reqObj, m.qosValue(),
		)
		if err != nil || !ok {
			return &ANEError{Op: "chain", Err: fmt.Errorf("prepare chaining failed for procedure %d: %w", link.ProcedureIndex, err)}
		}
	}
	return nil
}
