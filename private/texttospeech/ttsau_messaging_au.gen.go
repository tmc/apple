// Code generated from Apple documentation for texttospeech. DO NOT EDIT.

package texttospeech

import (
	"context"
	"sync"

	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [TTSAUMessagingAU] class.
var (
	_TTSAUMessagingAUClass     TTSAUMessagingAUClass
	_TTSAUMessagingAUClassOnce sync.Once
)

func getTTSAUMessagingAUClass() TTSAUMessagingAUClass {
	_TTSAUMessagingAUClassOnce.Do(func() {
		_TTSAUMessagingAUClass = TTSAUMessagingAUClass{class: objc.GetClass("TTSAUMessagingAU")}
	})
	return _TTSAUMessagingAUClass
}

// GetTTSAUMessagingAUClass returns the class object for TTSAUMessagingAU.
func GetTTSAUMessagingAUClass() TTSAUMessagingAUClass {
	return getTTSAUMessagingAUClass()
}

type TTSAUMessagingAUClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (tc TTSAUMessagingAUClass) Class() objc.Class {
	return tc.class
}

// Alloc allocates memory for a new instance of the class.
func (tc TTSAUMessagingAUClass) Alloc() TTSAUMessagingAU {
	rv := objc.SendIfResponds[TTSAUMessagingAU](objc.ID(tc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [TTSAUMessagingAU.CallAudioUnit]
//   - [TTSAUMessagingAU.Echo]
//   - [TTSAUMessagingAU.OwningAudioUnit]
//   - [TTSAUMessagingAU.SetOwningAudioUnit]
//   - [TTSAUMessagingAU.SetCallHostBlock]
//   - [TTSAUMessagingAU.SetHostBlock]
type TTSAUMessagingAU struct {
	objectivec.Object
}

// TTSAUMessagingAUFromID constructs a [TTSAUMessagingAU] from an objc.ID.
func TTSAUMessagingAUFromID(id objc.ID) TTSAUMessagingAU {
	return TTSAUMessagingAU{objectivec.Object{ID: id}}
}

// Ensure TTSAUMessagingAU implements ITTSAUMessagingAU.
var _ ITTSAUMessagingAU = TTSAUMessagingAU{}

// An interface definition for the [TTSAUMessagingAU] class.
//
// # Methods
//
//   - [ITTSAUMessagingAU.CallAudioUnit]
//   - [ITTSAUMessagingAU.Echo]
//   - [ITTSAUMessagingAU.OwningAudioUnit]
//   - [ITTSAUMessagingAU.SetOwningAudioUnit]
//   - [ITTSAUMessagingAU.SetCallHostBlock]
//   - [ITTSAUMessagingAU.SetHostBlock]
type ITTSAUMessagingAU interface {
	objectivec.IObject

	// Topic: Methods

	CallAudioUnit(unit objectivec.IObject) objectivec.IObject
	Echo(echo objectivec.IObject) objectivec.IObject
	OwningAudioUnit() ITTSFirstPartyAudioUnit
	SetOwningAudioUnit(value ITTSFirstPartyAudioUnit)
	SetCallHostBlock(block VoidHandler)
	SetHostBlock(block VoidHandler)
}

// Init initializes the instance.
func (t TTSAUMessagingAU) Init() TTSAUMessagingAU {
	rv := objc.SendIfResponds[TTSAUMessagingAU](t.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (t TTSAUMessagingAU) Autorelease() TTSAUMessagingAU {
	rv := objc.SendIfResponds[TTSAUMessagingAU](t.ID, objc.Sel("autorelease"))
	return rv
}

// NewTTSAUMessagingAU creates a new TTSAUMessagingAU instance.
func NewTTSAUMessagingAU() TTSAUMessagingAU {
	class := getTTSAUMessagingAUClass()
	rv := objc.SendIfResponds[TTSAUMessagingAU](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (t TTSAUMessagingAU) CallAudioUnit(unit objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](t.ID, objc.Sel("callAudioUnit:"), unit)
	return objectivec.Object{ID: rv}
}
func (t TTSAUMessagingAU) Echo(echo objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](t.ID, objc.Sel("echo:"), echo)
	return objectivec.Object{ID: rv}
}

var _ttsaumessagingau_setcallhostblock_p0_key byte

func (t TTSAUMessagingAU) SetCallHostBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](t.ID, objc.Sel("setCallHostBlock:"), _block0)
}

var _ttsaumessagingau_sethostblock_p0_key byte

func (t TTSAUMessagingAU) SetHostBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](t.ID, objc.Sel("setHostBlock:"), _block0)
}

func (t TTSAUMessagingAU) OwningAudioUnit() ITTSFirstPartyAudioUnit {
	rv := objc.SendIfResponds[objc.ID](t.ID, objc.Sel("owningAudioUnit"))
	return TTSFirstPartyAudioUnitFromID(objc.ID(rv))
}
func (t TTSAUMessagingAU) SetOwningAudioUnit(value ITTSFirstPartyAudioUnit) {
	objc.SendIfResponds[struct{}](t.ID, objc.Sel("setOwningAudioUnit:"), value)
}

// SetCallHostBlockSync is a synchronous wrapper around [TTSAUMessagingAU.SetCallHostBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (t TTSAUMessagingAU) SetCallHostBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	t.SetCallHostBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetHostBlockSync is a synchronous wrapper around [TTSAUMessagingAU.SetHostBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (t TTSAUMessagingAU) SetHostBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	t.SetHostBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
