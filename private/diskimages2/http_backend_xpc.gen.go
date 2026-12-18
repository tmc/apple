// Code generated from Apple documentation for diskimages2. DO NOT EDIT.

package diskimages2

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [HTTPBackendXPC] class.
var (
	_HTTPBackendXPCClass     HTTPBackendXPCClass
	_HTTPBackendXPCClassOnce sync.Once
)

func getHTTPBackendXPCClass() HTTPBackendXPCClass {
	_HTTPBackendXPCClassOnce.Do(func() {
		_HTTPBackendXPCClass = HTTPBackendXPCClass{class: objc.GetClass("HTTPBackendXPC")}
	})
	return _HTTPBackendXPCClass
}

// GetHTTPBackendXPCClass returns the class object for HTTPBackendXPC.
func GetHTTPBackendXPCClass() HTTPBackendXPCClass {
	return getHTTPBackendXPCClass()
}

type HTTPBackendXPCClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (hc HTTPBackendXPCClass) Class() objc.Class {
	return hc.class
}

// Alloc allocates memory for a new instance of the class.
func (hc HTTPBackendXPCClass) Alloc() HTTPBackendXPC {
	rv := objc.SendIfResponds[HTTPBackendXPC](objc.ID(hc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [HTTPBackendXPC.URL]
//   - [HTTPBackendXPC.SetURL]
//   - [HTTPBackendXPC.AddToURLWithUserPassword]
//   - [HTTPBackendXPC.AskForPasswordUsingGUI]
//   - [HTTPBackendXPC.AskForPasswordUsingTTY]
//   - [HTTPBackendXPC.CreateBackend]
//   - [HTTPBackendXPC.CreateBackendWithSize]
//   - [HTTPBackendXPC.LookupPasswordInKeychainWithRealm]
//   - [HTTPBackendXPC.InitWithURL]
type HTTPBackendXPC struct {
	BackendXPC
}

// HTTPBackendXPCFromID constructs a [HTTPBackendXPC] from an objc.ID.
func HTTPBackendXPCFromID(id objc.ID) HTTPBackendXPC {
	return HTTPBackendXPC{BackendXPC: BackendXPCFromID(id)}
}

// Ensure HTTPBackendXPC implements IHTTPBackendXPC.
var _ IHTTPBackendXPC = HTTPBackendXPC{}

// An interface definition for the [HTTPBackendXPC] class.
//
// # Methods
//
//   - [IHTTPBackendXPC.URL]
//   - [IHTTPBackendXPC.SetURL]
//   - [IHTTPBackendXPC.AddToURLWithUserPassword]
//   - [IHTTPBackendXPC.AskForPasswordUsingGUI]
//   - [IHTTPBackendXPC.AskForPasswordUsingTTY]
//   - [IHTTPBackendXPC.CreateBackend]
//   - [IHTTPBackendXPC.CreateBackendWithSize]
//   - [IHTTPBackendXPC.LookupPasswordInKeychainWithRealm]
//   - [IHTTPBackendXPC.InitWithURL]
type IHTTPBackendXPC interface {
	IBackendXPC

	// Topic: Methods

	URL() IDIURL
	SetURL(value IDIURL)
	AddToURLWithUserPassword(user objectivec.IObject, password objectivec.IObject)
	AskForPasswordUsingGUI() bool
	AskForPasswordUsingTTY() bool
	CreateBackend()
	CreateBackendWithSize(size uint64)
	LookupPasswordInKeychainWithRealm(realm objectivec.IObject) bool
	InitWithURL(url foundation.NSURL) HTTPBackendXPC
}

// Init initializes the instance.
func (h HTTPBackendXPC) Init() HTTPBackendXPC {
	rv := objc.SendIfResponds[HTTPBackendXPC](h.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (h HTTPBackendXPC) Autorelease() HTTPBackendXPC {
	rv := objc.SendIfResponds[HTTPBackendXPC](h.ID, objc.Sel("autorelease"))
	return rv
}

// NewHTTPBackendXPC creates a new HTTPBackendXPC instance.
func NewHTTPBackendXPC() HTTPBackendXPC {
	class := getHTTPBackendXPCClass()
	rv := objc.SendIfResponds[HTTPBackendXPC](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewHTTPBackendXPCWithCoder(coder objectivec.IObject) HTTPBackendXPC {
	instance := getHTTPBackendXPCClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return HTTPBackendXPC{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return HTTPBackendXPCFromID(rv)
}

func NewHTTPBackendXPCWithURL(url foundation.NSURL) HTTPBackendXPC {
	instance := getHTTPBackendXPCClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithURL:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return HTTPBackendXPC{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithURL:"), url)
	return HTTPBackendXPCFromID(rv)
}

func (h HTTPBackendXPC) AddToURLWithUserPassword(user objectivec.IObject, password objectivec.IObject) {
	objc.SendIfResponds[struct{}](h.ID, objc.Sel("addToURLWithUser:password:"), user, password)
}
func (h HTTPBackendXPC) AskForPasswordUsingGUI() bool {
	rv := objc.SendIfResponds[bool](h.ID, objc.Sel("askForPasswordUsingGUI"))
	return rv
}
func (h HTTPBackendXPC) AskForPasswordUsingTTY() bool {
	rv := objc.SendIfResponds[bool](h.ID, objc.Sel("askForPasswordUsingTTY"))
	return rv
}
func (h HTTPBackendXPC) CreateBackend() {
	objc.SendIfResponds[struct{}](h.ID, objc.Sel("createBackend"))
}
func (h HTTPBackendXPC) CreateBackendWithSize(size uint64) {
	objc.SendIfResponds[struct{}](h.ID, objc.Sel("createBackendWithSize:"), size)
}
func (h HTTPBackendXPC) LookupPasswordInKeychainWithRealm(realm objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](h.ID, objc.Sel("lookupPasswordInKeychainWithRealm:"), realm)
	return rv
}
func (h HTTPBackendXPC) InitWithURL(url foundation.NSURL) HTTPBackendXPC {
	rv := objc.SendIfResponds[HTTPBackendXPC](h.ID, objc.Sel("initWithURL:"), url)
	return rv
}

func (h HTTPBackendXPC) URL() IDIURL {
	rv := objc.SendIfResponds[objc.ID](h.ID, objc.Sel("URL"))
	return DIURLFromID(objc.ID(rv))
}
func (h HTTPBackendXPC) SetURL(value IDIURL) {
	objc.SendIfResponds[struct{}](h.ID, objc.Sel("setURL:"), value)
}
