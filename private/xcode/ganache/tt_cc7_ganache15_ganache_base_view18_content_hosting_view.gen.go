// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [ContentHostingView] class.
var (
	_ContentHostingViewClass     ContentHostingViewClass
	_ContentHostingViewClassOnce sync.Once
)

func getContentHostingViewClass() ContentHostingViewClass {
	_ContentHostingViewClassOnce.Do(func() {
		_ContentHostingViewClass = ContentHostingViewClass{class: objc.GetClass("_TtCC7Ganache15GanacheBaseView18ContentHostingView")}
	})
	return _ContentHostingViewClass
}

// GetContentHostingViewClass returns the class object for _TtCC7Ganache15GanacheBaseView18ContentHostingView.
func GetContentHostingViewClass() ContentHostingViewClass {
	return getContentHostingViewClass()
}

type ContentHostingViewClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc ContentHostingViewClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc ContentHostingViewClass) Alloc() ContentHostingView {
	rv := objc.SendIfResponds[ContentHostingView](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

type ContentHostingView struct {
	appkit.NSView
}

// ContentHostingViewFromID constructs a [ContentHostingView] from an objc.ID.
func ContentHostingViewFromID(id objc.ID) ContentHostingView {
	return ContentHostingView{NSView: appkit.NSViewFromID(id)}
}

// Ensure ContentHostingView implements IContentHostingView.
var _ IContentHostingView = ContentHostingView{}

// An interface definition for the [ContentHostingView] class.
type IContentHostingView interface {
	appkit.INSView
}

// Init initializes the instance.
func (c ContentHostingView) Init() ContentHostingView {
	rv := objc.SendIfResponds[ContentHostingView](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c ContentHostingView) Autorelease() ContentHostingView {
	rv := objc.SendIfResponds[ContentHostingView](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewContentHostingView creates a new ContentHostingView instance.
func NewContentHostingView() ContentHostingView {
	class := getContentHostingViewClass()
	rv := objc.SendIfResponds[ContentHostingView](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewContentHostingViewWithCoder(coder objectivec.IObject) ContentHostingView {
	instance := getContentHostingViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return ContentHostingViewFromID(rv)
}

func NewContentHostingViewWithFrame(frame corefoundation.CGRect) ContentHostingView {
	instance := getContentHostingViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFrame:"), frame)
	return ContentHostingViewFromID(rv)
}
