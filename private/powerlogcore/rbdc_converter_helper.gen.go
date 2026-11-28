// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [RbdcConverterHelper] class.
var (
	_RbdcConverterHelperClass     RbdcConverterHelperClass
	_RbdcConverterHelperClassOnce sync.Once
)

func getRbdcConverterHelperClass() RbdcConverterHelperClass {
	_RbdcConverterHelperClassOnce.Do(func() {
		_RbdcConverterHelperClass = RbdcConverterHelperClass{class: objc.GetClass("RbdcConverterHelper")}
	})
	return _RbdcConverterHelperClass
}

// GetRbdcConverterHelperClass returns the class object for RbdcConverterHelper.
func GetRbdcConverterHelperClass() RbdcConverterHelperClass {
	return getRbdcConverterHelperClass()
}

type RbdcConverterHelperClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (rc RbdcConverterHelperClass) Class() objc.Class {
	return rc.class
}

// Alloc allocates memory for a new instance of the class.
func (rc RbdcConverterHelperClass) Alloc() RbdcConverterHelper {
	rv := objc.SendIfResponds[RbdcConverterHelper](objc.ID(rc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [RbdcConverterHelper.CloseXPCConnection]
//   - [RbdcConverterHelper.ConnectionToServer]
//   - [RbdcConverterHelper.SetConnectionToServer]
//   - [RbdcConverterHelper.CopyRBDCLogsToPathWithServiceType]
//   - [RbdcConverterHelper.CreateXPCConnection]
//   - [RbdcConverterHelper.IsProcessRbdcAllowed]
//   - [RbdcConverterHelper.ProcessRbdcWithServiceType]
type RbdcConverterHelper struct {
	objectivec.Object
}

// RbdcConverterHelperFromID constructs a [RbdcConverterHelper] from an objc.ID.
func RbdcConverterHelperFromID(id objc.ID) RbdcConverterHelper {
	return RbdcConverterHelper{objectivec.Object{ID: id}}
}

// Ensure RbdcConverterHelper implements IRbdcConverterHelper.
var _ IRbdcConverterHelper = RbdcConverterHelper{}

// An interface definition for the [RbdcConverterHelper] class.
//
// # Methods
//
//   - [IRbdcConverterHelper.CloseXPCConnection]
//   - [IRbdcConverterHelper.ConnectionToServer]
//   - [IRbdcConverterHelper.SetConnectionToServer]
//   - [IRbdcConverterHelper.CopyRBDCLogsToPathWithServiceType]
//   - [IRbdcConverterHelper.CreateXPCConnection]
//   - [IRbdcConverterHelper.IsProcessRbdcAllowed]
//   - [IRbdcConverterHelper.ProcessRbdcWithServiceType]
type IRbdcConverterHelper interface {
	objectivec.IObject

	// Topic: Methods

	CloseXPCConnection()
	ConnectionToServer() foundation.NSXPCConnection
	SetConnectionToServer(value foundation.NSXPCConnection)
	CopyRBDCLogsToPathWithServiceType(path objectivec.IObject, type_ int32) objectivec.IObject
	CreateXPCConnection() objectivec.IObject
	IsProcessRbdcAllowed() bool
	ProcessRbdcWithServiceType(rbdc objectivec.IObject, type_ int32) objectivec.IObject
}

// Init initializes the instance.
func (r RbdcConverterHelper) Init() RbdcConverterHelper {
	rv := objc.SendIfResponds[RbdcConverterHelper](r.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (r RbdcConverterHelper) Autorelease() RbdcConverterHelper {
	rv := objc.SendIfResponds[RbdcConverterHelper](r.ID, objc.Sel("autorelease"))
	return rv
}

// NewRbdcConverterHelper creates a new RbdcConverterHelper instance.
func NewRbdcConverterHelper() RbdcConverterHelper {
	class := getRbdcConverterHelperClass()
	rv := objc.SendIfResponds[RbdcConverterHelper](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (r RbdcConverterHelper) CloseXPCConnection() {
	objc.SendIfResponds[struct{}](r.ID, objc.Sel("closeXPCConnection"))
}
func (r RbdcConverterHelper) CopyRBDCLogsToPathWithServiceType(path objectivec.IObject, type_ int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](r.ID, objc.Sel("copyRBDCLogsToPath:withServiceType:"), path, type_)
	return objectivec.Object{ID: rv}
}
func (r RbdcConverterHelper) CreateXPCConnection() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](r.ID, objc.Sel("createXPCConnection"))
	return objectivec.Object{ID: rv}
}
func (r RbdcConverterHelper) IsProcessRbdcAllowed() bool {
	rv := objc.SendIfResponds[bool](r.ID, objc.Sel("isProcessRbdcAllowed"))
	return rv
}
func (r RbdcConverterHelper) ProcessRbdcWithServiceType(rbdc objectivec.IObject, type_ int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](r.ID, objc.Sel("processRbdc:withServiceType:"), rbdc, type_)
	return objectivec.Object{ID: rv}
}

func (r RbdcConverterHelper) ConnectionToServer() foundation.NSXPCConnection {
	rv := objc.SendIfResponds[objc.ID](r.ID, objc.Sel("connectionToServer"))
	return foundation.NSXPCConnectionFromID(objc.ID(rv))
}
func (r RbdcConverterHelper) SetConnectionToServer(value foundation.NSXPCConnection) {
	objc.SendIfResponds[struct{}](r.ID, objc.Sel("setConnectionToServer:"), value)
}
