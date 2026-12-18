// Code generated from Apple documentation for skylight. DO NOT EDIT.

package skylight

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/quartzcore"
)

// The class instance for the [WSDisplayRenderSpace] class.
var (
	_WSDisplayRenderSpaceClass     WSDisplayRenderSpaceClass
	_WSDisplayRenderSpaceClassOnce sync.Once
)

func getWSDisplayRenderSpaceClass() WSDisplayRenderSpaceClass {
	_WSDisplayRenderSpaceClassOnce.Do(func() {
		_WSDisplayRenderSpaceClass = WSDisplayRenderSpaceClass{class: objc.GetClass("WSDisplayRenderSpace")}
	})
	return _WSDisplayRenderSpaceClass
}

// GetWSDisplayRenderSpaceClass returns the class object for WSDisplayRenderSpace.
func GetWSDisplayRenderSpaceClass() WSDisplayRenderSpaceClass {
	return getWSDisplayRenderSpaceClass()
}

type WSDisplayRenderSpaceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (wc WSDisplayRenderSpaceClass) Class() objc.Class {
	return wc.class
}

// Alloc allocates memory for a new instance of the class.
func (wc WSDisplayRenderSpaceClass) Alloc() WSDisplayRenderSpace {
	rv := objc.SendIfResponds[WSDisplayRenderSpace](objc.ID(wc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [WSDisplayRenderSpace._convertDesktopLocationToScreenLocationDisplayUUID]
//   - [WSDisplayRenderSpace.AddDisplayBlankingObserver]
//   - [WSDisplayRenderSpace.ConvertReferenceLocationToScreenLocationForDisplayUUID]
//   - [WSDisplayRenderSpace.ConvertScreenLocationToReferenceLocationForDisplayUUID]
//   - [WSDisplayRenderSpace.ConvertScreenLocationToDesktopLocationDisplayUUID]
//   - [WSDisplayRenderSpace.DisplayForUUID]
//   - [WSDisplayRenderSpace.DisplayIsBlanked]
//   - [WSDisplayRenderSpace.HitTestLayerInformationFromHitTestResults]
//   - [WSDisplayRenderSpace.ScaleForDisplay]
//   - [WSDisplayRenderSpace.TargetIDAtScreenLocationDisplayUUIDOptionsSecurityAnalysisResults]
//   - [WSDisplayRenderSpace.TargetIDAtScreenLocationDisplayUUIDOptionsSecurityAnalysisResultsHitTestPassthroughTargetsResult]
//   - [WSDisplayRenderSpace.TransformFromLayerIdContextIDDisplayUUID]
//   - [WSDisplayRenderSpace.DebugDescription]
//   - [WSDisplayRenderSpace.Description]
//   - [WSDisplayRenderSpace.Hash]
//   - [WSDisplayRenderSpace.Superclass]
type WSDisplayRenderSpace struct {
	objectivec.Object
}

// WSDisplayRenderSpaceFromID constructs a [WSDisplayRenderSpace] from an objc.ID.
func WSDisplayRenderSpaceFromID(id objc.ID) WSDisplayRenderSpace {
	return WSDisplayRenderSpace{objectivec.Object{ID: id}}
}

// Ensure WSDisplayRenderSpace implements IWSDisplayRenderSpace.
var _ IWSDisplayRenderSpace = WSDisplayRenderSpace{}

// An interface definition for the [WSDisplayRenderSpace] class.
//
// # Methods
//
//   - [IWSDisplayRenderSpace._convertDesktopLocationToScreenLocationDisplayUUID]
//   - [IWSDisplayRenderSpace.AddDisplayBlankingObserver]
//   - [IWSDisplayRenderSpace.ConvertReferenceLocationToScreenLocationForDisplayUUID]
//   - [IWSDisplayRenderSpace.ConvertScreenLocationToReferenceLocationForDisplayUUID]
//   - [IWSDisplayRenderSpace.ConvertScreenLocationToDesktopLocationDisplayUUID]
//   - [IWSDisplayRenderSpace.DisplayForUUID]
//   - [IWSDisplayRenderSpace.DisplayIsBlanked]
//   - [IWSDisplayRenderSpace.HitTestLayerInformationFromHitTestResults]
//   - [IWSDisplayRenderSpace.ScaleForDisplay]
//   - [IWSDisplayRenderSpace.TargetIDAtScreenLocationDisplayUUIDOptionsSecurityAnalysisResults]
//   - [IWSDisplayRenderSpace.TargetIDAtScreenLocationDisplayUUIDOptionsSecurityAnalysisResultsHitTestPassthroughTargetsResult]
//   - [IWSDisplayRenderSpace.TransformFromLayerIdContextIDDisplayUUID]
//   - [IWSDisplayRenderSpace.DebugDescription]
//   - [IWSDisplayRenderSpace.Description]
//   - [IWSDisplayRenderSpace.Hash]
//   - [IWSDisplayRenderSpace.Superclass]
type IWSDisplayRenderSpace interface {
	objectivec.IObject

	// Topic: Methods

	_convertDesktopLocationToScreenLocationDisplayUUID(location corefoundation.CGPoint, uuid objectivec.IObject) corefoundation.CGPoint
	AddDisplayBlankingObserver(observer objectivec.IObject) objectivec.IObject
	ConvertReferenceLocationToScreenLocationForDisplayUUID(location corefoundation.CGPoint, uuid objectivec.IObject) corefoundation.CGPoint
	ConvertScreenLocationToReferenceLocationForDisplayUUID(location corefoundation.CGPoint, uuid objectivec.IObject) corefoundation.CGPoint
	ConvertScreenLocationToDesktopLocationDisplayUUID(location corefoundation.CGPoint, uuid objectivec.IObject) corefoundation.CGPoint
	DisplayForUUID(uuid objectivec.IObject) objectivec.IObject
	DisplayIsBlanked(blanked objectivec.IObject) bool
	HitTestLayerInformationFromHitTestResults(results unsafe.Pointer) objectivec.IObject
	ScaleForDisplay(display objectivec.IObject) float64
	TargetIDAtScreenLocationDisplayUUIDOptionsSecurityAnalysisResults(location corefoundation.CGPoint, uuid objectivec.IObject, options objectivec.IObject, analysis *objc.ID, results unsafe.Pointer) bool
	TargetIDAtScreenLocationDisplayUUIDOptionsSecurityAnalysisResultsHitTestPassthroughTargetsResult(location corefoundation.CGPoint, uuid objectivec.IObject, options objectivec.IObject, analysis *objc.ID, results unsafe.Pointer, result *objc.ID) bool
	TransformFromLayerIdContextIDDisplayUUID(id objectivec.IObject, id2 objectivec.IObject, uuid objectivec.IObject) quartzcore.CATransform3D
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (w WSDisplayRenderSpace) Init() WSDisplayRenderSpace {
	rv := objc.SendIfResponds[WSDisplayRenderSpace](w.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (w WSDisplayRenderSpace) Autorelease() WSDisplayRenderSpace {
	rv := objc.SendIfResponds[WSDisplayRenderSpace](w.ID, objc.Sel("autorelease"))
	return rv
}

// NewWSDisplayRenderSpace creates a new WSDisplayRenderSpace instance.
func NewWSDisplayRenderSpace() WSDisplayRenderSpace {
	class := getWSDisplayRenderSpaceClass()
	rv := objc.SendIfResponds[WSDisplayRenderSpace](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (w WSDisplayRenderSpace) _convertDesktopLocationToScreenLocationDisplayUUID(location corefoundation.CGPoint, uuid objectivec.IObject) corefoundation.CGPoint {
	rv := objc.SendIfResponds[corefoundation.CGPoint](w.ID, objc.Sel("_convertDesktopLocationToScreenLocation:displayUUID:"), location, uuid)
	return corefoundation.CGPoint(rv)
}

// ConvertDesktopLocationToScreenLocationDisplayUUID is an exported wrapper for the private method _convertDesktopLocationToScreenLocationDisplayUUID.
func (w WSDisplayRenderSpace) ConvertDesktopLocationToScreenLocationDisplayUUID(location corefoundation.CGPoint, uuid objectivec.IObject) (corefoundation.CGPoint, error) {
	if !objc.RespondsToSelector(w.ID, objc.Sel("_convertDesktopLocationToScreenLocation:displayUUID:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_convertDesktopLocationToScreenLocation:displayUUID:"}
		return corefoundation.CGPoint{}, err
	}
	return w._convertDesktopLocationToScreenLocationDisplayUUID(location, uuid), nil
}

// CanConvertDesktopLocationToScreenLocationDisplayUUID reports whether the receiver responds to the private selector _convertDesktopLocationToScreenLocation:displayUUID:.
func (w WSDisplayRenderSpace) CanConvertDesktopLocationToScreenLocationDisplayUUID() bool {
	return objc.RespondsToSelector(w.ID, objc.Sel("_convertDesktopLocationToScreenLocation:displayUUID:"))
}
func (w WSDisplayRenderSpace) AddDisplayBlankingObserver(observer objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](w.ID, objc.Sel("addDisplayBlankingObserver:"), observer)
	return objectivec.Object{ID: rv}
}
func (w WSDisplayRenderSpace) ConvertReferenceLocationToScreenLocationForDisplayUUID(location corefoundation.CGPoint, uuid objectivec.IObject) corefoundation.CGPoint {
	rv := objc.SendIfResponds[corefoundation.CGPoint](w.ID, objc.Sel("convertReferenceLocation:toScreenLocationForDisplayUUID:"), location, uuid)
	return corefoundation.CGPoint(rv)
}
func (w WSDisplayRenderSpace) ConvertScreenLocationToReferenceLocationForDisplayUUID(location corefoundation.CGPoint, uuid objectivec.IObject) corefoundation.CGPoint {
	rv := objc.SendIfResponds[corefoundation.CGPoint](w.ID, objc.Sel("convertScreenLocation:toReferenceLocationForDisplayUUID:"), location, uuid)
	return corefoundation.CGPoint(rv)
}
func (w WSDisplayRenderSpace) ConvertScreenLocationToDesktopLocationDisplayUUID(location corefoundation.CGPoint, uuid objectivec.IObject) corefoundation.CGPoint {
	rv := objc.SendIfResponds[corefoundation.CGPoint](w.ID, objc.Sel("convertScreenLocationToDesktopLocation:displayUUID:"), location, uuid)
	return corefoundation.CGPoint(rv)
}
func (w WSDisplayRenderSpace) DisplayForUUID(uuid objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](w.ID, objc.Sel("displayForUUID:"), uuid)
	return objectivec.Object{ID: rv}
}
func (w WSDisplayRenderSpace) DisplayIsBlanked(blanked objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](w.ID, objc.Sel("displayIsBlanked:"), blanked)
	return rv
}
func (w WSDisplayRenderSpace) HitTestLayerInformationFromHitTestResults(results unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](w.ID, objc.Sel("hitTestLayerInformationFromHitTestResults:"), results)
	return objectivec.Object{ID: rv}
}
func (w WSDisplayRenderSpace) ScaleForDisplay(display objectivec.IObject) float64 {
	rv := objc.SendIfResponds[float64](w.ID, objc.Sel("scaleForDisplay:"), display)
	return rv
}
func (w WSDisplayRenderSpace) TargetIDAtScreenLocationDisplayUUIDOptionsSecurityAnalysisResults(location corefoundation.CGPoint, uuid objectivec.IObject, options objectivec.IObject, analysis *objc.ID, results unsafe.Pointer) bool {
	rv := objc.SendIfResponds[bool](w.ID, objc.Sel("targetIDAtScreenLocation:displayUUID:options:securityAnalysis:results:"), location, uuid, options, unsafe.Pointer(analysis), results)
	return rv
}
func (w WSDisplayRenderSpace) TargetIDAtScreenLocationDisplayUUIDOptionsSecurityAnalysisResultsHitTestPassthroughTargetsResult(location corefoundation.CGPoint, uuid objectivec.IObject, options objectivec.IObject, analysis *objc.ID, results unsafe.Pointer, result *objc.ID) bool {
	rv := objc.SendIfResponds[bool](w.ID, objc.Sel("targetIDAtScreenLocation:displayUUID:options:securityAnalysis:results:hitTestPassthroughTargetsResult:"), location, uuid, options, unsafe.Pointer(analysis), results, unsafe.Pointer(result))
	return rv
}
func (w WSDisplayRenderSpace) TransformFromLayerIdContextIDDisplayUUID(id objectivec.IObject, id2 objectivec.IObject, uuid objectivec.IObject) quartzcore.CATransform3D {
	rv := objc.SendIfResponds[quartzcore.CATransform3D](w.ID, objc.Sel("transformFromLayerId:contextID:displayUUID:"), id, id2, uuid)
	return quartzcore.CATransform3D(rv)
}

func (w WSDisplayRenderSpace) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](w.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (w WSDisplayRenderSpace) Description() string {
	rv := objc.SendIfResponds[objc.ID](w.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (w WSDisplayRenderSpace) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](w.ID, objc.Sel("hash"))
	return rv
}
func (w WSDisplayRenderSpace) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](w.ID, objc.Sel("superclass"))
	return rv
}
