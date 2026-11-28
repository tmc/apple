// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PPSFeatureFlagReaderHelper] class.
var (
	_PPSFeatureFlagReaderHelperClass     PPSFeatureFlagReaderHelperClass
	_PPSFeatureFlagReaderHelperClassOnce sync.Once
)

func getPPSFeatureFlagReaderHelperClass() PPSFeatureFlagReaderHelperClass {
	_PPSFeatureFlagReaderHelperClassOnce.Do(func() {
		_PPSFeatureFlagReaderHelperClass = PPSFeatureFlagReaderHelperClass{class: objc.GetClass("PPSFeatureFlagReaderHelper")}
	})
	return _PPSFeatureFlagReaderHelperClass
}

// GetPPSFeatureFlagReaderHelperClass returns the class object for PPSFeatureFlagReaderHelper.
func GetPPSFeatureFlagReaderHelperClass() PPSFeatureFlagReaderHelperClass {
	return getPPSFeatureFlagReaderHelperClass()
}

type PPSFeatureFlagReaderHelperClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PPSFeatureFlagReaderHelperClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PPSFeatureFlagReaderHelperClass) Alloc() PPSFeatureFlagReaderHelper {
	rv := objc.SendIfResponds[PPSFeatureFlagReaderHelper](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PPSFeatureFlagReaderHelper.CloseXPCConnection]
//   - [PPSFeatureFlagReaderHelper.ConnectionToServer]
//   - [PPSFeatureFlagReaderHelper.SetConnectionToServer]
//   - [PPSFeatureFlagReaderHelper.CreateXPCConnection]
//   - [PPSFeatureFlagReaderHelper.GetFeatureFlags]
type PPSFeatureFlagReaderHelper struct {
	objectivec.Object
}

// PPSFeatureFlagReaderHelperFromID constructs a [PPSFeatureFlagReaderHelper] from an objc.ID.
func PPSFeatureFlagReaderHelperFromID(id objc.ID) PPSFeatureFlagReaderHelper {
	return PPSFeatureFlagReaderHelper{objectivec.Object{ID: id}}
}

// Ensure PPSFeatureFlagReaderHelper implements IPPSFeatureFlagReaderHelper.
var _ IPPSFeatureFlagReaderHelper = PPSFeatureFlagReaderHelper{}

// An interface definition for the [PPSFeatureFlagReaderHelper] class.
//
// # Methods
//
//   - [IPPSFeatureFlagReaderHelper.CloseXPCConnection]
//   - [IPPSFeatureFlagReaderHelper.ConnectionToServer]
//   - [IPPSFeatureFlagReaderHelper.SetConnectionToServer]
//   - [IPPSFeatureFlagReaderHelper.CreateXPCConnection]
//   - [IPPSFeatureFlagReaderHelper.GetFeatureFlags]
type IPPSFeatureFlagReaderHelper interface {
	objectivec.IObject

	// Topic: Methods

	CloseXPCConnection()
	ConnectionToServer() foundation.NSXPCConnection
	SetConnectionToServer(value foundation.NSXPCConnection)
	CreateXPCConnection() objectivec.IObject
	GetFeatureFlags() objectivec.IObject
}

// Init initializes the instance.
func (p PPSFeatureFlagReaderHelper) Init() PPSFeatureFlagReaderHelper {
	rv := objc.SendIfResponds[PPSFeatureFlagReaderHelper](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PPSFeatureFlagReaderHelper) Autorelease() PPSFeatureFlagReaderHelper {
	rv := objc.SendIfResponds[PPSFeatureFlagReaderHelper](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPPSFeatureFlagReaderHelper creates a new PPSFeatureFlagReaderHelper instance.
func NewPPSFeatureFlagReaderHelper() PPSFeatureFlagReaderHelper {
	class := getPPSFeatureFlagReaderHelperClass()
	rv := objc.SendIfResponds[PPSFeatureFlagReaderHelper](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (p PPSFeatureFlagReaderHelper) CloseXPCConnection() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("closeXPCConnection"))
}
func (p PPSFeatureFlagReaderHelper) CreateXPCConnection() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("createXPCConnection"))
	return objectivec.Object{ID: rv}
}
func (p PPSFeatureFlagReaderHelper) GetFeatureFlags() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("getFeatureFlags"))
	return objectivec.Object{ID: rv}
}

func (p PPSFeatureFlagReaderHelper) ConnectionToServer() foundation.NSXPCConnection {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("connectionToServer"))
	return foundation.NSXPCConnectionFromID(objc.ID(rv))
}
func (p PPSFeatureFlagReaderHelper) SetConnectionToServer(value foundation.NSXPCConnection) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setConnectionToServer:"), value)
}
