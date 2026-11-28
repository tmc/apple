// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTL4CompilerTask protocol.
type MTL4CompilerTask interface {
	objectivec.IObject

	// Compiler protocol.
	Compiler() objectivec.IObject

	// Status protocol.
	Status() int64

	// WaitUntilCompleted protocol.
	WaitUntilCompleted()
}

// MTL4CompilerTaskObject wraps an existing Objective-C object that conforms to the MTL4CompilerTask protocol.
type MTL4CompilerTaskObject struct {
	objectivec.Object
}

func (o MTL4CompilerTaskObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTL4CompilerTaskObjectFromID constructs a [MTL4CompilerTaskObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTL4CompilerTaskObjectFromID(id objc.ID) MTL4CompilerTaskObject {
	return MTL4CompilerTaskObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTL4CompilerTaskObject) Compiler() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("compiler"))
	return objectivec.Object{ID: rv}
}
func (o MTL4CompilerTaskObject) Status() int64 {
	rv := objc.SendIfResponds[int64](o.ID, objc.Sel("status"))
	return rv
}
func (o MTL4CompilerTaskObject) WaitUntilCompleted() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("waitUntilCompleted"))
}
