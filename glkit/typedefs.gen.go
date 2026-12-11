// Code generated from Apple documentation. DO NOT EDIT.

package glkit

import (
	"github.com/tmc/apple/foundation"
)

// See: https://developer.apple.com/documentation/GLKit/GLKEffectPropertyPrvPtr
type GLKEffectPropertyPrvPtr = uintptr

// GLKMatrixStackRef is an opaque type that represents a stack of 4 x 4 matrices, providing support for hierarchical transform modeling and similar tasks.
//
// See: https://developer.apple.com/documentation/GLKit/GLKMatrixStack
type GLKMatrixStackRef uintptr

// GLKTextureLoaderCallback is signature for the block executed after an asynchronous texture loading operation completes.
//
// See: https://developer.apple.com/documentation/GLKit/GLKTextureLoaderCallback
type GLKTextureLoaderCallback = func(GLKTextureInfo, foundation.NSError)

// See: https://developer.apple.com/documentation/GLKit/GLKVertexAttributeParameters
// GLKVertexAttributeParameters is opaque storage with the size and alignment C gives GLKVertexAttributeParameters:
// 12 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 12 into.
type GLKVertexAttributeParameters [3]uint32
