// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [XRVMRegionAnnotation] class.
var (
	_XRVMRegionAnnotationClass     XRVMRegionAnnotationClass
	_XRVMRegionAnnotationClassOnce sync.Once
)

func getXRVMRegionAnnotationClass() XRVMRegionAnnotationClass {
	_XRVMRegionAnnotationClassOnce.Do(func() {
		_XRVMRegionAnnotationClass = XRVMRegionAnnotationClass{class: objc.GetClass("XRVMRegionAnnotation")}
	})
	return _XRVMRegionAnnotationClass
}

// GetXRVMRegionAnnotationClass returns the class object for XRVMRegionAnnotation.
func GetXRVMRegionAnnotationClass() XRVMRegionAnnotationClass {
	return getXRVMRegionAnnotationClass()
}

type XRVMRegionAnnotationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (xc XRVMRegionAnnotationClass) Class() objc.Class {
	return xc.class
}

// Alloc allocates memory for a new instance of the class.
func (xc XRVMRegionAnnotationClass) Alloc() XRVMRegionAnnotation {
	rv := objc.SendIfResponds[XRVMRegionAnnotation](objc.ID(xc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [XRVMRegionAnnotation.DispositionForPage]
//   - [XRVMRegionAnnotation.EncodeWithCoder]
//   - [XRVMRegionAnnotation.PageSize]
//   - [XRVMRegionAnnotation.SetPageSize]
//   - [XRVMRegionAnnotation.InitSamplingRegionInTask]
//   - [XRVMRegionAnnotation.InitWithCoder]
type XRVMRegionAnnotation struct {
	objectivec.Object
}

// XRVMRegionAnnotationFromID constructs a [XRVMRegionAnnotation] from an objc.ID.
func XRVMRegionAnnotationFromID(id objc.ID) XRVMRegionAnnotation {
	return XRVMRegionAnnotation{objectivec.Object{ID: id}}
}

// Ensure XRVMRegionAnnotation implements IXRVMRegionAnnotation.
var _ IXRVMRegionAnnotation = XRVMRegionAnnotation{}

// An interface definition for the [XRVMRegionAnnotation] class.
//
// # Methods
//
//   - [IXRVMRegionAnnotation.DispositionForPage]
//   - [IXRVMRegionAnnotation.EncodeWithCoder]
//   - [IXRVMRegionAnnotation.PageSize]
//   - [IXRVMRegionAnnotation.SetPageSize]
//   - [IXRVMRegionAnnotation.InitSamplingRegionInTask]
//   - [IXRVMRegionAnnotation.InitWithCoder]
type IXRVMRegionAnnotation interface {
	objectivec.IObject

	// Topic: Methods

	DispositionForPage(page uint64) int32
	EncodeWithCoder(coder foundation.INSCoder)
	PageSize() uint64
	SetPageSize(value uint64)
	InitSamplingRegionInTask(region objectivec.IObject, task uint32) XRVMRegionAnnotation
	InitWithCoder(coder foundation.INSCoder) XRVMRegionAnnotation
}

// Init initializes the instance.
func (x XRVMRegionAnnotation) Init() XRVMRegionAnnotation {
	rv := objc.SendIfResponds[XRVMRegionAnnotation](x.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (x XRVMRegionAnnotation) Autorelease() XRVMRegionAnnotation {
	rv := objc.SendIfResponds[XRVMRegionAnnotation](x.ID, objc.Sel("autorelease"))
	return rv
}

// NewXRVMRegionAnnotation creates a new XRVMRegionAnnotation instance.
func NewXRVMRegionAnnotation() XRVMRegionAnnotation {
	class := getXRVMRegionAnnotationClass()
	rv := objc.SendIfResponds[XRVMRegionAnnotation](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewXRVMRegionAnnotationSamplingRegionInTask(region objectivec.IObject, task uint32) XRVMRegionAnnotation {
	instance := getXRVMRegionAnnotationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initSamplingRegion:inTask:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return XRVMRegionAnnotation{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initSamplingRegion:inTask:"), region, task)
	return XRVMRegionAnnotationFromID(rv)
}

func NewXRVMRegionAnnotationWithCoder(coder objectivec.IObject) XRVMRegionAnnotation {
	instance := getXRVMRegionAnnotationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return XRVMRegionAnnotation{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return XRVMRegionAnnotationFromID(rv)
}

func (x XRVMRegionAnnotation) DispositionForPage(page uint64) int32 {
	rv := objc.SendIfResponds[int32](x.ID, objc.Sel("dispositionForPage:"), page)
	return rv
}
func (x XRVMRegionAnnotation) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](x.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (x XRVMRegionAnnotation) InitSamplingRegionInTask(region objectivec.IObject, task uint32) XRVMRegionAnnotation {
	rv := objc.SendIfResponds[XRVMRegionAnnotation](x.ID, objc.Sel("initSamplingRegion:inTask:"), region, task)
	return rv
}
func (x XRVMRegionAnnotation) InitWithCoder(coder foundation.INSCoder) XRVMRegionAnnotation {
	rv := objc.SendIfResponds[XRVMRegionAnnotation](x.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_XRVMRegionAnnotationClass XRVMRegionAnnotationClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_XRVMRegionAnnotationClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (x XRVMRegionAnnotation) PageSize() uint64 {
	rv := objc.SendIfResponds[uint64](x.ID, objc.Sel("pageSize"))
	return rv
}
func (x XRVMRegionAnnotation) SetPageSize(value uint64) {
	objc.SendIfResponds[struct{}](x.ID, objc.Sel("setPageSize:"), value)
}
