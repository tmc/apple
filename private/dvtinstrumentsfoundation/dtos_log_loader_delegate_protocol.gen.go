// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// DTOSLogLoaderDelegate protocol.
type DTOSLogLoaderDelegate interface {
	objectivec.IObject

	// LogLoaderNeedsFetchNow protocol.
	LogLoaderNeedsFetchNow(now objectivec.IObject)
}

// DTOSLogLoaderDelegateObject wraps an existing Objective-C object that conforms to the DTOSLogLoaderDelegate protocol.
type DTOSLogLoaderDelegateObject struct {
	objectivec.Object
}

func (o DTOSLogLoaderDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// DTOSLogLoaderDelegateObjectFromID constructs a [DTOSLogLoaderDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func DTOSLogLoaderDelegateObjectFromID(id objc.ID) DTOSLogLoaderDelegateObject {
	return DTOSLogLoaderDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o DTOSLogLoaderDelegateObject) LogLoaderNeedsFetchNow(now objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("logLoaderNeedsFetchNow:"), now)
}
