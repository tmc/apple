// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"context"
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [AVAudioUnitComponent] class.
var (
	_AVAudioUnitComponentClass     AVAudioUnitComponentClass
	_AVAudioUnitComponentClassOnce sync.Once
)

func getAVAudioUnitComponentClass() AVAudioUnitComponentClass {
	_AVAudioUnitComponentClassOnce.Do(func() {
		_AVAudioUnitComponentClass = AVAudioUnitComponentClass{class: objc.GetClass("AVAudioUnitComponent")}
	})
	return _AVAudioUnitComponentClass
}

// GetAVAudioUnitComponentClass returns the class object for AVAudioUnitComponent.
func GetAVAudioUnitComponentClass() AVAudioUnitComponentClass {
	return getAVAudioUnitComponentClass()
}

type AVAudioUnitComponentClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ac AVAudioUnitComponentClass) Class() objc.Class {
	return ac.class
}

// Alloc allocates memory for a new instance of the class.
func (ac AVAudioUnitComponentClass) Alloc() AVAudioUnitComponent {
	rv := objc.SendIfResponds[AVAudioUnitComponent](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [AVAudioUnitComponent.GetTypeName]
//   - [AVAudioUnitComponent.ComponentURL]
//   - [AVAudioUnitComponent.LocaleChanged]
//   - [AVAudioUnitComponent.ValidateWithResultsInCompletionHandler]
//   - [AVAudioUnitComponent.IsSandboxSafe]
type AVAudioUnitComponent struct {
	objectivec.Object
}

// AVAudioUnitComponentFromID constructs a [AVAudioUnitComponent] from an objc.ID.
func AVAudioUnitComponentFromID(id objc.ID) AVAudioUnitComponent {
	return AVAudioUnitComponent{objectivec.Object{ID: id}}
}

// Ensure AVAudioUnitComponent implements IAVAudioUnitComponent.
var _ IAVAudioUnitComponent = AVAudioUnitComponent{}

// An interface definition for the [AVAudioUnitComponent] class.
//
// # Methods
//
//   - [IAVAudioUnitComponent.GetTypeName]
//   - [IAVAudioUnitComponent.ComponentURL]
//   - [IAVAudioUnitComponent.LocaleChanged]
//   - [IAVAudioUnitComponent.ValidateWithResultsInCompletionHandler]
//   - [IAVAudioUnitComponent.IsSandboxSafe]
type IAVAudioUnitComponent interface {
	objectivec.IObject

	// Topic: Methods

	GetTypeName(name uint32) objectivec.IObject
	ComponentURL() foundation.NSURL
	LocaleChanged()
	ValidateWithResultsInCompletionHandler(results objectivec.IObject, handler ErrorHandler) bool
	IsSandboxSafe() bool
}

// Init initializes the instance.
func (a AVAudioUnitComponent) Init() AVAudioUnitComponent {
	rv := objc.SendIfResponds[AVAudioUnitComponent](a.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (a AVAudioUnitComponent) Autorelease() AVAudioUnitComponent {
	rv := objc.SendIfResponds[AVAudioUnitComponent](a.ID, objc.Sel("autorelease"))
	return rv
}

// NewAVAudioUnitComponent creates a new AVAudioUnitComponent instance.
func NewAVAudioUnitComponent() AVAudioUnitComponent {
	class := getAVAudioUnitComponentClass()
	rv := objc.SendIfResponds[AVAudioUnitComponent](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (a AVAudioUnitComponent) GetTypeName(name uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("GetTypeName:"), name)
	return objectivec.Object{ID: rv}
}
func (a AVAudioUnitComponent) LocaleChanged() {
	objc.SendIfResponds[objc.ID](a.ID, objc.Sel("localeChanged"))
}
func (a AVAudioUnitComponent) ValidateWithResultsInCompletionHandler(results objectivec.IObject, handler ErrorHandler) bool {
	_block1, _ := NewErrorBlock(handler)
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("validateWithResults:inCompletionHandler:"), results, _block1)
	return rv
}

func (a AVAudioUnitComponent) ComponentURL() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("componentURL"))
	return foundation.NSURLFromID(objc.ID(rv))
}
func (a AVAudioUnitComponent) IsSandboxSafe() bool {
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("isSandboxSafe"))
	return rv
}

// ValidateWithResultsIn is a synchronous wrapper around [AVAudioUnitComponent.ValidateWithResultsInCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (a AVAudioUnitComponent) ValidateWithResultsIn(ctx context.Context, results objectivec.IObject) error {
	done := make(chan error, 1)
	a.ValidateWithResultsInCompletionHandler(results, func(err error) {
		done <- err
	})
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}
