// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DVTKTraceSessionConfiguration] class.
var (
	_DVTKTraceSessionConfigurationClass     DVTKTraceSessionConfigurationClass
	_DVTKTraceSessionConfigurationClassOnce sync.Once
)

func getDVTKTraceSessionConfigurationClass() DVTKTraceSessionConfigurationClass {
	_DVTKTraceSessionConfigurationClassOnce.Do(func() {
		_DVTKTraceSessionConfigurationClass = DVTKTraceSessionConfigurationClass{class: objc.GetClass("DVTKTraceSessionConfiguration")}
	})
	return _DVTKTraceSessionConfigurationClass
}

// GetDVTKTraceSessionConfigurationClass returns the class object for DVTKTraceSessionConfiguration.
func GetDVTKTraceSessionConfigurationClass() DVTKTraceSessionConfigurationClass {
	return getDVTKTraceSessionConfigurationClass()
}

type DVTKTraceSessionConfigurationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DVTKTraceSessionConfigurationClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DVTKTraceSessionConfigurationClass) Alloc() DVTKTraceSessionConfiguration {
	rv := objc.SendIfResponds[DVTKTraceSessionConfiguration](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DVTKTraceSessionConfiguration.Bitmap]
//   - [DVTKTraceSessionConfiguration.SetBitmap]
//   - [DVTKTraceSessionConfiguration.CollectionInterval]
//   - [DVTKTraceSessionConfiguration.SetCollectionInterval]
//   - [DVTKTraceSessionConfiguration.EncodeWithCoder]
//   - [DVTKTraceSessionConfiguration.Providers]
//   - [DVTKTraceSessionConfiguration.SetProviders]
//   - [DVTKTraceSessionConfiguration.UseExisting]
//   - [DVTKTraceSessionConfiguration.SetUseExisting]
//   - [DVTKTraceSessionConfiguration.InitWithCoder]
type DVTKTraceSessionConfiguration struct {
	objectivec.Object
}

// DVTKTraceSessionConfigurationFromID constructs a [DVTKTraceSessionConfiguration] from an objc.ID.
func DVTKTraceSessionConfigurationFromID(id objc.ID) DVTKTraceSessionConfiguration {
	return DVTKTraceSessionConfiguration{objectivec.Object{ID: id}}
}

// Ensure DVTKTraceSessionConfiguration implements IDVTKTraceSessionConfiguration.
var _ IDVTKTraceSessionConfiguration = DVTKTraceSessionConfiguration{}

// An interface definition for the [DVTKTraceSessionConfiguration] class.
//
// # Methods
//
//   - [IDVTKTraceSessionConfiguration.Bitmap]
//   - [IDVTKTraceSessionConfiguration.SetBitmap]
//   - [IDVTKTraceSessionConfiguration.CollectionInterval]
//   - [IDVTKTraceSessionConfiguration.SetCollectionInterval]
//   - [IDVTKTraceSessionConfiguration.EncodeWithCoder]
//   - [IDVTKTraceSessionConfiguration.Providers]
//   - [IDVTKTraceSessionConfiguration.SetProviders]
//   - [IDVTKTraceSessionConfiguration.UseExisting]
//   - [IDVTKTraceSessionConfiguration.SetUseExisting]
//   - [IDVTKTraceSessionConfiguration.InitWithCoder]
type IDVTKTraceSessionConfiguration interface {
	objectivec.IObject

	// Topic: Methods

	Bitmap() foundation.NSData
	SetBitmap(value foundation.NSData)
	CollectionInterval() uint64
	SetCollectionInterval(value uint64)
	EncodeWithCoder(coder foundation.INSCoder)
	Providers() foundation.INSDictionary
	SetProviders(value foundation.INSDictionary)
	UseExisting() bool
	SetUseExisting(value bool)
	InitWithCoder(coder foundation.INSCoder) DVTKTraceSessionConfiguration
}

// Init initializes the instance.
func (d DVTKTraceSessionConfiguration) Init() DVTKTraceSessionConfiguration {
	rv := objc.SendIfResponds[DVTKTraceSessionConfiguration](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DVTKTraceSessionConfiguration) Autorelease() DVTKTraceSessionConfiguration {
	rv := objc.SendIfResponds[DVTKTraceSessionConfiguration](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDVTKTraceSessionConfiguration creates a new DVTKTraceSessionConfiguration instance.
func NewDVTKTraceSessionConfiguration() DVTKTraceSessionConfiguration {
	class := getDVTKTraceSessionConfigurationClass()
	rv := objc.SendIfResponds[DVTKTraceSessionConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDVTKTraceSessionConfigurationWithCoder(coder objectivec.IObject) DVTKTraceSessionConfiguration {
	instance := getDVTKTraceSessionConfigurationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DVTKTraceSessionConfiguration{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DVTKTraceSessionConfigurationFromID(rv)
}

func (d DVTKTraceSessionConfiguration) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (d DVTKTraceSessionConfiguration) InitWithCoder(coder foundation.INSCoder) DVTKTraceSessionConfiguration {
	rv := objc.SendIfResponds[DVTKTraceSessionConfiguration](d.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_DVTKTraceSessionConfigurationClass DVTKTraceSessionConfigurationClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DVTKTraceSessionConfigurationClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (d DVTKTraceSessionConfiguration) Bitmap() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("bitmap"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (d DVTKTraceSessionConfiguration) SetBitmap(value foundation.NSData) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setBitmap:"), value)
}
func (d DVTKTraceSessionConfiguration) CollectionInterval() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("collectionInterval"))
	return rv
}
func (d DVTKTraceSessionConfiguration) SetCollectionInterval(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setCollectionInterval:"), value)
}
func (d DVTKTraceSessionConfiguration) Providers() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("providers"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (d DVTKTraceSessionConfiguration) SetProviders(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setProviders:"), value)
}
func (d DVTKTraceSessionConfiguration) UseExisting() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("useExisting"))
	return rv
}
func (d DVTKTraceSessionConfiguration) SetUseExisting(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setUseExisting:"), value)
}
