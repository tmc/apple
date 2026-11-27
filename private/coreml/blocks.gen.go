// Code generated from Apple documentation. DO NOT EDIT.

package coreml

import (
	"unsafe"

	publicapi "github.com/tmc/apple/coreml"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// ErrorHandler is the signature for a completion handler block.
//
// Used by:
//   - [CoreMLMLOdieEngine.SubmitPredictionRequestCompletionHandler]
//   - [MLDelegateModel.PrepareWithCompletionHandler]
//   - [MLDelegateModel.SubmitPredictionRequestCompletionHandler]
//   - [MLDelegateModel._predictionFromFeaturesUsingStateOptionsCompletionHandler]
//   - [MLDelegateModel._schedulePredictionRequestCompletionHandler]
//   - [MLDelegateModel._submitPredictionRequestCompletionHandler]
//   - [MLE5Engine.SubmitPredictionRequestCompletionHandler]
//   - [MLE5Engine._predictionFromFeaturesOptionsCompletionHandler]
//   - [MLE5ExecutionStream.SubmitWithCompletionHandler]
//   - [MLGenericPredictionRequest.SubmitWithCompletionHandler]
//   - [MLModel.PrepareWithCompletionHandler]
//   - [MLModel.SubmitPredictionRequestCompletionHandler]
//   - [MLModelAsset.ModelStructureWithCompletionHandler]
//   - [MLModelAssetDescriptionVendor.FunctionNamesWithCompletionHandler]
//   - [MLModelAssetDescriptionVendor.ModelDescriptionOfFunctionNamedCompletionHandler]
//   - [MLModelAssetDescriptionVendor.ModelDescriptionWithCompletionHandler]
//   - [MLModelAssetDescriptionVendor._modelAssetDescriptionWithCompletionHandler]
//   - [MLModelAssetModelStructureVendor.ModelStructureWithCompletionHandler]
//   - [MLModelAssetModelStructureVendor._modelStructureWithCompletionHandler]
//   - [MLModelAssetModelVendor.ModelWithConfigurationCompletionHandler]
//   - [MLModelAssetResourceFactory.ModelAssetDescriptionWithCompletionHandler]
//   - [MLModelAssetResourceFactory.ModelStructureWithCompletionHandler]
//   - [MLModelAssetResourceFactory.ModelWithConfigurationCompletionHandler]
//   - [MLModelCollection.BeginAccessingModelCollectionWithIdentifierCompletionHandler]
//   - [MLModelCollection.EndAccessingModelCollectionWithIdentifierCompletionHandler]
//   - [MLModelEngine.SubmitPredictionRequestCompletionHandler]
//   - [MLPendingPrediction.InitWithPredictionRequestCompletionHandler]
//   - [MLPipelineClassifier.ClassifyOptionsCompletionHandler]
//   - [MLUpdateProgressHandlers.SetCompletionHandler]
type ErrorHandler = func(error)

// SPI: undocumented; may change or disappear between OS releases.
//
// NewErrorBlock wraps a Go [ErrorHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [CoreMLMLOdieEngine.SubmitPredictionRequestCompletionHandler]
//   - [MLDelegateModel.PrepareWithCompletionHandler]
//   - [MLDelegateModel.SubmitPredictionRequestCompletionHandler]
//   - [MLDelegateModel._predictionFromFeaturesUsingStateOptionsCompletionHandler]
//   - [MLDelegateModel._schedulePredictionRequestCompletionHandler]
//   - [MLDelegateModel._submitPredictionRequestCompletionHandler]
//   - [MLE5Engine.SubmitPredictionRequestCompletionHandler]
//   - [MLE5Engine._predictionFromFeaturesOptionsCompletionHandler]
//   - [MLE5ExecutionStream.SubmitWithCompletionHandler]
//   - [MLGenericPredictionRequest.SubmitWithCompletionHandler]
//   - [MLModel.PrepareWithCompletionHandler]
//   - [MLModel.SubmitPredictionRequestCompletionHandler]
//   - [MLModelAsset.ModelStructureWithCompletionHandler]
//   - [MLModelAssetDescriptionVendor.FunctionNamesWithCompletionHandler]
//   - [MLModelAssetDescriptionVendor.ModelDescriptionOfFunctionNamedCompletionHandler]
//   - [MLModelAssetDescriptionVendor.ModelDescriptionWithCompletionHandler]
//   - [MLModelAssetDescriptionVendor._modelAssetDescriptionWithCompletionHandler]
//   - [MLModelAssetModelStructureVendor.ModelStructureWithCompletionHandler]
//   - [MLModelAssetModelStructureVendor._modelStructureWithCompletionHandler]
//   - [MLModelAssetModelVendor.ModelWithConfigurationCompletionHandler]
//   - [MLModelAssetResourceFactory.ModelAssetDescriptionWithCompletionHandler]
//   - [MLModelAssetResourceFactory.ModelStructureWithCompletionHandler]
//   - [MLModelAssetResourceFactory.ModelWithConfigurationCompletionHandler]
//   - [MLModelCollection.BeginAccessingModelCollectionWithIdentifierCompletionHandler]
//   - [MLModelCollection.EndAccessingModelCollectionWithIdentifierCompletionHandler]
//   - [MLModelEngine.SubmitPredictionRequestCompletionHandler]
//   - [MLPendingPrediction.InitWithPredictionRequestCompletionHandler]
//   - [MLPipelineClassifier.ClassifyOptionsCompletionHandler]
//   - [MLUpdateProgressHandlers.SetCompletionHandler]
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

// MLClassifierResultErrorHandler is the signature for a completion handler block.
//
// Used by:
//   - [MLAsyncClassifier.ClassifyOptionsCompletionHandler]
type MLClassifierResultErrorHandler = func(*MLClassifierResult, error)

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLClassifierResultErrorBlock wraps a Go [MLClassifierResultErrorHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [MLAsyncClassifier.ClassifyOptionsCompletionHandler]
func NewMLClassifierResultErrorBlock(handler MLClassifierResultErrorHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, resultID objc.ID, errID objc.ID) {
		var result *MLClassifierResult
		if resultID != 0 {
			objc.Send[objc.ID](resultID, objc.Sel("retain"))
			v := MLClassifierResultFromID(resultID)
			result = &v
		}
		handler(result, foundation.SafeErrorFrom(errID))
	})
	return objc.ID(block), func() { block.Release() }
}

// MLFeatureProviderErrorHandler is the signature for a completion handler block.
//
// Used by:
//   - [MLModeling.SubmitPredictionRequestCompletionHandler]
//   - [MLPredictionRequest.SubmitWithCompletionHandler]
type MLFeatureProviderErrorHandler = func(*unsafe.Pointer, error)

// MLFeatureValueErrorHandler is the signature for a completion handler block.
//
// Used by:
//   - [CoreMLModelSecurityServiceToClientProtocol.ClientFeatureValueForNameUniqueKeyForProviderWithReply]
type MLFeatureValueErrorHandler = func(*publicapi.MLFeatureValue, error)

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLFeatureValueErrorBlock wraps a Go [MLFeatureValueErrorHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [CoreMLModelSecurityServiceToClientProtocol.ClientFeatureValueForNameUniqueKeyForProviderWithReply]
func NewMLFeatureValueErrorBlock(handler MLFeatureValueErrorHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block, resultID objc.ID, errID objc.ID) {
		var result *publicapi.MLFeatureValue
		if resultID != 0 {
			objc.Send[objc.ID](resultID, objc.Sel("retain"))
			v := publicapi.MLFeatureValueFromID(resultID)
			result = &v
		}
		handler(result, foundation.SafeErrorFrom(errID))
	})
	return objc.ID(block), func() { block.Release() }
}

// SetErrorHandler is the signature for a completion handler block.
//
// Used by:
//   - [CoreMLModelSecurityServiceToClientProtocol.ClientFeatureNamesWithReply]
type SetErrorHandler = func(*foundation.INSSet, error)

// VoidHandler is the signature for a completion handler block.
//
// Used by:
//   - [CoreMLModelSecurityServiceToClient.ClientFeatureNamesWithReply]
//   - [CoreMLModelSecurityServiceToClient.ClientFeatureValueForNameUniqueKeyForProviderWithReply]
//   - [MLAppleAudioFeatureExtractor.NewStateForFeatureNamedInitializerBlock]
//   - [MLAppleGazetteer.NewStateForFeatureNamedInitializerBlock]
//   - [MLAppleImageFeatureExtractor.NewStateForFeatureNamedInitializerBlock]
//   - [MLAppleSoundAnalysisPreprocessing.NewStateForFeatureNamedInitializerBlock]
//   - [MLAppleTextClassifier.NewStateForFeatureNamedInitializerBlock]
//   - [MLAppleWordEmbedding.NewStateForFeatureNamedInitializerBlock]
//   - [MLAppleWordTagger.NewStateForFeatureNamedInitializerBlock]
//   - [MLArrayFeatureExtractor.NewStateForFeatureNamedInitializerBlock]
//   - [MLClassConfidenceThresholding.NewStateForFeatureNamedInitializerBlock]
//   - [MLCustomModelWrapper.NewStateForFeatureNamedInitializerBlock]
//   - [MLDelegateModel.NewStateForFeatureNamedInitializerBlock]
//   - [MLDelegateUpdatableModel.NewStateForFeatureNamedInitializerBlock]
//   - [MLE5ProgramLibraryOnDeviceAOTCompilationImpl.InitWithIRProgramContainerConfigurationDeallocator]
//   - [MLE5ProgramLibraryOnDeviceAOTCompilationImpl.InitWithMILTextAtURLIrProgramDeallocatorContainerConfiguration]
//   - [MLIdentity.NewStateForFeatureNamedInitializerBlock]
//   - [MLItemSimilarityRecommender.NewStateForFeatureNamedInitializerBlock]
//   - [MLKNearestNeighborsClassifier.NewStateForFeatureNamedInitializerBlock]
//   - [MLLinkedModel.NewStateForFeatureNamedInitializerBlock]
//   - [MLLocalOutlierFactor.NewStateForFeatureNamedInitializerBlock]
//   - [MLMetalDeviceObserver.CopyAllMTLDevicesWithHandlerDeviceObserver]
//   - [MLMetalDeviceObserver.StartObservingWithBlockDeviceObserver]
//   - [MLModel.NewStateForFeatureNamedInitializerBlock]
//   - [MLModel.PredictionsFromSubbatchingBatchMaxSubbatchLengthPredictionBlockOptionsError]
//   - [MLModelCollection._downloadWithProgress]
//   - [MLMultiArray.GetContiguousFirstMajorFloat32BufferWithHandler]
//   - [MLMultiArray.InitWithBytesNoCopyShapeDataTypeStridesDeallocatorMutableShapedBufferProviderError]
//   - [MLMultiArray.InitWithBytesNoCopyShapeDataTypeStridesMutableShapedBufferProvider]
//   - [MLMultiArray.InitWithMultiArrayBufferMutableShapedBufferProvider]
//   - [MLMultiArray.InitWithPixelBufferShapeStridesMutableShapedBufferProvider]
//   - [MLMultiArrayView.InitWithBytesNoCopyShapeDataTypeStridesDeallocatorMutableShapedBufferProviderError]
//   - [MLMultiArrayView.InitWithBytesNoCopyShapeDataTypeStridesMutableShapedBufferProvider]
//   - [MLMultiArrayView.InitWithMultiArrayBufferMutableShapedBufferProvider]
//   - [MLMultiArrayView.InitWithPixelBufferShapeStridesMutableShapedBufferProvider]
//   - [MLNeuralNetworkCompiler.NewStateForFeatureNamedInitializerBlock]
//   - [MLSecureModel.NewStateForFeatureNamedInitializerBlock]
//   - [MLState.GetMultiArrayWithHandler]
//   - [MLState.InternalGetMultiArrayWithHandler]
//   - [MLUpdateProgressHandlers.SetProgressHandler]
//   - [MLWrappedModel.NewStateForFeatureNamedInitializerBlock]
//   - [MLWritableWrappedModel.NewStateForFeatureNamedInitializerBlock]
type VoidHandler = func()

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVoidBlock wraps a Go [VoidHandler] as an Objective-C block.
// The caller must defer the returned cleanup function.
//
// Used by:
//   - [CoreMLModelSecurityServiceToClient.ClientFeatureNamesWithReply]
//   - [CoreMLModelSecurityServiceToClient.ClientFeatureValueForNameUniqueKeyForProviderWithReply]
//   - [MLAppleAudioFeatureExtractor.NewStateForFeatureNamedInitializerBlock]
//   - [MLAppleGazetteer.NewStateForFeatureNamedInitializerBlock]
//   - [MLAppleImageFeatureExtractor.NewStateForFeatureNamedInitializerBlock]
//   - [MLAppleSoundAnalysisPreprocessing.NewStateForFeatureNamedInitializerBlock]
//   - [MLAppleTextClassifier.NewStateForFeatureNamedInitializerBlock]
//   - [MLAppleWordEmbedding.NewStateForFeatureNamedInitializerBlock]
//   - [MLAppleWordTagger.NewStateForFeatureNamedInitializerBlock]
//   - [MLArrayFeatureExtractor.NewStateForFeatureNamedInitializerBlock]
//   - [MLClassConfidenceThresholding.NewStateForFeatureNamedInitializerBlock]
//   - [MLCustomModelWrapper.NewStateForFeatureNamedInitializerBlock]
//   - [MLDelegateModel.NewStateForFeatureNamedInitializerBlock]
//   - [MLDelegateUpdatableModel.NewStateForFeatureNamedInitializerBlock]
//   - [MLE5ProgramLibraryOnDeviceAOTCompilationImpl.InitWithIRProgramContainerConfigurationDeallocator]
//   - [MLE5ProgramLibraryOnDeviceAOTCompilationImpl.InitWithMILTextAtURLIrProgramDeallocatorContainerConfiguration]
//   - [MLIdentity.NewStateForFeatureNamedInitializerBlock]
//   - [MLItemSimilarityRecommender.NewStateForFeatureNamedInitializerBlock]
//   - [MLKNearestNeighborsClassifier.NewStateForFeatureNamedInitializerBlock]
//   - [MLLinkedModel.NewStateForFeatureNamedInitializerBlock]
//   - [MLLocalOutlierFactor.NewStateForFeatureNamedInitializerBlock]
//   - [MLMetalDeviceObserver.CopyAllMTLDevicesWithHandlerDeviceObserver]
//   - [MLMetalDeviceObserver.StartObservingWithBlockDeviceObserver]
//   - [MLModel.NewStateForFeatureNamedInitializerBlock]
//   - [MLModel.PredictionsFromSubbatchingBatchMaxSubbatchLengthPredictionBlockOptionsError]
//   - [MLModelCollection._downloadWithProgress]
//   - [MLMultiArray.GetContiguousFirstMajorFloat32BufferWithHandler]
//   - [MLMultiArray.InitWithBytesNoCopyShapeDataTypeStridesDeallocatorMutableShapedBufferProviderError]
//   - [MLMultiArray.InitWithBytesNoCopyShapeDataTypeStridesMutableShapedBufferProvider]
//   - [MLMultiArray.InitWithMultiArrayBufferMutableShapedBufferProvider]
//   - [MLMultiArray.InitWithPixelBufferShapeStridesMutableShapedBufferProvider]
//   - [MLMultiArrayView.InitWithBytesNoCopyShapeDataTypeStridesDeallocatorMutableShapedBufferProviderError]
//   - [MLMultiArrayView.InitWithBytesNoCopyShapeDataTypeStridesMutableShapedBufferProvider]
//   - [MLMultiArrayView.InitWithMultiArrayBufferMutableShapedBufferProvider]
//   - [MLMultiArrayView.InitWithPixelBufferShapeStridesMutableShapedBufferProvider]
//   - [MLNeuralNetworkCompiler.NewStateForFeatureNamedInitializerBlock]
//   - [MLSecureModel.NewStateForFeatureNamedInitializerBlock]
//   - [MLState.GetMultiArrayWithHandler]
//   - [MLState.InternalGetMultiArrayWithHandler]
//   - [MLUpdateProgressHandlers.SetProgressHandler]
//   - [MLWrappedModel.NewStateForFeatureNamedInitializerBlock]
//   - [MLWritableWrappedModel.NewStateForFeatureNamedInitializerBlock]
func NewVoidBlock(handler VoidHandler) (objc.ID, func()) {
	if handler == nil {
		return 0, func() {}
	}
	block := objc.NewBlock(func(b objc.Block) {
		handler()
	})
	return objc.ID(block), func() { block.Release() }
}
