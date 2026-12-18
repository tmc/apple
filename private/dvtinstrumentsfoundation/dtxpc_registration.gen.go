// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"context"
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTXPCRegistration] class.
var (
	_DTXPCRegistrationClass     DTXPCRegistrationClass
	_DTXPCRegistrationClassOnce sync.Once
)

func getDTXPCRegistrationClass() DTXPCRegistrationClass {
	_DTXPCRegistrationClassOnce.Do(func() {
		_DTXPCRegistrationClass = DTXPCRegistrationClass{class: objc.GetClass("DTXPCRegistration")}
	})
	return _DTXPCRegistrationClass
}

// GetDTXPCRegistrationClass returns the class object for DTXPCRegistration.
func GetDTXPCRegistrationClass() DTXPCRegistrationClass {
	return getDTXPCRegistrationClass()
}

type DTXPCRegistrationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTXPCRegistrationClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTXPCRegistrationClass) Alloc() DTXPCRegistration {
	rv := objc.SendIfResponds[DTXPCRegistration](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTXPCRegistration.Client]
//   - [DTXPCRegistration.SetClient]
//   - [DTXPCRegistration.PkHandle]
//   - [DTXPCRegistration.SetPkHandle]
//   - [DTXPCRegistration.ServiceIdentifier]
//   - [DTXPCRegistration.SetServiceIdentifier]
//   - [DTXPCRegistration.SetOneshotHandler]
//   - [DTXPCRegistration.XpcObject]
//   - [DTXPCRegistration.SetXpcObject]
type DTXPCRegistration struct {
	objectivec.Object
}

// DTXPCRegistrationFromID constructs a [DTXPCRegistration] from an objc.ID.
func DTXPCRegistrationFromID(id objc.ID) DTXPCRegistration {
	return DTXPCRegistration{objectivec.Object{ID: id}}
}

// Ensure DTXPCRegistration implements IDTXPCRegistration.
var _ IDTXPCRegistration = DTXPCRegistration{}

// An interface definition for the [DTXPCRegistration] class.
//
// # Methods
//
//   - [IDTXPCRegistration.Client]
//   - [IDTXPCRegistration.SetClient]
//   - [IDTXPCRegistration.PkHandle]
//   - [IDTXPCRegistration.SetPkHandle]
//   - [IDTXPCRegistration.ServiceIdentifier]
//   - [IDTXPCRegistration.SetServiceIdentifier]
//   - [IDTXPCRegistration.SetOneshotHandler]
//   - [IDTXPCRegistration.XpcObject]
//   - [IDTXPCRegistration.SetXpcObject]
type IDTXPCRegistration interface {
	objectivec.IObject

	// Topic: Methods

	Client() objectivec.IObject
	SetClient(value objectivec.IObject)
	PkHandle() objectivec.IObject
	SetPkHandle(value objectivec.IObject)
	ServiceIdentifier() string
	SetServiceIdentifier(value string)
	SetOneshotHandler(handler VoidHandler)
	XpcObject() objectivec.Object
	SetXpcObject(value objectivec.Object)
}

// Init initializes the instance.
func (d DTXPCRegistration) Init() DTXPCRegistration {
	rv := objc.SendIfResponds[DTXPCRegistration](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTXPCRegistration) Autorelease() DTXPCRegistration {
	rv := objc.SendIfResponds[DTXPCRegistration](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTXPCRegistration creates a new DTXPCRegistration instance.
func NewDTXPCRegistration() DTXPCRegistration {
	class := getDTXPCRegistrationClass()
	rv := objc.SendIfResponds[DTXPCRegistration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DTXPCRegistration) SetOneshotHandler(handler VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setOneshotHandler:"), _block0)
}

func (d DTXPCRegistration) Client() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("client"))
	return objectivec.Object{ID: rv}
}
func (d DTXPCRegistration) SetClient(value objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setClient:"), value)
}
func (d DTXPCRegistration) PkHandle() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("pkHandle"))
	return objectivec.Object{ID: rv}
}
func (d DTXPCRegistration) SetPkHandle(value objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setPkHandle:"), value)
}
func (d DTXPCRegistration) ServiceIdentifier() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("serviceIdentifier"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTXPCRegistration) SetServiceIdentifier(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setServiceIdentifier:"), objc.String(value))
}
func (d DTXPCRegistration) XpcObject() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("xpcObject"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (d DTXPCRegistration) SetXpcObject(value objectivec.Object) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setXpcObject:"), value)
}

// SetOneshotHandlerSync is a synchronous wrapper around [DTXPCRegistration.SetOneshotHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (d DTXPCRegistration) SetOneshotHandlerSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.SetOneshotHandler(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
