// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMTLCaptureScopeInfo] class.
var (
	_GTMTLCaptureScopeInfoClass     GTMTLCaptureScopeInfoClass
	_GTMTLCaptureScopeInfoClassOnce sync.Once
)

func getGTMTLCaptureScopeInfoClass() GTMTLCaptureScopeInfoClass {
	_GTMTLCaptureScopeInfoClassOnce.Do(func() {
		_GTMTLCaptureScopeInfoClass = GTMTLCaptureScopeInfoClass{class: objc.GetClass("GTMTLCaptureScopeInfo")}
	})
	return _GTMTLCaptureScopeInfoClass
}

// GetGTMTLCaptureScopeInfoClass returns the class object for GTMTLCaptureScopeInfo.
func GetGTMTLCaptureScopeInfoClass() GTMTLCaptureScopeInfoClass {
	return getGTMTLCaptureScopeInfoClass()
}

type GTMTLCaptureScopeInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMTLCaptureScopeInfoClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMTLCaptureScopeInfoClass) Alloc() GTMTLCaptureScopeInfo {
	rv := objc.SendIfResponds[GTMTLCaptureScopeInfo](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTMTLCaptureScopeInfo struct {
	objectivec.Object
}

// GTMTLCaptureScopeInfoFromID constructs a [GTMTLCaptureScopeInfo] from an objc.ID.
func GTMTLCaptureScopeInfoFromID(id objc.ID) GTMTLCaptureScopeInfo {
	return GTMTLCaptureScopeInfo{objectivec.Object{ID: id}}
}

// Ensure GTMTLCaptureScopeInfo implements IGTMTLCaptureScopeInfo.
var _ IGTMTLCaptureScopeInfo = GTMTLCaptureScopeInfo{}

// An interface definition for the [GTMTLCaptureScopeInfo] class.
type IGTMTLCaptureScopeInfo interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GTMTLCaptureScopeInfo) Init() GTMTLCaptureScopeInfo {
	rv := objc.SendIfResponds[GTMTLCaptureScopeInfo](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMTLCaptureScopeInfo) Autorelease() GTMTLCaptureScopeInfo {
	rv := objc.SendIfResponds[GTMTLCaptureScopeInfo](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMTLCaptureScopeInfo creates a new GTMTLCaptureScopeInfo instance.
func NewGTMTLCaptureScopeInfo() GTMTLCaptureScopeInfo {
	class := getGTMTLCaptureScopeInfoClass()
	rv := objc.SendIfResponds[GTMTLCaptureScopeInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (_GTMTLCaptureScopeInfoClass GTMTLCaptureScopeInfoClass) AddScope(scope objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_GTMTLCaptureScopeInfoClass.class), objc.Sel("addScope:"), scope)
}
func (_GTMTLCaptureScopeInfoClass GTMTLCaptureScopeInfoClass) AllCaptureScopes() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTMTLCaptureScopeInfoClass.class), objc.Sel("allCaptureScopes"))
	return objectivec.Object{ID: rv}
}
func (_GTMTLCaptureScopeInfoClass GTMTLCaptureScopeInfoClass) GetInfoWithAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTMTLCaptureScopeInfoClass.class), objc.Sel("getInfoWithAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (_GTMTLCaptureScopeInfoClass GTMTLCaptureScopeInfoClass) GetInfoWithStreamRef(ref uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTMTLCaptureScopeInfoClass.class), objc.Sel("getInfoWithStreamRef:"), ref)
	return objectivec.Object{ID: rv}
}
func (_GTMTLCaptureScopeInfoClass GTMTLCaptureScopeInfoClass) RemoveScope(scope objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_GTMTLCaptureScopeInfoClass.class), objc.Sel("removeScope:"), scope)
}
func (_GTMTLCaptureScopeInfoClass GTMTLCaptureScopeInfoClass) SendAll(all *OSUnfairLockS) {
	objc.SendIfResponds[struct{}](objc.ID(_GTMTLCaptureScopeInfoClass.class), objc.Sel("sendAll:"), unsafe.Pointer(all))
}
func (_GTMTLCaptureScopeInfoClass GTMTLCaptureScopeInfoClass) UpdateAll() {
	objc.SendIfResponds[struct{}](objc.ID(_GTMTLCaptureScopeInfoClass.class), objc.Sel("updateAll"))
}
