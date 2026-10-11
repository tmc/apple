// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostStackFrame] class.
var (
	_SignpostStackFrameClass     SignpostStackFrameClass
	_SignpostStackFrameClassOnce sync.Once
)

func getSignpostStackFrameClass() SignpostStackFrameClass {
	_SignpostStackFrameClassOnce.Do(func() {
		_SignpostStackFrameClass = SignpostStackFrameClass{class: objc.GetClass("SignpostStackFrame")}
	})
	return _SignpostStackFrameClass
}

// GetSignpostStackFrameClass returns the class object for SignpostStackFrame.
func GetSignpostStackFrameClass() SignpostStackFrameClass {
	return getSignpostStackFrameClass()
}

type SignpostStackFrameClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostStackFrameClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostStackFrameClass) Alloc() SignpostStackFrame {
	rv := objc.SendIfResponds[SignpostStackFrame](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostStackFrame._serializableArrayRepresentation]
//   - [SignpostStackFrame.InitWithUUIDOffset]
//   - [SignpostStackFrame.InitWithArrayRepresentation]
//   - [SignpostStackFrame.SymbolOwnerUUID]
//   - [SignpostStackFrame.Offset]
type SignpostStackFrame struct {
	objectivec.Object
}

// SignpostStackFrameFromID constructs a [SignpostStackFrame] from an objc.ID.
func SignpostStackFrameFromID(id objc.ID) SignpostStackFrame {
	return SignpostStackFrame{objectivec.Object{ID: id}}
}

// Ensure SignpostStackFrame implements ISignpostStackFrame.
var _ ISignpostStackFrame = SignpostStackFrame{}

// An interface definition for the [SignpostStackFrame] class.
//
// # Methods
//
//   - [ISignpostStackFrame._serializableArrayRepresentation]
//   - [ISignpostStackFrame.InitWithUUIDOffset]
//   - [ISignpostStackFrame.InitWithArrayRepresentation]
//   - [ISignpostStackFrame.SymbolOwnerUUID]
//   - [ISignpostStackFrame.Offset]
type ISignpostStackFrame interface {
	objectivec.IObject

	// Topic: Methods

	_serializableArrayRepresentation() objectivec.IObject
	InitWithUUIDOffset(uuid objectivec.IObject, offset uint64) SignpostStackFrame
	InitWithArrayRepresentation(representation objectivec.IObject) SignpostStackFrame
	SymbolOwnerUUID() foundation.NSUUID
	Offset() uint64
}

// Init initializes the instance.
func (s SignpostStackFrame) Init() SignpostStackFrame {
	rv := objc.SendIfResponds[SignpostStackFrame](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostStackFrame) Autorelease() SignpostStackFrame {
	rv := objc.SendIfResponds[SignpostStackFrame](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostStackFrame creates a new SignpostStackFrame instance.
func NewSignpostStackFrame() SignpostStackFrame {
	class := getSignpostStackFrameClass()
	rv := objc.SendIfResponds[SignpostStackFrame](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSignpostStackFrameWithArrayRepresentation(representation objectivec.IObject) SignpostStackFrame {
	instance := getSignpostStackFrameClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithArrayRepresentation:"), representation)
	return SignpostStackFrameFromID(rv)
}

func NewSignpostStackFrameWithUUIDOffset(uuid objectivec.IObject, offset uint64) SignpostStackFrame {
	instance := getSignpostStackFrameClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithUUID:offset:"), uuid, offset)
	return SignpostStackFrameFromID(rv)
}

func (s SignpostStackFrame) _serializableArrayRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_serializableArrayRepresentation"))
	return objectivec.Object{ID: rv}
}

// SerializableArrayRepresentation is an exported wrapper for the private method _serializableArrayRepresentation.
func (s SignpostStackFrame) SerializableArrayRepresentation() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_serializableArrayRepresentation")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_serializableArrayRepresentation"}
		return nil, err
	}
	return s._serializableArrayRepresentation(), nil
}

// CanSerializableArrayRepresentation reports whether the receiver responds to the private selector _serializableArrayRepresentation.
func (s SignpostStackFrame) CanSerializableArrayRepresentation() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_serializableArrayRepresentation"))
}
func (s SignpostStackFrame) InitWithUUIDOffset(uuid objectivec.IObject, offset uint64) SignpostStackFrame {
	rv := objc.SendIfResponds[SignpostStackFrame](s.ID, objc.Sel("initWithUUID:offset:"), uuid, offset)
	return rv
}
func (s SignpostStackFrame) InitWithArrayRepresentation(representation objectivec.IObject) SignpostStackFrame {
	rv := objc.SendIfResponds[SignpostStackFrame](s.ID, objc.Sel("initWithArrayRepresentation:"), representation)
	return rv
}

func (s SignpostStackFrame) SymbolOwnerUUID() foundation.NSUUID {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("symbolOwnerUUID"))
	return foundation.NSUUIDFromID(objc.ID(rv))
}
func (s SignpostStackFrame) Offset() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("offset"))
	return rv
}
