// Code generated from Apple documentation for ganachebufferviewer. DO NOT EDIT.

package ganachebufferviewer

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheBufferViewerFilterToken] class.
var (
	_GanacheBufferViewerFilterTokenClass     GanacheBufferViewerFilterTokenClass
	_GanacheBufferViewerFilterTokenClassOnce sync.Once
)

func getGanacheBufferViewerFilterTokenClass() GanacheBufferViewerFilterTokenClass {
	_GanacheBufferViewerFilterTokenClassOnce.Do(func() {
		_GanacheBufferViewerFilterTokenClass = GanacheBufferViewerFilterTokenClass{class: objc.GetClass("GanacheBufferViewerFilterToken")}
	})
	return _GanacheBufferViewerFilterTokenClass
}

// GetGanacheBufferViewerFilterTokenClass returns the class object for GanacheBufferViewerFilterToken.
func GetGanacheBufferViewerFilterTokenClass() GanacheBufferViewerFilterTokenClass {
	return getGanacheBufferViewerFilterTokenClass()
}

type GanacheBufferViewerFilterTokenClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheBufferViewerFilterTokenClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheBufferViewerFilterTokenClass) Alloc() GanacheBufferViewerFilterToken {
	rv := objc.SendIfResponds[GanacheBufferViewerFilterToken](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GanacheBufferViewerFilterToken.IsMatchWithNumber]
//   - [GanacheBufferViewerFilterToken.IsMatchWithString]
//   - [GanacheBufferViewerFilterToken.IsMatchWithBoolean]
//   - [GanacheBufferViewerFilterToken.InitWithNumberType]
//   - [GanacheBufferViewerFilterToken.InitWithStringType]
//   - [GanacheBufferViewerFilterToken.InitWithBooleanType]
//   - [GanacheBufferViewerFilterToken.Type]
//   - [GanacheBufferViewerFilterToken.SetType]
//   - [GanacheBufferViewerFilterToken.Number]
//   - [GanacheBufferViewerFilterToken.SetNumber]
//   - [GanacheBufferViewerFilterToken.NumberType]
//   - [GanacheBufferViewerFilterToken.SetNumberType]
//   - [GanacheBufferViewerFilterToken.Epsilon]
//   - [GanacheBufferViewerFilterToken.SetEpsilon]
//   - [GanacheBufferViewerFilterToken.String]
//   - [GanacheBufferViewerFilterToken.SetString]
//   - [GanacheBufferViewerFilterToken.Boolean]
//   - [GanacheBufferViewerFilterToken.SetBoolean]
type GanacheBufferViewerFilterToken struct {
	objectivec.Object
}

// GanacheBufferViewerFilterTokenFromID constructs a [GanacheBufferViewerFilterToken] from an objc.ID.
func GanacheBufferViewerFilterTokenFromID(id objc.ID) GanacheBufferViewerFilterToken {
	return GanacheBufferViewerFilterToken{objectivec.Object{ID: id}}
}

// Ensure GanacheBufferViewerFilterToken implements IGanacheBufferViewerFilterToken.
var _ IGanacheBufferViewerFilterToken = GanacheBufferViewerFilterToken{}

// An interface definition for the [GanacheBufferViewerFilterToken] class.
//
// # Methods
//
//   - [IGanacheBufferViewerFilterToken.IsMatchWithNumber]
//   - [IGanacheBufferViewerFilterToken.IsMatchWithString]
//   - [IGanacheBufferViewerFilterToken.IsMatchWithBoolean]
//   - [IGanacheBufferViewerFilterToken.InitWithNumberType]
//   - [IGanacheBufferViewerFilterToken.InitWithStringType]
//   - [IGanacheBufferViewerFilterToken.InitWithBooleanType]
//   - [IGanacheBufferViewerFilterToken.Type]
//   - [IGanacheBufferViewerFilterToken.SetType]
//   - [IGanacheBufferViewerFilterToken.Number]
//   - [IGanacheBufferViewerFilterToken.SetNumber]
//   - [IGanacheBufferViewerFilterToken.NumberType]
//   - [IGanacheBufferViewerFilterToken.SetNumberType]
//   - [IGanacheBufferViewerFilterToken.Epsilon]
//   - [IGanacheBufferViewerFilterToken.SetEpsilon]
//   - [IGanacheBufferViewerFilterToken.String]
//   - [IGanacheBufferViewerFilterToken.SetString]
//   - [IGanacheBufferViewerFilterToken.Boolean]
//   - [IGanacheBufferViewerFilterToken.SetBoolean]
type IGanacheBufferViewerFilterToken interface {
	objectivec.IObject

	// Topic: Methods

	IsMatchWithNumber(number objectivec.IObject) bool
	IsMatchWithString(string_ objectivec.IObject) bool
	IsMatchWithBoolean(boolean bool) bool
	InitWithNumberType(number objectivec.IObject, type_ int64) GanacheBufferViewerFilterToken
	InitWithStringType(string_ objectivec.IObject, type_ int64) GanacheBufferViewerFilterToken
	InitWithBooleanType(boolean bool, type_ int64) GanacheBufferViewerFilterToken
	Type() int64
	SetType(value int64)
	Number() foundation.NSNumber
	SetNumber(value foundation.NSNumber)
	NumberType() int64
	SetNumberType(value int64)
	Epsilon() float32
	SetEpsilon(value float32)
	String() string
	SetString(value string)
	Boolean() bool
	SetBoolean(value bool)
}

// Init initializes the instance.
func (g GanacheBufferViewerFilterToken) Init() GanacheBufferViewerFilterToken {
	rv := objc.SendIfResponds[GanacheBufferViewerFilterToken](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheBufferViewerFilterToken) Autorelease() GanacheBufferViewerFilterToken {
	rv := objc.SendIfResponds[GanacheBufferViewerFilterToken](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheBufferViewerFilterToken creates a new GanacheBufferViewerFilterToken instance.
func NewGanacheBufferViewerFilterToken() GanacheBufferViewerFilterToken {
	class := getGanacheBufferViewerFilterTokenClass()
	rv := objc.SendIfResponds[GanacheBufferViewerFilterToken](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGanacheBufferViewerFilterTokenWithBooleanType(boolean bool, type_ int64) GanacheBufferViewerFilterToken {
	instance := getGanacheBufferViewerFilterTokenClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBoolean:type:"), boolean, type_)
	return GanacheBufferViewerFilterTokenFromID(rv)
}

func NewGanacheBufferViewerFilterTokenWithNumberType(number objectivec.IObject, type_ int64) GanacheBufferViewerFilterToken {
	instance := getGanacheBufferViewerFilterTokenClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithNumber:type:"), number, type_)
	return GanacheBufferViewerFilterTokenFromID(rv)
}

func NewGanacheBufferViewerFilterTokenWithStringType(string_ objectivec.IObject, type_ int64) GanacheBufferViewerFilterToken {
	instance := getGanacheBufferViewerFilterTokenClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithString:type:"), string_, type_)
	return GanacheBufferViewerFilterTokenFromID(rv)
}

func (g GanacheBufferViewerFilterToken) IsMatchWithNumber(number objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("isMatchWithNumber:"), number)
	return rv
}
func (g GanacheBufferViewerFilterToken) IsMatchWithString(string_ objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("isMatchWithString:"), string_)
	return rv
}
func (g GanacheBufferViewerFilterToken) IsMatchWithBoolean(boolean bool) bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("isMatchWithBoolean:"), boolean)
	return rv
}
func (g GanacheBufferViewerFilterToken) InitWithNumberType(number objectivec.IObject, type_ int64) GanacheBufferViewerFilterToken {
	rv := objc.SendIfResponds[GanacheBufferViewerFilterToken](g.ID, objc.Sel("initWithNumber:type:"), number, type_)
	return rv
}
func (g GanacheBufferViewerFilterToken) InitWithStringType(string_ objectivec.IObject, type_ int64) GanacheBufferViewerFilterToken {
	rv := objc.SendIfResponds[GanacheBufferViewerFilterToken](g.ID, objc.Sel("initWithString:type:"), string_, type_)
	return rv
}
func (g GanacheBufferViewerFilterToken) InitWithBooleanType(boolean bool, type_ int64) GanacheBufferViewerFilterToken {
	rv := objc.SendIfResponds[GanacheBufferViewerFilterToken](g.ID, objc.Sel("initWithBoolean:type:"), boolean, type_)
	return rv
}

func (g GanacheBufferViewerFilterToken) Type() int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("type"))
	return rv
}
func (g GanacheBufferViewerFilterToken) SetType(value int64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setType:"), value)
}
func (g GanacheBufferViewerFilterToken) Number() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("number"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (g GanacheBufferViewerFilterToken) SetNumber(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setNumber:"), value)
}
func (g GanacheBufferViewerFilterToken) NumberType() int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("numberType"))
	return rv
}
func (g GanacheBufferViewerFilterToken) SetNumberType(value int64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setNumberType:"), value)
}
func (g GanacheBufferViewerFilterToken) Epsilon() float32 {
	rv := objc.SendIfResponds[float32](g.ID, objc.Sel("epsilon"))
	return rv
}
func (g GanacheBufferViewerFilterToken) SetEpsilon(value float32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setEpsilon:"), value)
}
func (g GanacheBufferViewerFilterToken) String() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("string"))
	return foundation.NSStringFromID(rv).String()
}
func (g GanacheBufferViewerFilterToken) SetString(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setString:"), objc.String(value))
}
func (g GanacheBufferViewerFilterToken) Boolean() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("boolean"))
	return rv
}
func (g GanacheBufferViewerFilterToken) SetBoolean(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setBoolean:"), value)
}
