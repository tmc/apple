// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTAssetHTTPServer] class.
var (
	_DTAssetHTTPServerClass     DTAssetHTTPServerClass
	_DTAssetHTTPServerClassOnce sync.Once
)

func getDTAssetHTTPServerClass() DTAssetHTTPServerClass {
	_DTAssetHTTPServerClassOnce.Do(func() {
		_DTAssetHTTPServerClass = DTAssetHTTPServerClass{class: objc.GetClass("DTAssetHTTPServer")}
	})
	return _DTAssetHTTPServerClass
}

// GetDTAssetHTTPServerClass returns the class object for DTAssetHTTPServer.
func GetDTAssetHTTPServerClass() DTAssetHTTPServerClass {
	return getDTAssetHTTPServerClass()
}

type DTAssetHTTPServerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTAssetHTTPServerClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTAssetHTTPServerClass) Alloc() DTAssetHTTPServer {
	rv := objc.SendIfResponds[DTAssetHTTPServer](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTAssetHTTPServer.AllowedResources]
//   - [DTAssetHTTPServer.SetAllowedResources]
//   - [DTAssetHTTPServer.BasicAuthExpectedHeaderValue]
//   - [DTAssetHTTPServer.SetBasicAuthExpectedHeaderValue]
//   - [DTAssetHTTPServer.BasicAuthRealm]
//   - [DTAssetHTTPServer.SetBasicAuthRealm]
//   - [DTAssetHTTPServer.Channel]
//   - [DTAssetHTTPServer.SetChannel]
//   - [DTAssetHTTPServer.Port]
//   - [DTAssetHTTPServer.SetPort]
//   - [DTAssetHTTPServer.StartListeningAndReturnError]
//   - [DTAssetHTTPServer.StopListening]
//   - [DTAssetHTTPServer.TrustMaterial]
//   - [DTAssetHTTPServer.SetTrustMaterial]
type DTAssetHTTPServer struct {
	objectivec.Object
}

// DTAssetHTTPServerFromID constructs a [DTAssetHTTPServer] from an objc.ID.
func DTAssetHTTPServerFromID(id objc.ID) DTAssetHTTPServer {
	return DTAssetHTTPServer{objectivec.Object{ID: id}}
}

// Ensure DTAssetHTTPServer implements IDTAssetHTTPServer.
var _ IDTAssetHTTPServer = DTAssetHTTPServer{}

// An interface definition for the [DTAssetHTTPServer] class.
//
// # Methods
//
//   - [IDTAssetHTTPServer.AllowedResources]
//   - [IDTAssetHTTPServer.SetAllowedResources]
//   - [IDTAssetHTTPServer.BasicAuthExpectedHeaderValue]
//   - [IDTAssetHTTPServer.SetBasicAuthExpectedHeaderValue]
//   - [IDTAssetHTTPServer.BasicAuthRealm]
//   - [IDTAssetHTTPServer.SetBasicAuthRealm]
//   - [IDTAssetHTTPServer.Channel]
//   - [IDTAssetHTTPServer.SetChannel]
//   - [IDTAssetHTTPServer.Port]
//   - [IDTAssetHTTPServer.SetPort]
//   - [IDTAssetHTTPServer.StartListeningAndReturnError]
//   - [IDTAssetHTTPServer.StopListening]
//   - [IDTAssetHTTPServer.TrustMaterial]
//   - [IDTAssetHTTPServer.SetTrustMaterial]
type IDTAssetHTTPServer interface {
	objectivec.IObject

	// Topic: Methods

	AllowedResources() foundation.INSSet
	SetAllowedResources(value foundation.INSSet)
	BasicAuthExpectedHeaderValue() string
	SetBasicAuthExpectedHeaderValue(value string)
	BasicAuthRealm() string
	SetBasicAuthRealm(value string)
	Channel() unsafe.Pointer
	SetChannel(value unsafe.Pointer)
	Port() uint16
	SetPort(value uint16)
	StartListeningAndReturnError() (bool, error)
	StopListening()
	TrustMaterial() unsafe.Pointer
	SetTrustMaterial(value unsafe.Pointer)
}

// Init initializes the instance.
func (d DTAssetHTTPServer) Init() DTAssetHTTPServer {
	rv := objc.SendIfResponds[DTAssetHTTPServer](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTAssetHTTPServer) Autorelease() DTAssetHTTPServer {
	rv := objc.SendIfResponds[DTAssetHTTPServer](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTAssetHTTPServer creates a new DTAssetHTTPServer instance.
func NewDTAssetHTTPServer() DTAssetHTTPServer {
	class := getDTAssetHTTPServerClass()
	rv := objc.SendIfResponds[DTAssetHTTPServer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DTAssetHTTPServer) StartListeningAndReturnError() (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("startListeningAndReturnError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("startListeningAndReturnError: returned NO with nil NSError")
	}
	return rv, nil

}
func (d DTAssetHTTPServer) StopListening() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("stopListening"))
}

func (d DTAssetHTTPServer) AllowedResources() foundation.INSSet {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("allowedResources"))
	return foundation.NSSetFromID(objc.ID(rv))
}
func (d DTAssetHTTPServer) SetAllowedResources(value foundation.INSSet) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setAllowedResources:"), value)
}
func (d DTAssetHTTPServer) BasicAuthExpectedHeaderValue() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("basicAuthExpectedHeaderValue"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTAssetHTTPServer) SetBasicAuthExpectedHeaderValue(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setBasicAuthExpectedHeaderValue:"), objc.String(value))
}
func (d DTAssetHTTPServer) BasicAuthRealm() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("basicAuthRealm"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTAssetHTTPServer) SetBasicAuthRealm(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setBasicAuthRealm:"), objc.String(value))
}
func (d DTAssetHTTPServer) Channel() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("channel"))
	return rv
}
func (d DTAssetHTTPServer) SetChannel(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setChannel:"), value)
}
func (d DTAssetHTTPServer) Port() uint16 {
	rv := objc.SendIfResponds[uint16](d.ID, objc.Sel("port"))
	return rv
}
func (d DTAssetHTTPServer) SetPort(value uint16) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setPort:"), value)
}
func (d DTAssetHTTPServer) TrustMaterial() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("trustMaterial"))
	return rv
}
func (d DTAssetHTTPServer) SetTrustMaterial(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setTrustMaterial:"), value)
}
