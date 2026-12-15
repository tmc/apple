// Code generated from Apple documentation for viewbridge. DO NOT EDIT.

package viewbridge

import (
	"sync"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/objc"
)

// The class instance for the [NSServiceViewController] class.
var (
	_NSServiceViewControllerClass     NSServiceViewControllerClass
	_NSServiceViewControllerClassOnce sync.Once
)

func getNSServiceViewControllerClass() NSServiceViewControllerClass {
	_NSServiceViewControllerClassOnce.Do(func() {
		_NSServiceViewControllerClass = NSServiceViewControllerClass{class: objc.GetClass("NSServiceViewController")}
	})
	return _NSServiceViewControllerClass
}

// GetNSServiceViewControllerClass returns the class object for NSServiceViewController.
func GetNSServiceViewControllerClass() NSServiceViewControllerClass {
	return getNSServiceViewControllerClass()
}

type NSServiceViewControllerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (nc NSServiceViewControllerClass) Class() objc.Class {
	return nc.class
}

// Alloc allocates memory for a new instance of the class.
func (nc NSServiceViewControllerClass) Alloc() NSServiceViewController {
	rv := objc.SendIfResponds[NSServiceViewController](objc.ID(nc.class), objc.Sel("alloc"))
	return rv
}

type NSServiceViewController struct {
	appkit.NSViewController
}

// NSServiceViewControllerFromID constructs a [NSServiceViewController] from an objc.ID.
func NSServiceViewControllerFromID(id objc.ID) NSServiceViewController {
	return NSServiceViewController{NSViewController: appkit.NSViewControllerFromID(id)}
}

// Ensure NSServiceViewController implements INSServiceViewController.
var _ INSServiceViewController = NSServiceViewController{}

// An interface definition for the [NSServiceViewController] class.
type INSServiceViewController interface {
	appkit.INSViewController
}

// Init initializes the instance.
func (n NSServiceViewController) Init() NSServiceViewController {
	rv := objc.SendIfResponds[NSServiceViewController](n.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (n NSServiceViewController) Autorelease() NSServiceViewController {
	rv := objc.SendIfResponds[NSServiceViewController](n.ID, objc.Sel("autorelease"))
	return rv
}

// NewNSServiceViewController creates a new NSServiceViewController instance.
func NewNSServiceViewController() NSServiceViewController {
	class := getNSServiceViewControllerClass()
	rv := objc.SendIfResponds[NSServiceViewController](objc.ID(class.class), objc.Sel("new"))
	return rv
}
