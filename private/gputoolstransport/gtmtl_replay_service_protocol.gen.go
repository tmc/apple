// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTMTLReplayService protocol.
type GTMTLReplayService interface {
	objectivec.IObject

	// Cancel protocol.
	Cancel(cancel uint64) bool

	// Decode protocol.
	Decode(decode objectivec.IObject) objectivec.IObject

	// Display protocol.
	Display(display objectivec.IObject)

	// Fetch protocol.
	Fetch(fetch objectivec.IObject) objectivec.IObject

	// FetchInto protocol.
	FetchInto(into objectivec.IObject) objectivec.IObject

	// LoadError protocol.
	LoadError(load objectivec.IObject) (bool, error)

	// Pause protocol.
	Pause(pause uint64) bool

	// Profile protocol.
	Profile(profile objectivec.IObject) objectivec.IObject

	// Query protocol.
	Query(query objectivec.IObject) objectivec.IObject

	// Raytrace protocol.
	Raytrace(raytrace objectivec.IObject) objectivec.IObject

	// Resume protocol.
	Resume(resume uint64) bool

	// Shaderdebug protocol.
	Shaderdebug(shaderdebug objectivec.IObject) objectivec.IObject

	// TerminateProcess protocol.
	TerminateProcess()

	// Update protocol.
	Update(update objectivec.IObject) objectivec.IObject
}

// GTMTLReplayServiceObject wraps an existing Objective-C object that conforms to the GTMTLReplayService protocol.
type GTMTLReplayServiceObject struct {
	objectivec.Object
}

func (o GTMTLReplayServiceObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTMTLReplayServiceObjectFromID constructs a [GTMTLReplayServiceObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTMTLReplayServiceObjectFromID(id objc.ID) GTMTLReplayServiceObject {
	return GTMTLReplayServiceObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTMTLReplayServiceObject) Cancel(cancel uint64) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("cancel:"), cancel)
	return rv
}
func (o GTMTLReplayServiceObject) Decode(decode objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("decode:"), decode)
	return objectivec.Object{ID: rv}
}
func (o GTMTLReplayServiceObject) Display(display objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("display:"), display)
}
func (o GTMTLReplayServiceObject) Fetch(fetch objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("fetch:"), fetch)
	return objectivec.Object{ID: rv}
}
func (o GTMTLReplayServiceObject) FetchInto(into objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("fetchInto:"), into)
	return objectivec.Object{ID: rv}
}
func (o GTMTLReplayServiceObject) LoadError(load objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("load:error:")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "load:error:"}
	}
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("load:error:"), load)
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o GTMTLReplayServiceObject) Pause(pause uint64) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("pause:"), pause)
	return rv
}
func (o GTMTLReplayServiceObject) Profile(profile objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("profile:"), profile)
	return objectivec.Object{ID: rv}
}
func (o GTMTLReplayServiceObject) Query(query objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("query:"), query)
	return objectivec.Object{ID: rv}
}
func (o GTMTLReplayServiceObject) Raytrace(raytrace objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("raytrace:"), raytrace)
	return objectivec.Object{ID: rv}
}
func (o GTMTLReplayServiceObject) Resume(resume uint64) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("resume:"), resume)
	return rv
}
func (o GTMTLReplayServiceObject) Shaderdebug(shaderdebug objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("shaderdebug:"), shaderdebug)
	return objectivec.Object{ID: rv}
}
func (o GTMTLReplayServiceObject) TerminateProcess() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("terminateProcess"))
}
func (o GTMTLReplayServiceObject) Update(update objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("update:"), update)
	return objectivec.Object{ID: rv}
}
