// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MPSExternalPluginBase protocol.
type MPSExternalPluginBase interface {
	objectivec.IObject

	// Device protocol.
	Device() objectivec.IObject

	// MaxBatchSize protocol.
	MaxBatchSize() uint64
}

// MPSExternalPluginBaseObject wraps an existing Objective-C object that conforms to the MPSExternalPluginBase protocol.
type MPSExternalPluginBaseObject struct {
	objectivec.Object
}

func (o MPSExternalPluginBaseObject) BaseObject() objectivec.Object {
	return o.Object
}

// MPSExternalPluginBaseObjectFromID constructs a [MPSExternalPluginBaseObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MPSExternalPluginBaseObjectFromID(id objc.ID) MPSExternalPluginBaseObject {
	return MPSExternalPluginBaseObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MPSExternalPluginBaseObject) Device() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("device"))
	return objectivec.Object{ID: rv}
}
func (o MPSExternalPluginBaseObject) MaxBatchSize() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxBatchSize"))
	return rv
}
