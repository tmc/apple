// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLOpGraphTokenizedFilterField] class.
var (
	_MLOpGraphTokenizedFilterFieldClass     MLOpGraphTokenizedFilterFieldClass
	_MLOpGraphTokenizedFilterFieldClassOnce sync.Once
)

func getMLOpGraphTokenizedFilterFieldClass() MLOpGraphTokenizedFilterFieldClass {
	_MLOpGraphTokenizedFilterFieldClassOnce.Do(func() {
		_MLOpGraphTokenizedFilterFieldClass = MLOpGraphTokenizedFilterFieldClass{class: objc.GetClass("_TtC9MLOpGraph29MLOpGraphTokenizedFilterField")}
	})
	return _MLOpGraphTokenizedFilterFieldClass
}

// GetMLOpGraphTokenizedFilterFieldClass returns the class object for _TtC9MLOpGraph29MLOpGraphTokenizedFilterField.
func GetMLOpGraphTokenizedFilterFieldClass() MLOpGraphTokenizedFilterFieldClass {
	return getMLOpGraphTokenizedFilterFieldClass()
}

type MLOpGraphTokenizedFilterFieldClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpGraphTokenizedFilterFieldClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpGraphTokenizedFilterFieldClass) Alloc() MLOpGraphTokenizedFilterField {
	rv := objc.SendIfResponds[MLOpGraphTokenizedFilterField](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [MLOpGraphTokenizedFilterField.TokenFieldRepresentedObjectForEditingString]
//   - [MLOpGraphTokenizedFilterField.TokenFieldHasMenuForRepresentedObject]
//   - [MLOpGraphTokenizedFilterField.TokenFieldMenuForRepresentedObject]
//   - [MLOpGraphTokenizedFilterField.TokenFieldCompletionsForSubstringIndexOfTokenIndexOfSelectedItem]
//   - [MLOpGraphTokenizedFilterField.TokenFieldDisplayStringForRepresentedObject]
//   - [MLOpGraphTokenizedFilterField.TokenFieldEditingStringForRepresentedObject]
//   - [MLOpGraphTokenizedFilterField.ControlTextDidChange]
//   - [MLOpGraphTokenizedFilterField.TokenField]
//   - [MLOpGraphTokenizedFilterField.SetTokenField]
type MLOpGraphTokenizedFilterField struct {
	appkit.NSView
}

// MLOpGraphTokenizedFilterFieldFromID constructs a [MLOpGraphTokenizedFilterField] from an objc.ID.
func MLOpGraphTokenizedFilterFieldFromID(id objc.ID) MLOpGraphTokenizedFilterField {
	return MLOpGraphTokenizedFilterField{NSView: appkit.NSViewFromID(id)}
}

// Ensure MLOpGraphTokenizedFilterField implements IMLOpGraphTokenizedFilterField.
var _ IMLOpGraphTokenizedFilterField = MLOpGraphTokenizedFilterField{}

// An interface definition for the [MLOpGraphTokenizedFilterField] class.
//
// # Methods
//
//   - [IMLOpGraphTokenizedFilterField.TokenFieldRepresentedObjectForEditingString]
//   - [IMLOpGraphTokenizedFilterField.TokenFieldHasMenuForRepresentedObject]
//   - [IMLOpGraphTokenizedFilterField.TokenFieldMenuForRepresentedObject]
//   - [IMLOpGraphTokenizedFilterField.TokenFieldCompletionsForSubstringIndexOfTokenIndexOfSelectedItem]
//   - [IMLOpGraphTokenizedFilterField.TokenFieldDisplayStringForRepresentedObject]
//   - [IMLOpGraphTokenizedFilterField.TokenFieldEditingStringForRepresentedObject]
//   - [IMLOpGraphTokenizedFilterField.ControlTextDidChange]
//   - [IMLOpGraphTokenizedFilterField.TokenField]
//   - [IMLOpGraphTokenizedFilterField.SetTokenField]
type IMLOpGraphTokenizedFilterField interface {
	appkit.INSView

	// Topic: Methods

	TokenFieldRepresentedObjectForEditingString(field objectivec.IObject, string_ objectivec.IObject) objectivec.IObject
	TokenFieldHasMenuForRepresentedObject(field objectivec.IObject, object objectivec.IObject) bool
	TokenFieldMenuForRepresentedObject(field objectivec.IObject, object objectivec.IObject) objectivec.IObject
	TokenFieldCompletionsForSubstringIndexOfTokenIndexOfSelectedItem(field objectivec.IObject, substring objectivec.IObject, token int64, item *int64) objectivec.IObject
	TokenFieldDisplayStringForRepresentedObject(field objectivec.IObject, object objectivec.IObject) objectivec.IObject
	TokenFieldEditingStringForRepresentedObject(field objectivec.IObject, object objectivec.IObject) objectivec.IObject
	ControlTextDidChange(change objectivec.IObject)
	TokenField() appkit.NSTokenField
	SetTokenField(value appkit.NSTokenField)
}

// Init initializes the instance.
func (m MLOpGraphTokenizedFilterField) Init() MLOpGraphTokenizedFilterField {
	rv := objc.SendIfResponds[MLOpGraphTokenizedFilterField](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpGraphTokenizedFilterField) Autorelease() MLOpGraphTokenizedFilterField {
	rv := objc.SendIfResponds[MLOpGraphTokenizedFilterField](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMLOpGraphTokenizedFilterField creates a new MLOpGraphTokenizedFilterField instance.
func NewMLOpGraphTokenizedFilterField() MLOpGraphTokenizedFilterField {
	class := getMLOpGraphTokenizedFilterFieldClass()
	rv := objc.SendIfResponds[MLOpGraphTokenizedFilterField](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewTtC9MLOpGraph29MLOpGraphTokenizedFilterFieldWithCoder(coder objectivec.IObject) MLOpGraphTokenizedFilterField {
	instance := getMLOpGraphTokenizedFilterFieldClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return MLOpGraphTokenizedFilterFieldFromID(rv)
}

func NewTtC9MLOpGraph29MLOpGraphTokenizedFilterFieldWithFrame(frame unsafe.Pointer) MLOpGraphTokenizedFilterField {
	instance := getMLOpGraphTokenizedFilterFieldClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFrame:"), frame)
	return MLOpGraphTokenizedFilterFieldFromID(rv)
}

func (m MLOpGraphTokenizedFilterField) TokenFieldRepresentedObjectForEditingString(field objectivec.IObject, string_ objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("tokenField:representedObjectForEditingString:"), field, string_)
	return objectivec.Object{ID: rv}
}
func (m MLOpGraphTokenizedFilterField) TokenFieldHasMenuForRepresentedObject(field objectivec.IObject, object objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("tokenField:hasMenuForRepresentedObject:"), field, object)
	return rv
}
func (m MLOpGraphTokenizedFilterField) TokenFieldMenuForRepresentedObject(field objectivec.IObject, object objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("tokenField:menuForRepresentedObject:"), field, object)
	return objectivec.Object{ID: rv}
}
func (m MLOpGraphTokenizedFilterField) TokenFieldCompletionsForSubstringIndexOfTokenIndexOfSelectedItem(field objectivec.IObject, substring objectivec.IObject, token int64, item *int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("tokenField:completionsForSubstring:indexOfToken:indexOfSelectedItem:"), field, substring, token, item)
	return objectivec.Object{ID: rv}
}
func (m MLOpGraphTokenizedFilterField) TokenFieldDisplayStringForRepresentedObject(field objectivec.IObject, object objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("tokenField:displayStringForRepresentedObject:"), field, object)
	return objectivec.Object{ID: rv}
}
func (m MLOpGraphTokenizedFilterField) TokenFieldEditingStringForRepresentedObject(field objectivec.IObject, object objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("tokenField:editingStringForRepresentedObject:"), field, object)
	return objectivec.Object{ID: rv}
}
func (m MLOpGraphTokenizedFilterField) ControlTextDidChange(change objectivec.IObject) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("controlTextDidChange:"), change)
}

func (m MLOpGraphTokenizedFilterField) TokenField() appkit.NSTokenField {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("tokenField"))
	return appkit.NSTokenFieldFromID(objc.ID(rv))
}
func (m MLOpGraphTokenizedFilterField) SetTokenField(value appkit.NSTokenField) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setTokenField:"), value)
}
