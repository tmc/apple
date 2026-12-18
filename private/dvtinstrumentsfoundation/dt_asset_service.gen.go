// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTAssetService] class.
var (
	_DTAssetServiceClass     DTAssetServiceClass
	_DTAssetServiceClassOnce sync.Once
)

func getDTAssetServiceClass() DTAssetServiceClass {
	_DTAssetServiceClassOnce.Do(func() {
		_DTAssetServiceClass = DTAssetServiceClass{class: objc.GetClass("DTAssetService")}
	})
	return _DTAssetServiceClass
}

// GetDTAssetServiceClass returns the class object for DTAssetService.
func GetDTAssetServiceClass() DTAssetServiceClass {
	return getDTAssetServiceClass()
}

type DTAssetServiceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTAssetServiceClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTAssetServiceClass) Alloc() DTAssetService {
	rv := objc.SendIfResponds[DTAssetService](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTAssetService._newBASession]
//   - [DTAssetService._tearDownBASessionIfNeeded]
//   - [DTAssetService.AppendAllowedResources]
//   - [DTAssetService.ClearBackgroundAssetsOverride]
//   - [DTAssetService.ConnectToOnDemandDaemon]
//   - [DTAssetService.MessageReceived]
//   - [DTAssetService.OndemandConnection]
//   - [DTAssetService.SetOndemandConnection]
//   - [DTAssetService.RegisterApplicationIdentifierManifest]
//   - [DTAssetService.Server]
//   - [DTAssetService.SetServer]
//   - [DTAssetService.StartServer]
//   - [DTAssetService.StartServerForApplicationWithDevicePath]
//   - [DTAssetService.StartServerForBackgroundAssets]
//   - [DTAssetService.DebugDescription]
//   - [DTAssetService.Description]
//   - [DTAssetService.Hash]
//   - [DTAssetService.Superclass]
type DTAssetService struct {
	DTXService
}

// DTAssetServiceFromID constructs a [DTAssetService] from an objc.ID.
func DTAssetServiceFromID(id objc.ID) DTAssetService {
	return DTAssetService{DTXService: DTXServiceFromID(id)}
}

// Ensure DTAssetService implements IDTAssetService.
var _ IDTAssetService = DTAssetService{}

// An interface definition for the [DTAssetService] class.
//
// # Methods
//
//   - [IDTAssetService._newBASession]
//   - [IDTAssetService._tearDownBASessionIfNeeded]
//   - [IDTAssetService.AppendAllowedResources]
//   - [IDTAssetService.ClearBackgroundAssetsOverride]
//   - [IDTAssetService.ConnectToOnDemandDaemon]
//   - [IDTAssetService.MessageReceived]
//   - [IDTAssetService.OndemandConnection]
//   - [IDTAssetService.SetOndemandConnection]
//   - [IDTAssetService.RegisterApplicationIdentifierManifest]
//   - [IDTAssetService.Server]
//   - [IDTAssetService.SetServer]
//   - [IDTAssetService.StartServer]
//   - [IDTAssetService.StartServerForApplicationWithDevicePath]
//   - [IDTAssetService.StartServerForBackgroundAssets]
//   - [IDTAssetService.DebugDescription]
//   - [IDTAssetService.Description]
//   - [IDTAssetService.Hash]
//   - [IDTAssetService.Superclass]
type IDTAssetService interface {
	IDTXService

	// Topic: Methods

	_newBASession() objectivec.IObject
	_tearDownBASessionIfNeeded()
	AppendAllowedResources(resources objectivec.IObject)
	ClearBackgroundAssetsOverride()
	ConnectToOnDemandDaemon()
	MessageReceived(received objectivec.IObject)
	OndemandConnection() foundation.NSXPCConnection
	SetOndemandConnection(value foundation.NSXPCConnection)
	RegisterApplicationIdentifierManifest(identifier objectivec.IObject, manifest objectivec.IObject) objectivec.IObject
	Server() IDTAssetHTTPServer
	SetServer(value IDTAssetHTTPServer)
	StartServer() objectivec.IObject
	StartServerForApplicationWithDevicePath(path objectivec.IObject) objectivec.IObject
	StartServerForBackgroundAssets() objectivec.IObject
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (d DTAssetService) Init() DTAssetService {
	rv := objc.SendIfResponds[DTAssetService](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTAssetService) Autorelease() DTAssetService {
	rv := objc.SendIfResponds[DTAssetService](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTAssetService creates a new DTAssetService instance.
func NewDTAssetService() DTAssetService {
	class := getDTAssetServiceClass()
	rv := objc.SendIfResponds[DTAssetService](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DTAssetService) _newBASession() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_newBASession"))
	return objectivec.Object{ID: rv}
}

// NewBASession is an exported wrapper for the private method _newBASession.
func (d DTAssetService) NewBASession() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_newBASession")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_newBASession"}
		return nil, err
	}
	return d._newBASession(), nil
}

// CanNewBASession reports whether the receiver responds to the private selector _newBASession.
func (d DTAssetService) CanNewBASession() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_newBASession"))
}
func (d DTAssetService) _tearDownBASessionIfNeeded() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_tearDownBASessionIfNeeded"))
}

// TearDownBASessionIfNeeded is an exported wrapper for the private method _tearDownBASessionIfNeeded.
func (d DTAssetService) TearDownBASessionIfNeeded() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_tearDownBASessionIfNeeded")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_tearDownBASessionIfNeeded"}
		return err
	}
	d._tearDownBASessionIfNeeded()
	return nil
}

// CanTearDownBASessionIfNeeded reports whether the receiver responds to the private selector _tearDownBASessionIfNeeded.
func (d DTAssetService) CanTearDownBASessionIfNeeded() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_tearDownBASessionIfNeeded"))
}
func (d DTAssetService) AppendAllowedResources(resources objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("appendAllowedResources:"), resources)
}
func (d DTAssetService) ClearBackgroundAssetsOverride() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("clearBackgroundAssetsOverride"))
}
func (d DTAssetService) ConnectToOnDemandDaemon() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("connectToOnDemandDaemon"))
}
func (d DTAssetService) MessageReceived(received objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("messageReceived:"), received)
}
func (d DTAssetService) RegisterApplicationIdentifierManifest(identifier objectivec.IObject, manifest objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("registerApplicationIdentifier:manifest:"), identifier, manifest)
	return objectivec.Object{ID: rv}
}
func (d DTAssetService) StartServer() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("startServer"))
	return objectivec.Object{ID: rv}
}
func (d DTAssetService) StartServerForApplicationWithDevicePath(path objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("startServerForApplicationWithDevicePath:"), path)
	return objectivec.Object{ID: rv}
}
func (d DTAssetService) StartServerForBackgroundAssets() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("startServerForBackgroundAssets"))
	return objectivec.Object{ID: rv}
}

func (_DTAssetServiceClass DTAssetServiceClass) RegisterCapabilities(capabilities objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_DTAssetServiceClass.class), objc.Sel("registerCapabilities:"), capabilities)
}
func (_DTAssetServiceClass DTAssetServiceClass) TranslatedManifestWithAssetServicePort(manifest objectivec.IObject, port uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DTAssetServiceClass.class), objc.Sel("translatedManifest:withAssetServicePort:"), manifest, port)
	return objectivec.Object{ID: rv}
}

func (d DTAssetService) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTAssetService) Description() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTAssetService) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("hash"))
	return rv
}
func (d DTAssetService) OndemandConnection() foundation.NSXPCConnection {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("ondemandConnection"))
	return foundation.NSXPCConnectionFromID(objc.ID(rv))
}
func (d DTAssetService) SetOndemandConnection(value foundation.NSXPCConnection) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setOndemandConnection:"), value)
}
func (d DTAssetService) Server() IDTAssetHTTPServer {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("server"))
	return DTAssetHTTPServerFromID(objc.ID(rv))
}
func (d DTAssetService) SetServer(value IDTAssetHTTPServer) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setServer:"), value)
}
func (d DTAssetService) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](d.ID, objc.Sel("superclass"))
	return rv
}
