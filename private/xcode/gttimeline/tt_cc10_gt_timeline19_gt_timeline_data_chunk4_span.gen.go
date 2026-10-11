// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [Span] class.
var (
	_SpanClass     SpanClass
	_SpanClassOnce sync.Once
)

func getSpanClass() SpanClass {
	_SpanClassOnce.Do(func() {
		_SpanClass = SpanClass{class: objc.GetClass("_TtCC10GTTimeline19GTTimelineDataChunk4Span")}
	})
	return _SpanClass
}

// GetSpanClass returns the class object for _TtCC10GTTimeline19GTTimelineDataChunk4Span.
func GetSpanClass() SpanClass {
	return getSpanClass()
}

type SpanClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SpanClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SpanClass) Alloc() Span {
	rv := objc.SendIfResponds[Span](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

type Span struct {
	objectivec.Object
}

// SpanFromID constructs a [Span] from an objc.ID.
func SpanFromID(id objc.ID) Span {
	return Span{objectivec.Object{ID: id}}
}

// NOTE: Span struct embeds objectivec.Object (parent type unavailable) but
// ISpan embeds the parent interface; skip compile-time assertion.

// An interface definition for the [Span] class.
type ISpan interface {
	objectivec.IObject
}

// Init initializes the instance.
func (s Span) Init() Span {
	rv := objc.SendIfResponds[Span](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s Span) Autorelease() Span {
	rv := objc.SendIfResponds[Span](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSpan creates a new Span instance.
func NewSpan() Span {
	class := getSpanClass()
	rv := objc.SendIfResponds[Span](objc.ID(class.class), objc.Sel("new"))
	return rv
}
