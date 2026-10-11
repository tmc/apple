// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLOpGraphInspectorViewController] class.
var (
	_MLOpGraphInspectorViewControllerClass     MLOpGraphInspectorViewControllerClass
	_MLOpGraphInspectorViewControllerClassOnce sync.Once
)

func getMLOpGraphInspectorViewControllerClass() MLOpGraphInspectorViewControllerClass {
	_MLOpGraphInspectorViewControllerClassOnce.Do(func() {
		_MLOpGraphInspectorViewControllerClass = MLOpGraphInspectorViewControllerClass{class: objc.GetClass("_TtC9MLOpGraph32MLOpGraphInspectorViewController")}
	})
	return _MLOpGraphInspectorViewControllerClass
}

// GetMLOpGraphInspectorViewControllerClass returns the class object for _TtC9MLOpGraph32MLOpGraphInspectorViewController.
func GetMLOpGraphInspectorViewControllerClass() MLOpGraphInspectorViewControllerClass {
	return getMLOpGraphInspectorViewControllerClass()
}

type MLOpGraphInspectorViewControllerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpGraphInspectorViewControllerClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpGraphInspectorViewControllerClass) Alloc() MLOpGraphInspectorViewController {
	rv := objc.SendIfResponds[MLOpGraphInspectorViewController](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [MLOpGraphInspectorViewController.GanacheView]
//   - [MLOpGraphInspectorViewController.SetGanacheView]
type MLOpGraphInspectorViewController struct {
	appkit.NSViewController
}

// MLOpGraphInspectorViewControllerFromID constructs a [MLOpGraphInspectorViewController] from an objc.ID.
func MLOpGraphInspectorViewControllerFromID(id objc.ID) MLOpGraphInspectorViewController {
	return MLOpGraphInspectorViewController{NSViewController: appkit.NSViewControllerFromID(id)}
}

// Ensure MLOpGraphInspectorViewController implements IMLOpGraphInspectorViewController.
var _ IMLOpGraphInspectorViewController = MLOpGraphInspectorViewController{}

// An interface definition for the [MLOpGraphInspectorViewController] class.
//
// # Methods
//
//   - [IMLOpGraphInspectorViewController.GanacheView]
//   - [IMLOpGraphInspectorViewController.SetGanacheView]
type IMLOpGraphInspectorViewController interface {
	appkit.INSViewController

	// Topic: Methods

	GanacheView() unsafe.Pointer
	SetGanacheView(value unsafe.Pointer)
}

// Init initializes the instance.
func (m MLOpGraphInspectorViewController) Init() MLOpGraphInspectorViewController {
	rv := objc.SendIfResponds[MLOpGraphInspectorViewController](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpGraphInspectorViewController) Autorelease() MLOpGraphInspectorViewController {
	rv := objc.SendIfResponds[MLOpGraphInspectorViewController](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMLOpGraphInspectorViewController creates a new MLOpGraphInspectorViewController instance.
func NewMLOpGraphInspectorViewController() MLOpGraphInspectorViewController {
	class := getMLOpGraphInspectorViewControllerClass()
	rv := objc.SendIfResponds[MLOpGraphInspectorViewController](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewTtC9MLOpGraph32MLOpGraphInspectorViewControllerWithCoder(coder objectivec.IObject) MLOpGraphInspectorViewController {
	instance := getMLOpGraphInspectorViewControllerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return MLOpGraphInspectorViewControllerFromID(rv)
}

func (m MLOpGraphInspectorViewController) GanacheView() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("ganacheView"))
	return rv
}
func (m MLOpGraphInspectorViewController) SetGanacheView(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setGanacheView:"), value)
}
