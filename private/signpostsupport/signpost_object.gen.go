// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostObject] class.
var (
	_SignpostObjectClass     SignpostObjectClass
	_SignpostObjectClassOnce sync.Once
)

func getSignpostObjectClass() SignpostObjectClass {
	_SignpostObjectClassOnce.Do(func() {
		_SignpostObjectClass = SignpostObjectClass{class: objc.GetClass("SignpostObject")}
	})
	return _SignpostObjectClass
}

// GetSignpostObjectClass returns the class object for SignpostObject.
func GetSignpostObjectClass() SignpostObjectClass {
	return getSignpostObjectClass()
}

type SignpostObjectClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostObjectClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostObjectClass) Alloc() SignpostObject {
	rv := objc.SendIfResponds[SignpostObject](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostObject.Attributes]
//   - [SignpostObject.SetAttributes]
//   - [SignpostObject.Name]
//   - [SignpostObject.SetName]
//   - [SignpostObject.Number1Name]
//   - [SignpostObject.SetNumber1Name]
//   - [SignpostObject.Number1Value]
//   - [SignpostObject.SetNumber1Value]
//   - [SignpostObject.Number2Name]
//   - [SignpostObject.SetNumber2Name]
//   - [SignpostObject.Number2Value]
//   - [SignpostObject.SetNumber2Value]
//   - [SignpostObject.Scope]
//   - [SignpostObject.SetScope]
//   - [SignpostObject.ScopeString]
//   - [SignpostObject.SignpostId]
//   - [SignpostObject.SetSignpostId]
//   - [SignpostObject.String1Name]
//   - [SignpostObject.SetString1Name]
//   - [SignpostObject.String1Value]
//   - [SignpostObject.SetString1Value]
//   - [SignpostObject.String2Name]
//   - [SignpostObject.SetString2Name]
//   - [SignpostObject.String2Value]
//   - [SignpostObject.SetString2Value]
//   - [SignpostObject.TelemetryEnabled]
//   - [SignpostObject.SetTelemetryEnabled]
//   - [SignpostObject.InitWithSubsystemCategoryNameSignpostIdScopeTimebaseRatioAttributes]
type SignpostObject struct {
	SignpostSupportObject
}

// SignpostObjectFromID constructs a [SignpostObject] from an objc.ID.
func SignpostObjectFromID(id objc.ID) SignpostObject {
	return SignpostObject{SignpostSupportObject: SignpostSupportObjectFromID(id)}
}

// Ensure SignpostObject implements ISignpostObject.
var _ ISignpostObject = SignpostObject{}

// An interface definition for the [SignpostObject] class.
//
// # Methods
//
//   - [ISignpostObject.Attributes]
//   - [ISignpostObject.SetAttributes]
//   - [ISignpostObject.Name]
//   - [ISignpostObject.SetName]
//   - [ISignpostObject.Number1Name]
//   - [ISignpostObject.SetNumber1Name]
//   - [ISignpostObject.Number1Value]
//   - [ISignpostObject.SetNumber1Value]
//   - [ISignpostObject.Number2Name]
//   - [ISignpostObject.SetNumber2Name]
//   - [ISignpostObject.Number2Value]
//   - [ISignpostObject.SetNumber2Value]
//   - [ISignpostObject.Scope]
//   - [ISignpostObject.SetScope]
//   - [ISignpostObject.ScopeString]
//   - [ISignpostObject.SignpostId]
//   - [ISignpostObject.SetSignpostId]
//   - [ISignpostObject.String1Name]
//   - [ISignpostObject.SetString1Name]
//   - [ISignpostObject.String1Value]
//   - [ISignpostObject.SetString1Value]
//   - [ISignpostObject.String2Name]
//   - [ISignpostObject.SetString2Name]
//   - [ISignpostObject.String2Value]
//   - [ISignpostObject.SetString2Value]
//   - [ISignpostObject.TelemetryEnabled]
//   - [ISignpostObject.SetTelemetryEnabled]
//   - [ISignpostObject.InitWithSubsystemCategoryNameSignpostIdScopeTimebaseRatioAttributes]
type ISignpostObject interface {
	ISignpostSupportObject

	// Topic: Methods

	Attributes() foundation.INSDictionary
	SetAttributes(value foundation.INSDictionary)
	Name() string
	SetName(value string)
	Number1Name() string
	SetNumber1Name(value string)
	Number1Value() foundation.NSNumber
	SetNumber1Value(value foundation.NSNumber)
	Number2Name() string
	SetNumber2Name(value string)
	Number2Value() foundation.NSNumber
	SetNumber2Value(value foundation.NSNumber)
	Scope() uint64
	SetScope(value uint64)
	ScopeString() string
	SignpostId() uint64
	SetSignpostId(value uint64)
	String1Name() string
	SetString1Name(value string)
	String1Value() string
	SetString1Value(value string)
	String2Name() string
	SetString2Name(value string)
	String2Value() string
	SetString2Value(value string)
	TelemetryEnabled() bool
	SetTelemetryEnabled(value bool)
	InitWithSubsystemCategoryNameSignpostIdScopeTimebaseRatioAttributes(subsystem objectivec.IObject, category objectivec.IObject, name objectivec.IObject, id uint64, scope uint64, ratio float64, attributes objectivec.IObject) SignpostObject
}

// Init initializes the instance.
func (s SignpostObject) Init() SignpostObject {
	rv := objc.SendIfResponds[SignpostObject](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostObject) Autorelease() SignpostObject {
	rv := objc.SendIfResponds[SignpostObject](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostObject creates a new SignpostObject instance.
func NewSignpostObject() SignpostObject {
	class := getSignpostObjectClass()
	rv := objc.SendIfResponds[SignpostObject](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSignpostObjectWithDictionary(dictionary objectivec.IObject) SignpostObject {
	instance := getSignpostObjectClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDictionary:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostObject{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDictionary:"), dictionary)
	return SignpostObjectFromID(rv)
}

func NewSignpostObjectWithSubsystemCategoryNameSignpostIdScopeTimebaseRatioAttributes(subsystem objectivec.IObject, category objectivec.IObject, name objectivec.IObject, id uint64, scope uint64, ratio float64, attributes objectivec.IObject) SignpostObject {
	instance := getSignpostObjectClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSubsystem:category:name:signpostId:scope:timebaseRatio:attributes:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostObject{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSubsystem:category:name:signpostId:scope:timebaseRatio:attributes:"), subsystem, category, name, id, scope, ratio, attributes)
	return SignpostObjectFromID(rv)
}

func NewSignpostObjectWithSubsystemCategoryTimebaseRatio(subsystem objectivec.IObject, category objectivec.IObject, ratio float64) SignpostObject {
	instance := getSignpostObjectClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSubsystem:category:timebaseRatio:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostObject{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSubsystem:category:timebaseRatio:"), subsystem, category, ratio)
	return SignpostObjectFromID(rv)
}

func (s SignpostObject) InitWithSubsystemCategoryNameSignpostIdScopeTimebaseRatioAttributes(subsystem objectivec.IObject, category objectivec.IObject, name objectivec.IObject, id uint64, scope uint64, ratio float64, attributes objectivec.IObject) SignpostObject {
	rv := objc.SendIfResponds[SignpostObject](s.ID, objc.Sel("initWithSubsystem:category:name:signpostId:scope:timebaseRatio:attributes:"), subsystem, category, name, id, scope, ratio, attributes)
	return rv
}

func (s SignpostObject) Attributes() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("attributes"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (s SignpostObject) SetAttributes(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setAttributes:"), value)
}
func (s SignpostObject) Name() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostObject) SetName(value string) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setName:"), objc.String(value))
}
func (s SignpostObject) Number1Name() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("number1Name"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostObject) SetNumber1Name(value string) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setNumber1Name:"), objc.String(value))
}
func (s SignpostObject) Number1Value() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("number1Value"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SignpostObject) SetNumber1Value(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setNumber1Value:"), value)
}
func (s SignpostObject) Number2Name() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("number2Name"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostObject) SetNumber2Name(value string) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setNumber2Name:"), objc.String(value))
}
func (s SignpostObject) Number2Value() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("number2Value"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SignpostObject) SetNumber2Value(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setNumber2Value:"), value)
}
func (s SignpostObject) Scope() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("scope"))
	return rv
}
func (s SignpostObject) SetScope(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setScope:"), value)
}
func (s SignpostObject) ScopeString() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("scopeString"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostObject) SignpostId() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("signpostId"))
	return rv
}
func (s SignpostObject) SetSignpostId(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setSignpostId:"), value)
}
func (s SignpostObject) String1Name() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("string1Name"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostObject) SetString1Name(value string) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setString1Name:"), objc.String(value))
}
func (s SignpostObject) String1Value() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("string1Value"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostObject) SetString1Value(value string) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setString1Value:"), objc.String(value))
}
func (s SignpostObject) String2Name() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("string2Name"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostObject) SetString2Name(value string) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setString2Name:"), objc.String(value))
}
func (s SignpostObject) String2Value() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("string2Value"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostObject) SetString2Value(value string) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setString2Value:"), objc.String(value))
}
func (s SignpostObject) TelemetryEnabled() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("telemetryEnabled"))
	return rv
}
func (s SignpostObject) SetTelemetryEnabled(value bool) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setTelemetryEnabled:"), value)
}
