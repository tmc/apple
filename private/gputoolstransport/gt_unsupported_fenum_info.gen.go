// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTUnsupportedFenumInfo] class.
var (
	_GTUnsupportedFenumInfoClass     GTUnsupportedFenumInfoClass
	_GTUnsupportedFenumInfoClassOnce sync.Once
)

func getGTUnsupportedFenumInfoClass() GTUnsupportedFenumInfoClass {
	_GTUnsupportedFenumInfoClassOnce.Do(func() {
		_GTUnsupportedFenumInfoClass = GTUnsupportedFenumInfoClass{class: objc.GetClass("GTUnsupportedFenumInfo")}
	})
	return _GTUnsupportedFenumInfoClass
}

// GetGTUnsupportedFenumInfoClass returns the class object for GTUnsupportedFenumInfo.
func GetGTUnsupportedFenumInfoClass() GTUnsupportedFenumInfoClass {
	return getGTUnsupportedFenumInfoClass()
}

type GTUnsupportedFenumInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTUnsupportedFenumInfoClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTUnsupportedFenumInfoClass) Alloc() GTUnsupportedFenumInfo {
	rv := objc.SendIfResponds[GTUnsupportedFenumInfo](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTUnsupportedFenumInfo.AsError]
//   - [GTUnsupportedFenumInfo.Category]
//   - [GTUnsupportedFenumInfo.CustomMessage]
//   - [GTUnsupportedFenumInfo.CustomRecoverySuggestion]
//   - [GTUnsupportedFenumInfo.EncodeWithCoder]
//   - [GTUnsupportedFenumInfo.Fenum]
//   - [GTUnsupportedFenumInfo.InitWithCoder]
//   - [GTUnsupportedFenumInfo.InitWithFenumCategoryCustomMessageCustomRecoverySuggestion]
type GTUnsupportedFenumInfo struct {
	objectivec.Object
}

// GTUnsupportedFenumInfoFromID constructs a [GTUnsupportedFenumInfo] from an objc.ID.
func GTUnsupportedFenumInfoFromID(id objc.ID) GTUnsupportedFenumInfo {
	return GTUnsupportedFenumInfo{objectivec.Object{ID: id}}
}

// Ensure GTUnsupportedFenumInfo implements IGTUnsupportedFenumInfo.
var _ IGTUnsupportedFenumInfo = GTUnsupportedFenumInfo{}

// An interface definition for the [GTUnsupportedFenumInfo] class.
//
// # Methods
//
//   - [IGTUnsupportedFenumInfo.AsError]
//   - [IGTUnsupportedFenumInfo.Category]
//   - [IGTUnsupportedFenumInfo.CustomMessage]
//   - [IGTUnsupportedFenumInfo.CustomRecoverySuggestion]
//   - [IGTUnsupportedFenumInfo.EncodeWithCoder]
//   - [IGTUnsupportedFenumInfo.Fenum]
//   - [IGTUnsupportedFenumInfo.InitWithCoder]
//   - [IGTUnsupportedFenumInfo.InitWithFenumCategoryCustomMessageCustomRecoverySuggestion]
type IGTUnsupportedFenumInfo interface {
	objectivec.IObject

	// Topic: Methods

	AsError() objectivec.IObject
	Category() string
	CustomMessage() string
	CustomRecoverySuggestion() string
	EncodeWithCoder(coder foundation.INSCoder)
	Fenum() string
	InitWithCoder(coder foundation.INSCoder) GTUnsupportedFenumInfo
	InitWithFenumCategoryCustomMessageCustomRecoverySuggestion(fenum objectivec.IObject, category objectivec.IObject, message objectivec.IObject, suggestion objectivec.IObject) GTUnsupportedFenumInfo
}

// Init initializes the instance.
func (g GTUnsupportedFenumInfo) Init() GTUnsupportedFenumInfo {
	rv := objc.SendIfResponds[GTUnsupportedFenumInfo](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTUnsupportedFenumInfo) Autorelease() GTUnsupportedFenumInfo {
	rv := objc.SendIfResponds[GTUnsupportedFenumInfo](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTUnsupportedFenumInfo creates a new GTUnsupportedFenumInfo instance.
func NewGTUnsupportedFenumInfo() GTUnsupportedFenumInfo {
	class := getGTUnsupportedFenumInfoClass()
	rv := objc.SendIfResponds[GTUnsupportedFenumInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTUnsupportedFenumInfoWithCoder(coder objectivec.IObject) GTUnsupportedFenumInfo {
	instance := getGTUnsupportedFenumInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTUnsupportedFenumInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTUnsupportedFenumInfoFromID(rv)
}

func NewGTUnsupportedFenumInfoWithFenumCategoryCustomMessageCustomRecoverySuggestion(fenum objectivec.IObject, category objectivec.IObject, message objectivec.IObject, suggestion objectivec.IObject) GTUnsupportedFenumInfo {
	instance := getGTUnsupportedFenumInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithFenum:category:customMessage:customRecoverySuggestion:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTUnsupportedFenumInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFenum:category:customMessage:customRecoverySuggestion:"), fenum, category, message, suggestion)
	return GTUnsupportedFenumInfoFromID(rv)
}

func (g GTUnsupportedFenumInfo) AsError() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("asError"))
	return objectivec.Object{ID: rv}
}
func (g GTUnsupportedFenumInfo) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTUnsupportedFenumInfo) InitWithCoder(coder foundation.INSCoder) GTUnsupportedFenumInfo {
	rv := objc.SendIfResponds[GTUnsupportedFenumInfo](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}
func (g GTUnsupportedFenumInfo) InitWithFenumCategoryCustomMessageCustomRecoverySuggestion(fenum objectivec.IObject, category objectivec.IObject, message objectivec.IObject, suggestion objectivec.IObject) GTUnsupportedFenumInfo {
	rv := objc.SendIfResponds[GTUnsupportedFenumInfo](g.ID, objc.Sel("initWithFenum:category:customMessage:customRecoverySuggestion:"), fenum, category, message, suggestion)
	return rv
}

func (_GTUnsupportedFenumInfoClass GTUnsupportedFenumInfoClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTUnsupportedFenumInfoClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTUnsupportedFenumInfo) Category() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("category"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTUnsupportedFenumInfo) CustomMessage() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("customMessage"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTUnsupportedFenumInfo) CustomRecoverySuggestion() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("customRecoverySuggestion"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTUnsupportedFenumInfo) Fenum() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("fenum"))
	return foundation.NSStringFromID(rv).String()
}
