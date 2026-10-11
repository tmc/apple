// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [Band] class.
var (
	_BandClass     BandClass
	_BandClassOnce sync.Once
)

func getBandClass() BandClass {
	_BandClassOnce.Do(func() {
		_BandClass = BandClass{class: objc.GetClass("_TtCCC10GTTimeline19GTTimelineDataChunk4Span4Band")}
	})
	return _BandClass
}

// GetBandClass returns the class object for _TtCCC10GTTimeline19GTTimelineDataChunk4Span4Band.
func GetBandClass() BandClass {
	return getBandClass()
}

type BandClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (bc BandClass) Class() objc.Class {
	return bc.class
}

// Alloc allocates memory for a new instance of the class.
func (bc BandClass) Alloc() Band {
	rv := objc.SendIfResponds[Band](objc.ID(bc.class), objc.Sel("alloc"))
	return rv
}

type Band struct {
	objectivec.Object
}

// BandFromID constructs a [Band] from an objc.ID.
func BandFromID(id objc.ID) Band {
	return Band{objectivec.Object{ID: id}}
}

// NOTE: Band struct embeds objectivec.Object (parent type unavailable) but
// IBand embeds the parent interface; skip compile-time assertion.

// An interface definition for the [Band] class.
type IBand interface {
	objectivec.IObject
}

// Init initializes the instance.
func (b Band) Init() Band {
	rv := objc.SendIfResponds[Band](b.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (b Band) Autorelease() Band {
	rv := objc.SendIfResponds[Band](b.ID, objc.Sel("autorelease"))
	return rv
}

// NewBand creates a new Band instance.
func NewBand() Band {
	class := getBandClass()
	rv := objc.SendIfResponds[Band](objc.ID(class.class), objc.Sel("new"))
	return rv
}
