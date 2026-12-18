// Code generated from Apple documentation for diskimages2. DO NOT EDIT.

package diskimages2

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DIShadowNode] class.
var (
	_DIShadowNodeClass     DIShadowNodeClass
	_DIShadowNodeClassOnce sync.Once
)

func getDIShadowNodeClass() DIShadowNodeClass {
	_DIShadowNodeClassOnce.Do(func() {
		_DIShadowNodeClass = DIShadowNodeClass{class: objc.GetClass("DIShadowNode")}
	})
	return _DIShadowNodeClass
}

// GetDIShadowNodeClass returns the class object for DIShadowNode.
func GetDIShadowNodeClass() DIShadowNodeClass {
	return getDIShadowNodeClass()
}

type DIShadowNodeClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DIShadowNodeClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DIShadowNodeClass) Alloc() DIShadowNode {
	rv := objc.SendIfResponds[DIShadowNode](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DIShadowNode.URL]
//   - [DIShadowNode.CreateBackendWithFlags]
//   - [DIShadowNode.EncodeWithCoder]
//   - [DIShadowNode.FileBackend]
//   - [DIShadowNode.SetFileBackend]
//   - [DIShadowNode.IsCache]
//   - [DIShadowNode.NumBlocks]
//   - [DIShadowNode.SetNumBlocks]
//   - [DIShadowNode.InitWithCoder]
//   - [DIShadowNode.InitWithURLIsCache]
type DIShadowNode struct {
	objectivec.Object
}

// DIShadowNodeFromID constructs a [DIShadowNode] from an objc.ID.
func DIShadowNodeFromID(id objc.ID) DIShadowNode {
	return DIShadowNode{objectivec.Object{ID: id}}
}

// Ensure DIShadowNode implements IDIShadowNode.
var _ IDIShadowNode = DIShadowNode{}

// An interface definition for the [DIShadowNode] class.
//
// # Methods
//
//   - [IDIShadowNode.URL]
//   - [IDIShadowNode.CreateBackendWithFlags]
//   - [IDIShadowNode.EncodeWithCoder]
//   - [IDIShadowNode.FileBackend]
//   - [IDIShadowNode.SetFileBackend]
//   - [IDIShadowNode.IsCache]
//   - [IDIShadowNode.NumBlocks]
//   - [IDIShadowNode.SetNumBlocks]
//   - [IDIShadowNode.InitWithCoder]
//   - [IDIShadowNode.InitWithURLIsCache]
type IDIShadowNode interface {
	objectivec.IObject

	// Topic: Methods

	URL() IDIURL
	CreateBackendWithFlags(flags int32)
	EncodeWithCoder(coder foundation.INSCoder)
	FileBackend() IFileLocalXPC
	SetFileBackend(value IFileLocalXPC)
	IsCache() bool
	NumBlocks() uint64
	SetNumBlocks(value uint64)
	InitWithCoder(coder foundation.INSCoder) DIShadowNode
	InitWithURLIsCache(url foundation.NSURL, cache bool) DIShadowNode
}

// Init initializes the instance.
func (d DIShadowNode) Init() DIShadowNode {
	rv := objc.SendIfResponds[DIShadowNode](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DIShadowNode) Autorelease() DIShadowNode {
	rv := objc.SendIfResponds[DIShadowNode](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDIShadowNode creates a new DIShadowNode instance.
func NewDIShadowNode() DIShadowNode {
	class := getDIShadowNodeClass()
	rv := objc.SendIfResponds[DIShadowNode](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDIShadowNodeWithCoder(coder objectivec.IObject) DIShadowNode {
	instance := getDIShadowNodeClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DIShadowNode{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DIShadowNodeFromID(rv)
}

func NewDIShadowNodeWithURLIsCache(url foundation.NSURL, cache bool) DIShadowNode {
	instance := getDIShadowNodeClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithURL:isCache:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DIShadowNode{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithURL:isCache:"), url, cache)
	return DIShadowNodeFromID(rv)
}

func (d DIShadowNode) CreateBackendWithFlags(flags int32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("createBackendWithFlags:"), flags)
}
func (d DIShadowNode) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (d DIShadowNode) InitWithCoder(coder foundation.INSCoder) DIShadowNode {
	rv := objc.SendIfResponds[DIShadowNode](d.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}
func (d DIShadowNode) InitWithURLIsCache(url foundation.NSURL, cache bool) DIShadowNode {
	rv := objc.SendIfResponds[DIShadowNode](d.ID, objc.Sel("initWithURL:isCache:"), url, cache)
	return rv
}

func (_DIShadowNodeClass DIShadowNodeClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DIShadowNodeClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (d DIShadowNode) URL() IDIURL {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("URL"))
	return DIURLFromID(objc.ID(rv))
}
func (d DIShadowNode) FileBackend() IFileLocalXPC {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("fileBackend"))
	return FileLocalXPCFromID(objc.ID(rv))
}
func (d DIShadowNode) SetFileBackend(value IFileLocalXPC) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setFileBackend:"), value)
}
func (d DIShadowNode) IsCache() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isCache"))
	return rv
}
func (d DIShadowNode) NumBlocks() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("numBlocks"))
	return rv
}
func (d DIShadowNode) SetNumBlocks(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setNumBlocks:"), value)
}
