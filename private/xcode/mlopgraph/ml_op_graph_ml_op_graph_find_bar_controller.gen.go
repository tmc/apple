// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLOpGraphMLOpGraphFindBarController] class.
var (
	_MLOpGraphMLOpGraphFindBarControllerClass     MLOpGraphMLOpGraphFindBarControllerClass
	_MLOpGraphMLOpGraphFindBarControllerClassOnce sync.Once
)

func getMLOpGraphMLOpGraphFindBarControllerClass() MLOpGraphMLOpGraphFindBarControllerClass {
	_MLOpGraphMLOpGraphFindBarControllerClassOnce.Do(func() {
		_MLOpGraphMLOpGraphFindBarControllerClass = MLOpGraphMLOpGraphFindBarControllerClass{class: objc.GetClass("MLOpGraph.MLOpGraphFindBarController")}
	})
	return _MLOpGraphMLOpGraphFindBarControllerClass
}

// GetMLOpGraphMLOpGraphFindBarControllerClass returns the class object for MLOpGraph.MLOpGraphFindBarController.
func GetMLOpGraphMLOpGraphFindBarControllerClass() MLOpGraphMLOpGraphFindBarControllerClass {
	return getMLOpGraphMLOpGraphFindBarControllerClass()
}

type MLOpGraphMLOpGraphFindBarControllerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpGraphMLOpGraphFindBarControllerClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpGraphMLOpGraphFindBarControllerClass) Alloc() MLOpGraphMLOpGraphFindBarController {
	rv := objc.SendIfResponds[MLOpGraphMLOpGraphFindBarController](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [MLOpGraphMLOpGraphFindBarController.DoneButton]
//   - [MLOpGraphMLOpGraphFindBarController.SetDoneButton]
//   - [MLOpGraphMLOpGraphFindBarController.DoneButtonClicked]
//   - [MLOpGraphMLOpGraphFindBarController.MoveResultClicked]
//   - [MLOpGraphMLOpGraphFindBarController.NextPrevSegment]
//   - [MLOpGraphMLOpGraphFindBarController.SetNextPrevSegment]
//   - [MLOpGraphMLOpGraphFindBarController.NumResultsField]
//   - [MLOpGraphMLOpGraphFindBarController.SetNumResultsField]
//   - [MLOpGraphMLOpGraphFindBarController.SearchField]
//   - [MLOpGraphMLOpGraphFindBarController.SetSearchField]
type MLOpGraphMLOpGraphFindBarController struct {
	appkit.NSViewController
}

// MLOpGraphMLOpGraphFindBarControllerFromID constructs a [MLOpGraphMLOpGraphFindBarController] from an objc.ID.
func MLOpGraphMLOpGraphFindBarControllerFromID(id objc.ID) MLOpGraphMLOpGraphFindBarController {
	return MLOpGraphMLOpGraphFindBarController{NSViewController: appkit.NSViewControllerFromID(id)}
}

// Ensure MLOpGraphMLOpGraphFindBarController implements IMLOpGraphMLOpGraphFindBarController.
var _ IMLOpGraphMLOpGraphFindBarController = MLOpGraphMLOpGraphFindBarController{}

// An interface definition for the [MLOpGraphMLOpGraphFindBarController] class.
//
// # Methods
//
//   - [IMLOpGraphMLOpGraphFindBarController.DoneButton]
//   - [IMLOpGraphMLOpGraphFindBarController.SetDoneButton]
//   - [IMLOpGraphMLOpGraphFindBarController.DoneButtonClicked]
//   - [IMLOpGraphMLOpGraphFindBarController.MoveResultClicked]
//   - [IMLOpGraphMLOpGraphFindBarController.NextPrevSegment]
//   - [IMLOpGraphMLOpGraphFindBarController.SetNextPrevSegment]
//   - [IMLOpGraphMLOpGraphFindBarController.NumResultsField]
//   - [IMLOpGraphMLOpGraphFindBarController.SetNumResultsField]
//   - [IMLOpGraphMLOpGraphFindBarController.SearchField]
//   - [IMLOpGraphMLOpGraphFindBarController.SetSearchField]
type IMLOpGraphMLOpGraphFindBarController interface {
	appkit.INSViewController

	// Topic: Methods

	DoneButton() appkit.NSButton
	SetDoneButton(value appkit.NSButton)
	DoneButtonClicked(clicked objectivec.IObject)
	MoveResultClicked(clicked objectivec.IObject)
	NextPrevSegment() appkit.NSSegmentedControl
	SetNextPrevSegment(value appkit.NSSegmentedControl)
	NumResultsField() appkit.NSTextField
	SetNumResultsField(value appkit.NSTextField)
	SearchField() unsafe.Pointer
	SetSearchField(value unsafe.Pointer)
}

// Init initializes the instance.
func (m MLOpGraphMLOpGraphFindBarController) Init() MLOpGraphMLOpGraphFindBarController {
	rv := objc.SendIfResponds[MLOpGraphMLOpGraphFindBarController](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpGraphMLOpGraphFindBarController) Autorelease() MLOpGraphMLOpGraphFindBarController {
	rv := objc.SendIfResponds[MLOpGraphMLOpGraphFindBarController](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMLOpGraphMLOpGraphFindBarController creates a new MLOpGraphMLOpGraphFindBarController instance.
func NewMLOpGraphMLOpGraphFindBarController() MLOpGraphMLOpGraphFindBarController {
	class := getMLOpGraphMLOpGraphFindBarControllerClass()
	rv := objc.SendIfResponds[MLOpGraphMLOpGraphFindBarController](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewMLOpGraphMLOpGraphFindBarControllerWithCoder(coder objectivec.IObject) MLOpGraphMLOpGraphFindBarController {
	instance := getMLOpGraphMLOpGraphFindBarControllerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return MLOpGraphMLOpGraphFindBarControllerFromID(rv)
}

func NewMLOpGraphMLOpGraphFindBarControllerWithNibNameBundle(name objectivec.IObject, bundle objectivec.IObject) MLOpGraphMLOpGraphFindBarController {
	instance := getMLOpGraphMLOpGraphFindBarControllerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithNibName:bundle:"), name, bundle)
	return MLOpGraphMLOpGraphFindBarControllerFromID(rv)
}

func (m MLOpGraphMLOpGraphFindBarController) DoneButtonClicked(clicked objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("doneButtonClicked:"), clicked)
}
func (m MLOpGraphMLOpGraphFindBarController) MoveResultClicked(clicked objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("moveResultClicked:"), clicked)
}

func (m MLOpGraphMLOpGraphFindBarController) DoneButton() appkit.NSButton {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("doneButton"))
	return appkit.NSButtonFromID(objc.ID(rv))
}
func (m MLOpGraphMLOpGraphFindBarController) SetDoneButton(value appkit.NSButton) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setDoneButton:"), value)
}
func (m MLOpGraphMLOpGraphFindBarController) NextPrevSegment() appkit.NSSegmentedControl {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("nextPrevSegment"))
	return appkit.NSSegmentedControlFromID(objc.ID(rv))
}
func (m MLOpGraphMLOpGraphFindBarController) SetNextPrevSegment(value appkit.NSSegmentedControl) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setNextPrevSegment:"), value)
}
func (m MLOpGraphMLOpGraphFindBarController) NumResultsField() appkit.NSTextField {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("numResultsField"))
	return appkit.NSTextFieldFromID(objc.ID(rv))
}
func (m MLOpGraphMLOpGraphFindBarController) SetNumResultsField(value appkit.NSTextField) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setNumResultsField:"), value)
}
func (m MLOpGraphMLOpGraphFindBarController) SearchField() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("searchField"))
	return rv
}
func (m MLOpGraphMLOpGraphFindBarController) SetSearchField(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setSearchField:"), value)
}
