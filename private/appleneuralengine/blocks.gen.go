// Code generated from Apple documentation. DO NOT EDIT.

package appleneuralengine

import (
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// BoolErrorHandler handles completion with a boolean result and optional error
// The error can be type-asserted to *foundation.NSError for Domain, Code, and UserInfo.
//
// Used by:
//   - [ANECompilerServiceProtocol.MoveCachedModelFromSourceToDestinationWithReply]
//   - [ANECompilerServiceProtocol.UpdateSourcePathAtToWithContainerAtWithContainerWithReply]
//   - [ANEDaemonProtocol.CompiledModelExistsInCacheForLimitToCurrentProcessWithReply]
//   - [ANEDaemonProtocol.UpdateCachedModelLocationForModelTrackedByHashToAppGroupWithReply]
//   - [ANEDaemonProtocol.UpdatePurgeabilityLevelForModelTrackedByHashToWithReply]
//   - [ANEDaemonProtocol.UpdateSourcePathForModelTrackedByHashToWithReply]
type BoolErrorHandler = func(bool, error)

// NewBoolErrorBlock wraps a Go [BoolErrorHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [ANECompilerServiceProtocol.MoveCachedModelFromSourceToDestinationWithReply]
//   - [ANECompilerServiceProtocol.UpdateSourcePathAtToWithContainerAtWithContainerWithReply]
//   - [ANEDaemonProtocol.CompiledModelExistsInCacheForLimitToCurrentProcessWithReply]
//   - [ANEDaemonProtocol.UpdateCachedModelLocationForModelTrackedByHashToAppGroupWithReply]
//   - [ANEDaemonProtocol.UpdatePurgeabilityLevelForModelTrackedByHashToWithReply]
//   - [ANEDaemonProtocol.UpdateSourcePathForModelTrackedByHashToWithReply]
func NewBoolErrorBlock(handler BoolErrorHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, primitiveVal bool, errID objc.ID) {
		handler(primitiveVal, foundation.SafeErrorFrom(errID))
	})
	return objc.ID(block), func() { block.Release() }
}

// BoolHandler handles completion with a primitive value.
//
// Used by:
//   - [ANECompilerServiceProtocol.CompileModelAtCsIdentitySandboxExtensionOptionsTempDirectoryCloneDirectoryOutputURLAotModelBinaryPathMaxModelMemorySizeWithReply]
//   - [ANERequest.SetCompletionHandler]
type BoolHandler = func(bool)

// NewBoolBlock wraps a Go [BoolHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [ANECompilerServiceProtocol.CompileModelAtCsIdentitySandboxExtensionOptionsTempDirectoryCloneDirectoryOutputURLAotModelBinaryPathMaxModelMemorySizeWithReply]
//   - [ANERequest.SetCompletionHandler]
func NewBoolBlock(handler BoolHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, primitiveVal bool) {
		handler(primitiveVal)
	})
	return objc.ID(block), func() { block.Release() }
}

// VoidHandler is the signature for a completion handler block.
//
// Used by:
//   - [ANECompilerServiceProtocol.CompileModelAtCsIdentitySandboxExtensionOptionsTempDirectoryCloneDirectoryOutputURLAotModelBinaryPathWithReply]
//   - [ANEDaemonConnection.BeginRealTimeTaskWithReply]
//   - [ANEDaemonConnection.CompileModelSandboxExtensionOptionsQosWithReply]
//   - [ANEDaemonConnection.CompiledModelExistsForWithReply]
//   - [ANEDaemonConnection.CompiledModelExistsInCacheForLimitToCurrentProcessWithReply]
//   - [ANEDaemonConnection.CompiledModelExistsMatchingHashWithReply]
//   - [ANEDaemonConnection.EchoWithReply]
//   - [ANEDaemonConnection.EndRealTimeTaskWithReply]
//   - [ANEDaemonConnection.LoadModelNewInstanceOptionsModelInstParamsQosWithReply]
//   - [ANEDaemonConnection.LoadModelSandboxExtensionOptionsQosWithReply]
//   - [ANEDaemonConnection.PrepareChainingWithModelOptionsChainingReqQosWithReply]
//   - [ANEDaemonConnection.PurgeCompiledModelMatchingHashWithReply]
//   - [ANEDaemonConnection.PurgeCompiledModelWithReply]
//   - [ANEDaemonConnection.UnloadModelOptionsQosWithReply]
//   - [ANEDaemonConnection.UpdateCachedModelLocationForModelTrackedByHashToAppGroupWithReply]
//   - [ANEDaemonConnection.UpdatePurgeabilityLevelForModelTrackedByHashToWithReply]
//   - [ANEDaemonConnection.UpdateSourcePathForModelTrackedByHashToWithReply]
//   - [ANEDaemonProtocol.CompileModelSandboxExtensionOptionsQosWithReply]
//   - [ANEDaemonProtocol.CompiledModelExistsForWithReply]
//   - [ANEDaemonProtocol.CompiledModelExistsMatchingHashWithReply]
//   - [ANEDaemonProtocol.LoadModelNewInstanceOptionsModelInstParamsQosWithReply]
//   - [ANEDaemonProtocol.LoadModelSandboxExtensionOptionsQosWithReply]
//   - [ANEDaemonProtocol.PrepareChainingWithModelOptionsChainingReqQosWithReply]
//   - [ANEDaemonProtocol.PurgeCompiledModelMatchingHashWithReply]
//   - [ANEDaemonProtocol.PurgeCompiledModelWithReply]
//   - [ANEDaemonProtocol.UnloadModelOptionsQosWithReply]
//   - [ANEHashEncoding._hexStringByFeeding]
//   - [ANEStorageMaintainerProtocol.PurgeDanglingModelsAtWithReply]
type VoidHandler = func()

// NewVoidBlock wraps a Go [VoidHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [ANECompilerServiceProtocol.CompileModelAtCsIdentitySandboxExtensionOptionsTempDirectoryCloneDirectoryOutputURLAotModelBinaryPathWithReply]
//   - [ANEDaemonConnection.BeginRealTimeTaskWithReply]
//   - [ANEDaemonConnection.CompileModelSandboxExtensionOptionsQosWithReply]
//   - [ANEDaemonConnection.CompiledModelExistsForWithReply]
//   - [ANEDaemonConnection.CompiledModelExistsInCacheForLimitToCurrentProcessWithReply]
//   - [ANEDaemonConnection.CompiledModelExistsMatchingHashWithReply]
//   - [ANEDaemonConnection.EchoWithReply]
//   - [ANEDaemonConnection.EndRealTimeTaskWithReply]
//   - [ANEDaemonConnection.LoadModelNewInstanceOptionsModelInstParamsQosWithReply]
//   - [ANEDaemonConnection.LoadModelSandboxExtensionOptionsQosWithReply]
//   - [ANEDaemonConnection.PrepareChainingWithModelOptionsChainingReqQosWithReply]
//   - [ANEDaemonConnection.PurgeCompiledModelMatchingHashWithReply]
//   - [ANEDaemonConnection.PurgeCompiledModelWithReply]
//   - [ANEDaemonConnection.UnloadModelOptionsQosWithReply]
//   - [ANEDaemonConnection.UpdateCachedModelLocationForModelTrackedByHashToAppGroupWithReply]
//   - [ANEDaemonConnection.UpdatePurgeabilityLevelForModelTrackedByHashToWithReply]
//   - [ANEDaemonConnection.UpdateSourcePathForModelTrackedByHashToWithReply]
//   - [ANEDaemonProtocol.CompileModelSandboxExtensionOptionsQosWithReply]
//   - [ANEDaemonProtocol.CompiledModelExistsForWithReply]
//   - [ANEDaemonProtocol.CompiledModelExistsMatchingHashWithReply]
//   - [ANEDaemonProtocol.LoadModelNewInstanceOptionsModelInstParamsQosWithReply]
//   - [ANEDaemonProtocol.LoadModelSandboxExtensionOptionsQosWithReply]
//   - [ANEDaemonProtocol.PrepareChainingWithModelOptionsChainingReqQosWithReply]
//   - [ANEDaemonProtocol.PurgeCompiledModelMatchingHashWithReply]
//   - [ANEDaemonProtocol.PurgeCompiledModelWithReply]
//   - [ANEDaemonProtocol.UnloadModelOptionsQosWithReply]
//   - [ANEHashEncoding._hexStringByFeeding]
//   - [ANEStorageMaintainerProtocol.PurgeDanglingModelsAtWithReply]
func NewVoidBlock(handler VoidHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block) {
		handler()
	})
	return objc.ID(block), func() { block.Release() }
}
