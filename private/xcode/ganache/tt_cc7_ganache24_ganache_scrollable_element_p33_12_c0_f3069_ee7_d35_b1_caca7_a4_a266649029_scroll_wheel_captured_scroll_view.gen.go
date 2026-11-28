// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [ScrollWheelCapturedScrollView] class.
var (
	_ScrollWheelCapturedScrollViewClass     ScrollWheelCapturedScrollViewClass
	_ScrollWheelCapturedScrollViewClassOnce sync.Once
)

func getScrollWheelCapturedScrollViewClass() ScrollWheelCapturedScrollViewClass {
	_ScrollWheelCapturedScrollViewClassOnce.Do(func() {
		_ScrollWheelCapturedScrollViewClass = ScrollWheelCapturedScrollViewClass{class: objc.GetClass("_TtCC7Ganache24GanacheScrollableElementP33_12C0F3069EE7D35B1CACA7A4A266649029ScrollWheelCapturedScrollView")}
	})
	return _ScrollWheelCapturedScrollViewClass
}

// GetScrollWheelCapturedScrollViewClass returns the class object for _TtCC7Ganache24GanacheScrollableElementP33_12C0F3069EE7D35B1CACA7A4A266649029ScrollWheelCapturedScrollView.
func GetScrollWheelCapturedScrollViewClass() ScrollWheelCapturedScrollViewClass {
	return getScrollWheelCapturedScrollViewClass()
}

type ScrollWheelCapturedScrollViewClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc ScrollWheelCapturedScrollViewClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc ScrollWheelCapturedScrollViewClass) Alloc() ScrollWheelCapturedScrollView {
	rv := objc.SendIfResponds[ScrollWheelCapturedScrollView](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

type ScrollWheelCapturedScrollView struct {
	appkit.NSScrollView
}

// ScrollWheelCapturedScrollViewFromID constructs a [ScrollWheelCapturedScrollView] from an objc.ID.
func ScrollWheelCapturedScrollViewFromID(id objc.ID) ScrollWheelCapturedScrollView {
	return ScrollWheelCapturedScrollView{NSScrollView: appkit.NSScrollViewFromID(id)}
}

// Ensure ScrollWheelCapturedScrollView implements IScrollWheelCapturedScrollView.
var _ IScrollWheelCapturedScrollView = ScrollWheelCapturedScrollView{}

// An interface definition for the [ScrollWheelCapturedScrollView] class.
type IScrollWheelCapturedScrollView interface {
	appkit.INSScrollView
}

// Init initializes the instance.
func (s ScrollWheelCapturedScrollView) Init() ScrollWheelCapturedScrollView {
	rv := objc.SendIfResponds[ScrollWheelCapturedScrollView](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s ScrollWheelCapturedScrollView) Autorelease() ScrollWheelCapturedScrollView {
	rv := objc.SendIfResponds[ScrollWheelCapturedScrollView](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewScrollWheelCapturedScrollView creates a new ScrollWheelCapturedScrollView instance.
func NewScrollWheelCapturedScrollView() ScrollWheelCapturedScrollView {
	class := getScrollWheelCapturedScrollViewClass()
	rv := objc.SendIfResponds[ScrollWheelCapturedScrollView](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewScrollWheelCapturedScrollViewWithCoder(coder objectivec.IObject) ScrollWheelCapturedScrollView {
	instance := getScrollWheelCapturedScrollViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return ScrollWheelCapturedScrollViewFromID(rv)
}

func NewScrollWheelCapturedScrollViewWithFrame(frame corefoundation.CGRect) ScrollWheelCapturedScrollView {
	instance := getScrollWheelCapturedScrollViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFrame:"), frame)
	return ScrollWheelCapturedScrollViewFromID(rv)
}

func (_ScrollWheelCapturedScrollViewClass ScrollWheelCapturedScrollViewClass) IsCompatibleWithResponsiveScrolling() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_ScrollWheelCapturedScrollViewClass.class), objc.Sel("isCompatibleWithResponsiveScrolling"))
	return rv
}
