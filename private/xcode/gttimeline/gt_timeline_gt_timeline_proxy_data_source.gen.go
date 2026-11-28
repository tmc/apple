// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineGTTimelineProxyDataSource] class.
var (
	_GTTimelineGTTimelineProxyDataSourceClass     GTTimelineGTTimelineProxyDataSourceClass
	_GTTimelineGTTimelineProxyDataSourceClassOnce sync.Once
)

func getGTTimelineGTTimelineProxyDataSourceClass() GTTimelineGTTimelineProxyDataSourceClass {
	_GTTimelineGTTimelineProxyDataSourceClassOnce.Do(func() {
		_GTTimelineGTTimelineProxyDataSourceClass = GTTimelineGTTimelineProxyDataSourceClass{class: objc.GetClass("GTTimeline.GTTimelineProxyDataSource")}
	})
	return _GTTimelineGTTimelineProxyDataSourceClass
}

// GetGTTimelineGTTimelineProxyDataSourceClass returns the class object for GTTimeline.GTTimelineProxyDataSource.
func GetGTTimelineGTTimelineProxyDataSourceClass() GTTimelineGTTimelineProxyDataSourceClass {
	return getGTTimelineGTTimelineProxyDataSourceClass()
}

type GTTimelineGTTimelineProxyDataSourceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineGTTimelineProxyDataSourceClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineGTTimelineProxyDataSourceClass) Alloc() GTTimelineGTTimelineProxyDataSource {
	rv := objc.SendIfResponds[GTTimelineGTTimelineProxyDataSource](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTTimelineGTTimelineProxyDataSource struct {
	objectivec.Object
}

// GTTimelineGTTimelineProxyDataSourceFromID constructs a [GTTimelineGTTimelineProxyDataSource] from an objc.ID.
func GTTimelineGTTimelineProxyDataSourceFromID(id objc.ID) GTTimelineGTTimelineProxyDataSource {
	return GTTimelineGTTimelineProxyDataSource{objectivec.Object{ID: id}}
}

// Ensure GTTimelineGTTimelineProxyDataSource implements IGTTimelineGTTimelineProxyDataSource.
var _ IGTTimelineGTTimelineProxyDataSource = GTTimelineGTTimelineProxyDataSource{}

// An interface definition for the [GTTimelineGTTimelineProxyDataSource] class.
type IGTTimelineGTTimelineProxyDataSource interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GTTimelineGTTimelineProxyDataSource) Init() GTTimelineGTTimelineProxyDataSource {
	rv := objc.SendIfResponds[GTTimelineGTTimelineProxyDataSource](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineGTTimelineProxyDataSource) Autorelease() GTTimelineGTTimelineProxyDataSource {
	rv := objc.SendIfResponds[GTTimelineGTTimelineProxyDataSource](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineGTTimelineProxyDataSource creates a new GTTimelineGTTimelineProxyDataSource instance.
func NewGTTimelineGTTimelineProxyDataSource() GTTimelineGTTimelineProxyDataSource {
	class := getGTTimelineGTTimelineProxyDataSourceClass()
	rv := objc.SendIfResponds[GTTimelineGTTimelineProxyDataSource](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (_GTTimelineGTTimelineProxyDataSourceClass GTTimelineGTTimelineProxyDataSourceClass) RequestBufferWithTokenLength(token unsafe.Pointer, length *int64) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](objc.ID(_GTTimelineGTTimelineProxyDataSourceClass.class), objc.Sel("requestBufferWithToken:length:"), token, length)
	return rv
}
