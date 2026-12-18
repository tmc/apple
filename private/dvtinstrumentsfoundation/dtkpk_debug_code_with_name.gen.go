// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTKPKDebugCodeWithName] class.
var (
	_DTKPKDebugCodeWithNameClass     DTKPKDebugCodeWithNameClass
	_DTKPKDebugCodeWithNameClassOnce sync.Once
)

func getDTKPKDebugCodeWithNameClass() DTKPKDebugCodeWithNameClass {
	_DTKPKDebugCodeWithNameClassOnce.Do(func() {
		_DTKPKDebugCodeWithNameClass = DTKPKDebugCodeWithNameClass{class: objc.GetClass("DTKPKDebugCodeWithName")}
	})
	return _DTKPKDebugCodeWithNameClass
}

// GetDTKPKDebugCodeWithNameClass returns the class object for DTKPKDebugCodeWithName.
func GetDTKPKDebugCodeWithNameClass() DTKPKDebugCodeWithNameClass {
	return getDTKPKDebugCodeWithNameClass()
}

type DTKPKDebugCodeWithNameClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTKPKDebugCodeWithNameClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTKPKDebugCodeWithNameClass) Alloc() DTKPKDebugCodeWithName {
	rv := objc.SendIfResponds[DTKPKDebugCodeWithName](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTKPKDebugCodeWithName.EncodeWithCoder]
//   - [DTKPKDebugCodeWithName.Name]
//   - [DTKPKDebugCodeWithName.InitWithCoder]
//   - [DTKPKDebugCodeWithName.InitWithValueName]
type DTKPKDebugCodeWithName struct {
	objectivec.Object
}

// DTKPKDebugCodeWithNameFromID constructs a [DTKPKDebugCodeWithName] from an objc.ID.
func DTKPKDebugCodeWithNameFromID(id objc.ID) DTKPKDebugCodeWithName {
	return DTKPKDebugCodeWithName{objectivec.Object{ID: id}}
}

// Ensure DTKPKDebugCodeWithName implements IDTKPKDebugCodeWithName.
var _ IDTKPKDebugCodeWithName = DTKPKDebugCodeWithName{}

// An interface definition for the [DTKPKDebugCodeWithName] class.
//
// # Methods
//
//   - [IDTKPKDebugCodeWithName.EncodeWithCoder]
//   - [IDTKPKDebugCodeWithName.Name]
//   - [IDTKPKDebugCodeWithName.InitWithCoder]
//   - [IDTKPKDebugCodeWithName.InitWithValueName]
type IDTKPKDebugCodeWithName interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	Name() string
	InitWithCoder(coder foundation.INSCoder) DTKPKDebugCodeWithName
	InitWithValueName(value uint32, name objectivec.IObject) DTKPKDebugCodeWithName
}

// Init initializes the instance.
func (d DTKPKDebugCodeWithName) Init() DTKPKDebugCodeWithName {
	rv := objc.SendIfResponds[DTKPKDebugCodeWithName](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTKPKDebugCodeWithName) Autorelease() DTKPKDebugCodeWithName {
	rv := objc.SendIfResponds[DTKPKDebugCodeWithName](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTKPKDebugCodeWithName creates a new DTKPKDebugCodeWithName instance.
func NewDTKPKDebugCodeWithName() DTKPKDebugCodeWithName {
	class := getDTKPKDebugCodeWithNameClass()
	rv := objc.SendIfResponds[DTKPKDebugCodeWithName](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTKPKDebugCodeWithNameWithCoder(coder objectivec.IObject) DTKPKDebugCodeWithName {
	instance := getDTKPKDebugCodeWithNameClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTKPKDebugCodeWithName{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DTKPKDebugCodeWithNameFromID(rv)
}

func NewDTKPKDebugCodeWithNameWithValueName(value uint32, name objectivec.IObject) DTKPKDebugCodeWithName {
	instance := getDTKPKDebugCodeWithNameClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithValue:name:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTKPKDebugCodeWithName{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithValue:name:"), value, name)
	return DTKPKDebugCodeWithNameFromID(rv)
}

func (d DTKPKDebugCodeWithName) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (d DTKPKDebugCodeWithName) InitWithCoder(coder foundation.INSCoder) DTKPKDebugCodeWithName {
	rv := objc.SendIfResponds[DTKPKDebugCodeWithName](d.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}
func (d DTKPKDebugCodeWithName) InitWithValueName(value uint32, name objectivec.IObject) DTKPKDebugCodeWithName {
	rv := objc.SendIfResponds[DTKPKDebugCodeWithName](d.ID, objc.Sel("initWithValue:name:"), value, name)
	return rv
}

func (_DTKPKDebugCodeWithNameClass DTKPKDebugCodeWithNameClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DTKPKDebugCodeWithNameClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (d DTKPKDebugCodeWithName) Name() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
