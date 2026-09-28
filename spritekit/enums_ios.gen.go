//go:build ios

// Code generated from Apple documentation for SpriteKit. DO NOT EDIT.

package spritekit

import (
	"fmt"
)

// See: https://developer.apple.com/documentation/SpriteKit/SKNodeFocusBehavior
type SKNodeFocusBehavior int

const (
	// SKNodeFocusBehaviorFocusable: Node is focusable and prevents nodes that it visually obscures from becoming focusable.
	SKNodeFocusBehaviorFocusable SKNodeFocusBehavior = 2
	// SKNodeFocusBehaviorNone: Node is not focusable.
	SKNodeFocusBehaviorNone SKNodeFocusBehavior = 0
	// SKNodeFocusBehaviorOccluding: Node is not focusable and prevents nodes that it visually obscures from becoming focusable.
	SKNodeFocusBehaviorOccluding SKNodeFocusBehavior = 1
)

func (e SKNodeFocusBehavior) String() string {
	switch e {
	case SKNodeFocusBehaviorFocusable:
		return "SKNodeFocusBehaviorFocusable"
	case SKNodeFocusBehaviorNone:
		return "SKNodeFocusBehaviorNone"
	case SKNodeFocusBehaviorOccluding:
		return "SKNodeFocusBehaviorOccluding"
	default:
		return fmt.Sprintf("SKNodeFocusBehavior(%d)", e)
	}
}
