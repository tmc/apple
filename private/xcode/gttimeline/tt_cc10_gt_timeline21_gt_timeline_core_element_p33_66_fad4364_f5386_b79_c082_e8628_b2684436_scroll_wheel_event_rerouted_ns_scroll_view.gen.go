// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [ScrollWheelEventReroutedNSScrollView] class.
var (
	_ScrollWheelEventReroutedNSScrollViewClass     ScrollWheelEventReroutedNSScrollViewClass
	_ScrollWheelEventReroutedNSScrollViewClassOnce sync.Once
)

func getScrollWheelEventReroutedNSScrollViewClass() ScrollWheelEventReroutedNSScrollViewClass {
	_ScrollWheelEventReroutedNSScrollViewClassOnce.Do(func() {
		_ScrollWheelEventReroutedNSScrollViewClass = ScrollWheelEventReroutedNSScrollViewClass{class: objc.GetClass("_TtCC10GTTimeline21GTTimelineCoreElementP33_66FAD4364F5386B79C082E8628B2684436ScrollWheelEventReroutedNSScrollView")}
	})
	return _ScrollWheelEventReroutedNSScrollViewClass
}

// GetScrollWheelEventReroutedNSScrollViewClass returns the class object for _TtCC10GTTimeline21GTTimelineCoreElementP33_66FAD4364F5386B79C082E8628B2684436ScrollWheelEventReroutedNSScrollView.
func GetScrollWheelEventReroutedNSScrollViewClass() ScrollWheelEventReroutedNSScrollViewClass {
	return getScrollWheelEventReroutedNSScrollViewClass()
}

type ScrollWheelEventReroutedNSScrollViewClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc ScrollWheelEventReroutedNSScrollViewClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc ScrollWheelEventReroutedNSScrollViewClass) Alloc() ScrollWheelEventReroutedNSScrollView {
	rv := objc.SendIfResponds[ScrollWheelEventReroutedNSScrollView](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

type ScrollWheelEventReroutedNSScrollView struct {
	appkit.NSScrollView
}

// ScrollWheelEventReroutedNSScrollViewFromID constructs a [ScrollWheelEventReroutedNSScrollView] from an objc.ID.
func ScrollWheelEventReroutedNSScrollViewFromID(id objc.ID) ScrollWheelEventReroutedNSScrollView {
	return ScrollWheelEventReroutedNSScrollView{NSScrollView: appkit.NSScrollViewFromID(id)}
}

// Ensure ScrollWheelEventReroutedNSScrollView implements IScrollWheelEventReroutedNSScrollView.
var _ IScrollWheelEventReroutedNSScrollView = ScrollWheelEventReroutedNSScrollView{}

// An interface definition for the [ScrollWheelEventReroutedNSScrollView] class.
type IScrollWheelEventReroutedNSScrollView interface {
	appkit.INSScrollView
}

// Init initializes the instance.
func (s ScrollWheelEventReroutedNSScrollView) Init() ScrollWheelEventReroutedNSScrollView {
	rv := objc.SendIfResponds[ScrollWheelEventReroutedNSScrollView](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s ScrollWheelEventReroutedNSScrollView) Autorelease() ScrollWheelEventReroutedNSScrollView {
	rv := objc.SendIfResponds[ScrollWheelEventReroutedNSScrollView](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewScrollWheelEventReroutedNSScrollView creates a new ScrollWheelEventReroutedNSScrollView instance.
func NewScrollWheelEventReroutedNSScrollView() ScrollWheelEventReroutedNSScrollView {
	class := getScrollWheelEventReroutedNSScrollViewClass()
	rv := objc.SendIfResponds[ScrollWheelEventReroutedNSScrollView](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewTtCC10GTTimeline21GTTimelineCoreElementP33_66FAD4364F5386B79C082E8628B2684436ScrollWheelEventReroutedNSScrollViewWithCoder(coder objectivec.IObject) ScrollWheelEventReroutedNSScrollView {
	instance := getScrollWheelEventReroutedNSScrollViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return ScrollWheelEventReroutedNSScrollViewFromID(rv)
}

func NewTtCC10GTTimeline21GTTimelineCoreElementP33_66FAD4364F5386B79C082E8628B2684436ScrollWheelEventReroutedNSScrollViewWithFrame(frame unsafe.Pointer) ScrollWheelEventReroutedNSScrollView {
	instance := getScrollWheelEventReroutedNSScrollViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFrame:"), frame)
	return ScrollWheelEventReroutedNSScrollViewFromID(rv)
}
