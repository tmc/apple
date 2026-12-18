// Code generated from Apple documentation for gtshaderprofiler. DO NOT EDIT.

package gtshaderprofiler

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTShaderProfilerOLLAMAClient] class.
var (
	_GTShaderProfilerOLLAMAClientClass     GTShaderProfilerOLLAMAClientClass
	_GTShaderProfilerOLLAMAClientClassOnce sync.Once
)

func getGTShaderProfilerOLLAMAClientClass() GTShaderProfilerOLLAMAClientClass {
	_GTShaderProfilerOLLAMAClientClassOnce.Do(func() {
		_GTShaderProfilerOLLAMAClientClass = GTShaderProfilerOLLAMAClientClass{class: objc.GetClass("GTShaderProfilerOLLAMAClient")}
	})
	return _GTShaderProfilerOLLAMAClientClass
}

// GetGTShaderProfilerOLLAMAClientClass returns the class object for GTShaderProfilerOLLAMAClient.
func GetGTShaderProfilerOLLAMAClientClass() GTShaderProfilerOLLAMAClientClass {
	return getGTShaderProfilerOLLAMAClientClass()
}

type GTShaderProfilerOLLAMAClientClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTShaderProfilerOLLAMAClientClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTShaderProfilerOLLAMAClientClass) Alloc() GTShaderProfilerOLLAMAClient {
	rv := objc.SendIfResponds[GTShaderProfilerOLLAMAClient](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTShaderProfilerOLLAMAClient.CloseConnection]
//   - [GTShaderProfilerOLLAMAClient.ConnectToServer]
//   - [GTShaderProfilerOLLAMAClient.ConnectedToServer]
//   - [GTShaderProfilerOLLAMAClient.Delegate]
//   - [GTShaderProfilerOLLAMAClient.SetDelegate]
//   - [GTShaderProfilerOLLAMAClient.QueryAvailableModels]
//   - [GTShaderProfilerOLLAMAClient.ReceiveMessage]
//   - [GTShaderProfilerOLLAMAClient.SelectModel]
//   - [GTShaderProfilerOLLAMAClient.SendMessage]
//   - [GTShaderProfilerOLLAMAClient.SendQuery]
//   - [GTShaderProfilerOLLAMAClient.SendQuestionPromptVariant]
//   - [GTShaderProfilerOLLAMAClient.SetSystemPrompt]
type GTShaderProfilerOLLAMAClient struct {
	objectivec.Object
}

// GTShaderProfilerOLLAMAClientFromID constructs a [GTShaderProfilerOLLAMAClient] from an objc.ID.
func GTShaderProfilerOLLAMAClientFromID(id objc.ID) GTShaderProfilerOLLAMAClient {
	return GTShaderProfilerOLLAMAClient{objectivec.Object{ID: id}}
}

// Ensure GTShaderProfilerOLLAMAClient implements IGTShaderProfilerOLLAMAClient.
var _ IGTShaderProfilerOLLAMAClient = GTShaderProfilerOLLAMAClient{}

// An interface definition for the [GTShaderProfilerOLLAMAClient] class.
//
// # Methods
//
//   - [IGTShaderProfilerOLLAMAClient.CloseConnection]
//   - [IGTShaderProfilerOLLAMAClient.ConnectToServer]
//   - [IGTShaderProfilerOLLAMAClient.ConnectedToServer]
//   - [IGTShaderProfilerOLLAMAClient.Delegate]
//   - [IGTShaderProfilerOLLAMAClient.SetDelegate]
//   - [IGTShaderProfilerOLLAMAClient.QueryAvailableModels]
//   - [IGTShaderProfilerOLLAMAClient.ReceiveMessage]
//   - [IGTShaderProfilerOLLAMAClient.SelectModel]
//   - [IGTShaderProfilerOLLAMAClient.SendMessage]
//   - [IGTShaderProfilerOLLAMAClient.SendQuery]
//   - [IGTShaderProfilerOLLAMAClient.SendQuestionPromptVariant]
//   - [IGTShaderProfilerOLLAMAClient.SetSystemPrompt]
type IGTShaderProfilerOLLAMAClient interface {
	objectivec.IObject

	// Topic: Methods

	CloseConnection()
	ConnectToServer()
	ConnectedToServer() bool
	Delegate() unsafe.Pointer
	SetDelegate(value unsafe.Pointer)
	QueryAvailableModels() objectivec.IObject
	ReceiveMessage() objectivec.IObject
	SelectModel(model objectivec.IObject) bool
	SendMessage(message objectivec.IObject)
	SendQuery(query objectivec.IObject)
	SendQuestionPromptVariant(question objectivec.IObject, variant uint64)
	SetSystemPrompt(prompt objectivec.IObject)
}

// Init initializes the instance.
func (g GTShaderProfilerOLLAMAClient) Init() GTShaderProfilerOLLAMAClient {
	rv := objc.SendIfResponds[GTShaderProfilerOLLAMAClient](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTShaderProfilerOLLAMAClient) Autorelease() GTShaderProfilerOLLAMAClient {
	rv := objc.SendIfResponds[GTShaderProfilerOLLAMAClient](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTShaderProfilerOLLAMAClient creates a new GTShaderProfilerOLLAMAClient instance.
func NewGTShaderProfilerOLLAMAClient() GTShaderProfilerOLLAMAClient {
	class := getGTShaderProfilerOLLAMAClientClass()
	rv := objc.SendIfResponds[GTShaderProfilerOLLAMAClient](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (g GTShaderProfilerOLLAMAClient) CloseConnection() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("closeConnection"))
}
func (g GTShaderProfilerOLLAMAClient) ConnectToServer() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("connectToServer"))
}
func (g GTShaderProfilerOLLAMAClient) QueryAvailableModels() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("queryAvailableModels"))
	return objectivec.Object{ID: rv}
}
func (g GTShaderProfilerOLLAMAClient) ReceiveMessage() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("receiveMessage"))
	return objectivec.Object{ID: rv}
}
func (g GTShaderProfilerOLLAMAClient) SelectModel(model objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("selectModel:"), model)
	return rv
}
func (g GTShaderProfilerOLLAMAClient) SendMessage(message objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("sendMessage:"), message)
}
func (g GTShaderProfilerOLLAMAClient) SendQuery(query objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("sendQuery:"), query)
}
func (g GTShaderProfilerOLLAMAClient) SendQuestionPromptVariant(question objectivec.IObject, variant uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("sendQuestion:promptVariant:"), question, variant)
}
func (g GTShaderProfilerOLLAMAClient) SetSystemPrompt(prompt objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSystemPrompt:"), prompt)
}

func (g GTShaderProfilerOLLAMAClient) ConnectedToServer() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("connectedToServer"))
	return rv
}
func (g GTShaderProfilerOLLAMAClient) Delegate() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("delegate"))
	return rv
}
func (g GTShaderProfilerOLLAMAClient) SetDelegate(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDelegate:"), value)
}
