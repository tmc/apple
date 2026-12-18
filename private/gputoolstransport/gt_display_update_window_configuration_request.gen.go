// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTDisplayUpdateWindowConfigurationRequest] class.
var (
	_GTDisplayUpdateWindowConfigurationRequestClass     GTDisplayUpdateWindowConfigurationRequestClass
	_GTDisplayUpdateWindowConfigurationRequestClassOnce sync.Once
)

func getGTDisplayUpdateWindowConfigurationRequestClass() GTDisplayUpdateWindowConfigurationRequestClass {
	_GTDisplayUpdateWindowConfigurationRequestClassOnce.Do(func() {
		_GTDisplayUpdateWindowConfigurationRequestClass = GTDisplayUpdateWindowConfigurationRequestClass{class: objc.GetClass("GTDisplayUpdateWindowConfigurationRequest")}
	})
	return _GTDisplayUpdateWindowConfigurationRequestClass
}

// GetGTDisplayUpdateWindowConfigurationRequestClass returns the class object for GTDisplayUpdateWindowConfigurationRequest.
func GetGTDisplayUpdateWindowConfigurationRequestClass() GTDisplayUpdateWindowConfigurationRequestClass {
	return getGTDisplayUpdateWindowConfigurationRequestClass()
}

type GTDisplayUpdateWindowConfigurationRequestClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTDisplayUpdateWindowConfigurationRequestClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTDisplayUpdateWindowConfigurationRequestClass) Alloc() GTDisplayUpdateWindowConfigurationRequest {
	rv := objc.SendIfResponds[GTDisplayUpdateWindowConfigurationRequest](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTDisplayUpdateWindowConfigurationRequest.Orientation]
//   - [GTDisplayUpdateWindowConfigurationRequest.SetOrientation]
//   - [GTDisplayUpdateWindowConfigurationRequest.Visible]
//   - [GTDisplayUpdateWindowConfigurationRequest.SetVisible]
//   - [GTDisplayUpdateWindowConfigurationRequest.WindowTitle]
//   - [GTDisplayUpdateWindowConfigurationRequest.SetWindowTitle]
type GTDisplayUpdateWindowConfigurationRequest struct {
	GTDisplayUpdateRequest
}

// GTDisplayUpdateWindowConfigurationRequestFromID constructs a [GTDisplayUpdateWindowConfigurationRequest] from an objc.ID.
func GTDisplayUpdateWindowConfigurationRequestFromID(id objc.ID) GTDisplayUpdateWindowConfigurationRequest {
	return GTDisplayUpdateWindowConfigurationRequest{GTDisplayUpdateRequest: GTDisplayUpdateRequestFromID(id)}
}

// Ensure GTDisplayUpdateWindowConfigurationRequest implements IGTDisplayUpdateWindowConfigurationRequest.
var _ IGTDisplayUpdateWindowConfigurationRequest = GTDisplayUpdateWindowConfigurationRequest{}

// An interface definition for the [GTDisplayUpdateWindowConfigurationRequest] class.
//
// # Methods
//
//   - [IGTDisplayUpdateWindowConfigurationRequest.Orientation]
//   - [IGTDisplayUpdateWindowConfigurationRequest.SetOrientation]
//   - [IGTDisplayUpdateWindowConfigurationRequest.Visible]
//   - [IGTDisplayUpdateWindowConfigurationRequest.SetVisible]
//   - [IGTDisplayUpdateWindowConfigurationRequest.WindowTitle]
//   - [IGTDisplayUpdateWindowConfigurationRequest.SetWindowTitle]
type IGTDisplayUpdateWindowConfigurationRequest interface {
	IGTDisplayUpdateRequest

	// Topic: Methods

	Orientation() int64
	SetOrientation(value int64)
	Visible() bool
	SetVisible(value bool)
	WindowTitle() string
	SetWindowTitle(value string)
}

// Init initializes the instance.
func (g GTDisplayUpdateWindowConfigurationRequest) Init() GTDisplayUpdateWindowConfigurationRequest {
	rv := objc.SendIfResponds[GTDisplayUpdateWindowConfigurationRequest](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTDisplayUpdateWindowConfigurationRequest) Autorelease() GTDisplayUpdateWindowConfigurationRequest {
	rv := objc.SendIfResponds[GTDisplayUpdateWindowConfigurationRequest](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTDisplayUpdateWindowConfigurationRequest creates a new GTDisplayUpdateWindowConfigurationRequest instance.
func NewGTDisplayUpdateWindowConfigurationRequest() GTDisplayUpdateWindowConfigurationRequest {
	class := getGTDisplayUpdateWindowConfigurationRequestClass()
	rv := objc.SendIfResponds[GTDisplayUpdateWindowConfigurationRequest](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTDisplayUpdateWindowConfigurationRequestWithCoder(coder objectivec.IObject) GTDisplayUpdateWindowConfigurationRequest {
	instance := getGTDisplayUpdateWindowConfigurationRequestClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTDisplayUpdateWindowConfigurationRequest{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTDisplayUpdateWindowConfigurationRequestFromID(rv)
}

func (g GTDisplayUpdateWindowConfigurationRequest) Orientation() int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("orientation"))
	return rv
}
func (g GTDisplayUpdateWindowConfigurationRequest) SetOrientation(value int64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setOrientation:"), value)
}
func (g GTDisplayUpdateWindowConfigurationRequest) Visible() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("visible"))
	return rv
}
func (g GTDisplayUpdateWindowConfigurationRequest) SetVisible(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setVisible:"), value)
}
func (g GTDisplayUpdateWindowConfigurationRequest) WindowTitle() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("windowTitle"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDisplayUpdateWindowConfigurationRequest) SetWindowTitle(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setWindowTitle:"), objc.String(value))
}
