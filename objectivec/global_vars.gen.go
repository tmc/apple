// Code generated from Apple documentation. DO NOT EDIT.

package objectivec

import (
	"github.com/ebitengine/purego"
	"github.com/tmc/apple/objc"
)

type Objc_associationPolicy = uintptr

var (
	//
	// Deprecated: Deprecated since macOS 10.1.
	//
	// See: https://developer.apple.com/documentation/ObjectiveC/NXPtrPrototype
	NXPtrPrototype NXHashTablePrototype
	//
	// Deprecated: Deprecated since macOS 10.1.
	//
	// See: https://developer.apple.com/documentation/ObjectiveC/NXPtrStructKeyPrototype
	NXPtrStructKeyPrototype NXHashTablePrototype
	//
	// Deprecated: Deprecated since macOS 10.1.
	//
	// See: https://developer.apple.com/documentation/ObjectiveC/NXStrPrototype
	NXStrPrototype NXHashTablePrototype
	//
	// Deprecated: Deprecated since macOS 10.1.
	//
	// See: https://developer.apple.com/documentation/ObjectiveC/NXStrStructKeyPrototype
	NXStrStructKeyPrototype NXHashTablePrototype
)

func init() {
	if frameworkHandle == 0 {
		return
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "NXPtrPrototype"); err == nil && ptr != 0 {
		NXPtrPrototype = objc.ValueAt[NXHashTablePrototype](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "NXPtrStructKeyPrototype"); err == nil && ptr != 0 {
		NXPtrStructKeyPrototype = objc.ValueAt[NXHashTablePrototype](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "NXStrPrototype"); err == nil && ptr != 0 {
		NXStrPrototype = objc.ValueAt[NXHashTablePrototype](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "NXStrStructKeyPrototype"); err == nil && ptr != 0 {
		NXStrStructKeyPrototype = objc.ValueAt[NXHashTablePrototype](ptr)
	}

}
