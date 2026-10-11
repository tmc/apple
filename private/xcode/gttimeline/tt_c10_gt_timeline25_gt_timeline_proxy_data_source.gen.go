// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineProxyDataSource] class.
var (
	_GTTimelineProxyDataSourceClass     GTTimelineProxyDataSourceClass
	_GTTimelineProxyDataSourceClassOnce sync.Once
)

func getGTTimelineProxyDataSourceClass() GTTimelineProxyDataSourceClass {
	_GTTimelineProxyDataSourceClassOnce.Do(func() {
		_GTTimelineProxyDataSourceClass = GTTimelineProxyDataSourceClass{class: objc.GetClass("_TtC10GTTimeline25GTTimelineProxyDataSource")}
	})
	return _GTTimelineProxyDataSourceClass
}

// GetGTTimelineProxyDataSourceClass returns the class object for _TtC10GTTimeline25GTTimelineProxyDataSource.
func GetGTTimelineProxyDataSourceClass() GTTimelineProxyDataSourceClass {
	return getGTTimelineProxyDataSourceClass()
}

type GTTimelineProxyDataSourceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineProxyDataSourceClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineProxyDataSourceClass) Alloc() GTTimelineProxyDataSource {
	rv := objc.SendIfResponds[GTTimelineProxyDataSource](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTTimelineProxyDataSource struct {
	objectivec.Object
}

// GTTimelineProxyDataSourceFromID constructs a [GTTimelineProxyDataSource] from an objc.ID.
func GTTimelineProxyDataSourceFromID(id objc.ID) GTTimelineProxyDataSource {
	return GTTimelineProxyDataSource{objectivec.Object{ID: id}}
}

// Ensure GTTimelineProxyDataSource implements IGTTimelineProxyDataSource.
var _ IGTTimelineProxyDataSource = GTTimelineProxyDataSource{}

// An interface definition for the [GTTimelineProxyDataSource] class.
type IGTTimelineProxyDataSource interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GTTimelineProxyDataSource) Init() GTTimelineProxyDataSource {
	rv := objc.SendIfResponds[GTTimelineProxyDataSource](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineProxyDataSource) Autorelease() GTTimelineProxyDataSource {
	rv := objc.SendIfResponds[GTTimelineProxyDataSource](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineProxyDataSource creates a new GTTimelineProxyDataSource instance.
func NewGTTimelineProxyDataSource() GTTimelineProxyDataSource {
	class := getGTTimelineProxyDataSourceClass()
	rv := objc.SendIfResponds[GTTimelineProxyDataSource](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (_GTTimelineProxyDataSourceClass GTTimelineProxyDataSourceClass) RequestBufferWithTokenLength(token unsafe.Pointer, length *int64) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](objc.ID(_GTTimelineProxyDataSourceClass.class), objc.Sel("requestBufferWithToken:length:"), token, length)
	return rv
}
