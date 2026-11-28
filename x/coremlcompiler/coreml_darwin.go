//go:build darwin

package coremlcompiler

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"text/scanner"
	"unsafe"

	"github.com/tmc/apple/coreml"
	"github.com/tmc/apple/foundation"
)

// MultiArrayDataType is the CoreML multi-array element data type.
type MultiArrayDataType = coreml.MLMultiArrayDataType

// CompileMLModelAtURL uses [MLModel compileModelAtURL:error:] to compile a
// .mlpackage or .mlmodel to a .mlmodelc directory. Returns the path to the
// compiled model in a temporary location chosen by CoreML.
func CompileMLModelAtURL(sourcePath string) (string, error) {
	sourceURL := foundation.NewURLFileURLWithPath(sourcePath)
	resultURL, err := coreml.GetMLModelClass().CompileModelAtURL(context.Background(), sourceURL)
	if err != nil {
		return "", fmt.Errorf("coreml compile: %w", err)
	}
	return resultURL.Path(), nil
}

// CoreMLModel wraps a loaded MLModel for inference.
type CoreMLModel struct {
	model coreml.MLModel
}

// LoadCoreMLModel loads a compiled .mlmodelc from disk using
// [MLModel modelWithContentsOfURL:error:].
func LoadCoreMLModel(modelcPath string) (*CoreMLModel, error) {
	if err := checkLoadable(modelcPath); err != nil {
		return nil, fmt.Errorf("coreml: load model: %w", err)
	}
	url := foundation.NewURLFileURLWithPath(modelcPath)
	model, err := coreml.NewMLModelWithContentsOfURLError(url)
	if err != nil {
		return nil, fmt.Errorf("coreml: load model: %w", err)
	}
	model.Retain()
	return &CoreMLModel{model: model}, nil
}

// checkLoadable screens the compiled MIL for the measured macOS 27 crash:
// constexpr_affine_dequantize with parameters in its input list. This older
// operation takes attributes even in an iOS18 program; newer constexpr
// operations can legitimately take inputs.
func checkLoadable(modelcPath string) error {
	mil, err := os.ReadFile(filepath.Join(modelcPath, "model.mil"))
	if errors.Is(err, fs.ErrNotExist) {
		// Neural-network bundles need not contain a MIL architecture file.
		return nil
	}
	if err != nil {
		return fmt.Errorf("read model.mil: %w", err)
	}
	// Tokenize to avoid matching operation spellings in strings or comments.
	// This is a check for one unsupported construct, not MIL validation.
	var s scanner.Scanner
	s.Init(bytes.NewReader(mil))
	s.Mode = scanner.ScanIdents | scanner.ScanStrings | scanner.ScanComments | scanner.SkipComments
	var scanErr error
	s.Error = func(s *scanner.Scanner, msg string) {
		if scanErr == nil {
			scanErr = fmt.Errorf("scan model.mil at %s: %s", s.Position, msg)
		}
	}
	state := 0
	for tok := s.Scan(); tok != scanner.EOF; tok = s.Scan() {
		switch {
		case tok == '=':
			state = 1
		case state == 1 && tok == scanner.Ident && s.TokenText() == "constexpr_affine_dequantize":
			state = 2
		case state == 2 && tok == '(':
			state = 3
		case state == 3:
			if tok != ')' {
				return fmt.Errorf("constexpr_affine_dequantize takes attributes, not runtime inputs")
			}
			state = 0
		default:
			state = 0
		}
	}
	return scanErr
}

// Predict runs inference with the given named inputs and returns the
// named output feature's MLMultiArray data pointer and shape.
func (m *CoreMLModel) Predict(inputs []PredictInput, outputName string) (*PredictOutput, error) {
	if m == nil || m.model.ID == 0 {
		return nil, errors.New("coreml: model is closed")
	}

	dict := foundation.NewNSMutableDictionary()
	defer dict.Release()

	for _, inp := range inputs {
		shape := intsToNSNumbers(inp.Shape)
		defer releaseNSNumbers(shape)
		strides := intsToNSNumbers(inp.Strides)
		defer releaseNSNumbers(strides)

		// Pass a non-nil no-op deallocator because the generated binding wraps
		// the callback in an ObjC block unconditionally; a nil func would panic
		// when MLMultiArray is deallocated.
		multiArr, err := coreml.GetMLMultiArrayClass().Alloc().InitWithDataPointerShapeDataTypeStridesDeallocatorError(
			inp.Data, shape, inp.DType, strides, func(unsafe.Pointer) {},
		)
		if err != nil {
			return nil, fmt.Errorf("coreml: create MLMultiArray for %s: %w", inp.Name, err)
		}
		defer multiArr.Release()

		fv := coreml.NewMLFeatureValueWithMultiArray(multiArr)
		key := foundation.NewStringWithString(inp.Name)
		defer key.Release()
		dict.SetObjectForKey(fv, key)
	}

	provider, err := coreml.NewMLDictionaryFeatureProviderWithDictionaryError(dict)
	if err != nil {
		return nil, fmt.Errorf("coreml: create feature provider: %w", err)
	}
	defer provider.Release()

	result, err := m.model.PredictionFromFeaturesError(provider)
	if err != nil {
		return nil, fmt.Errorf("coreml: prediction failed: %w", err)
	}

	outFV := result.FeatureValueForName(outputName)
	if outFV == nil || outFV.GetID() == 0 {
		return nil, fmt.Errorf("coreml: output %q not found", outputName)
	}

	// Convert IMLFeatureValue → concrete MLFeatureValue to access MultiArrayValue.
	fv := coreml.MLFeatureValueFromID(outFV.GetID())
	ma := fv.MultiArrayValue()
	if ma == nil || ma.GetID() == 0 {
		return nil, fmt.Errorf("coreml: output %q is not a multi-array", outputName)
	}
	outMultiArr := coreml.MLMultiArrayFromID(ma.GetID())
	outShape := nsNumbersToInts(outMultiArr.Shape())

	// Use GetBytesWithHandler (non-deprecated) to copy output data.
	var outBytes []byte
	outMultiArr.GetBytesWithHandler(func(ptr unsafe.Pointer, size int) {
		outBytes = make([]byte, size)
		copy(outBytes, unsafe.Slice((*byte)(ptr), size))
	})

	return &PredictOutput{
		Bytes: outBytes,
		Shape: outShape,
		DType: outMultiArr.DataType(),
	}, nil
}

// Close releases the CoreML model reference. It is safe to call more than once.
func (m *CoreMLModel) Close() {
	if m == nil || m.model.ID == 0 {
		return
	}
	m.model.Release()
	m.model = coreml.MLModel{}
}

func releaseNSNumbers(nums []foundation.NSNumber) {
	for _, n := range nums {
		n.Release()
	}
}

func intsToNSNumbers(vals []int) []foundation.NSNumber {
	nums := make([]foundation.NSNumber, len(vals))
	for i, v := range vals {
		nums[i] = foundation.NewNumberWithInteger(v)
	}
	return nums
}

func nsNumbersToInts(nums []foundation.NSNumber) []int {
	vals := make([]int, len(nums))
	for i, n := range nums {
		vals[i] = n.IntegerValue()
	}
	return vals
}
