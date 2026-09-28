// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMProcessingInstruction] class.
var (
	_DOMProcessingInstructionClass     DOMProcessingInstructionClass
	_DOMProcessingInstructionClassOnce sync.Once
)

func getDOMProcessingInstructionClass() DOMProcessingInstructionClass {
	_DOMProcessingInstructionClassOnce.Do(func() {
		_DOMProcessingInstructionClass = DOMProcessingInstructionClass{class: objc.GetClass("DOMProcessingInstruction")}
	})
	return _DOMProcessingInstructionClass
}

// GetDOMProcessingInstructionClass returns the class object for DOMProcessingInstruction.
func GetDOMProcessingInstructionClass() DOMProcessingInstructionClass {
	return getDOMProcessingInstructionClass()
}

type DOMProcessingInstructionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMProcessingInstructionClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMProcessingInstructionClass) Alloc() DOMProcessingInstruction {
	rv := objc.Send[DOMProcessingInstruction](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMProcessingInstruction.Target]
//
// See: https://developer.apple.com/documentation/WebKit/DOMProcessingInstruction
type DOMProcessingInstruction struct {
	DOMCharacterData
}

// DOMProcessingInstructionFromID constructs a [DOMProcessingInstruction] from an objc.ID.
func DOMProcessingInstructionFromID(id objc.ID) DOMProcessingInstruction {
	return DOMProcessingInstruction{DOMCharacterData: DOMCharacterDataFromID(id)}
}

// NOTE: DOMProcessingInstruction adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMProcessingInstruction] class.
//
// # Instance Properties
//
//   - [IDOMProcessingInstruction.Target]
//
// See: https://developer.apple.com/documentation/WebKit/DOMProcessingInstruction
type IDOMProcessingInstruction interface {
	IDOMCharacterData

	// Topic: Instance Properties

	Target() string
}

// Init initializes the instance.
func (d DOMProcessingInstruction) Init() DOMProcessingInstruction {
	rv := objc.Send[DOMProcessingInstruction](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMProcessingInstruction) Autorelease() DOMProcessingInstruction {
	rv := objc.Send[DOMProcessingInstruction](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMProcessingInstruction creates a new DOMProcessingInstruction instance.
func NewDOMProcessingInstruction() DOMProcessingInstruction {
	class := getDOMProcessingInstructionClass()
	rv := objc.Send[DOMProcessingInstruction](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMProcessingInstruction/target
func (d DOMProcessingInstruction) Target() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("target"))
	return foundation.NSStringFromID(rv).String()
}
