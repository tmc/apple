// Code generated from Apple documentation for espresso. DO NOT EDIT.

package espresso

import (
	"sync"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [EspressoFaceDetectedObject] class.
var (
	_EspressoFaceDetectedObjectClass     EspressoFaceDetectedObjectClass
	_EspressoFaceDetectedObjectClassOnce sync.Once
)

func getEspressoFaceDetectedObjectClass() EspressoFaceDetectedObjectClass {
	_EspressoFaceDetectedObjectClassOnce.Do(func() {
		_EspressoFaceDetectedObjectClass = EspressoFaceDetectedObjectClass{class: objc.GetClass("EspressoFaceDetectedObject")}
	})
	return _EspressoFaceDetectedObjectClass
}

// GetEspressoFaceDetectedObjectClass returns the class object for EspressoFaceDetectedObject.
func GetEspressoFaceDetectedObjectClass() EspressoFaceDetectedObjectClass {
	return getEspressoFaceDetectedObjectClass()
}

type EspressoFaceDetectedObjectClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ec EspressoFaceDetectedObjectClass) Class() objc.Class {
	return ec.class
}

// Alloc allocates memory for a new instance of the class.
func (ec EspressoFaceDetectedObjectClass) Alloc() EspressoFaceDetectedObject {
	rv := objc.SendIfResponds[EspressoFaceDetectedObject](objc.ID(ec.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [EspressoFaceDetectedObject.Bounds]
//   - [EspressoFaceDetectedObject.SetBounds]
//   - [EspressoFaceDetectedObject.Center]
//   - [EspressoFaceDetectedObject.SetCenter]
//   - [EspressoFaceDetectedObject.Confidence]
//   - [EspressoFaceDetectedObject.SetConfidence]
//   - [EspressoFaceDetectedObject.ObjectType]
//   - [EspressoFaceDetectedObject.SetObjectType]
//   - [EspressoFaceDetectedObject.InitWithOptionsXlocYlocSizeConfidence]
//   - [EspressoFaceDetectedObject.DebugDescription]
//   - [EspressoFaceDetectedObject.Description]
//   - [EspressoFaceDetectedObject.Hash]
//   - [EspressoFaceDetectedObject.Superclass]
type EspressoFaceDetectedObject struct {
	objectivec.Object
}

// EspressoFaceDetectedObjectFromID constructs a [EspressoFaceDetectedObject] from an objc.ID.
func EspressoFaceDetectedObjectFromID(id objc.ID) EspressoFaceDetectedObject {
	return EspressoFaceDetectedObject{objectivec.Object{ID: id}}
}

// Ensure EspressoFaceDetectedObject implements IEspressoFaceDetectedObject.
var _ IEspressoFaceDetectedObject = EspressoFaceDetectedObject{}

// An interface definition for the [EspressoFaceDetectedObject] class.
//
// # Methods
//
//   - [IEspressoFaceDetectedObject.Bounds]
//   - [IEspressoFaceDetectedObject.SetBounds]
//   - [IEspressoFaceDetectedObject.Center]
//   - [IEspressoFaceDetectedObject.SetCenter]
//   - [IEspressoFaceDetectedObject.Confidence]
//   - [IEspressoFaceDetectedObject.SetConfidence]
//   - [IEspressoFaceDetectedObject.ObjectType]
//   - [IEspressoFaceDetectedObject.SetObjectType]
//   - [IEspressoFaceDetectedObject.InitWithOptionsXlocYlocSizeConfidence]
//   - [IEspressoFaceDetectedObject.DebugDescription]
//   - [IEspressoFaceDetectedObject.Description]
//   - [IEspressoFaceDetectedObject.Hash]
//   - [IEspressoFaceDetectedObject.Superclass]
type IEspressoFaceDetectedObject interface {
	objectivec.IObject

	// Topic: Methods

	Bounds() corefoundation.CGRect
	SetBounds(value corefoundation.CGRect)
	Center() corefoundation.CGPoint
	SetCenter(value corefoundation.CGPoint)
	Confidence() float32
	SetConfidence(value float32)
	ObjectType() int64
	SetObjectType(value int64)
	InitWithOptionsXlocYlocSizeConfidence(xloc float32, yloc float32, size float32, confidence float32) EspressoFaceDetectedObject
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (e EspressoFaceDetectedObject) Init() EspressoFaceDetectedObject {
	rv := objc.SendIfResponds[EspressoFaceDetectedObject](e.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (e EspressoFaceDetectedObject) Autorelease() EspressoFaceDetectedObject {
	rv := objc.SendIfResponds[EspressoFaceDetectedObject](e.ID, objc.Sel("autorelease"))
	return rv
}

// NewEspressoFaceDetectedObject creates a new EspressoFaceDetectedObject instance.
func NewEspressoFaceDetectedObject() EspressoFaceDetectedObject {
	class := getEspressoFaceDetectedObjectClass()
	rv := objc.SendIfResponds[EspressoFaceDetectedObject](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewEspressoFaceDetectedObjectWithOptionsXlocYlocSizeConfidence(xloc float32, yloc float32, size float32, confidence float32) EspressoFaceDetectedObject {
	instance := getEspressoFaceDetectedObjectClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithOptionsXloc:yloc:size:confidence:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return EspressoFaceDetectedObject{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithOptionsXloc:yloc:size:confidence:"), xloc, yloc, size, confidence)
	return EspressoFaceDetectedObjectFromID(rv)
}

func (e EspressoFaceDetectedObject) InitWithOptionsXlocYlocSizeConfidence(xloc float32, yloc float32, size float32, confidence float32) EspressoFaceDetectedObject {
	rv := objc.SendIfResponds[EspressoFaceDetectedObject](e.ID, objc.Sel("initWithOptionsXloc:yloc:size:confidence:"), xloc, yloc, size, confidence)
	return rv
}

func (e EspressoFaceDetectedObject) Bounds() corefoundation.CGRect {
	rv := objc.SendIfResponds[corefoundation.CGRect](e.ID, objc.Sel("bounds"))
	return corefoundation.CGRect(rv)
}
func (e EspressoFaceDetectedObject) SetBounds(value corefoundation.CGRect) {
	objc.SendIfResponds[struct{}](e.ID, objc.Sel("setBounds:"), value)
}
func (e EspressoFaceDetectedObject) Center() corefoundation.CGPoint {
	rv := objc.SendIfResponds[corefoundation.CGPoint](e.ID, objc.Sel("center"))
	return corefoundation.CGPoint(rv)
}
func (e EspressoFaceDetectedObject) SetCenter(value corefoundation.CGPoint) {
	objc.SendIfResponds[struct{}](e.ID, objc.Sel("setCenter:"), value)
}
func (e EspressoFaceDetectedObject) Confidence() float32 {
	rv := objc.SendIfResponds[float32](e.ID, objc.Sel("confidence"))
	return rv
}
func (e EspressoFaceDetectedObject) SetConfidence(value float32) {
	objc.SendIfResponds[struct{}](e.ID, objc.Sel("setConfidence:"), value)
}
func (e EspressoFaceDetectedObject) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](e.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (e EspressoFaceDetectedObject) Description() string {
	rv := objc.SendIfResponds[objc.ID](e.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (e EspressoFaceDetectedObject) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](e.ID, objc.Sel("hash"))
	return rv
}
func (e EspressoFaceDetectedObject) ObjectType() int64 {
	rv := objc.SendIfResponds[int64](e.ID, objc.Sel("objectType"))
	return rv
}
func (e EspressoFaceDetectedObject) SetObjectType(value int64) {
	objc.SendIfResponds[struct{}](e.ID, objc.Sel("setObjectType:"), value)
}
func (e EspressoFaceDetectedObject) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](e.ID, objc.Sel("superclass"))
	return rv
}
