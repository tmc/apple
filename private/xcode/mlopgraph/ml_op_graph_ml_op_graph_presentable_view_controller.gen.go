// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLOpGraphMLOpGraphPresentableViewController] class.
var (
	_MLOpGraphMLOpGraphPresentableViewControllerClass     MLOpGraphMLOpGraphPresentableViewControllerClass
	_MLOpGraphMLOpGraphPresentableViewControllerClassOnce sync.Once
)

func getMLOpGraphMLOpGraphPresentableViewControllerClass() MLOpGraphMLOpGraphPresentableViewControllerClass {
	_MLOpGraphMLOpGraphPresentableViewControllerClassOnce.Do(func() {
		_MLOpGraphMLOpGraphPresentableViewControllerClass = MLOpGraphMLOpGraphPresentableViewControllerClass{class: objc.GetClass("MLOpGraph.MLOpGraphPresentableViewController")}
	})
	return _MLOpGraphMLOpGraphPresentableViewControllerClass
}

// GetMLOpGraphMLOpGraphPresentableViewControllerClass returns the class object for MLOpGraph.MLOpGraphPresentableViewController.
func GetMLOpGraphMLOpGraphPresentableViewControllerClass() MLOpGraphMLOpGraphPresentableViewControllerClass {
	return getMLOpGraphMLOpGraphPresentableViewControllerClass()
}

type MLOpGraphMLOpGraphPresentableViewControllerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpGraphMLOpGraphPresentableViewControllerClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpGraphMLOpGraphPresentableViewControllerClass) Alloc() MLOpGraphMLOpGraphPresentableViewController {
	rv := objc.SendIfResponds[MLOpGraphMLOpGraphPresentableViewController](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MLOpGraphMLOpGraphPresentableViewController struct {
	appkit.NSViewController
}

// MLOpGraphMLOpGraphPresentableViewControllerFromID constructs a [MLOpGraphMLOpGraphPresentableViewController] from an objc.ID.
func MLOpGraphMLOpGraphPresentableViewControllerFromID(id objc.ID) MLOpGraphMLOpGraphPresentableViewController {
	return MLOpGraphMLOpGraphPresentableViewController{NSViewController: appkit.NSViewControllerFromID(id)}
}

// Ensure MLOpGraphMLOpGraphPresentableViewController implements IMLOpGraphMLOpGraphPresentableViewController.
var _ IMLOpGraphMLOpGraphPresentableViewController = MLOpGraphMLOpGraphPresentableViewController{}

// An interface definition for the [MLOpGraphMLOpGraphPresentableViewController] class.
type IMLOpGraphMLOpGraphPresentableViewController interface {
	appkit.INSViewController
}

// Init initializes the instance.
func (m MLOpGraphMLOpGraphPresentableViewController) Init() MLOpGraphMLOpGraphPresentableViewController {
	rv := objc.SendIfResponds[MLOpGraphMLOpGraphPresentableViewController](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpGraphMLOpGraphPresentableViewController) Autorelease() MLOpGraphMLOpGraphPresentableViewController {
	rv := objc.SendIfResponds[MLOpGraphMLOpGraphPresentableViewController](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMLOpGraphMLOpGraphPresentableViewController creates a new MLOpGraphMLOpGraphPresentableViewController instance.
func NewMLOpGraphMLOpGraphPresentableViewController() MLOpGraphMLOpGraphPresentableViewController {
	class := getMLOpGraphMLOpGraphPresentableViewControllerClass()
	rv := objc.SendIfResponds[MLOpGraphMLOpGraphPresentableViewController](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewMLOpGraphMLOpGraphPresentableViewControllerWithCoder(coder objectivec.IObject) MLOpGraphMLOpGraphPresentableViewController {
	instance := getMLOpGraphMLOpGraphPresentableViewControllerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return MLOpGraphMLOpGraphPresentableViewControllerFromID(rv)
}

func NewMLOpGraphMLOpGraphPresentableViewControllerWithNibNameBundle(name objectivec.IObject, bundle objectivec.IObject) MLOpGraphMLOpGraphPresentableViewController {
	instance := getMLOpGraphMLOpGraphPresentableViewControllerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithNibName:bundle:"), name, bundle)
	return MLOpGraphMLOpGraphPresentableViewControllerFromID(rv)
}
