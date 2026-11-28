// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLOpGraphMLOpGraphViewController] class.
var (
	_MLOpGraphMLOpGraphViewControllerClass     MLOpGraphMLOpGraphViewControllerClass
	_MLOpGraphMLOpGraphViewControllerClassOnce sync.Once
)

func getMLOpGraphMLOpGraphViewControllerClass() MLOpGraphMLOpGraphViewControllerClass {
	_MLOpGraphMLOpGraphViewControllerClassOnce.Do(func() {
		_MLOpGraphMLOpGraphViewControllerClass = MLOpGraphMLOpGraphViewControllerClass{class: objc.GetClass("MLOpGraph.MLOpGraphViewController")}
	})
	return _MLOpGraphMLOpGraphViewControllerClass
}

// GetMLOpGraphMLOpGraphViewControllerClass returns the class object for MLOpGraph.MLOpGraphViewController.
func GetMLOpGraphMLOpGraphViewControllerClass() MLOpGraphMLOpGraphViewControllerClass {
	return getMLOpGraphMLOpGraphViewControllerClass()
}

type MLOpGraphMLOpGraphViewControllerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpGraphMLOpGraphViewControllerClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpGraphMLOpGraphViewControllerClass) Alloc() MLOpGraphMLOpGraphViewController {
	rv := objc.SendIfResponds[MLOpGraphMLOpGraphViewController](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [MLOpGraphMLOpGraphViewController.GanacheView]
//   - [MLOpGraphMLOpGraphViewController.SetGanacheView]
type MLOpGraphMLOpGraphViewController struct {
	appkit.NSViewController
}

// MLOpGraphMLOpGraphViewControllerFromID constructs a [MLOpGraphMLOpGraphViewController] from an objc.ID.
func MLOpGraphMLOpGraphViewControllerFromID(id objc.ID) MLOpGraphMLOpGraphViewController {
	return MLOpGraphMLOpGraphViewController{NSViewController: appkit.NSViewControllerFromID(id)}
}

// Ensure MLOpGraphMLOpGraphViewController implements IMLOpGraphMLOpGraphViewController.
var _ IMLOpGraphMLOpGraphViewController = MLOpGraphMLOpGraphViewController{}

// An interface definition for the [MLOpGraphMLOpGraphViewController] class.
//
// # Methods
//
//   - [IMLOpGraphMLOpGraphViewController.GanacheView]
//   - [IMLOpGraphMLOpGraphViewController.SetGanacheView]
type IMLOpGraphMLOpGraphViewController interface {
	appkit.INSViewController

	// Topic: Methods

	GanacheView() unsafe.Pointer
	SetGanacheView(value unsafe.Pointer)
}

// Init initializes the instance.
func (m MLOpGraphMLOpGraphViewController) Init() MLOpGraphMLOpGraphViewController {
	rv := objc.SendIfResponds[MLOpGraphMLOpGraphViewController](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpGraphMLOpGraphViewController) Autorelease() MLOpGraphMLOpGraphViewController {
	rv := objc.SendIfResponds[MLOpGraphMLOpGraphViewController](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMLOpGraphMLOpGraphViewController creates a new MLOpGraphMLOpGraphViewController instance.
func NewMLOpGraphMLOpGraphViewController() MLOpGraphMLOpGraphViewController {
	class := getMLOpGraphMLOpGraphViewControllerClass()
	rv := objc.SendIfResponds[MLOpGraphMLOpGraphViewController](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewMLOpGraphMLOpGraphViewControllerWithCoder(coder objectivec.IObject) MLOpGraphMLOpGraphViewController {
	instance := getMLOpGraphMLOpGraphViewControllerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return MLOpGraphMLOpGraphViewControllerFromID(rv)
}

func NewMLOpGraphMLOpGraphViewControllerWithNibNameBundle(name objectivec.IObject, bundle objectivec.IObject) MLOpGraphMLOpGraphViewController {
	instance := getMLOpGraphMLOpGraphViewControllerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithNibName:bundle:"), name, bundle)
	return MLOpGraphMLOpGraphViewControllerFromID(rv)
}

func (m MLOpGraphMLOpGraphViewController) GanacheView() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("ganacheView"))
	return rv
}
func (m MLOpGraphMLOpGraphViewController) SetGanacheView(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setGanacheView:"), value)
}
