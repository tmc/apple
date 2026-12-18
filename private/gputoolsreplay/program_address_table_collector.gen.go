// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [ProgramAddressTableCollector] class.
var (
	_ProgramAddressTableCollectorClass     ProgramAddressTableCollectorClass
	_ProgramAddressTableCollectorClassOnce sync.Once
)

func getProgramAddressTableCollectorClass() ProgramAddressTableCollectorClass {
	_ProgramAddressTableCollectorClassOnce.Do(func() {
		_ProgramAddressTableCollectorClass = ProgramAddressTableCollectorClass{class: objc.GetClass("ProgramAddressTableCollector")}
	})
	return _ProgramAddressTableCollectorClass
}

// GetProgramAddressTableCollectorClass returns the class object for ProgramAddressTableCollector.
func GetProgramAddressTableCollectorClass() ProgramAddressTableCollectorClass {
	return getProgramAddressTableCollectorClass()
}

type ProgramAddressTableCollectorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc ProgramAddressTableCollectorClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc ProgramAddressTableCollectorClass) Alloc() ProgramAddressTableCollector {
	rv := objc.SendIfResponds[ProgramAddressTableCollector](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [ProgramAddressTableCollector.AddBinaries]
//   - [ProgramAddressTableCollector.AddBinaryMappingForEncoderAtEncoderIndexForIndex]
//   - [ProgramAddressTableCollector.AddOtherEncoderFunctionIndexForEncoderAtEncoderIndexForType]
//   - [ProgramAddressTableCollector.AddProgramAddressTableForEncoderAtEncoderIndex]
//   - [ProgramAddressTableCollector.AddSampledCallFunctionIndex]
//   - [ProgramAddressTableCollector.AddSampledCallFunctionIndexForIndexForEncoderAtEncoderIndexForType]
//   - [ProgramAddressTableCollector.Binaries]
//   - [ProgramAddressTableCollector.Mappings]
//   - [ProgramAddressTableCollector.InitForHarvestingBinaries]
type ProgramAddressTableCollector struct {
	objectivec.Object
}

// ProgramAddressTableCollectorFromID constructs a [ProgramAddressTableCollector] from an objc.ID.
func ProgramAddressTableCollectorFromID(id objc.ID) ProgramAddressTableCollector {
	return ProgramAddressTableCollector{objectivec.Object{ID: id}}
}

// Ensure ProgramAddressTableCollector implements IProgramAddressTableCollector.
var _ IProgramAddressTableCollector = ProgramAddressTableCollector{}

// An interface definition for the [ProgramAddressTableCollector] class.
//
// # Methods
//
//   - [IProgramAddressTableCollector.AddBinaries]
//   - [IProgramAddressTableCollector.AddBinaryMappingForEncoderAtEncoderIndexForIndex]
//   - [IProgramAddressTableCollector.AddOtherEncoderFunctionIndexForEncoderAtEncoderIndexForType]
//   - [IProgramAddressTableCollector.AddProgramAddressTableForEncoderAtEncoderIndex]
//   - [IProgramAddressTableCollector.AddSampledCallFunctionIndex]
//   - [IProgramAddressTableCollector.AddSampledCallFunctionIndexForIndexForEncoderAtEncoderIndexForType]
//   - [IProgramAddressTableCollector.Binaries]
//   - [IProgramAddressTableCollector.Mappings]
//   - [IProgramAddressTableCollector.InitForHarvestingBinaries]
type IProgramAddressTableCollector interface {
	objectivec.IObject

	// Topic: Methods

	AddBinaries(binaries objectivec.IObject)
	AddBinaryMappingForEncoderAtEncoderIndexForIndex(mapping objectivec.IObject, encoder uint32, index uint32, index2 uint32)
	AddOtherEncoderFunctionIndexForEncoderAtEncoderIndexForType(index uint64, encoder uint32, index2 uint32, type_ objectivec.IObject)
	AddProgramAddressTableForEncoderAtEncoderIndex(table objectivec.IObject, encoder uint32, index uint32)
	AddSampledCallFunctionIndex(index uint64)
	AddSampledCallFunctionIndexForIndexForEncoderAtEncoderIndexForType(index uint64, index2 uint32, encoder uint32, index3 uint32, type_ objectivec.IObject)
	Binaries() objectivec.IObject
	Mappings() objectivec.IObject
	InitForHarvestingBinaries() ProgramAddressTableCollector
}

// Init initializes the instance.
func (p ProgramAddressTableCollector) Init() ProgramAddressTableCollector {
	rv := objc.SendIfResponds[ProgramAddressTableCollector](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p ProgramAddressTableCollector) Autorelease() ProgramAddressTableCollector {
	rv := objc.SendIfResponds[ProgramAddressTableCollector](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewProgramAddressTableCollector creates a new ProgramAddressTableCollector instance.
func NewProgramAddressTableCollector() ProgramAddressTableCollector {
	class := getProgramAddressTableCollectorClass()
	rv := objc.SendIfResponds[ProgramAddressTableCollector](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewProgramAddressTableCollectorForHarvestingBinaries() ProgramAddressTableCollector {
	instance := getProgramAddressTableCollectorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initForHarvestingBinaries")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return ProgramAddressTableCollector{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initForHarvestingBinaries"))
	return ProgramAddressTableCollectorFromID(rv)
}

func (p ProgramAddressTableCollector) AddBinaries(binaries objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("addBinaries:"), binaries)
}
func (p ProgramAddressTableCollector) AddBinaryMappingForEncoderAtEncoderIndexForIndex(mapping objectivec.IObject, encoder uint32, index uint32, index2 uint32) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("addBinaryMapping:forEncoder:atEncoderIndex:forIndex:"), mapping, encoder, index, index2)
}
func (p ProgramAddressTableCollector) AddOtherEncoderFunctionIndexForEncoderAtEncoderIndexForType(index uint64, encoder uint32, index2 uint32, type_ objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("addOtherEncoderFunctionIndex:forEncoder:atEncoderIndex:forType:"), index, encoder, index2, type_)
}
func (p ProgramAddressTableCollector) AddProgramAddressTableForEncoderAtEncoderIndex(table objectivec.IObject, encoder uint32, index uint32) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("addProgramAddressTable:forEncoder:atEncoderIndex:"), table, encoder, index)
}
func (p ProgramAddressTableCollector) AddSampledCallFunctionIndex(index uint64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("addSampledCallFunctionIndex:"), index)
}
func (p ProgramAddressTableCollector) AddSampledCallFunctionIndexForIndexForEncoderAtEncoderIndexForType(index uint64, index2 uint32, encoder uint32, index3 uint32, type_ objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("addSampledCallFunctionIndex:forIndex:forEncoder:atEncoderIndex:forType:"), index, index2, encoder, index3, type_)
}
func (p ProgramAddressTableCollector) Binaries() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("binaries"))
	return objectivec.Object{ID: rv}
}
func (p ProgramAddressTableCollector) Mappings() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("mappings"))
	return objectivec.Object{ID: rv}
}
func (p ProgramAddressTableCollector) InitForHarvestingBinaries() ProgramAddressTableCollector {
	rv := objc.SendIfResponds[ProgramAddressTableCollector](p.ID, objc.Sel("initForHarvestingBinaries"))
	return rv
}
