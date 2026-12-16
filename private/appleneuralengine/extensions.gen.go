// Code generated from Apple documentation for appleneuralengine. DO NOT EDIT.

package appleneuralengine

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var completionHandlerAssocKey struct{}

// CompletionHandlerBinding keeps an Objective-C completion block alive while
// a request is in flight. Call Release once completion has fired (or on error).
type CompletionHandlerBinding struct {
	requestID objc.ID
	cleanup   func()
	once      sync.Once
}

// Release detaches and releases the retained completion block.
func (b *CompletionHandlerBinding) Release() {
	if b == nil {
		return
	}
	b.once.Do(func() {
		if b.requestID != 0 {
			objc.SendIfResponds[struct{}](b.requestID, objc.Sel("setCompletionHandler:"), objc.ID(0))
			objectivec.Objc_setAssociatedObject(
				objectivec.Object{ID: b.requestID},
				unsafe.Pointer(&completionHandlerAssocKey),
				objectivec.Object{},
				objectivec.OBJC_ASSOCIATION_RETAIN_NONATOMIC,
			)
		}
		if b.cleanup != nil {
			b.cleanup()
		}
	})
}

// SetCompletionHandlerRetained sets a completion handler and retains the block
// via associated object to avoid premature release on async paths.
//
// The handler takes one BOOL. The framework invokes setCompletionHandler:'s
// block with a single argument, established from runtime evidence rather than
// from the header: the pinned _ANERequest.h declares the property as an opaque
// "id /* block */", and an ObjC block encoding is "@?", which carries no inner
// signature at all. A block must therefore be treated as arity-unknown, never
// as arity-0 and never as taking an error.
//
// This helper previously declared func(bool, error) and read a second register
// that the caller never set. Under the arm64 procedure call standard a callee
// reading FEWER arguments than were passed is safe, while one reading MORE is
// not: the extra register holds whatever was left there, and consuming it as
// an NSError sends a message to a non-object. That is the SIGSEGV reported
// against this path.
func (a ANERequest) SetCompletionHandlerRetained(handler BoolHandler) *CompletionHandlerBinding {
	if a.ID == 0 {
		return nil
	}
	blockID, blockCleanup := NewBoolBlock(handler)
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setCompletionHandler:"), blockID)
	objectivec.Objc_setAssociatedObject(
		objectivec.Object{ID: a.ID},
		unsafe.Pointer(&completionHandlerAssocKey),
		objectivec.Object{ID: blockID},
		objectivec.OBJC_ASSOCIATION_RETAIN_NONATOMIC,
	)
	return &CompletionHandlerBinding{requestID: a.ID, cleanup: blockCleanup}
}

// ClearCompletionHandler clears and releases any retained completion handler.
func (a ANERequest) ClearCompletionHandler() {
	(&CompletionHandlerBinding{requestID: a.ID}).Release()
}

// DoEvaluateWithModelOptionsRequestQosCompletionEventHandlerError wraps the
// completionEvent argument with a typed BoolError handler block.
//
// The caller must keep the returned release func alive until completion has
// fired, then call it exactly once.
func (a ANEVirtualClient) DoEvaluateWithModelOptionsRequestQosCompletionEventHandlerError(model objectivec.IObject, options objectivec.IObject, request objectivec.IObject, qos uint32, handler BoolErrorHandler) (ok bool, release func(), err error) {
	if a.ID == 0 {
		return false, nil, nil
	}
	blockID, blockCleanup := NewBoolErrorBlock(handler)
	ok, err = a.DoEvaluateWithModelOptionsRequestQosCompletionEventError(model, options, request, qos, objectivec.Object{ID: blockID})
	if !ok || err != nil {
		blockCleanup()
		return ok, nil, err
	}
	return ok, blockCleanup, nil
}

// DoEvaluateWithModelLegacyOptionsRequestQosCompletionEventHandlerError wraps
// legacy completionEvent with a typed BoolError handler block.
//
// The caller must keep the returned release func alive until completion has
// fired, then call it exactly once.
func (a ANEVirtualClient) DoEvaluateWithModelLegacyOptionsRequestQosCompletionEventHandlerError(legacy objectivec.IObject, options objectivec.IObject, request objectivec.IObject, qos uint32, handler BoolErrorHandler) (ok bool, release func(), err error) {
	if a.ID == 0 {
		return false, nil, nil
	}
	blockID, blockCleanup := NewBoolErrorBlock(handler)
	ok, err = a.DoEvaluateWithModelLegacyOptionsRequestQosCompletionEventError(legacy, options, request, qos, objectivec.Object{ID: blockID})
	if !ok || err != nil {
		blockCleanup()
		return ok, nil, err
	}
	return ok, blockCleanup, nil
}

// ModelWithMILTextWeightsOptionsPlistIsMILModel calls
// modelWithMILText:weights:optionsPlist:isMILModel: when available, and falls
// back to alloc/initWithNetworkText:weights:optionsPlist:isMILModel: when the
// class factory selector is absent.
func (_ANEInMemoryModelDescriptorClass ANEInMemoryModelDescriptorClass) ModelWithMILTextWeightsOptionsPlistIsMILModel(mILText objectivec.IObject, weights objectivec.IObject, plist objectivec.IObject, isMILModel bool) objectivec.IObject {
	sel := objc.Sel("modelWithMILText:weights:optionsPlist:isMILModel:")
	if objc.RespondsToSelector(objc.ID(_ANEInMemoryModelDescriptorClass.class), sel) {
		rv := objc.SendIfResponds[objc.ID](objc.ID(_ANEInMemoryModelDescriptorClass.class), sel, mILText, weights, plist, isMILModel)
		return objectivec.Object{ID: rv}
	}
	return NewANEInMemoryModelDescriptorWithNetworkTextWeightsOptionsPlistIsMILModel(mILText, weights, plist, isMILModel).Autorelease()
}
