// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PBCodable] class.
var (
	_PBCodableClass     PBCodableClass
	_PBCodableClassOnce sync.Once
)

func getPBCodableClass() PBCodableClass {
	_PBCodableClassOnce.Do(func() {
		_PBCodableClass = PBCodableClass{class: objc.GetClass("PBCodable")}
	})
	return _PBCodableClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetPBCodableClass returns the class object for PBCodable.
func GetPBCodableClass() PBCodableClass {
	return getPBCodableClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type PBCodableClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (pc PBCodableClass) Class() objc.Class {
	return pc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (pc PBCodableClass) Alloc() PBCodable {
	rv := objc.SendIfResponds[PBCodable](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// A parent class referenced by other CoreML classes. [Full Topic]
type PBCodable struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// PBCodableFromID constructs a [PBCodable] from an objc.ID.
//
// A parent class referenced by other CoreML classes.
func PBCodableFromID(id objc.ID) PBCodable {
	return PBCodable{objectivec.Object{ID: id}}
}

// Ensure PBCodable implements IPBCodable.
var _ IPBCodable = PBCodable{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [PBCodable] class.
type IPBCodable interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (p PBCodable) Init() PBCodable {
	rv := objc.SendIfResponds[PBCodable](p.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (p PBCodable) Autorelease() PBCodable {
	rv := objc.SendIfResponds[PBCodable](p.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewPBCodable creates a new PBCodable instance.
func NewPBCodable() PBCodable {
	class := getPBCodableClass()
	rv := objc.SendIfResponds[PBCodable](objc.ID(class.class), objc.Sel("new"))
	return rv
}
