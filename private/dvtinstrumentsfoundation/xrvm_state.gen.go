// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [XRVMState] class.
var (
	_XRVMStateClass     XRVMStateClass
	_XRVMStateClassOnce sync.Once
)

func getXRVMStateClass() XRVMStateClass {
	_XRVMStateClassOnce.Do(func() {
		_XRVMStateClass = XRVMStateClass{class: objc.GetClass("XRVMState")}
	})
	return _XRVMStateClass
}

// GetXRVMStateClass returns the class object for XRVMState.
func GetXRVMStateClass() XRVMStateClass {
	return getXRVMStateClass()
}

type XRVMStateClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (xc XRVMStateClass) Class() objc.Class {
	return xc.class
}

// Alloc allocates memory for a new instance of the class.
func (xc XRVMStateClass) Alloc() XRVMState {
	rv := objc.SendIfResponds[XRVMState](objc.ID(xc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [XRVMState._addRegionAnnotationNew]
//   - [XRVMState._annotateRangeWithPathType]
//   - [XRVMState._annotationForRegion]
//   - [XRVMState._recalculateSizes]
//   - [XRVMState.DetailsForRegion]
//   - [XRVMState.DirtySize]
//   - [XRVMState.EncodeWithCoder]
//   - [XRVMState.HydrateWithPreviousState]
//   - [XRVMState.MachAbsoluteTimestamp]
//   - [XRVMState.RegionForAddress]
//   - [XRVMState.Regions]
//   - [XRVMState.RegionsWithOptions]
//   - [XRVMState.ResidentSize]
//   - [XRVMState.SetPageSize]
//   - [XRVMState.SetSyntheticMachAbsoluteTimestamp]
//   - [XRVMState.SummaryRegionsWithOptions]
//   - [XRVMState.SwappedSize]
//   - [XRVMState.TraceRelativeTimestamp]
//   - [XRVMState.VirtualSize]
//   - [XRVMState.InitWithCoder]
type XRVMState struct {
	objectivec.Object
}

// XRVMStateFromID constructs a [XRVMState] from an objc.ID.
func XRVMStateFromID(id objc.ID) XRVMState {
	return XRVMState{objectivec.Object{ID: id}}
}

// Ensure XRVMState implements IXRVMState.
var _ IXRVMState = XRVMState{}

// An interface definition for the [XRVMState] class.
//
// # Methods
//
//   - [IXRVMState._addRegionAnnotationNew]
//   - [IXRVMState._annotateRangeWithPathType]
//   - [IXRVMState._annotationForRegion]
//   - [IXRVMState._recalculateSizes]
//   - [IXRVMState.DetailsForRegion]
//   - [IXRVMState.DirtySize]
//   - [IXRVMState.EncodeWithCoder]
//   - [IXRVMState.HydrateWithPreviousState]
//   - [IXRVMState.MachAbsoluteTimestamp]
//   - [IXRVMState.RegionForAddress]
//   - [IXRVMState.Regions]
//   - [IXRVMState.RegionsWithOptions]
//   - [IXRVMState.ResidentSize]
//   - [IXRVMState.SetPageSize]
//   - [IXRVMState.SetSyntheticMachAbsoluteTimestamp]
//   - [IXRVMState.SummaryRegionsWithOptions]
//   - [IXRVMState.SwappedSize]
//   - [IXRVMState.TraceRelativeTimestamp]
//   - [IXRVMState.VirtualSize]
//   - [IXRVMState.InitWithCoder]
type IXRVMState interface {
	objectivec.IObject

	// Topic: Methods

	_addRegionAnnotationNew(region objectivec.IObject, annotation objectivec.IObject, new_ bool)
	_annotateRangeWithPathType(range_ CSRange, path objectivec.IObject, type_ objectivec.IObject)
	_annotationForRegion(region objectivec.IObject) objectivec.IObject
	_recalculateSizes()
	DetailsForRegion(region objectivec.IObject) objectivec.IObject
	DirtySize() uint64
	EncodeWithCoder(coder foundation.INSCoder)
	HydrateWithPreviousState(state objectivec.IObject)
	MachAbsoluteTimestamp() uint64
	RegionForAddress(address uint64) objectivec.IObject
	Regions() objectivec.IObject
	RegionsWithOptions(options int32) objectivec.IObject
	ResidentSize() uint64
	SetPageSize(size uint64)
	SetSyntheticMachAbsoluteTimestamp(timestamp uint64)
	SummaryRegionsWithOptions(options int32) objectivec.IObject
	SwappedSize() uint64
	TraceRelativeTimestamp() uint64
	VirtualSize() uint64
	InitWithCoder(coder foundation.INSCoder) XRVMState
}

// Init initializes the instance.
func (x XRVMState) Init() XRVMState {
	rv := objc.SendIfResponds[XRVMState](x.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (x XRVMState) Autorelease() XRVMState {
	rv := objc.SendIfResponds[XRVMState](x.ID, objc.Sel("autorelease"))
	return rv
}

// NewXRVMState creates a new XRVMState instance.
func NewXRVMState() XRVMState {
	class := getXRVMStateClass()
	rv := objc.SendIfResponds[XRVMState](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewXRVMStateWithCoder(coder objectivec.IObject) XRVMState {
	instance := getXRVMStateClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return XRVMState{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return XRVMStateFromID(rv)
}

func (x XRVMState) _addRegionAnnotationNew(region objectivec.IObject, annotation objectivec.IObject, new_ bool) {
	objc.SendIfResponds[struct{}](x.ID, objc.Sel("_addRegion:annotation:new:"), region, annotation, new_)
}

// AddRegionAnnotationNew is an exported wrapper for the private method _addRegionAnnotationNew.
func (x XRVMState) AddRegionAnnotationNew(region objectivec.IObject, annotation objectivec.IObject, new_ bool) error {
	if !objc.RespondsToSelector(x.ID, objc.Sel("_addRegion:annotation:new:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_addRegion:annotation:new:"}
		return err
	}
	x._addRegionAnnotationNew(region, annotation, new_)
	return nil
}

// CanAddRegionAnnotationNew reports whether the receiver responds to the private selector _addRegion:annotation:new:.
func (x XRVMState) CanAddRegionAnnotationNew() bool {
	return objc.RespondsToSelector(x.ID, objc.Sel("_addRegion:annotation:new:"))
}
func (x XRVMState) _annotateRangeWithPathType(range_ CSRange, path objectivec.IObject, type_ objectivec.IObject) {
	objc.SendIfResponds[struct{}](x.ID, objc.Sel("_annotateRange:withPath:type:"), range_, path, type_)
}

// AnnotateRangeWithPathType is an exported wrapper for the private method _annotateRangeWithPathType.
func (x XRVMState) AnnotateRangeWithPathType(range_ CSRange, path objectivec.IObject, type_ objectivec.IObject) error {
	if !objc.RespondsToSelector(x.ID, objc.Sel("_annotateRange:withPath:type:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_annotateRange:withPath:type:"}
		return err
	}
	x._annotateRangeWithPathType(range_, path, type_)
	return nil
}

// CanAnnotateRangeWithPathType reports whether the receiver responds to the private selector _annotateRange:withPath:type:.
func (x XRVMState) CanAnnotateRangeWithPathType() bool {
	return objc.RespondsToSelector(x.ID, objc.Sel("_annotateRange:withPath:type:"))
}
func (x XRVMState) _annotationForRegion(region objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](x.ID, objc.Sel("_annotationForRegion:"), region)
	return objectivec.Object{ID: rv}
}

// AnnotationForRegion is an exported wrapper for the private method _annotationForRegion.
func (x XRVMState) AnnotationForRegion(region objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(x.ID, objc.Sel("_annotationForRegion:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_annotationForRegion:"}
		return nil, err
	}
	return x._annotationForRegion(region), nil
}

// CanAnnotationForRegion reports whether the receiver responds to the private selector _annotationForRegion:.
func (x XRVMState) CanAnnotationForRegion() bool {
	return objc.RespondsToSelector(x.ID, objc.Sel("_annotationForRegion:"))
}
func (x XRVMState) _recalculateSizes() {
	objc.SendIfResponds[struct{}](x.ID, objc.Sel("_recalculateSizes"))
}

// RecalculateSizes is an exported wrapper for the private method _recalculateSizes.
func (x XRVMState) RecalculateSizes() error {
	if !objc.RespondsToSelector(x.ID, objc.Sel("_recalculateSizes")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_recalculateSizes"}
		return err
	}
	x._recalculateSizes()
	return nil
}

// CanRecalculateSizes reports whether the receiver responds to the private selector _recalculateSizes.
func (x XRVMState) CanRecalculateSizes() bool {
	return objc.RespondsToSelector(x.ID, objc.Sel("_recalculateSizes"))
}
func (x XRVMState) DetailsForRegion(region objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](x.ID, objc.Sel("detailsForRegion:"), region)
	return objectivec.Object{ID: rv}
}
func (x XRVMState) DirtySize() uint64 {
	rv := objc.SendIfResponds[uint64](x.ID, objc.Sel("dirtySize"))
	return rv
}
func (x XRVMState) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](x.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (x XRVMState) HydrateWithPreviousState(state objectivec.IObject) {
	objc.SendIfResponds[struct{}](x.ID, objc.Sel("hydrateWithPreviousState:"), state)
}
func (x XRVMState) MachAbsoluteTimestamp() uint64 {
	rv := objc.SendIfResponds[uint64](x.ID, objc.Sel("machAbsoluteTimestamp"))
	return rv
}
func (x XRVMState) RegionForAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](x.ID, objc.Sel("regionForAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (x XRVMState) Regions() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](x.ID, objc.Sel("regions"))
	return objectivec.Object{ID: rv}
}
func (x XRVMState) RegionsWithOptions(options int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](x.ID, objc.Sel("regionsWithOptions:"), options)
	return objectivec.Object{ID: rv}
}
func (x XRVMState) ResidentSize() uint64 {
	rv := objc.SendIfResponds[uint64](x.ID, objc.Sel("residentSize"))
	return rv
}
func (x XRVMState) SetPageSize(size uint64) {
	objc.SendIfResponds[struct{}](x.ID, objc.Sel("setPageSize:"), size)
}
func (x XRVMState) SetSyntheticMachAbsoluteTimestamp(timestamp uint64) {
	objc.SendIfResponds[struct{}](x.ID, objc.Sel("setSyntheticMachAbsoluteTimestamp:"), timestamp)
}
func (x XRVMState) SummaryRegionsWithOptions(options int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](x.ID, objc.Sel("summaryRegionsWithOptions:"), options)
	return objectivec.Object{ID: rv}
}
func (x XRVMState) SwappedSize() uint64 {
	rv := objc.SendIfResponds[uint64](x.ID, objc.Sel("swappedSize"))
	return rv
}
func (x XRVMState) TraceRelativeTimestamp() uint64 {
	rv := objc.SendIfResponds[uint64](x.ID, objc.Sel("traceRelativeTimestamp"))
	return rv
}
func (x XRVMState) VirtualSize() uint64 {
	rv := objc.SendIfResponds[uint64](x.ID, objc.Sel("virtualSize"))
	return rv
}
func (x XRVMState) InitWithCoder(coder foundation.INSCoder) XRVMState {
	rv := objc.SendIfResponds[XRVMState](x.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_XRVMStateClass XRVMStateClass) CurrentStateForTaskPidPreviousStateDehydratedDiffVersion(task uint32, pid int32, state objectivec.IObject, version bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_XRVMStateClass.class), objc.Sel("currentStateForTask:pid:previousState:dehydratedDiffVersion:"), task, pid, state, version)
	return objectivec.Object{ID: rv}
}
func (_XRVMStateClass XRVMStateClass) StateFrom(from objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_XRVMStateClass.class), objc.Sel("stateFrom:"), from)
	return objectivec.Object{ID: rv}
}
func (_XRVMStateClass XRVMStateClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_XRVMStateClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}
