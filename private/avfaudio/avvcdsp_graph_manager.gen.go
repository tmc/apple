// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [AVVCDSPGraphManager] class.
var (
	_AVVCDSPGraphManagerClass     AVVCDSPGraphManagerClass
	_AVVCDSPGraphManagerClassOnce sync.Once
)

func getAVVCDSPGraphManagerClass() AVVCDSPGraphManagerClass {
	_AVVCDSPGraphManagerClassOnce.Do(func() {
		_AVVCDSPGraphManagerClass = AVVCDSPGraphManagerClass{class: objc.GetClass("AVVCDSPGraphManager")}
	})
	return _AVVCDSPGraphManagerClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetAVVCDSPGraphManagerClass returns the class object for AVVCDSPGraphManager.
func GetAVVCDSPGraphManagerClass() AVVCDSPGraphManagerClass {
	return getAVVCDSPGraphManagerClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type AVVCDSPGraphManagerClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (ac AVVCDSPGraphManagerClass) Class() objc.Class {
	return ac.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (ac AVVCDSPGraphManagerClass) Alloc() AVVCDSPGraphManager {
	rv := objc.SendIfResponds[AVVCDSPGraphManager](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [AVVCDSPGraphManager.DSPGraphAU]
//   - [AVVCDSPGraphManager.SetDSPGraphAU]
//   - [AVVCDSPGraphManager.SetAggressiveECMode]
type AVVCDSPGraphManager struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// AVVCDSPGraphManagerFromID constructs a [AVVCDSPGraphManager] from an objc.ID.
func AVVCDSPGraphManagerFromID(id objc.ID) AVVCDSPGraphManager {
	return AVVCDSPGraphManager{objectivec.Object{ID: id}}
}

// Ensure AVVCDSPGraphManager implements IAVVCDSPGraphManager.
var _ IAVVCDSPGraphManager = AVVCDSPGraphManager{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [AVVCDSPGraphManager] class.
//
// # Methods
//
//   - [IAVVCDSPGraphManager.DSPGraphAU]
//   - [IAVVCDSPGraphManager.SetDSPGraphAU]
//   - [IAVVCDSPGraphManager.SetAggressiveECMode]
type IAVVCDSPGraphManager interface {
	objectivec.IObject

	// Topic: Methods

	DSPGraphAU() *ComponentInstanceRecord
	SetDSPGraphAU(value *ComponentInstanceRecord)
	SetAggressiveECMode(eCMode bool) int32
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (a AVVCDSPGraphManager) Init() AVVCDSPGraphManager {
	rv := objc.SendIfResponds[AVVCDSPGraphManager](a.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (a AVVCDSPGraphManager) Autorelease() AVVCDSPGraphManager {
	rv := objc.SendIfResponds[AVVCDSPGraphManager](a.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewAVVCDSPGraphManager creates a new AVVCDSPGraphManager instance.
func NewAVVCDSPGraphManager() AVVCDSPGraphManager {
	class := getAVVCDSPGraphManagerClass()
	rv := objc.SendIfResponds[AVVCDSPGraphManager](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCDSPGraphManager) SetAggressiveECMode(eCMode bool) int32 {
	rv := objc.SendIfResponds[int32](a.ID, objc.Sel("setAggressiveECMode:"), eCMode)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVVCDSPGraphManagerClass AVVCDSPGraphManagerClass) SharedInstance() AVVCDSPGraphManager {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_AVVCDSPGraphManagerClass.class), objc.Sel("sharedInstance"))
	return AVVCDSPGraphManagerFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCDSPGraphManager) DSPGraphAU() *ComponentInstanceRecord {
	rv := objc.SendIfResponds[unsafe.Pointer](a.ID, objc.Sel("DSPGraphAU"))
	return (*ComponentInstanceRecord)(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCDSPGraphManager) SetDSPGraphAU(value *ComponentInstanceRecord) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setDSPGraphAU:"), value)
}
