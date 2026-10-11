// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLOpGraphViewController] class.
var (
	_MLOpGraphViewControllerClass     MLOpGraphViewControllerClass
	_MLOpGraphViewControllerClassOnce sync.Once
)

func getMLOpGraphViewControllerClass() MLOpGraphViewControllerClass {
	_MLOpGraphViewControllerClassOnce.Do(func() {
		_MLOpGraphViewControllerClass = MLOpGraphViewControllerClass{class: objc.GetClass("_TtC9MLOpGraph23MLOpGraphViewController")}
	})
	return _MLOpGraphViewControllerClass
}

// GetMLOpGraphViewControllerClass returns the class object for _TtC9MLOpGraph23MLOpGraphViewController.
func GetMLOpGraphViewControllerClass() MLOpGraphViewControllerClass {
	return getMLOpGraphViewControllerClass()
}

type MLOpGraphViewControllerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpGraphViewControllerClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpGraphViewControllerClass) Alloc() MLOpGraphViewController {
	rv := objc.SendIfResponds[MLOpGraphViewController](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [MLOpGraphViewController.GanacheView]
//   - [MLOpGraphViewController.SetGanacheView]
type MLOpGraphViewController struct {
	appkit.NSViewController
}

// MLOpGraphViewControllerFromID constructs a [MLOpGraphViewController] from an objc.ID.
func MLOpGraphViewControllerFromID(id objc.ID) MLOpGraphViewController {
	return MLOpGraphViewController{NSViewController: appkit.NSViewControllerFromID(id)}
}

// Ensure MLOpGraphViewController implements IMLOpGraphViewController.
var _ IMLOpGraphViewController = MLOpGraphViewController{}

// An interface definition for the [MLOpGraphViewController] class.
//
// # Methods
//
//   - [IMLOpGraphViewController.GanacheView]
//   - [IMLOpGraphViewController.SetGanacheView]
type IMLOpGraphViewController interface {
	appkit.INSViewController

	// Topic: Methods

	GanacheView() unsafe.Pointer
	SetGanacheView(value unsafe.Pointer)
}

// Init initializes the instance.
func (m MLOpGraphViewController) Init() MLOpGraphViewController {
	rv := objc.SendIfResponds[MLOpGraphViewController](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpGraphViewController) Autorelease() MLOpGraphViewController {
	rv := objc.SendIfResponds[MLOpGraphViewController](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMLOpGraphViewController creates a new MLOpGraphViewController instance.
func NewMLOpGraphViewController() MLOpGraphViewController {
	class := getMLOpGraphViewControllerClass()
	rv := objc.SendIfResponds[MLOpGraphViewController](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewTtC9MLOpGraph23MLOpGraphViewControllerWithCoder(coder objectivec.IObject) MLOpGraphViewController {
	instance := getMLOpGraphViewControllerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return MLOpGraphViewControllerFromID(rv)
}

func (m MLOpGraphViewController) GanacheView() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("ganacheView"))
	return rv
}
func (m MLOpGraphViewController) SetGanacheView(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setGanacheView:"), value)
}
func (m MLOpGraphViewController) RepresentedObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("representedObject"))
	return objectivec.Object{ID: rv}
}
func (m MLOpGraphViewController) SetRepresentedObject(value objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setRepresentedObject:"), value)
}
