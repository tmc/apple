// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMLReplayIntermediate] class.
var (
	_GTMLReplayIntermediateClass     GTMLReplayIntermediateClass
	_GTMLReplayIntermediateClassOnce sync.Once
)

func getGTMLReplayIntermediateClass() GTMLReplayIntermediateClass {
	_GTMLReplayIntermediateClassOnce.Do(func() {
		_GTMLReplayIntermediateClass = GTMLReplayIntermediateClass{class: objc.GetClass("GTMLReplayIntermediate")}
	})
	return _GTMLReplayIntermediateClass
}

// GetGTMLReplayIntermediateClass returns the class object for GTMLReplayIntermediate.
func GetGTMLReplayIntermediateClass() GTMLReplayIntermediateClass {
	return getGTMLReplayIntermediateClass()
}

type GTMLReplayIntermediateClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMLReplayIntermediateClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMLReplayIntermediateClass) Alloc() GTMLReplayIntermediate {
	rv := objc.SendIfResponds[GTMLReplayIntermediate](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMLReplayIntermediate.CompileIds]
//   - [GTMLReplayIntermediate.SetCompileIds]
//   - [GTMLReplayIntermediate.EncodeWithCoder]
//   - [GTMLReplayIntermediate.Error]
//   - [GTMLReplayIntermediate.SetError]
//   - [GTMLReplayIntermediate.Index]
//   - [GTMLReplayIntermediate.SetIndex]
//   - [GTMLReplayIntermediate.IntermediateId]
//   - [GTMLReplayIntermediate.SetIntermediateId]
//   - [GTMLReplayIntermediate.IntermediateType]
//   - [GTMLReplayIntermediate.SetIntermediateType]
//   - [GTMLReplayIntermediate.Tensor]
//   - [GTMLReplayIntermediate.SetTensor]
//   - [GTMLReplayIntermediate.InitWithCoder]
type GTMLReplayIntermediate struct {
	objectivec.Object
}

// GTMLReplayIntermediateFromID constructs a [GTMLReplayIntermediate] from an objc.ID.
func GTMLReplayIntermediateFromID(id objc.ID) GTMLReplayIntermediate {
	return GTMLReplayIntermediate{objectivec.Object{ID: id}}
}

// Ensure GTMLReplayIntermediate implements IGTMLReplayIntermediate.
var _ IGTMLReplayIntermediate = GTMLReplayIntermediate{}

// An interface definition for the [GTMLReplayIntermediate] class.
//
// # Methods
//
//   - [IGTMLReplayIntermediate.CompileIds]
//   - [IGTMLReplayIntermediate.SetCompileIds]
//   - [IGTMLReplayIntermediate.EncodeWithCoder]
//   - [IGTMLReplayIntermediate.Error]
//   - [IGTMLReplayIntermediate.SetError]
//   - [IGTMLReplayIntermediate.Index]
//   - [IGTMLReplayIntermediate.SetIndex]
//   - [IGTMLReplayIntermediate.IntermediateId]
//   - [IGTMLReplayIntermediate.SetIntermediateId]
//   - [IGTMLReplayIntermediate.IntermediateType]
//   - [IGTMLReplayIntermediate.SetIntermediateType]
//   - [IGTMLReplayIntermediate.Tensor]
//   - [IGTMLReplayIntermediate.SetTensor]
//   - [IGTMLReplayIntermediate.InitWithCoder]
type IGTMLReplayIntermediate interface {
	objectivec.IObject

	// Topic: Methods

	CompileIds() IGTMLReplayCompileIdentifiers
	SetCompileIds(value IGTMLReplayCompileIdentifiers)
	EncodeWithCoder(coder foundation.INSCoder)
	Error() foundation.NSError
	SetError(value foundation.NSError)
	Index() int64
	SetIndex(value int64)
	IntermediateId() string
	SetIntermediateId(value string)
	IntermediateType() int64
	SetIntermediateType(value int64)
	Tensor() IGTMLTensor
	SetTensor(value IGTMLTensor)
	InitWithCoder(coder foundation.INSCoder) GTMLReplayIntermediate
}

// Init initializes the instance.
func (g GTMLReplayIntermediate) Init() GTMLReplayIntermediate {
	rv := objc.SendIfResponds[GTMLReplayIntermediate](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMLReplayIntermediate) Autorelease() GTMLReplayIntermediate {
	rv := objc.SendIfResponds[GTMLReplayIntermediate](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMLReplayIntermediate creates a new GTMLReplayIntermediate instance.
func NewGTMLReplayIntermediate() GTMLReplayIntermediate {
	class := getGTMLReplayIntermediateClass()
	rv := objc.SendIfResponds[GTMLReplayIntermediate](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMLReplayIntermediateWithCoder(coder objectivec.IObject) GTMLReplayIntermediate {
	instance := getGTMLReplayIntermediateClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMLReplayIntermediate{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTMLReplayIntermediateFromID(rv)
}

func (g GTMLReplayIntermediate) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTMLReplayIntermediate) InitWithCoder(coder foundation.INSCoder) GTMLReplayIntermediate {
	rv := objc.SendIfResponds[GTMLReplayIntermediate](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTMLReplayIntermediateClass GTMLReplayIntermediateClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTMLReplayIntermediateClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}
func (_GTMLReplayIntermediateClass GTMLReplayIntermediateClass) UnarchiverClasses() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTMLReplayIntermediateClass.class), objc.Sel("unarchiverClasses"))
	return objectivec.Object{ID: rv}
}

func (g GTMLReplayIntermediate) CompileIds() IGTMLReplayCompileIdentifiers {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("compileIds"))
	return GTMLReplayCompileIdentifiersFromID(objc.ID(rv))
}
func (g GTMLReplayIntermediate) SetCompileIds(value IGTMLReplayCompileIdentifiers) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCompileIds:"), value)
}
func (g GTMLReplayIntermediate) Error() foundation.NSError {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("error"))
	return foundation.NSErrorFromID(objc.ID(rv))
}
func (g GTMLReplayIntermediate) SetError(value foundation.NSError) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setError:"), value)
}
func (g GTMLReplayIntermediate) Index() int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("index"))
	return rv
}
func (g GTMLReplayIntermediate) SetIndex(value int64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setIndex:"), value)
}
func (g GTMLReplayIntermediate) IntermediateId() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("intermediateId"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTMLReplayIntermediate) SetIntermediateId(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setIntermediateId:"), objc.String(value))
}
func (g GTMLReplayIntermediate) IntermediateType() int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("intermediateType"))
	return rv
}
func (g GTMLReplayIntermediate) SetIntermediateType(value int64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setIntermediateType:"), value)
}
func (g GTMLReplayIntermediate) Tensor() IGTMLTensor {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("tensor"))
	return GTMLTensorFromID(objc.ID(rv))
}
func (g GTMLReplayIntermediate) SetTensor(value IGTMLTensor) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTensor:"), value)
}
