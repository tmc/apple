// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// DTScreenshotRequestServiceAPI protocol.
type DTScreenshotRequestServiceAPI interface {
	objectivec.IObject

	// TakeScreenshot protocol.
	TakeScreenshot() objectivec.IObject
}

// DTScreenshotRequestServiceAPIObject wraps an existing Objective-C object that conforms to the DTScreenshotRequestServiceAPI protocol.
type DTScreenshotRequestServiceAPIObject struct {
	objectivec.Object
}

func (o DTScreenshotRequestServiceAPIObject) BaseObject() objectivec.Object {
	return o.Object
}

// DTScreenshotRequestServiceAPIObjectFromID constructs a [DTScreenshotRequestServiceAPIObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func DTScreenshotRequestServiceAPIObjectFromID(id objc.ID) DTScreenshotRequestServiceAPIObject {
	return DTScreenshotRequestServiceAPIObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o DTScreenshotRequestServiceAPIObject) TakeScreenshot() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("takeScreenshot"))
	return objectivec.Object{ID: rv}
}
