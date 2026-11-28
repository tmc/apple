// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DVTKtraceSymbolsInformation] class.
var (
	_DVTKtraceSymbolsInformationClass     DVTKtraceSymbolsInformationClass
	_DVTKtraceSymbolsInformationClassOnce sync.Once
)

func getDVTKtraceSymbolsInformationClass() DVTKtraceSymbolsInformationClass {
	_DVTKtraceSymbolsInformationClassOnce.Do(func() {
		_DVTKtraceSymbolsInformationClass = DVTKtraceSymbolsInformationClass{class: objc.GetClass("DVTKtraceSymbolsInformation")}
	})
	return _DVTKtraceSymbolsInformationClass
}

// GetDVTKtraceSymbolsInformationClass returns the class object for DVTKtraceSymbolsInformation.
func GetDVTKtraceSymbolsInformationClass() DVTKtraceSymbolsInformationClass {
	return getDVTKtraceSymbolsInformationClass()
}

type DVTKtraceSymbolsInformationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DVTKtraceSymbolsInformationClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DVTKtraceSymbolsInformationClass) Alloc() DVTKtraceSymbolsInformation {
	rv := objc.SendIfResponds[DVTKtraceSymbolsInformation](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DVTKtraceSymbolsInformation.AddSymbolInfoForRangeLengthSymbolInfo]
//   - [DVTKtraceSymbolsInformation.GetSymbolInfoForAddress]
type DVTKtraceSymbolsInformation struct {
	objectivec.Object
}

// DVTKtraceSymbolsInformationFromID constructs a [DVTKtraceSymbolsInformation] from an objc.ID.
func DVTKtraceSymbolsInformationFromID(id objc.ID) DVTKtraceSymbolsInformation {
	return DVTKtraceSymbolsInformation{objectivec.Object{ID: id}}
}

// Ensure DVTKtraceSymbolsInformation implements IDVTKtraceSymbolsInformation.
var _ IDVTKtraceSymbolsInformation = DVTKtraceSymbolsInformation{}

// An interface definition for the [DVTKtraceSymbolsInformation] class.
//
// # Methods
//
//   - [IDVTKtraceSymbolsInformation.AddSymbolInfoForRangeLengthSymbolInfo]
//   - [IDVTKtraceSymbolsInformation.GetSymbolInfoForAddress]
type IDVTKtraceSymbolsInformation interface {
	objectivec.IObject

	// Topic: Methods

	AddSymbolInfoForRangeLengthSymbolInfo(range_ uint64, length uint64, info objectivec.IObject)
	GetSymbolInfoForAddress(address uint64) objectivec.IObject
}

// Init initializes the instance.
func (d DVTKtraceSymbolsInformation) Init() DVTKtraceSymbolsInformation {
	rv := objc.SendIfResponds[DVTKtraceSymbolsInformation](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DVTKtraceSymbolsInformation) Autorelease() DVTKtraceSymbolsInformation {
	rv := objc.SendIfResponds[DVTKtraceSymbolsInformation](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDVTKtraceSymbolsInformation creates a new DVTKtraceSymbolsInformation instance.
func NewDVTKtraceSymbolsInformation() DVTKtraceSymbolsInformation {
	class := getDVTKtraceSymbolsInformationClass()
	rv := objc.SendIfResponds[DVTKtraceSymbolsInformation](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DVTKtraceSymbolsInformation) AddSymbolInfoForRangeLengthSymbolInfo(range_ uint64, length uint64, info objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("addSymbolInfoForRange:length:symbolInfo:"), range_, length, info)
}
func (d DVTKtraceSymbolsInformation) GetSymbolInfoForAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("getSymbolInfoForAddress:"), address)
	return objectivec.Object{ID: rv}
}
