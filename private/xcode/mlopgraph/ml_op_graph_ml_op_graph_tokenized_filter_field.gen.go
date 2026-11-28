// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLOpGraphMLOpGraphTokenizedFilterField] class.
var (
	_MLOpGraphMLOpGraphTokenizedFilterFieldClass     MLOpGraphMLOpGraphTokenizedFilterFieldClass
	_MLOpGraphMLOpGraphTokenizedFilterFieldClassOnce sync.Once
)

func getMLOpGraphMLOpGraphTokenizedFilterFieldClass() MLOpGraphMLOpGraphTokenizedFilterFieldClass {
	_MLOpGraphMLOpGraphTokenizedFilterFieldClassOnce.Do(func() {
		_MLOpGraphMLOpGraphTokenizedFilterFieldClass = MLOpGraphMLOpGraphTokenizedFilterFieldClass{class: objc.GetClass("MLOpGraph.MLOpGraphTokenizedFilterField")}
	})
	return _MLOpGraphMLOpGraphTokenizedFilterFieldClass
}

// GetMLOpGraphMLOpGraphTokenizedFilterFieldClass returns the class object for MLOpGraph.MLOpGraphTokenizedFilterField.
func GetMLOpGraphMLOpGraphTokenizedFilterFieldClass() MLOpGraphMLOpGraphTokenizedFilterFieldClass {
	return getMLOpGraphMLOpGraphTokenizedFilterFieldClass()
}

type MLOpGraphMLOpGraphTokenizedFilterFieldClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpGraphMLOpGraphTokenizedFilterFieldClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpGraphMLOpGraphTokenizedFilterFieldClass) Alloc() MLOpGraphMLOpGraphTokenizedFilterField {
	rv := objc.SendIfResponds[MLOpGraphMLOpGraphTokenizedFilterField](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [MLOpGraphMLOpGraphTokenizedFilterField.ControlTextDidChange]
//   - [MLOpGraphMLOpGraphTokenizedFilterField.TokenField]
//   - [MLOpGraphMLOpGraphTokenizedFilterField.SetTokenField]
//   - [MLOpGraphMLOpGraphTokenizedFilterField.TokenFieldCompletionsForSubstringIndexOfTokenIndexOfSelectedItem]
//   - [MLOpGraphMLOpGraphTokenizedFilterField.TokenFieldDisplayStringForRepresentedObject]
//   - [MLOpGraphMLOpGraphTokenizedFilterField.TokenFieldEditingStringForRepresentedObject]
//   - [MLOpGraphMLOpGraphTokenizedFilterField.TokenFieldHasMenuForRepresentedObject]
//   - [MLOpGraphMLOpGraphTokenizedFilterField.TokenFieldMenuForRepresentedObject]
//   - [MLOpGraphMLOpGraphTokenizedFilterField.TokenFieldRepresentedObjectForEditingString]
type MLOpGraphMLOpGraphTokenizedFilterField struct {
	appkit.NSView
}

// MLOpGraphMLOpGraphTokenizedFilterFieldFromID constructs a [MLOpGraphMLOpGraphTokenizedFilterField] from an objc.ID.
func MLOpGraphMLOpGraphTokenizedFilterFieldFromID(id objc.ID) MLOpGraphMLOpGraphTokenizedFilterField {
	return MLOpGraphMLOpGraphTokenizedFilterField{NSView: appkit.NSViewFromID(id)}
}

// Ensure MLOpGraphMLOpGraphTokenizedFilterField implements IMLOpGraphMLOpGraphTokenizedFilterField.
var _ IMLOpGraphMLOpGraphTokenizedFilterField = MLOpGraphMLOpGraphTokenizedFilterField{}

// An interface definition for the [MLOpGraphMLOpGraphTokenizedFilterField] class.
//
// # Methods
//
//   - [IMLOpGraphMLOpGraphTokenizedFilterField.ControlTextDidChange]
//   - [IMLOpGraphMLOpGraphTokenizedFilterField.TokenField]
//   - [IMLOpGraphMLOpGraphTokenizedFilterField.SetTokenField]
//   - [IMLOpGraphMLOpGraphTokenizedFilterField.TokenFieldCompletionsForSubstringIndexOfTokenIndexOfSelectedItem]
//   - [IMLOpGraphMLOpGraphTokenizedFilterField.TokenFieldDisplayStringForRepresentedObject]
//   - [IMLOpGraphMLOpGraphTokenizedFilterField.TokenFieldEditingStringForRepresentedObject]
//   - [IMLOpGraphMLOpGraphTokenizedFilterField.TokenFieldHasMenuForRepresentedObject]
//   - [IMLOpGraphMLOpGraphTokenizedFilterField.TokenFieldMenuForRepresentedObject]
//   - [IMLOpGraphMLOpGraphTokenizedFilterField.TokenFieldRepresentedObjectForEditingString]
type IMLOpGraphMLOpGraphTokenizedFilterField interface {
	appkit.INSView

	// Topic: Methods

	ControlTextDidChange(change objectivec.IObject)
	TokenField() appkit.NSTokenField
	SetTokenField(value appkit.NSTokenField)
	TokenFieldCompletionsForSubstringIndexOfTokenIndexOfSelectedItem(field objectivec.IObject, substring objectivec.IObject, token int64, item *int64) objectivec.IObject
	TokenFieldDisplayStringForRepresentedObject(field objectivec.IObject, object objectivec.IObject) objectivec.IObject
	TokenFieldEditingStringForRepresentedObject(field objectivec.IObject, object objectivec.IObject) objectivec.IObject
	TokenFieldHasMenuForRepresentedObject(field objectivec.IObject, object objectivec.IObject) bool
	TokenFieldMenuForRepresentedObject(field objectivec.IObject, object objectivec.IObject) objectivec.IObject
	TokenFieldRepresentedObjectForEditingString(field objectivec.IObject, string_ objectivec.IObject) objectivec.IObject
}

// Init initializes the instance.
func (m MLOpGraphMLOpGraphTokenizedFilterField) Init() MLOpGraphMLOpGraphTokenizedFilterField {
	rv := objc.SendIfResponds[MLOpGraphMLOpGraphTokenizedFilterField](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpGraphMLOpGraphTokenizedFilterField) Autorelease() MLOpGraphMLOpGraphTokenizedFilterField {
	rv := objc.SendIfResponds[MLOpGraphMLOpGraphTokenizedFilterField](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMLOpGraphMLOpGraphTokenizedFilterField creates a new MLOpGraphMLOpGraphTokenizedFilterField instance.
func NewMLOpGraphMLOpGraphTokenizedFilterField() MLOpGraphMLOpGraphTokenizedFilterField {
	class := getMLOpGraphMLOpGraphTokenizedFilterFieldClass()
	rv := objc.SendIfResponds[MLOpGraphMLOpGraphTokenizedFilterField](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewMLOpGraphMLOpGraphTokenizedFilterFieldWithCoder(coder objectivec.IObject) MLOpGraphMLOpGraphTokenizedFilterField {
	instance := getMLOpGraphMLOpGraphTokenizedFilterFieldClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return MLOpGraphMLOpGraphTokenizedFilterFieldFromID(rv)
}

func NewMLOpGraphMLOpGraphTokenizedFilterFieldWithFrame(frame corefoundation.CGRect) MLOpGraphMLOpGraphTokenizedFilterField {
	instance := getMLOpGraphMLOpGraphTokenizedFilterFieldClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFrame:"), frame)
	return MLOpGraphMLOpGraphTokenizedFilterFieldFromID(rv)
}

func (m MLOpGraphMLOpGraphTokenizedFilterField) ControlTextDidChange(change objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("controlTextDidChange:"), change)
}
func (m MLOpGraphMLOpGraphTokenizedFilterField) TokenFieldCompletionsForSubstringIndexOfTokenIndexOfSelectedItem(field objectivec.IObject, substring objectivec.IObject, token int64, item *int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("tokenField:completionsForSubstring:indexOfToken:indexOfSelectedItem:"), field, substring, token, item)
	return objectivec.Object{ID: rv}
}
func (m MLOpGraphMLOpGraphTokenizedFilterField) TokenFieldDisplayStringForRepresentedObject(field objectivec.IObject, object objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("tokenField:displayStringForRepresentedObject:"), field, object)
	return objectivec.Object{ID: rv}
}
func (m MLOpGraphMLOpGraphTokenizedFilterField) TokenFieldEditingStringForRepresentedObject(field objectivec.IObject, object objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("tokenField:editingStringForRepresentedObject:"), field, object)
	return objectivec.Object{ID: rv}
}
func (m MLOpGraphMLOpGraphTokenizedFilterField) TokenFieldHasMenuForRepresentedObject(field objectivec.IObject, object objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("tokenField:hasMenuForRepresentedObject:"), field, object)
	return rv
}
func (m MLOpGraphMLOpGraphTokenizedFilterField) TokenFieldMenuForRepresentedObject(field objectivec.IObject, object objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("tokenField:menuForRepresentedObject:"), field, object)
	return objectivec.Object{ID: rv}
}
func (m MLOpGraphMLOpGraphTokenizedFilterField) TokenFieldRepresentedObjectForEditingString(field objectivec.IObject, string_ objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("tokenField:representedObjectForEditingString:"), field, string_)
	return objectivec.Object{ID: rv}
}

func (m MLOpGraphMLOpGraphTokenizedFilterField) TokenField() appkit.NSTokenField {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("tokenField"))
	return appkit.NSTokenFieldFromID(objc.ID(rv))
}
func (m MLOpGraphMLOpGraphTokenizedFilterField) SetTokenField(value appkit.NSTokenField) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setTokenField:"), value)
}
