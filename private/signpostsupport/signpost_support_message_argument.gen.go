// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostSupportMessageArgument] class.
var (
	_SignpostSupportMessageArgumentClass     SignpostSupportMessageArgumentClass
	_SignpostSupportMessageArgumentClassOnce sync.Once
)

func getSignpostSupportMessageArgumentClass() SignpostSupportMessageArgumentClass {
	_SignpostSupportMessageArgumentClassOnce.Do(func() {
		_SignpostSupportMessageArgumentClass = SignpostSupportMessageArgumentClass{class: objc.GetClass("SignpostSupportMessageArgument")}
	})
	return _SignpostSupportMessageArgumentClass
}

// GetSignpostSupportMessageArgumentClass returns the class object for SignpostSupportMessageArgument.
func GetSignpostSupportMessageArgumentClass() SignpostSupportMessageArgumentClass {
	return getSignpostSupportMessageArgumentClass()
}

type SignpostSupportMessageArgumentClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostSupportMessageArgumentClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostSupportMessageArgumentClass) Alloc() SignpostSupportMessageArgument {
	rv := objc.SendIfResponds[SignpostSupportMessageArgument](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostSupportMessageArgument.InitWithArgumentObjectPrivacy]
//   - [SignpostSupportMessageArgument.Type]
//   - [SignpostSupportMessageArgument.ArgumentObject]
//   - [SignpostSupportMessageArgument.PrivacyLevel]
type SignpostSupportMessageArgument struct {
	objectivec.Object
}

// SignpostSupportMessageArgumentFromID constructs a [SignpostSupportMessageArgument] from an objc.ID.
func SignpostSupportMessageArgumentFromID(id objc.ID) SignpostSupportMessageArgument {
	return SignpostSupportMessageArgument{objectivec.Object{ID: id}}
}

// Ensure SignpostSupportMessageArgument implements ISignpostSupportMessageArgument.
var _ ISignpostSupportMessageArgument = SignpostSupportMessageArgument{}

// An interface definition for the [SignpostSupportMessageArgument] class.
//
// # Methods
//
//   - [ISignpostSupportMessageArgument.InitWithArgumentObjectPrivacy]
//   - [ISignpostSupportMessageArgument.Type]
//   - [ISignpostSupportMessageArgument.ArgumentObject]
//   - [ISignpostSupportMessageArgument.PrivacyLevel]
type ISignpostSupportMessageArgument interface {
	objectivec.IObject

	// Topic: Methods

	InitWithArgumentObjectPrivacy(object objectivec.IObject, privacy objectivec.IObject) SignpostSupportMessageArgument
	Type() byte
	ArgumentObject() objectivec.Object
	PrivacyLevel() byte
}

// Init initializes the instance.
func (s SignpostSupportMessageArgument) Init() SignpostSupportMessageArgument {
	rv := objc.SendIfResponds[SignpostSupportMessageArgument](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostSupportMessageArgument) Autorelease() SignpostSupportMessageArgument {
	rv := objc.SendIfResponds[SignpostSupportMessageArgument](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostSupportMessageArgument creates a new SignpostSupportMessageArgument instance.
func NewSignpostSupportMessageArgument() SignpostSupportMessageArgument {
	class := getSignpostSupportMessageArgumentClass()
	rv := objc.SendIfResponds[SignpostSupportMessageArgument](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSignpostSupportMessageArgumentWithArgumentObjectPrivacy(object objectivec.IObject, privacy objectivec.IObject) SignpostSupportMessageArgument {
	instance := getSignpostSupportMessageArgumentClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithArgumentObject:privacy:"), object, privacy)
	return SignpostSupportMessageArgumentFromID(rv)
}

func (s SignpostSupportMessageArgument) InitWithArgumentObjectPrivacy(object objectivec.IObject, privacy objectivec.IObject) SignpostSupportMessageArgument {
	rv := objc.SendIfResponds[SignpostSupportMessageArgument](s.ID, objc.Sel("initWithArgumentObject:privacy:"), object, privacy)
	return rv
}

func (s SignpostSupportMessageArgument) Type() byte {
	rv := objc.SendIfResponds[byte](s.ID, objc.Sel("type"))
	return rv
}
func (s SignpostSupportMessageArgument) ArgumentObject() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("argumentObject"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (s SignpostSupportMessageArgument) PrivacyLevel() byte {
	rv := objc.SendIfResponds[byte](s.ID, objc.Sel("privacyLevel"))
	return rv
}
