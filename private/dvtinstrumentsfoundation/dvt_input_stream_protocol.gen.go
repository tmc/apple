// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// DVTInputStream protocol.
type DVTInputStream interface {
	objectivec.IObject

	// HasData protocol.
	HasData() bool

	// PeekError protocol.
	PeekError(peek uint64) (objectivec.IObject, error)

	// ReadError protocol.
	ReadError(read uint64) (objectivec.IObject, error)

	// SupportsPeek protocol.
	SupportsPeek() bool
}

// DVTInputStreamObject wraps an existing Objective-C object that conforms to the DVTInputStream protocol.
type DVTInputStreamObject struct {
	objectivec.Object
}

func (o DVTInputStreamObject) BaseObject() objectivec.Object {
	return o.Object
}

// DVTInputStreamObjectFromID constructs a [DVTInputStreamObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func DVTInputStreamObjectFromID(id objc.ID) DVTInputStreamObject {
	return DVTInputStreamObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o DVTInputStreamObject) HasData() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("hasData"))
	return rv
}
func (o DVTInputStreamObject) PeekError(peek uint64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("peek:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "peek:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("peek:error:"), peek)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o DVTInputStreamObject) ReadError(read uint64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("read:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "read:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("read:error:"), read)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o DVTInputStreamObject) SupportsPeek() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsPeek"))
	return rv
}
