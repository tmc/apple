// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTransportClient] class.
var (
	_GTTransportClientClass     GTTransportClientClass
	_GTTransportClientClassOnce sync.Once
)

func getGTTransportClientClass() GTTransportClientClass {
	_GTTransportClientClassOnce.Do(func() {
		_GTTransportClientClass = GTTransportClientClass{class: objc.GetClass("GTTransportClient")}
	})
	return _GTTransportClientClass
}

// GetGTTransportClientClass returns the class object for GTTransportClient.
func GetGTTransportClientClass() GTTransportClientClass {
	return getGTTransportClientClass()
}

type GTTransportClientClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTransportClientClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTransportClientClass) Alloc() GTTransportClient {
	rv := objc.SendIfResponds[GTTransportClient](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTransportClient.AllServices]
//   - [GTTransportClient.Capture]
//   - [GTTransportClient.Launcher]
//   - [GTTransportClient.Loopback]
//   - [GTTransportClient.Replayer]
//   - [GTTransportClient.ServiceProvider]
//   - [GTTransportClient.InitWithConnection]
type GTTransportClient struct {
	objectivec.Object
}

// GTTransportClientFromID constructs a [GTTransportClient] from an objc.ID.
func GTTransportClientFromID(id objc.ID) GTTransportClient {
	return GTTransportClient{objectivec.Object{ID: id}}
}

// Ensure GTTransportClient implements IGTTransportClient.
var _ IGTTransportClient = GTTransportClient{}

// An interface definition for the [GTTransportClient] class.
//
// # Methods
//
//   - [IGTTransportClient.AllServices]
//   - [IGTTransportClient.Capture]
//   - [IGTTransportClient.Launcher]
//   - [IGTTransportClient.Loopback]
//   - [IGTTransportClient.Replayer]
//   - [IGTTransportClient.ServiceProvider]
//   - [IGTTransportClient.InitWithConnection]
type IGTTransportClient interface {
	objectivec.IObject

	// Topic: Methods

	AllServices() objectivec.IObject
	Capture() objectivec.IObject
	Launcher() objectivec.IObject
	Loopback() objectivec.IObject
	Replayer() objectivec.IObject
	ServiceProvider() objectivec.IObject
	InitWithConnection(connection objectivec.IObject) GTTransportClient
}

// Init initializes the instance.
func (g GTTransportClient) Init() GTTransportClient {
	rv := objc.SendIfResponds[GTTransportClient](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTransportClient) Autorelease() GTTransportClient {
	rv := objc.SendIfResponds[GTTransportClient](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTransportClient creates a new GTTransportClient instance.
func NewGTTransportClient() GTTransportClient {
	class := getGTTransportClientClass()
	rv := objc.SendIfResponds[GTTransportClient](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTTransportClientWithConnection(connection objectivec.IObject) GTTransportClient {
	instance := getGTTransportClientClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConnection:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTTransportClient{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConnection:"), connection)
	return GTTransportClientFromID(rv)
}

func (g GTTransportClient) AllServices() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("allServices"))
	return objectivec.Object{ID: rv}
}
func (g GTTransportClient) Capture() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("capture"))
	return objectivec.Object{ID: rv}
}
func (g GTTransportClient) Launcher() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("launcher"))
	return objectivec.Object{ID: rv}
}
func (g GTTransportClient) Loopback() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("loopback"))
	return objectivec.Object{ID: rv}
}
func (g GTTransportClient) Replayer() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("replayer"))
	return objectivec.Object{ID: rv}
}
func (g GTTransportClient) ServiceProvider() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("serviceProvider"))
	return objectivec.Object{ID: rv}
}
func (g GTTransportClient) InitWithConnection(connection objectivec.IObject) GTTransportClient {
	rv := objc.SendIfResponds[GTTransportClient](g.ID, objc.Sel("initWithConnection:"), connection)
	return rv
}
