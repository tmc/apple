// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTDebugInfoText] class.
var (
	_GTDebugInfoTextClass     GTDebugInfoTextClass
	_GTDebugInfoTextClassOnce sync.Once
)

func getGTDebugInfoTextClass() GTDebugInfoTextClass {
	_GTDebugInfoTextClassOnce.Do(func() {
		_GTDebugInfoTextClass = GTDebugInfoTextClass{class: objc.GetClass("GTDebugInfoText")}
	})
	return _GTDebugInfoTextClass
}

// GetGTDebugInfoTextClass returns the class object for GTDebugInfoText.
func GetGTDebugInfoTextClass() GTDebugInfoTextClass {
	return getGTDebugInfoTextClass()
}

type GTDebugInfoTextClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTDebugInfoTextClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTDebugInfoTextClass) Alloc() GTDebugInfoText {
	rv := objc.SendIfResponds[GTDebugInfoText](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTDebugInfoText.Text]
//   - [GTDebugInfoText.SetText]
type GTDebugInfoText struct {
	GTDebugInfoEntry
}

// GTDebugInfoTextFromID constructs a [GTDebugInfoText] from an objc.ID.
func GTDebugInfoTextFromID(id objc.ID) GTDebugInfoText {
	return GTDebugInfoText{GTDebugInfoEntry: GTDebugInfoEntryFromID(id)}
}

// Ensure GTDebugInfoText implements IGTDebugInfoText.
var _ IGTDebugInfoText = GTDebugInfoText{}

// An interface definition for the [GTDebugInfoText] class.
//
// # Methods
//
//   - [IGTDebugInfoText.Text]
//   - [IGTDebugInfoText.SetText]
type IGTDebugInfoText interface {
	IGTDebugInfoEntry

	// Topic: Methods

	Text() string
	SetText(value string)
}

// Init initializes the instance.
func (g GTDebugInfoText) Init() GTDebugInfoText {
	rv := objc.SendIfResponds[GTDebugInfoText](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTDebugInfoText) Autorelease() GTDebugInfoText {
	rv := objc.SendIfResponds[GTDebugInfoText](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTDebugInfoText creates a new GTDebugInfoText instance.
func NewGTDebugInfoText() GTDebugInfoText {
	class := getGTDebugInfoTextClass()
	rv := objc.SendIfResponds[GTDebugInfoText](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTDebugInfoTextWithCoder(coder objectivec.IObject) GTDebugInfoText {
	instance := getGTDebugInfoTextClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTDebugInfoText{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTDebugInfoTextFromID(rv)
}

func (g GTDebugInfoText) Text() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("text"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDebugInfoText) SetText(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setText:"), objc.String(value))
}
