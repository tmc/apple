// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLOpGraphPresentableViewController] class.
var (
	_MLOpGraphPresentableViewControllerClass     MLOpGraphPresentableViewControllerClass
	_MLOpGraphPresentableViewControllerClassOnce sync.Once
)

func getMLOpGraphPresentableViewControllerClass() MLOpGraphPresentableViewControllerClass {
	_MLOpGraphPresentableViewControllerClassOnce.Do(func() {
		_MLOpGraphPresentableViewControllerClass = MLOpGraphPresentableViewControllerClass{class: objc.GetClass("_TtC9MLOpGraph34MLOpGraphPresentableViewController")}
	})
	return _MLOpGraphPresentableViewControllerClass
}

// GetMLOpGraphPresentableViewControllerClass returns the class object for _TtC9MLOpGraph34MLOpGraphPresentableViewController.
func GetMLOpGraphPresentableViewControllerClass() MLOpGraphPresentableViewControllerClass {
	return getMLOpGraphPresentableViewControllerClass()
}

type MLOpGraphPresentableViewControllerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpGraphPresentableViewControllerClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpGraphPresentableViewControllerClass) Alloc() MLOpGraphPresentableViewController {
	rv := objc.SendIfResponds[MLOpGraphPresentableViewController](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MLOpGraphPresentableViewController struct {
	appkit.NSViewController
}

// MLOpGraphPresentableViewControllerFromID constructs a [MLOpGraphPresentableViewController] from an objc.ID.
func MLOpGraphPresentableViewControllerFromID(id objc.ID) MLOpGraphPresentableViewController {
	return MLOpGraphPresentableViewController{NSViewController: appkit.NSViewControllerFromID(id)}
}

// Ensure MLOpGraphPresentableViewController implements IMLOpGraphPresentableViewController.
var _ IMLOpGraphPresentableViewController = MLOpGraphPresentableViewController{}

// An interface definition for the [MLOpGraphPresentableViewController] class.
type IMLOpGraphPresentableViewController interface {
	appkit.INSViewController
}

// Init initializes the instance.
func (m MLOpGraphPresentableViewController) Init() MLOpGraphPresentableViewController {
	rv := objc.SendIfResponds[MLOpGraphPresentableViewController](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpGraphPresentableViewController) Autorelease() MLOpGraphPresentableViewController {
	rv := objc.SendIfResponds[MLOpGraphPresentableViewController](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMLOpGraphPresentableViewController creates a new MLOpGraphPresentableViewController instance.
func NewMLOpGraphPresentableViewController() MLOpGraphPresentableViewController {
	class := getMLOpGraphPresentableViewControllerClass()
	rv := objc.SendIfResponds[MLOpGraphPresentableViewController](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewTtC9MLOpGraph34MLOpGraphPresentableViewControllerWithCoder(coder objectivec.IObject) MLOpGraphPresentableViewController {
	instance := getMLOpGraphPresentableViewControllerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return MLOpGraphPresentableViewControllerFromID(rv)
}
