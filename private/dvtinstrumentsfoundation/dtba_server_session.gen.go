// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTBAServerSession] class.
var (
	_DTBAServerSessionClass     DTBAServerSessionClass
	_DTBAServerSessionClassOnce sync.Once
)

func getDTBAServerSessionClass() DTBAServerSessionClass {
	_DTBAServerSessionClassOnce.Do(func() {
		_DTBAServerSessionClass = DTBAServerSessionClass{class: objc.GetClass("DTBAServerSession")}
	})
	return _DTBAServerSessionClass
}

// GetDTBAServerSessionClass returns the class object for DTBAServerSession.
func GetDTBAServerSessionClass() DTBAServerSessionClass {
	return getDTBAServerSessionClass()
}

type DTBAServerSessionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTBAServerSessionClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTBAServerSessionClass) Alloc() DTBAServerSession {
	rv := objc.SendIfResponds[DTBAServerSession](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTBAServerSession.BasicPassword]
//   - [DTBAServerSession.SetBasicPassword]
//   - [DTBAServerSession.BasicUser]
//   - [DTBAServerSession.SetBasicUser]
//   - [DTBAServerSession.Port]
//   - [DTBAServerSession.SetPort]
//   - [DTBAServerSession.PriorOverrideValue]
//   - [DTBAServerSession.SetPriorOverrideValue]
//   - [DTBAServerSession.Server]
//   - [DTBAServerSession.SetServer]
//   - [DTBAServerSession.TrustMaterial]
//   - [DTBAServerSession.SetTrustMaterial]
type DTBAServerSession struct {
	objectivec.Object
}

// DTBAServerSessionFromID constructs a [DTBAServerSession] from an objc.ID.
func DTBAServerSessionFromID(id objc.ID) DTBAServerSession {
	return DTBAServerSession{objectivec.Object{ID: id}}
}

// Ensure DTBAServerSession implements IDTBAServerSession.
var _ IDTBAServerSession = DTBAServerSession{}

// An interface definition for the [DTBAServerSession] class.
//
// # Methods
//
//   - [IDTBAServerSession.BasicPassword]
//   - [IDTBAServerSession.SetBasicPassword]
//   - [IDTBAServerSession.BasicUser]
//   - [IDTBAServerSession.SetBasicUser]
//   - [IDTBAServerSession.Port]
//   - [IDTBAServerSession.SetPort]
//   - [IDTBAServerSession.PriorOverrideValue]
//   - [IDTBAServerSession.SetPriorOverrideValue]
//   - [IDTBAServerSession.Server]
//   - [IDTBAServerSession.SetServer]
//   - [IDTBAServerSession.TrustMaterial]
//   - [IDTBAServerSession.SetTrustMaterial]
type IDTBAServerSession interface {
	objectivec.IObject

	// Topic: Methods

	BasicPassword() string
	SetBasicPassword(value string)
	BasicUser() string
	SetBasicUser(value string)
	Port() uint64
	SetPort(value uint64)
	PriorOverrideValue() objectivec.IObject
	SetPriorOverrideValue(value objectivec.IObject)
	Server() IDTAssetHTTPServer
	SetServer(value IDTAssetHTTPServer)
	TrustMaterial() unsafe.Pointer
	SetTrustMaterial(value unsafe.Pointer)
}

// Init initializes the instance.
func (d DTBAServerSession) Init() DTBAServerSession {
	rv := objc.SendIfResponds[DTBAServerSession](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTBAServerSession) Autorelease() DTBAServerSession {
	rv := objc.SendIfResponds[DTBAServerSession](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTBAServerSession creates a new DTBAServerSession instance.
func NewDTBAServerSession() DTBAServerSession {
	class := getDTBAServerSessionClass()
	rv := objc.SendIfResponds[DTBAServerSession](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DTBAServerSession) BasicPassword() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("basicPassword"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTBAServerSession) SetBasicPassword(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setBasicPassword:"), objc.String(value))
}
func (d DTBAServerSession) BasicUser() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("basicUser"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTBAServerSession) SetBasicUser(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setBasicUser:"), objc.String(value))
}
func (d DTBAServerSession) Port() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("port"))
	return rv
}
func (d DTBAServerSession) SetPort(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setPort:"), value)
}
func (d DTBAServerSession) PriorOverrideValue() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("priorOverrideValue"))
	return objectivec.Object{ID: rv}
}
func (d DTBAServerSession) SetPriorOverrideValue(value objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setPriorOverrideValue:"), value)
}
func (d DTBAServerSession) Server() IDTAssetHTTPServer {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("server"))
	return DTAssetHTTPServerFromID(objc.ID(rv))
}
func (d DTBAServerSession) SetServer(value IDTAssetHTTPServer) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setServer:"), value)
}
func (d DTBAServerSession) TrustMaterial() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("trustMaterial"))
	return rv
}
func (d DTBAServerSession) SetTrustMaterial(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setTrustMaterial:"), value)
}
