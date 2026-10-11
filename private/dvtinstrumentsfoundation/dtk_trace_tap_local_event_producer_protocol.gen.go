// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// DTKTraceTapLocalEventProducer protocol.
type DTKTraceTapLocalEventProducer interface {
	objectivec.IObject

	// Pause protocol.
	Pause()

	// Start protocol.
	Start()

	// Stop protocol.
	Stop()

	// Unpause protocol.
	Unpause()
}

// DTKTraceTapLocalEventProducerObject wraps an existing Objective-C object that conforms to the DTKTraceTapLocalEventProducer protocol.
type DTKTraceTapLocalEventProducerObject struct {
	objectivec.Object
}

func (o DTKTraceTapLocalEventProducerObject) BaseObject() objectivec.Object {
	return o.Object
}

// DTKTraceTapLocalEventProducerObjectFromID constructs a [DTKTraceTapLocalEventProducerObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func DTKTraceTapLocalEventProducerObjectFromID(id objc.ID) DTKTraceTapLocalEventProducerObject {
	return DTKTraceTapLocalEventProducerObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o DTKTraceTapLocalEventProducerObject) Pause() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("pause"))
}
func (o DTKTraceTapLocalEventProducerObject) Start() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("start"))
}
func (o DTKTraceTapLocalEventProducerObject) Stop() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("stop"))
}
func (o DTKTraceTapLocalEventProducerObject) Unpause() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("unpause"))
}
