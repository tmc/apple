// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTDebugNode] class.
var (
	_GTDebugNodeClass     GTDebugNodeClass
	_GTDebugNodeClassOnce sync.Once
)

func getGTDebugNodeClass() GTDebugNodeClass {
	_GTDebugNodeClassOnce.Do(func() {
		_GTDebugNodeClass = GTDebugNodeClass{class: objc.GetClass("GTDebugNode")}
	})
	return _GTDebugNodeClass
}

// GetGTDebugNodeClass returns the class object for GTDebugNode.
func GetGTDebugNodeClass() GTDebugNodeClass {
	return getGTDebugNodeClass()
}

type GTDebugNodeClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTDebugNodeClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTDebugNodeClass) Alloc() GTDebugNode {
	rv := objc.SendIfResponds[GTDebugNode](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTDebugNode.Actions]
//   - [GTDebugNode.SetActions]
//   - [GTDebugNode.ChildCount]
//   - [GTDebugNode.SetChildCount]
//   - [GTDebugNode.EncodeWithCoder]
//   - [GTDebugNode.Name]
//   - [GTDebugNode.SetName]
//   - [GTDebugNode.Url]
//   - [GTDebugNode.SetUrl]
//   - [GTDebugNode.Values]
//   - [GTDebugNode.SetValues]
//   - [GTDebugNode.InitWithCoder]
type GTDebugNode struct {
	objectivec.Object
}

// GTDebugNodeFromID constructs a [GTDebugNode] from an objc.ID.
func GTDebugNodeFromID(id objc.ID) GTDebugNode {
	return GTDebugNode{objectivec.Object{ID: id}}
}

// Ensure GTDebugNode implements IGTDebugNode.
var _ IGTDebugNode = GTDebugNode{}

// An interface definition for the [GTDebugNode] class.
//
// # Methods
//
//   - [IGTDebugNode.Actions]
//   - [IGTDebugNode.SetActions]
//   - [IGTDebugNode.ChildCount]
//   - [IGTDebugNode.SetChildCount]
//   - [IGTDebugNode.EncodeWithCoder]
//   - [IGTDebugNode.Name]
//   - [IGTDebugNode.SetName]
//   - [IGTDebugNode.Url]
//   - [IGTDebugNode.SetUrl]
//   - [IGTDebugNode.Values]
//   - [IGTDebugNode.SetValues]
//   - [IGTDebugNode.InitWithCoder]
type IGTDebugNode interface {
	objectivec.IObject

	// Topic: Methods

	Actions() uint32
	SetActions(value uint32)
	ChildCount() uint64
	SetChildCount(value uint64)
	EncodeWithCoder(coder foundation.INSCoder)
	Name() string
	SetName(value string)
	Url() string
	SetUrl(value string)
	Values() foundation.INSArray
	SetValues(value foundation.INSArray)
	InitWithCoder(coder foundation.INSCoder) GTDebugNode
}

// Init initializes the instance.
func (g GTDebugNode) Init() GTDebugNode {
	rv := objc.SendIfResponds[GTDebugNode](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTDebugNode) Autorelease() GTDebugNode {
	rv := objc.SendIfResponds[GTDebugNode](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTDebugNode creates a new GTDebugNode instance.
func NewGTDebugNode() GTDebugNode {
	class := getGTDebugNodeClass()
	rv := objc.SendIfResponds[GTDebugNode](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTDebugNodeWithCoder(coder objectivec.IObject) GTDebugNode {
	instance := getGTDebugNodeClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTDebugNode{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTDebugNodeFromID(rv)
}

func (g GTDebugNode) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTDebugNode) InitWithCoder(coder foundation.INSCoder) GTDebugNode {
	rv := objc.SendIfResponds[GTDebugNode](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTDebugNodeClass GTDebugNodeClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTDebugNodeClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTDebugNode) Actions() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("actions"))
	return rv
}
func (g GTDebugNode) SetActions(value uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setActions:"), value)
}
func (g GTDebugNode) ChildCount() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("childCount"))
	return rv
}
func (g GTDebugNode) SetChildCount(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setChildCount:"), value)
}
func (g GTDebugNode) Name() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDebugNode) SetName(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setName:"), objc.String(value))
}
func (g GTDebugNode) Url() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("url"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDebugNode) SetUrl(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setUrl:"), objc.String(value))
}
func (g GTDebugNode) Values() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("values"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTDebugNode) SetValues(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setValues:"), value)
}
