// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTDebugService protocol.
type GTDebugService interface {
	objectivec.IObject

	// CompleteURL protocol.
	CompleteURL(url foundation.NSURL) objectivec.IObject

	// FetchCompletionHandler protocol.
	FetchCompletionHandler(fetch objectivec.IObject, handler GTDebugFetchResponseHandler)

	// Find protocol.
	Find(find objectivec.IObject) objectivec.IObject

	// Go protocol.
	Go(go_ objectivec.IObject) objectivec.IObject

	// Info protocol.
	Info(info objectivec.IObject) objectivec.IObject

	// List protocol.
	List(list objectivec.IObject) objectivec.IObject

	// LoadTraceProgressHandlerCompletionHandler protocol.
	LoadTraceProgressHandlerCompletionHandler(trace objectivec.IObject, handler ObjectHandler, handler2 ErrorHandler)

	// ProfileEmbed protocol.
	ProfileEmbed() objectivec.IObject

	// ProfileListSessions protocol.
	ProfileListSessions() objectivec.IObject

	// ProfileLoad protocol.
	ProfileLoad(load int64)

	// ProfileRun protocol.
	ProfileRun(run objectivec.IObject)

	// SessionStatus protocol.
	SessionStatus() objectivec.IObject

	// SetAnchorPID protocol.
	SetAnchorPID(pid int32)

	// SetIdleTimeout protocol.
	SetIdleTimeout(timeout float64)

	// Terminate protocol.
	Terminate()
}

// GTDebugServiceObject wraps an existing Objective-C object that conforms to the GTDebugService protocol.
type GTDebugServiceObject struct {
	objectivec.Object
}

func (o GTDebugServiceObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTDebugServiceObjectFromID constructs a [GTDebugServiceObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTDebugServiceObjectFromID(id objc.ID) GTDebugServiceObject {
	return GTDebugServiceObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTDebugServiceObject) CompleteURL(url foundation.NSURL) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("completeURL:"), url)
	return objectivec.Object{ID: rv}
}
func (o GTDebugServiceObject) FetchCompletionHandler(fetch objectivec.IObject, handler GTDebugFetchResponseHandler) {
	_block1, _cleanup1 := NewGTDebugFetchResponseBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("fetch:completionHandler:"), fetch, _block1)
}
func (o GTDebugServiceObject) Find(find objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("find:"), find)
	return objectivec.Object{ID: rv}
}
func (o GTDebugServiceObject) Go(go_ objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("go:"), go_)
	return objectivec.Object{ID: rv}
}
func (o GTDebugServiceObject) Info(info objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("info:"), info)
	return objectivec.Object{ID: rv}
}
func (o GTDebugServiceObject) List(list objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("list:"), list)
	return objectivec.Object{ID: rv}
}
func (o GTDebugServiceObject) LoadTraceProgressHandlerCompletionHandler(trace objectivec.IObject, handler ObjectHandler, handler2 ErrorHandler) {
	_block1, _cleanup1 := NewObjectBlock(handler)
	defer _cleanup1()
	_block2, _cleanup2 := NewErrorBlock(handler2)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("loadTrace:progressHandler:completionHandler:"), trace, _block1, _block2)
}
func (o GTDebugServiceObject) ProfileEmbed() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("profileEmbed"))
	return objectivec.Object{ID: rv}
}
func (o GTDebugServiceObject) ProfileListSessions() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("profileListSessions"))
	return objectivec.Object{ID: rv}
}
func (o GTDebugServiceObject) ProfileLoad(load int64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("profileLoad:"), load)
}
func (o GTDebugServiceObject) ProfileRun(run objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("profileRun:"), run)
}
func (o GTDebugServiceObject) SessionStatus() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("sessionStatus"))
	return objectivec.Object{ID: rv}
}
func (o GTDebugServiceObject) SetAnchorPID(pid int32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setAnchorPID:"), pid)
}
func (o GTDebugServiceObject) SetIdleTimeout(timeout float64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setIdleTimeout:"), timeout)
}
func (o GTDebugServiceObject) Terminate() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("terminate"))
}
