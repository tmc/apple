// Code generated from Apple documentation for viewbridge. DO NOT EDIT.

package viewbridge

import (
	"sync"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/objc"
)

// The class instance for the [NSRemoteView] class.
var (
	_NSRemoteViewClass     NSRemoteViewClass
	_NSRemoteViewClassOnce sync.Once
)

func getNSRemoteViewClass() NSRemoteViewClass {
	_NSRemoteViewClassOnce.Do(func() {
		_NSRemoteViewClass = NSRemoteViewClass{class: objc.GetClass("NSRemoteView")}
	})
	return _NSRemoteViewClass
}

// GetNSRemoteViewClass returns the class object for NSRemoteView.
func GetNSRemoteViewClass() NSRemoteViewClass {
	return getNSRemoteViewClass()
}

type NSRemoteViewClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (nc NSRemoteViewClass) Class() objc.Class {
	return nc.class
}

// Alloc allocates memory for a new instance of the class.
func (nc NSRemoteViewClass) Alloc() NSRemoteView {
	rv := objc.SendIfResponds[NSRemoteView](objc.ID(nc.class), objc.Sel("alloc"))
	return rv
}

type NSRemoteView struct {
	appkit.NSView
}

// NSRemoteViewFromID constructs a [NSRemoteView] from an objc.ID.
func NSRemoteViewFromID(id objc.ID) NSRemoteView {
	return NSRemoteView{NSView: appkit.NSViewFromID(id)}
}

// Ensure NSRemoteView implements INSRemoteView.
var _ INSRemoteView = NSRemoteView{}

// An interface definition for the [NSRemoteView] class.
type INSRemoteView interface {
	appkit.INSView
}

// Init initializes the instance.
func (n NSRemoteView) Init() NSRemoteView {
	rv := objc.SendIfResponds[NSRemoteView](n.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (n NSRemoteView) Autorelease() NSRemoteView {
	rv := objc.SendIfResponds[NSRemoteView](n.ID, objc.Sel("autorelease"))
	return rv
}

// NewNSRemoteView creates a new NSRemoteView instance.
func NewNSRemoteView() NSRemoteView {
	class := getNSRemoteViewClass()
	rv := objc.SendIfResponds[NSRemoteView](objc.ID(class.class), objc.Sel("new"))
	return rv
}
