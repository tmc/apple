// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// DVTOutputStream protocol.
type DVTOutputStream interface {
	objectivec.IObject

	// CreateNextStream protocol.
	CreateNextStream(stream *objc.ID) objectivec.IObject

	// HasSpace protocol.
	HasSpace() bool

	// WriteError protocol.
	WriteError(write objectivec.IObject) (int64, error)
}

// DVTOutputStreamObject wraps an existing Objective-C object that conforms to the DVTOutputStream protocol.
type DVTOutputStreamObject struct {
	objectivec.Object
}

func (o DVTOutputStreamObject) BaseObject() objectivec.Object {
	return o.Object
}

// DVTOutputStreamObjectFromID constructs a [DVTOutputStreamObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func DVTOutputStreamObjectFromID(id objc.ID) DVTOutputStreamObject {
	return DVTOutputStreamObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o DVTOutputStreamObject) CreateNextStream(stream *objc.ID) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("createNextStream:"), unsafe.Pointer(stream))
	return objectivec.Object{ID: rv}
}
func (o DVTOutputStreamObject) HasSpace() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("hasSpace"))
	return rv
}
func (o DVTOutputStreamObject) WriteError(write objectivec.IObject) (int64, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("write:error:")) {
		return 0, &objc.UnrecognizedSelectorError{Selector: "write:error:"}
	}
	rv, err := objc.SendWithError[int64](o.ID, objc.Sel("write:error:"), write)
	if err != nil {
		return 0, err
	}
	return rv, nil
}
