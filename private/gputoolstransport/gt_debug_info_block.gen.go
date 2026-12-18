// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTDebugInfoBlock] class.
var (
	_GTDebugInfoBlockClass     GTDebugInfoBlockClass
	_GTDebugInfoBlockClassOnce sync.Once
)

func getGTDebugInfoBlockClass() GTDebugInfoBlockClass {
	_GTDebugInfoBlockClassOnce.Do(func() {
		_GTDebugInfoBlockClass = GTDebugInfoBlockClass{class: objc.GetClass("GTDebugInfoBlock")}
	})
	return _GTDebugInfoBlockClass
}

// GetGTDebugInfoBlockClass returns the class object for GTDebugInfoBlock.
func GetGTDebugInfoBlockClass() GTDebugInfoBlockClass {
	return getGTDebugInfoBlockClass()
}

type GTDebugInfoBlockClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTDebugInfoBlockClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTDebugInfoBlockClass) Alloc() GTDebugInfoBlock {
	rv := objc.SendIfResponds[GTDebugInfoBlock](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTDebugInfoBlock.Label]
//   - [GTDebugInfoBlock.SetLabel]
//   - [GTDebugInfoBlock.Text]
//   - [GTDebugInfoBlock.SetText]
type GTDebugInfoBlock struct {
	GTDebugInfoEntry
}

// GTDebugInfoBlockFromID constructs a [GTDebugInfoBlock] from an objc.ID.
func GTDebugInfoBlockFromID(id objc.ID) GTDebugInfoBlock {
	return GTDebugInfoBlock{GTDebugInfoEntry: GTDebugInfoEntryFromID(id)}
}

// Ensure GTDebugInfoBlock implements IGTDebugInfoBlock.
var _ IGTDebugInfoBlock = GTDebugInfoBlock{}

// An interface definition for the [GTDebugInfoBlock] class.
//
// # Methods
//
//   - [IGTDebugInfoBlock.Label]
//   - [IGTDebugInfoBlock.SetLabel]
//   - [IGTDebugInfoBlock.Text]
//   - [IGTDebugInfoBlock.SetText]
type IGTDebugInfoBlock interface {
	IGTDebugInfoEntry

	// Topic: Methods

	Label() string
	SetLabel(value string)
	Text() string
	SetText(value string)
}

// Init initializes the instance.
func (g GTDebugInfoBlock) Init() GTDebugInfoBlock {
	rv := objc.SendIfResponds[GTDebugInfoBlock](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTDebugInfoBlock) Autorelease() GTDebugInfoBlock {
	rv := objc.SendIfResponds[GTDebugInfoBlock](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTDebugInfoBlock creates a new GTDebugInfoBlock instance.
func NewGTDebugInfoBlock() GTDebugInfoBlock {
	class := getGTDebugInfoBlockClass()
	rv := objc.SendIfResponds[GTDebugInfoBlock](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTDebugInfoBlockWithCoder(coder objectivec.IObject) GTDebugInfoBlock {
	instance := getGTDebugInfoBlockClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTDebugInfoBlock{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTDebugInfoBlockFromID(rv)
}

func (g GTDebugInfoBlock) Label() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDebugInfoBlock) SetLabel(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setLabel:"), objc.String(value))
}
func (g GTDebugInfoBlock) Text() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("text"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDebugInfoBlock) SetText(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setText:"), objc.String(value))
}
