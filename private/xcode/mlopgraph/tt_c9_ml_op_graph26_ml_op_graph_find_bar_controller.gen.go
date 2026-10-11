// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLOpGraphFindBarController] class.
var (
	_MLOpGraphFindBarControllerClass     MLOpGraphFindBarControllerClass
	_MLOpGraphFindBarControllerClassOnce sync.Once
)

func getMLOpGraphFindBarControllerClass() MLOpGraphFindBarControllerClass {
	_MLOpGraphFindBarControllerClassOnce.Do(func() {
		_MLOpGraphFindBarControllerClass = MLOpGraphFindBarControllerClass{class: objc.GetClass("_TtC9MLOpGraph26MLOpGraphFindBarController")}
	})
	return _MLOpGraphFindBarControllerClass
}

// GetMLOpGraphFindBarControllerClass returns the class object for _TtC9MLOpGraph26MLOpGraphFindBarController.
func GetMLOpGraphFindBarControllerClass() MLOpGraphFindBarControllerClass {
	return getMLOpGraphFindBarControllerClass()
}

type MLOpGraphFindBarControllerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpGraphFindBarControllerClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpGraphFindBarControllerClass) Alloc() MLOpGraphFindBarController {
	rv := objc.SendIfResponds[MLOpGraphFindBarController](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [MLOpGraphFindBarController.DoneButtonClicked]
//   - [MLOpGraphFindBarController.MoveResultClicked]
//   - [MLOpGraphFindBarController.SearchField]
//   - [MLOpGraphFindBarController.SetSearchField]
//   - [MLOpGraphFindBarController.DoneButton]
//   - [MLOpGraphFindBarController.SetDoneButton]
//   - [MLOpGraphFindBarController.NextPrevSegment]
//   - [MLOpGraphFindBarController.SetNextPrevSegment]
//   - [MLOpGraphFindBarController.NumResultsField]
//   - [MLOpGraphFindBarController.SetNumResultsField]
type MLOpGraphFindBarController struct {
	appkit.NSViewController
}

// MLOpGraphFindBarControllerFromID constructs a [MLOpGraphFindBarController] from an objc.ID.
func MLOpGraphFindBarControllerFromID(id objc.ID) MLOpGraphFindBarController {
	return MLOpGraphFindBarController{NSViewController: appkit.NSViewControllerFromID(id)}
}

// Ensure MLOpGraphFindBarController implements IMLOpGraphFindBarController.
var _ IMLOpGraphFindBarController = MLOpGraphFindBarController{}

// An interface definition for the [MLOpGraphFindBarController] class.
//
// # Methods
//
//   - [IMLOpGraphFindBarController.DoneButtonClicked]
//   - [IMLOpGraphFindBarController.MoveResultClicked]
//   - [IMLOpGraphFindBarController.SearchField]
//   - [IMLOpGraphFindBarController.SetSearchField]
//   - [IMLOpGraphFindBarController.DoneButton]
//   - [IMLOpGraphFindBarController.SetDoneButton]
//   - [IMLOpGraphFindBarController.NextPrevSegment]
//   - [IMLOpGraphFindBarController.SetNextPrevSegment]
//   - [IMLOpGraphFindBarController.NumResultsField]
//   - [IMLOpGraphFindBarController.SetNumResultsField]
type IMLOpGraphFindBarController interface {
	appkit.INSViewController

	// Topic: Methods

	DoneButtonClicked(clicked objectivec.IObject)
	MoveResultClicked(clicked objectivec.IObject)
	SearchField() IMLOpGraphTokenizedFilterField
	SetSearchField(value IMLOpGraphTokenizedFilterField)
	DoneButton() appkit.NSButton
	SetDoneButton(value appkit.NSButton)
	NextPrevSegment() appkit.NSSegmentedControl
	SetNextPrevSegment(value appkit.NSSegmentedControl)
	NumResultsField() appkit.NSTextField
	SetNumResultsField(value appkit.NSTextField)
}

// Init initializes the instance.
func (m MLOpGraphFindBarController) Init() MLOpGraphFindBarController {
	rv := objc.SendIfResponds[MLOpGraphFindBarController](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpGraphFindBarController) Autorelease() MLOpGraphFindBarController {
	rv := objc.SendIfResponds[MLOpGraphFindBarController](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMLOpGraphFindBarController creates a new MLOpGraphFindBarController instance.
func NewMLOpGraphFindBarController() MLOpGraphFindBarController {
	class := getMLOpGraphFindBarControllerClass()
	rv := objc.SendIfResponds[MLOpGraphFindBarController](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewTtC9MLOpGraph26MLOpGraphFindBarControllerWithCoder(coder objectivec.IObject) MLOpGraphFindBarController {
	instance := getMLOpGraphFindBarControllerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return MLOpGraphFindBarControllerFromID(rv)
}

func (m MLOpGraphFindBarController) DoneButtonClicked(clicked objectivec.IObject) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("doneButtonClicked:"), clicked)
}
func (m MLOpGraphFindBarController) MoveResultClicked(clicked objectivec.IObject) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("moveResultClicked:"), clicked)
}

func (m MLOpGraphFindBarController) SearchField() IMLOpGraphTokenizedFilterField {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("searchField"))
	return MLOpGraphTokenizedFilterFieldFromID(objc.ID(rv))
}
func (m MLOpGraphFindBarController) SetSearchField(value IMLOpGraphTokenizedFilterField) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setSearchField:"), value)
}
func (m MLOpGraphFindBarController) DoneButton() appkit.NSButton {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("doneButton"))
	return appkit.NSButtonFromID(objc.ID(rv))
}
func (m MLOpGraphFindBarController) SetDoneButton(value appkit.NSButton) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setDoneButton:"), value)
}
func (m MLOpGraphFindBarController) NextPrevSegment() appkit.NSSegmentedControl {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("nextPrevSegment"))
	return appkit.NSSegmentedControlFromID(objc.ID(rv))
}
func (m MLOpGraphFindBarController) SetNextPrevSegment(value appkit.NSSegmentedControl) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setNextPrevSegment:"), value)
}
func (m MLOpGraphFindBarController) NumResultsField() appkit.NSTextField {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("numResultsField"))
	return appkit.NSTextFieldFromID(objc.ID(rv))
}
func (m MLOpGraphFindBarController) SetNumResultsField(value appkit.NSTextField) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setNumResultsField:"), value)
}
