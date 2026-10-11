// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// DTTapAuthorizedAPI protocol.
type DTTapAuthorizedAPI interface {
	objectivec.IObject

	// FetchDataNow protocol.
	FetchDataNow()

	// Pause protocol.
	Pause()

	// SetConfig protocol.
	SetConfig(config objectivec.IObject)

	// Start protocol.
	Start()

	// Stop protocol.
	Stop()

	// Unpause protocol.
	Unpause()
}

// DTTapAuthorizedAPIObject wraps an existing Objective-C object that conforms to the DTTapAuthorizedAPI protocol.
type DTTapAuthorizedAPIObject struct {
	objectivec.Object
}

func (o DTTapAuthorizedAPIObject) BaseObject() objectivec.Object {
	return o.Object
}

// DTTapAuthorizedAPIObjectFromID constructs a [DTTapAuthorizedAPIObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func DTTapAuthorizedAPIObjectFromID(id objc.ID) DTTapAuthorizedAPIObject {
	return DTTapAuthorizedAPIObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o DTTapAuthorizedAPIObject) FetchDataNow() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("fetchDataNow"))
}
func (o DTTapAuthorizedAPIObject) Pause() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("pause"))
}
func (o DTTapAuthorizedAPIObject) SetConfig(config objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setConfig:"), config)
}
func (o DTTapAuthorizedAPIObject) Start() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("start"))
}
func (o DTTapAuthorizedAPIObject) Stop() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("stop"))
}
func (o DTTapAuthorizedAPIObject) Unpause() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("unpause"))
}
