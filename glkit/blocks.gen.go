// Code generated from Apple documentation. DO NOT EDIT.

package glkit

import (
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// GLKTextureInfoErrorHandler handles A block to be called when the task completes.
// The error can be type-asserted to *foundation.NSError for Domain, Code, and UserInfo.
//
// Used by:
//   - [GLKTextureLoader.CubeMapWithContentsOfFileOptionsQueueCompletionHandler]
//   - [GLKTextureLoader.CubeMapWithContentsOfFilesOptionsQueueCompletionHandler]
//   - [GLKTextureLoader.CubeMapWithContentsOfURLOptionsQueueCompletionHandler]
//   - [GLKTextureLoader.TextureWithCGImageOptionsQueueCompletionHandler]
//   - [GLKTextureLoader.TextureWithContentsOfDataOptionsQueueCompletionHandler]
//   - [GLKTextureLoader.TextureWithContentsOfFileOptionsQueueCompletionHandler]
//   - [GLKTextureLoader.TextureWithContentsOfURLOptionsQueueCompletionHandler]
//   - [GLKTextureLoader.TextureWithNameScaleFactorBundleOptionsQueueCompletionHandler]
type GLKTextureInfoErrorHandler = func(*GLKTextureInfo, error)

// NewGLKTextureInfoErrorBlock wraps a Go [GLKTextureInfoErrorHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [GLKTextureLoader.CubeMapWithContentsOfFileOptionsQueueCompletionHandler]
//   - [GLKTextureLoader.CubeMapWithContentsOfFilesOptionsQueueCompletionHandler]
//   - [GLKTextureLoader.CubeMapWithContentsOfURLOptionsQueueCompletionHandler]
//   - [GLKTextureLoader.TextureWithCGImageOptionsQueueCompletionHandler]
//   - [GLKTextureLoader.TextureWithContentsOfDataOptionsQueueCompletionHandler]
//   - [GLKTextureLoader.TextureWithContentsOfFileOptionsQueueCompletionHandler]
//   - [GLKTextureLoader.TextureWithContentsOfURLOptionsQueueCompletionHandler]
//   - [GLKTextureLoader.TextureWithNameScaleFactorBundleOptionsQueueCompletionHandler]
func NewGLKTextureInfoErrorBlock(handler GLKTextureInfoErrorHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, resultID objc.ID, errID objc.ID) {
		var result *GLKTextureInfo
		if resultID != 0 {
			objc.Send[objc.ID](resultID, objc.Sel("retain"))
			v := GLKTextureInfoFromID(resultID)
			result = &v
		}
		handler(result, foundation.SafeErrorFrom(errID))
	})
	return objc.ID(block), func() { block.Release() }
}

// GLKTextureLoaderCallback handles Signature for the block executed after an asynchronous texture loading operation completes.

// NewGLKTextureLoaderCallbackBlock wraps a Go [GLKTextureLoaderCallback] as an Objective-C block.
// The caller must defer the returned cleanup function.
func NewGLKTextureLoaderCallbackBlock(handler GLKTextureLoaderCallback) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, primitiveID objc.ID, extra0ID objc.ID) {
		var primitive GLKTextureInfo
		if primitiveID != 0 {
			objc.Send[objc.ID](primitiveID, objc.Sel("retain"))
			primitive = GLKTextureInfoFromID(primitiveID)
		}
		var extra0 foundation.NSError
		if extra0ID != 0 {
			objc.Send[objc.ID](extra0ID, objc.Sel("retain"))
			extra0 = foundation.NSErrorFromID(extra0ID)
		}
		handler(primitive, extra0)
	})
	return objc.ID(block), func() { block.Release() }
}
