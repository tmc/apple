//go:build darwin

// Command coreml-inspect loads a CoreML model and prints its description as JSON.
//
// It accepts both compiled (.mlmodelc) and uncompiled (.mlmodel, .mlpackage) model files.
// Uncompiled models are compiled on the fly before loading.
//
// Usage:
//
//	coreml-inspect <path-to-model>
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/tmc/apple/coreml"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objectivec"
)

func init() {
	runtime.LockOSThread()
}

type featureInfo struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Optional bool   `json:"optional"`
	// MultiArray constraint details, if applicable.
	Shape    []int  `json:"shape,omitempty"`
	DataType string `json:"data_type,omitempty"`
	// Image constraint details, if applicable.
	PixelsWide  int    `json:"pixels_wide,omitempty"`
	PixelsHigh  int    `json:"pixels_high,omitempty"`
	PixelFormat string `json:"pixel_format,omitempty"`
}

type modelInfo struct {
	Path                   string            `json:"path"`
	Inputs                 []featureInfo     `json:"inputs"`
	Outputs                []featureInfo     `json:"outputs"`
	PredictedFeatureName   string            `json:"predicted_feature_name,omitempty"`
	PredictedProbabilities string            `json:"predicted_probabilities_name,omitempty"`
	IsUpdatable            bool              `json:"is_updatable"`
	Metadata               map[string]string `json:"metadata,omitempty"`
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "usage: coreml-inspect <model-path>\n")
		os.Exit(1)
	}
	if err := run(os.Args[1]); err != nil {
		fmt.Fprintf(os.Stderr, "coreml-inspect: %v\n", err)
		os.Exit(1)
	}
}

func run(modelPath string) error {
	absPath, err := filepath.Abs(modelPath)
	if err != nil {
		return fmt.Errorf("resolve path: %w", err)
	}

	url := foundation.NewURLFileURLWithPath(absPath)

	// If the model is uncompiled (.mlmodel or .mlpackage), compile it first.
	if strings.HasSuffix(absPath, ".mlmodel") || strings.HasSuffix(absPath, ".mlpackage") {
		compiledURL, err := coreml.GetMLModelClass().CompileModelAtURL(context.Background(), url)
		if err != nil {
			return fmt.Errorf("compile model: %w", err)
		}
		url = *compiledURL
	}

	model, err := coreml.NewMLModelWithContentsOfURLError(url)
	if err != nil {
		return fmt.Errorf("load model: %w", err)
	}

	desc, ok := model.ModelDescription().(coreml.MLModelDescription)
	if !ok || desc.ID == 0 {
		return fmt.Errorf("unexpected model description type %T", model.ModelDescription())
	}

	info := modelInfo{
		Path:                   absPath,
		PredictedFeatureName:   desc.PredictedFeatureName(),
		PredictedProbabilities: desc.PredictedProbabilitiesName(),
		IsUpdatable:            desc.IsUpdatable(),
	}

	inputDict, ok := desc.InputDescriptionsByName().(foundation.NSDictionary)
	if !ok {
		return fmt.Errorf("unexpected input descriptions type %T", desc.InputDescriptionsByName())
	}
	outputDict, ok := desc.OutputDescriptionsByName().(foundation.NSDictionary)
	if !ok {
		return fmt.Errorf("unexpected output descriptions type %T", desc.OutputDescriptionsByName())
	}
	metaDict, ok := desc.Metadata().(foundation.NSDictionary)
	if !ok {
		return fmt.Errorf("unexpected metadata type %T", desc.Metadata())
	}

	info.Inputs, err = describeFeatures(inputDict)
	if err != nil {
		return fmt.Errorf("describe inputs: %w", err)
	}
	info.Outputs, err = describeFeatures(outputDict)
	if err != nil {
		return fmt.Errorf("describe outputs: %w", err)
	}
	info.Metadata = extractMetadata(metaDict)

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(info)
}

func describeFeatures(dict foundation.NSDictionary) ([]featureInfo, error) {
	if dict.ID == 0 {
		return nil, nil
	}
	keys := dict.AllKeys()
	features := make([]featureInfo, 0, len(keys))
	for _, k := range keys {
		name := foundation.NSStringFromID(k.GetID()).String()
		val := dict.ObjectForKey(k)
		fd := coreml.MLFeatureDescriptionFromID(val.GetID())

		fi := featureInfo{
			Name:     name,
			Type:     featureTypeName(fd.Type()),
			Optional: fd.IsOptional(),
		}

		switch fd.Type() {
		case coreml.MLFeatureTypeMultiArray:
			c, ok := fd.MultiArrayConstraint().(coreml.MLMultiArrayConstraint)
			if !ok {
				return nil, fmt.Errorf("feature %q: unexpected multi-array constraint type %T", name, fd.MultiArrayConstraint())
			}
			if c.ID != 0 {
				for _, n := range c.Shape() {
					fi.Shape = append(fi.Shape, int(n.IntValue()))
				}
				fi.DataType = c.DataType().String()
			}
		case coreml.MLFeatureTypeImage:
			c, ok := fd.ImageConstraint().(coreml.MLImageConstraint)
			if !ok {
				return nil, fmt.Errorf("feature %q: unexpected image constraint type %T", name, fd.ImageConstraint())
			}
			if c.ID != 0 {
				fi.PixelsWide = c.PixelsWide()
				fi.PixelsHigh = c.PixelsHigh()
				fi.PixelFormat = fmt.Sprintf("0x%x", c.PixelFormatType())
			}
		}

		features = append(features, fi)
	}
	return features, nil
}

func extractMetadata(dict foundation.NSDictionary) map[string]string {
	if dict.ID == 0 || dict.Count() == 0 {
		return nil
	}
	m := make(map[string]string)
	for _, k := range dict.AllKeys() {
		key := foundation.NSStringFromID(k.GetID()).String()
		val := dict.ObjectForKey(k)
		m[key] = objectivec.ObjectFromID(val.GetID()).Description()
	}
	return m
}

func featureTypeName(t coreml.MLFeatureType) string {
	switch t {
	case coreml.MLFeatureTypeInt64:
		return "Int64"
	case coreml.MLFeatureTypeDouble:
		return "Double"
	case coreml.MLFeatureTypeString:
		return "String"
	case coreml.MLFeatureTypeImage:
		return "Image"
	case coreml.MLFeatureTypeMultiArray:
		return "MultiArray"
	case coreml.MLFeatureTypeDictionary:
		return "Dictionary"
	case coreml.MLFeatureTypeSequence:
		return "Sequence"
	case coreml.MLFeatureTypeState:
		return "State"
	default:
		return fmt.Sprintf("Unknown(%d)", t)
	}
}
