// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMLReplayCompileIdentifiers] class.
var (
	_GTMLReplayCompileIdentifiersClass     GTMLReplayCompileIdentifiersClass
	_GTMLReplayCompileIdentifiersClassOnce sync.Once
)

func getGTMLReplayCompileIdentifiersClass() GTMLReplayCompileIdentifiersClass {
	_GTMLReplayCompileIdentifiersClassOnce.Do(func() {
		_GTMLReplayCompileIdentifiersClass = GTMLReplayCompileIdentifiersClass{class: objc.GetClass("GTMLReplayCompileIdentifiers")}
	})
	return _GTMLReplayCompileIdentifiersClass
}

// GetGTMLReplayCompileIdentifiersClass returns the class object for GTMLReplayCompileIdentifiers.
func GetGTMLReplayCompileIdentifiersClass() GTMLReplayCompileIdentifiersClass {
	return getGTMLReplayCompileIdentifiersClass()
}

type GTMLReplayCompileIdentifiersClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMLReplayCompileIdentifiersClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMLReplayCompileIdentifiersClass) Alloc() GTMLReplayCompileIdentifiers {
	rv := objc.SendIfResponds[GTMLReplayCompileIdentifiers](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMLReplayCompileIdentifiers.DelegateId]
//   - [GTMLReplayCompileIdentifiers.SetDelegateId]
//   - [GTMLReplayCompileIdentifiers.EncodeWithCoder]
//   - [GTMLReplayCompileIdentifiers.OdixId]
//   - [GTMLReplayCompileIdentifiers.SetOdixId]
//   - [GTMLReplayCompileIdentifiers.InitWithCoder]
type GTMLReplayCompileIdentifiers struct {
	objectivec.Object
}

// GTMLReplayCompileIdentifiersFromID constructs a [GTMLReplayCompileIdentifiers] from an objc.ID.
func GTMLReplayCompileIdentifiersFromID(id objc.ID) GTMLReplayCompileIdentifiers {
	return GTMLReplayCompileIdentifiers{objectivec.Object{ID: id}}
}

// Ensure GTMLReplayCompileIdentifiers implements IGTMLReplayCompileIdentifiers.
var _ IGTMLReplayCompileIdentifiers = GTMLReplayCompileIdentifiers{}

// An interface definition for the [GTMLReplayCompileIdentifiers] class.
//
// # Methods
//
//   - [IGTMLReplayCompileIdentifiers.DelegateId]
//   - [IGTMLReplayCompileIdentifiers.SetDelegateId]
//   - [IGTMLReplayCompileIdentifiers.EncodeWithCoder]
//   - [IGTMLReplayCompileIdentifiers.OdixId]
//   - [IGTMLReplayCompileIdentifiers.SetOdixId]
//   - [IGTMLReplayCompileIdentifiers.InitWithCoder]
type IGTMLReplayCompileIdentifiers interface {
	objectivec.IObject

	// Topic: Methods

	DelegateId() uint64
	SetDelegateId(value uint64)
	EncodeWithCoder(coder foundation.INSCoder)
	OdixId() uint64
	SetOdixId(value uint64)
	InitWithCoder(coder foundation.INSCoder) GTMLReplayCompileIdentifiers
}

// Init initializes the instance.
func (g GTMLReplayCompileIdentifiers) Init() GTMLReplayCompileIdentifiers {
	rv := objc.SendIfResponds[GTMLReplayCompileIdentifiers](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMLReplayCompileIdentifiers) Autorelease() GTMLReplayCompileIdentifiers {
	rv := objc.SendIfResponds[GTMLReplayCompileIdentifiers](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMLReplayCompileIdentifiers creates a new GTMLReplayCompileIdentifiers instance.
func NewGTMLReplayCompileIdentifiers() GTMLReplayCompileIdentifiers {
	class := getGTMLReplayCompileIdentifiersClass()
	rv := objc.SendIfResponds[GTMLReplayCompileIdentifiers](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMLReplayCompileIdentifiersWithCoder(coder objectivec.IObject) GTMLReplayCompileIdentifiers {
	instance := getGTMLReplayCompileIdentifiersClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMLReplayCompileIdentifiers{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTMLReplayCompileIdentifiersFromID(rv)
}

func (g GTMLReplayCompileIdentifiers) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTMLReplayCompileIdentifiers) InitWithCoder(coder foundation.INSCoder) GTMLReplayCompileIdentifiers {
	rv := objc.SendIfResponds[GTMLReplayCompileIdentifiers](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTMLReplayCompileIdentifiersClass GTMLReplayCompileIdentifiersClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTMLReplayCompileIdentifiersClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}
func (_GTMLReplayCompileIdentifiersClass GTMLReplayCompileIdentifiersClass) UnarchiverClasses() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTMLReplayCompileIdentifiersClass.class), objc.Sel("unarchiverClasses"))
	return objectivec.Object{ID: rv}
}

func (g GTMLReplayCompileIdentifiers) DelegateId() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("delegateId"))
	return rv
}
func (g GTMLReplayCompileIdentifiers) SetDelegateId(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDelegateId:"), value)
}
func (g GTMLReplayCompileIdentifiers) OdixId() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("odixId"))
	return rv
}
func (g GTMLReplayCompileIdentifiers) SetOdixId(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setOdixId:"), value)
}
