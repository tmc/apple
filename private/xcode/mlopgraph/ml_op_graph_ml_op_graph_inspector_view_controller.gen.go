// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLOpGraphMLOpGraphInspectorViewController] class.
var (
	_MLOpGraphMLOpGraphInspectorViewControllerClass     MLOpGraphMLOpGraphInspectorViewControllerClass
	_MLOpGraphMLOpGraphInspectorViewControllerClassOnce sync.Once
)

func getMLOpGraphMLOpGraphInspectorViewControllerClass() MLOpGraphMLOpGraphInspectorViewControllerClass {
	_MLOpGraphMLOpGraphInspectorViewControllerClassOnce.Do(func() {
		_MLOpGraphMLOpGraphInspectorViewControllerClass = MLOpGraphMLOpGraphInspectorViewControllerClass{class: objc.GetClass("MLOpGraph.MLOpGraphInspectorViewController")}
	})
	return _MLOpGraphMLOpGraphInspectorViewControllerClass
}

// GetMLOpGraphMLOpGraphInspectorViewControllerClass returns the class object for MLOpGraph.MLOpGraphInspectorViewController.
func GetMLOpGraphMLOpGraphInspectorViewControllerClass() MLOpGraphMLOpGraphInspectorViewControllerClass {
	return getMLOpGraphMLOpGraphInspectorViewControllerClass()
}

type MLOpGraphMLOpGraphInspectorViewControllerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpGraphMLOpGraphInspectorViewControllerClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpGraphMLOpGraphInspectorViewControllerClass) Alloc() MLOpGraphMLOpGraphInspectorViewController {
	rv := objc.SendIfResponds[MLOpGraphMLOpGraphInspectorViewController](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [MLOpGraphMLOpGraphInspectorViewController.GanacheView]
//   - [MLOpGraphMLOpGraphInspectorViewController.SetGanacheView]
type MLOpGraphMLOpGraphInspectorViewController struct {
	appkit.NSViewController
}

// MLOpGraphMLOpGraphInspectorViewControllerFromID constructs a [MLOpGraphMLOpGraphInspectorViewController] from an objc.ID.
func MLOpGraphMLOpGraphInspectorViewControllerFromID(id objc.ID) MLOpGraphMLOpGraphInspectorViewController {
	return MLOpGraphMLOpGraphInspectorViewController{NSViewController: appkit.NSViewControllerFromID(id)}
}

// Ensure MLOpGraphMLOpGraphInspectorViewController implements IMLOpGraphMLOpGraphInspectorViewController.
var _ IMLOpGraphMLOpGraphInspectorViewController = MLOpGraphMLOpGraphInspectorViewController{}

// An interface definition for the [MLOpGraphMLOpGraphInspectorViewController] class.
//
// # Methods
//
//   - [IMLOpGraphMLOpGraphInspectorViewController.GanacheView]
//   - [IMLOpGraphMLOpGraphInspectorViewController.SetGanacheView]
type IMLOpGraphMLOpGraphInspectorViewController interface {
	appkit.INSViewController

	// Topic: Methods

	GanacheView() unsafe.Pointer
	SetGanacheView(value unsafe.Pointer)
}

// Init initializes the instance.
func (m MLOpGraphMLOpGraphInspectorViewController) Init() MLOpGraphMLOpGraphInspectorViewController {
	rv := objc.SendIfResponds[MLOpGraphMLOpGraphInspectorViewController](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpGraphMLOpGraphInspectorViewController) Autorelease() MLOpGraphMLOpGraphInspectorViewController {
	rv := objc.SendIfResponds[MLOpGraphMLOpGraphInspectorViewController](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMLOpGraphMLOpGraphInspectorViewController creates a new MLOpGraphMLOpGraphInspectorViewController instance.
func NewMLOpGraphMLOpGraphInspectorViewController() MLOpGraphMLOpGraphInspectorViewController {
	class := getMLOpGraphMLOpGraphInspectorViewControllerClass()
	rv := objc.SendIfResponds[MLOpGraphMLOpGraphInspectorViewController](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewMLOpGraphMLOpGraphInspectorViewControllerWithCoder(coder objectivec.IObject) MLOpGraphMLOpGraphInspectorViewController {
	instance := getMLOpGraphMLOpGraphInspectorViewControllerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return MLOpGraphMLOpGraphInspectorViewControllerFromID(rv)
}

func NewMLOpGraphMLOpGraphInspectorViewControllerWithNibNameBundle(name objectivec.IObject, bundle objectivec.IObject) MLOpGraphMLOpGraphInspectorViewController {
	instance := getMLOpGraphMLOpGraphInspectorViewControllerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithNibName:bundle:"), name, bundle)
	return MLOpGraphMLOpGraphInspectorViewControllerFromID(rv)
}

func (m MLOpGraphMLOpGraphInspectorViewController) GanacheView() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("ganacheView"))
	return rv
}
func (m MLOpGraphMLOpGraphInspectorViewController) SetGanacheView(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setGanacheView:"), value)
}
