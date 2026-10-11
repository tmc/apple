// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GeneratedSignpostMetadata] class.
var (
	_GeneratedSignpostMetadataClass     GeneratedSignpostMetadataClass
	_GeneratedSignpostMetadataClassOnce sync.Once
)

func getGeneratedSignpostMetadataClass() GeneratedSignpostMetadataClass {
	_GeneratedSignpostMetadataClassOnce.Do(func() {
		_GeneratedSignpostMetadataClass = GeneratedSignpostMetadataClass{class: objc.GetClass("_GeneratedSignpostMetadata")}
	})
	return _GeneratedSignpostMetadataClass
}

// GetGeneratedSignpostMetadataClass returns the class object for _GeneratedSignpostMetadata.
func GetGeneratedSignpostMetadataClass() GeneratedSignpostMetadataClass {
	return getGeneratedSignpostMetadataClass()
}

type GeneratedSignpostMetadataClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GeneratedSignpostMetadataClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GeneratedSignpostMetadataClass) Alloc() GeneratedSignpostMetadata {
	rv := objc.SendIfResponds[GeneratedSignpostMetadata](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GeneratedSignpostMetadata.InitWithName]
//   - [GeneratedSignpostMetadata.Name]
//   - [GeneratedSignpostMetadata.SignpostId]
//   - [GeneratedSignpostMetadata.SetSignpostId]
//   - [GeneratedSignpostMetadata.BeginMct]
//   - [GeneratedSignpostMetadata.SetBeginMct]
//   - [GeneratedSignpostMetadata.EndMct]
//   - [GeneratedSignpostMetadata.SetEndMct]
//   - [GeneratedSignpostMetadata.EmitMct]
//   - [GeneratedSignpostMetadata.SetEmitMct]
//   - [GeneratedSignpostMetadata.BaseMct]
//   - [GeneratedSignpostMetadata.SetBaseMct]
//   - [GeneratedSignpostMetadata.HasRelativeMcts]
//   - [GeneratedSignpostMetadata.SetHasRelativeMcts]
type GeneratedSignpostMetadata struct {
	objectivec.Object
}

// GeneratedSignpostMetadataFromID constructs a [GeneratedSignpostMetadata] from an objc.ID.
func GeneratedSignpostMetadataFromID(id objc.ID) GeneratedSignpostMetadata {
	return GeneratedSignpostMetadata{objectivec.Object{ID: id}}
}

// Ensure GeneratedSignpostMetadata implements IGeneratedSignpostMetadata.
var _ IGeneratedSignpostMetadata = GeneratedSignpostMetadata{}

// An interface definition for the [GeneratedSignpostMetadata] class.
//
// # Methods
//
//   - [IGeneratedSignpostMetadata.InitWithName]
//   - [IGeneratedSignpostMetadata.Name]
//   - [IGeneratedSignpostMetadata.SignpostId]
//   - [IGeneratedSignpostMetadata.SetSignpostId]
//   - [IGeneratedSignpostMetadata.BeginMct]
//   - [IGeneratedSignpostMetadata.SetBeginMct]
//   - [IGeneratedSignpostMetadata.EndMct]
//   - [IGeneratedSignpostMetadata.SetEndMct]
//   - [IGeneratedSignpostMetadata.EmitMct]
//   - [IGeneratedSignpostMetadata.SetEmitMct]
//   - [IGeneratedSignpostMetadata.BaseMct]
//   - [IGeneratedSignpostMetadata.SetBaseMct]
//   - [IGeneratedSignpostMetadata.HasRelativeMcts]
//   - [IGeneratedSignpostMetadata.SetHasRelativeMcts]
type IGeneratedSignpostMetadata interface {
	objectivec.IObject

	// Topic: Methods

	InitWithName(name objectivec.IObject) GeneratedSignpostMetadata
	Name() string
	SignpostId() foundation.NSNumber
	SetSignpostId(value foundation.NSNumber)
	BeginMct() foundation.NSNumber
	SetBeginMct(value foundation.NSNumber)
	EndMct() foundation.NSNumber
	SetEndMct(value foundation.NSNumber)
	EmitMct() foundation.NSNumber
	SetEmitMct(value foundation.NSNumber)
	BaseMct() foundation.NSNumber
	SetBaseMct(value foundation.NSNumber)
	HasRelativeMcts() bool
	SetHasRelativeMcts(value bool)
}

// Init initializes the instance.
func (g GeneratedSignpostMetadata) Init() GeneratedSignpostMetadata {
	rv := objc.SendIfResponds[GeneratedSignpostMetadata](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GeneratedSignpostMetadata) Autorelease() GeneratedSignpostMetadata {
	rv := objc.SendIfResponds[GeneratedSignpostMetadata](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGeneratedSignpostMetadata creates a new GeneratedSignpostMetadata instance.
func NewGeneratedSignpostMetadata() GeneratedSignpostMetadata {
	class := getGeneratedSignpostMetadataClass()
	rv := objc.SendIfResponds[GeneratedSignpostMetadata](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGeneratedSignpostMetadataWithName(name objectivec.IObject) GeneratedSignpostMetadata {
	instance := getGeneratedSignpostMetadataClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:"), name)
	return GeneratedSignpostMetadataFromID(rv)
}

func (g GeneratedSignpostMetadata) InitWithName(name objectivec.IObject) GeneratedSignpostMetadata {
	rv := objc.SendIfResponds[GeneratedSignpostMetadata](g.ID, objc.Sel("initWithName:"), name)
	return rv
}

func (g GeneratedSignpostMetadata) Name() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
func (g GeneratedSignpostMetadata) SignpostId() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("signpostId"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (g GeneratedSignpostMetadata) SetSignpostId(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSignpostId:"), value)
}
func (g GeneratedSignpostMetadata) BeginMct() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("beginMct"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (g GeneratedSignpostMetadata) SetBeginMct(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setBeginMct:"), value)
}
func (g GeneratedSignpostMetadata) EndMct() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("endMct"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (g GeneratedSignpostMetadata) SetEndMct(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setEndMct:"), value)
}
func (g GeneratedSignpostMetadata) EmitMct() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("emitMct"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (g GeneratedSignpostMetadata) SetEmitMct(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setEmitMct:"), value)
}
func (g GeneratedSignpostMetadata) BaseMct() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("baseMct"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (g GeneratedSignpostMetadata) SetBaseMct(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setBaseMct:"), value)
}
func (g GeneratedSignpostMetadata) HasRelativeMcts() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("hasRelativeMcts"))
	return rv
}
func (g GeneratedSignpostMetadata) SetHasRelativeMcts(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setHasRelativeMcts:"), value)
}
