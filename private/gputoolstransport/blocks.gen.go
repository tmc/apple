// Code generated from Apple documentation. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// ArrayErrorHandler is the signature for a completion handler block.
//
// Used by:
//   - [GTErrorReportService.FetchRejectedConnections]
type ArrayErrorHandler = func(*foundation.INSArray, error)

// DataBoolErrorHandler is the signature for a completion handler block.
//
// Used by:
//   - [GTBulkDataService.DownloadDataUsingTransferOptionsChunkHandler]
type DataBoolErrorHandler = func(*foundation.NSData, bool, error)

// NewDataBoolErrorBlock wraps a Go [DataBoolErrorHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [GTBulkDataService.DownloadDataUsingTransferOptionsChunkHandler]
func NewDataBoolErrorBlock(handler DataBoolErrorHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, resultID objc.ID, extra0 bool, errID objc.ID) {
		var result *foundation.NSData
		if resultID != 0 {
			objc.Send[objc.ID](resultID, objc.Sel("retain"))
			v := foundation.NSDataFromID(resultID)
			result = &v
		}
		handler(result, extra0, foundation.SafeErrorFrom(errID))
	})
	return objc.ID(block), func() { block.Release() }
}

// DataHandler is the signature for a completion handler block.
//
// Used by:
//   - [GTLaunchService.SymbolicatorForServiceCompletionHandler]
type DataHandler = func(*foundation.NSData)

// NewDataBlock wraps a Go [DataHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [GTLaunchService.SymbolicatorForServiceCompletionHandler]
func NewDataBlock(handler DataHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, resultID objc.ID) {
		var result *foundation.NSData
		if resultID != 0 {
			objc.Send[objc.ID](resultID, objc.Sel("retain"))
			v := foundation.NSDataFromID(resultID)
			result = &v
		}
		handler(result)
	})
	return objc.ID(block), func() { block.Release() }
}

// DictionaryHandler is the signature for a completion handler block.
//
// Used by:
//   - [GTLoopbackService.EchoCompletionHandler]
//   - [GTLoopbackService.EchoRepeatCallbackComplete]
//   - [GTLoopbackService.EchoRepeatCallback]
type DictionaryHandler = func(*foundation.INSDictionary)

// ErrorHandler is the signature for a completion handler block.
//
// Used by:
//   - [GTBulkDataServiceXPCProxy.DownloadDataCompletionHandler]
//   - [GTBulkDataServiceXPCProxy.DownloadDataUsingTransferOptionsCompletionHandler]
//   - [GTBulkDataServiceXPCProxy.UploadDataCompletionHandler]
//   - [GTBulkDataServiceXPCProxy.UploadDataUsingTransferOptionsCompletionHandler]
//   - [GTCaptureRequestBatch.SetCompletionHandler]
//   - [GTDebugService.LoadTraceProgressHandlerCompletionHandler]
//   - [GTDebugServiceXPCProxy.FetchCompletionHandler]
//   - [GTDebugServiceXPCProxy.LoadTraceProgressHandlerCompletionHandler]
//   - [GTDisplayServiceXPCProxy.ShowCompletionHandler]
//   - [GTDisplayServiceXPCProxy.UpdateCompletionHandler]
//   - [GTFileWriterService.BeginTransferSessionWithFileEntriesBasePathToDeviceOptionsSessionIDCompletionHandler]
//   - [GTFileWriterService.InitiateTransferBasePathFromDeviceOptionsCompletionHandler]
//   - [GTFileWriterService.WriteFileDataSessionIDCompletionHandler]
//   - [GTFileWriterServiceXPCProxy.BeginTransferSessionWithFileEntriesBasePathToDeviceOptionsSessionIDCompletionHandler]
//   - [GTFileWriterServiceXPCProxy.InitiateTransferBasePathFromDeviceOptionsCompletionHandler]
//   - [GTFileWriterServiceXPCProxy.StartTransferBasePathFromDeviceOptionsCompletionHandler]
//   - [GTFileWriterServiceXPCProxy.StartTransferBasePathFromDeviceToDirectoryOptionsCompletionHandler]
//   - [GTFileWriterServiceXPCProxy.WriteFileDataSessionIDCompletionHandler]
//   - [GTFileWriterSession.WriteFileDataCompletionHandler]
//   - [GTFileWriterSessionCompressed.WriteFileDataCompletionHandler]
//   - [GTFileWriterSessionUncompressed.WriteFileDataCompletionHandler]
//   - [GTLaunchServiceXPCProxy.ProcessStateForServiceCompletionHandler]
//   - [GTLaunchServiceXPCProxy.SymbolicatorForServiceCompletionHandler]
//   - [GTLoopbackServiceXPCProxy.EchoCompletionHandler]
//   - [GTMLReplayFetchDeviceCapabilities.SetCompletionHandler]
//   - [GTMLReplayFetchInputs.SetCompletionHandler]
//   - [GTMLReplayFetchIntermediates.SetCompletionHandler]
//   - [GTMLReplayFetchModelInfo.SetCompletionHandler]
//   - [GTMLReplayFetchViewerGraph.SetCompletionHandler]
//   - [GTMLReplayLoadCapture.SetCompletionHandler]
//   - [GTMLReplayLoadInference.SetCompletionHandler]
//   - [GTMLReplayLoadInputs.SetCompletionHandler]
//   - [GTMLReplayLoadModel.SetCompletionHandler]
//   - [GTMLReplayXPCMessage.InitWithRequestCompletionHandlerResponseServiceSelectorName]
//   - [GTMTLCaptureServiceXPCProxy.StartWithDescriptorCompletionHandler]
//   - [GTReplayRequestBatch.SetCompletionHandler]
//   - [GTReplayShaderDebugRequest.SetCompletionHandler]
//   - [GTServiceProvider.WaitForServiceCompletionHandler]
//   - [GTServiceProviderXPCProxy.WaitForServiceCompletionHandler]
//   - [GTTelemetryRequestBatch.SetCompletionHandler]
//   - [GTURLAccessProviderXPCProxy.CopyIdentifierToDeviceCompletionHandler]
//   - [GTURLAccessProviderXPCProxy.CopyIdentifierToDeviceDirectoryCompletionHandler]
//   - [GTURLAccessProviderXPCProxy.SecurityScopedURLFromSandboxIDCompletionHandler]
//   - [GTURLAccessProviderXPCProxy.TransferIdentifierToDeviceCompletionHandler]
type ErrorHandler = func(error)

// NewErrorBlock wraps a Go [ErrorHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [GTBulkDataServiceXPCProxy.DownloadDataCompletionHandler]
//   - [GTBulkDataServiceXPCProxy.DownloadDataUsingTransferOptionsCompletionHandler]
//   - [GTBulkDataServiceXPCProxy.UploadDataCompletionHandler]
//   - [GTBulkDataServiceXPCProxy.UploadDataUsingTransferOptionsCompletionHandler]
//   - [GTCaptureRequestBatch.SetCompletionHandler]
//   - [GTDebugService.LoadTraceProgressHandlerCompletionHandler]
//   - [GTDebugServiceXPCProxy.FetchCompletionHandler]
//   - [GTDebugServiceXPCProxy.LoadTraceProgressHandlerCompletionHandler]
//   - [GTDisplayServiceXPCProxy.ShowCompletionHandler]
//   - [GTDisplayServiceXPCProxy.UpdateCompletionHandler]
//   - [GTFileWriterService.BeginTransferSessionWithFileEntriesBasePathToDeviceOptionsSessionIDCompletionHandler]
//   - [GTFileWriterService.InitiateTransferBasePathFromDeviceOptionsCompletionHandler]
//   - [GTFileWriterService.WriteFileDataSessionIDCompletionHandler]
//   - [GTFileWriterServiceXPCProxy.BeginTransferSessionWithFileEntriesBasePathToDeviceOptionsSessionIDCompletionHandler]
//   - [GTFileWriterServiceXPCProxy.InitiateTransferBasePathFromDeviceOptionsCompletionHandler]
//   - [GTFileWriterServiceXPCProxy.StartTransferBasePathFromDeviceOptionsCompletionHandler]
//   - [GTFileWriterServiceXPCProxy.StartTransferBasePathFromDeviceToDirectoryOptionsCompletionHandler]
//   - [GTFileWriterServiceXPCProxy.WriteFileDataSessionIDCompletionHandler]
//   - [GTFileWriterSession.WriteFileDataCompletionHandler]
//   - [GTFileWriterSessionCompressed.WriteFileDataCompletionHandler]
//   - [GTFileWriterSessionUncompressed.WriteFileDataCompletionHandler]
//   - [GTLaunchServiceXPCProxy.ProcessStateForServiceCompletionHandler]
//   - [GTLaunchServiceXPCProxy.SymbolicatorForServiceCompletionHandler]
//   - [GTLoopbackServiceXPCProxy.EchoCompletionHandler]
//   - [GTMLReplayFetchDeviceCapabilities.SetCompletionHandler]
//   - [GTMLReplayFetchInputs.SetCompletionHandler]
//   - [GTMLReplayFetchIntermediates.SetCompletionHandler]
//   - [GTMLReplayFetchModelInfo.SetCompletionHandler]
//   - [GTMLReplayFetchViewerGraph.SetCompletionHandler]
//   - [GTMLReplayLoadCapture.SetCompletionHandler]
//   - [GTMLReplayLoadInference.SetCompletionHandler]
//   - [GTMLReplayLoadInputs.SetCompletionHandler]
//   - [GTMLReplayLoadModel.SetCompletionHandler]
//   - [GTMLReplayXPCMessage.InitWithRequestCompletionHandlerResponseServiceSelectorName]
//   - [GTMTLCaptureServiceXPCProxy.StartWithDescriptorCompletionHandler]
//   - [GTReplayRequestBatch.SetCompletionHandler]
//   - [GTReplayShaderDebugRequest.SetCompletionHandler]
//   - [GTServiceProvider.WaitForServiceCompletionHandler]
//   - [GTServiceProviderXPCProxy.WaitForServiceCompletionHandler]
//   - [GTTelemetryRequestBatch.SetCompletionHandler]
//   - [GTURLAccessProviderXPCProxy.CopyIdentifierToDeviceCompletionHandler]
//   - [GTURLAccessProviderXPCProxy.CopyIdentifierToDeviceDirectoryCompletionHandler]
//   - [GTURLAccessProviderXPCProxy.SecurityScopedURLFromSandboxIDCompletionHandler]
//   - [GTURLAccessProviderXPCProxy.TransferIdentifierToDeviceCompletionHandler]
func NewErrorBlock(handler ErrorHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, errID objc.ID) {
		handler(foundation.SafeErrorFrom(errID))
	})
	objc.SetNSErrorBlockSignature(block)
	return objc.ID(block), func() { block.Release() }
}

// GTCaptureCompletionStateHandler is the signature for a completion handler block.
//
// Used by:
//   - [GTMTLCaptureService.StartWithDescriptorCompletionHandler]
type GTCaptureCompletionStateHandler = func(*GTCaptureCompletionState)

// NewGTCaptureCompletionStateBlock wraps a Go [GTCaptureCompletionStateHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [GTMTLCaptureService.StartWithDescriptorCompletionHandler]
func NewGTCaptureCompletionStateBlock(handler GTCaptureCompletionStateHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, resultID objc.ID) {
		var result *GTCaptureCompletionState
		if resultID != 0 {
			objc.Send[objc.ID](resultID, objc.Sel("retain"))
			v := GTCaptureCompletionStateFromID(resultID)
			result = &v
		}
		handler(result)
	})
	return objc.ID(block), func() { block.Release() }
}

// GTDebugFetchResponseHandler is the signature for a completion handler block.
//
// Used by:
//   - [GTDebugService.FetchCompletionHandler]
type GTDebugFetchResponseHandler = func(*GTDebugFetchResponse)

// NewGTDebugFetchResponseBlock wraps a Go [GTDebugFetchResponseHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [GTDebugService.FetchCompletionHandler]
func NewGTDebugFetchResponseBlock(handler GTDebugFetchResponseHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, resultID objc.ID) {
		var result *GTDebugFetchResponse
		if resultID != 0 {
			objc.Send[objc.ID](resultID, objc.Sel("retain"))
			v := GTDebugFetchResponseFromID(resultID)
			result = &v
		}
		handler(result)
	})
	return objc.ID(block), func() { block.Release() }
}

// GTDisplayResponseHandler is the signature for a completion handler block.
//
// Used by:
//   - [GTDisplayService.ShowCompletionHandler]
//   - [GTDisplayService.UpdateCompletionHandler]
type GTDisplayResponseHandler = func(*GTDisplayResponse)

// NewGTDisplayResponseBlock wraps a Go [GTDisplayResponseHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [GTDisplayService.ShowCompletionHandler]
//   - [GTDisplayService.UpdateCompletionHandler]
func NewGTDisplayResponseBlock(handler GTDisplayResponseHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, resultID objc.ID) {
		var result *GTDisplayResponse
		if resultID != 0 {
			objc.Send[objc.ID](resultID, objc.Sel("retain"))
			v := GTDisplayResponseFromID(resultID)
			result = &v
		}
		handler(result)
	})
	return objc.ID(block), func() { block.Release() }
}

// GTProcessStateErrorHandler is the signature for a completion handler block.
//
// Used by:
//   - [GTLaunchService.ProcessStateForServiceCompletionHandler]
type GTProcessStateErrorHandler = func(*GTProcessState, error)

// NewGTProcessStateErrorBlock wraps a Go [GTProcessStateErrorHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [GTLaunchService.ProcessStateForServiceCompletionHandler]
func NewGTProcessStateErrorBlock(handler GTProcessStateErrorHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, resultID objc.ID, errID objc.ID) {
		var result *GTProcessState
		if resultID != 0 {
			objc.Send[objc.ID](resultID, objc.Sel("retain"))
			v := GTProcessStateFromID(resultID)
			result = &v
		}
		handler(result, foundation.SafeErrorFrom(errID))
	})
	return objc.ID(block), func() { block.Release() }
}

// OSXPCObjectObjectErrorHandler is the signature for a completion handler block.
//
// Used by:
//   - [GTXPCConnection.SendMessageReplyHandler]
type OSXPCObjectObjectErrorHandler = func(*objectivec.Object, error)

// NewOSXPCObjectObjectErrorBlock wraps a Go [OSXPCObjectObjectErrorHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [GTXPCConnection.SendMessageReplyHandler]
func NewOSXPCObjectObjectErrorBlock(handler OSXPCObjectObjectErrorHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, resultID objc.ID, errID objc.ID) {
		var result *objectivec.Object
		if resultID != 0 {
			objc.Send[objc.ID](resultID, objc.Sel("retain"))
			v := objectivec.ObjectFromID(resultID)
			result = &v
		}
		handler(result, foundation.SafeErrorFrom(errID))
	})
	return objc.ID(block), func() { block.Release() }
}

// OSXPCObjectObjectHandler is the signature for a completion handler block.
//
// Used by:
//   - [GTXPCConnection.ActivateWithMessageHandlerAndErrorHandler]
type OSXPCObjectObjectHandler = func(*objectivec.Object)

// NewOSXPCObjectObjectBlock wraps a Go [OSXPCObjectObjectHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [GTXPCConnection.ActivateWithMessageHandlerAndErrorHandler]
func NewOSXPCObjectObjectBlock(handler OSXPCObjectObjectHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, resultID objc.ID) {
		var result *objectivec.Object
		if resultID != 0 {
			objc.Send[objc.ID](resultID, objc.Sel("retain"))
			v := objectivec.ObjectFromID(resultID)
			result = &v
		}
		handler(result)
	})
	return objc.ID(block), func() { block.Release() }
}

// ObjectHandler handles completion with a primitive value.
//
// Used by:
//   - [GTDebugService.LoadTraceProgressHandlerCompletionHandler]
type ObjectHandler = func(objectivec.IObject)

// NewObjectBlock wraps a Go [ObjectHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [GTDebugService.LoadTraceProgressHandlerCompletionHandler]
func NewObjectBlock(handler ObjectHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, valID objc.ID) {
		var val objectivec.IObject
		if valID != 0 {
			objc.Send[objc.ID](valID, objc.Sel("retain"))
			obj := objectivec.ObjectFromID(valID)
			val = &obj
		}
		handler(val)
	})
	return objc.ID(block), func() { block.Release() }
}

// URLErrorHandler is the signature for a completion handler block.
//
// Used by:
//   - [GTFileWriterService.StartTransferBasePathFromDeviceOptionsCompletionHandler]
//   - [GTFileWriterService.StartTransferBasePathFromDeviceToDirectoryOptionsCompletionHandler]
//   - [GTURLAccessProvider.CopyIdentifierToDeviceCompletionHandler]
//   - [GTURLAccessProvider.CopyIdentifierToDeviceDirectoryCompletionHandler]
type URLErrorHandler = func(*foundation.NSURL, error)

// NewURLErrorBlock wraps a Go [URLErrorHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [GTFileWriterService.StartTransferBasePathFromDeviceOptionsCompletionHandler]
//   - [GTFileWriterService.StartTransferBasePathFromDeviceToDirectoryOptionsCompletionHandler]
//   - [GTURLAccessProvider.CopyIdentifierToDeviceCompletionHandler]
//   - [GTURLAccessProvider.CopyIdentifierToDeviceDirectoryCompletionHandler]
func NewURLErrorBlock(handler URLErrorHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, resultID objc.ID, errID objc.ID) {
		var result *foundation.NSURL
		if resultID != 0 {
			objc.Send[objc.ID](resultID, objc.Sel("retain"))
			v := foundation.NSURLFromID(resultID)
			result = &v
		}
		handler(result, foundation.SafeErrorFrom(errID))
	})
	return objc.ID(block), func() { block.Release() }
}

// URLHandler is the signature for a completion handler block.
//
// Used by:
//   - [GTURLAccessProvider.SecurityScopedURLFromSandboxIDCompletionHandler]
//   - [GTURLAccessProvider.TransferIdentifierToDeviceCompletionHandler]
type URLHandler = func(*foundation.NSURL)

// NewURLBlock wraps a Go [URLHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [GTURLAccessProvider.SecurityScopedURLFromSandboxIDCompletionHandler]
//   - [GTURLAccessProvider.TransferIdentifierToDeviceCompletionHandler]
func NewURLBlock(handler URLHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, resultID objc.ID) {
		var result *foundation.NSURL
		if resultID != 0 {
			objc.Send[objc.ID](resultID, objc.Sel("retain"))
			v := foundation.NSURLFromID(resultID)
			result = &v
		}
		handler(result)
	})
	return objc.ID(block), func() { block.Release() }
}

// VoidHandler is the signature for a completion handler block.
//
// Used by:
//   - [GTBulkDataReplyStream.InitWithCallback]
//   - [GTBulkDataServiceXPCProxy.DownloadDataUsingTransferOptionsChunkHandler]
//   - [GTErrorReportServiceXPCProxy.FetchRejectedConnections]
//   - [GTLocalXPCConnection.ActivateWithMessageHandlerAndErrorHandler]
//   - [GTLocalXPCConnection.SendMessageReplyHandler]
//   - [GTLoopbackReplyStream.InitWithCallback]
//   - [GTLoopbackServiceXPCProxy.EchoRepeatCallbackComplete]
//   - [GTLoopbackServiceXPCProxy.EchoRepeatCallback]
//   - [GTMLReplayFetchIntermediates.SetIntermediateHandler]
//   - [GTMLReplayIntermediateStreamDispatcher.InitWithHandler]
//   - [GTMLReplayXPCMessage.SendWithReplyStreamIdRawReplyHandler]
//   - [GTRelayedXPCConnection.ActivateWithMessageHandlerAndErrorHandler]
//   - [GTRelayedXPCConnection.SendMessageReplyHandler]
//   - [GTReplayADSReplyStream.InitWithCallbackBulkDataProxyAndToken]
//   - [GTReplayProfileReplyStream.InitWithCallbackBulkDataProxyAndToken]
//   - [GTReplayProfileRequest.SetStreamHandler]
//   - [GTReplayRaytraceRequest.SetStreamHandler]
//   - [GTServiceConnection.ActivateWithMessageHandlerAndErrorHandler]
//   - [GTServiceConnection.SendMessageReplyHandler]
//   - [GTServiceConnection.SendMessageWithReplyStreamIdReplyHandler]
type VoidHandler = func()

// NewVoidBlock wraps a Go [VoidHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [GTBulkDataReplyStream.InitWithCallback]
//   - [GTBulkDataServiceXPCProxy.DownloadDataUsingTransferOptionsChunkHandler]
//   - [GTErrorReportServiceXPCProxy.FetchRejectedConnections]
//   - [GTLocalXPCConnection.ActivateWithMessageHandlerAndErrorHandler]
//   - [GTLocalXPCConnection.SendMessageReplyHandler]
//   - [GTLoopbackReplyStream.InitWithCallback]
//   - [GTLoopbackServiceXPCProxy.EchoRepeatCallbackComplete]
//   - [GTLoopbackServiceXPCProxy.EchoRepeatCallback]
//   - [GTMLReplayFetchIntermediates.SetIntermediateHandler]
//   - [GTMLReplayIntermediateStreamDispatcher.InitWithHandler]
//   - [GTMLReplayXPCMessage.SendWithReplyStreamIdRawReplyHandler]
//   - [GTRelayedXPCConnection.ActivateWithMessageHandlerAndErrorHandler]
//   - [GTRelayedXPCConnection.SendMessageReplyHandler]
//   - [GTReplayADSReplyStream.InitWithCallbackBulkDataProxyAndToken]
//   - [GTReplayProfileReplyStream.InitWithCallbackBulkDataProxyAndToken]
//   - [GTReplayProfileRequest.SetStreamHandler]
//   - [GTReplayRaytraceRequest.SetStreamHandler]
//   - [GTServiceConnection.ActivateWithMessageHandlerAndErrorHandler]
//   - [GTServiceConnection.SendMessageReplyHandler]
//   - [GTServiceConnection.SendMessageWithReplyStreamIdReplyHandler]
func NewVoidBlock(handler VoidHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block) {
		handler()
	})
	return objc.ID(block), func() { block.Release() }
}
