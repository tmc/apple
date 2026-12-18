//go:build darwin

package naturallanguage_test

import (
	"testing"

	"github.com/tmc/apple/coreml"
	"github.com/tmc/apple/naturallanguage"
)

type customMLModel struct {
	coreml.MLModel
}

var (
	_ naturallanguage.MLModelInput = nil
	_ naturallanguage.MLModelInput = (*coreml.MLModel)(nil)
	_ naturallanguage.MLModelInput = coreml.MLModel{}
	_ naturallanguage.MLModelInput = customMLModel{}
	_ naturallanguage.MLModelInput = (*customMLModel)(nil)
)

func TestMLModelInputCallersCompile(t *testing.T) {
	// Compile-only verification of nil, typed-nil, concrete, and subclass callers.
	_ = func(m coreml.MLModel, ptr *coreml.MLModel, sub customMLModel) {
		var typedNil *coreml.MLModel
		_, _ = naturallanguage.NewNLModelWithMLModelError(nil)
		_, _ = naturallanguage.NewNLModelWithMLModelError(typedNil)
		_, _ = naturallanguage.NewNLModelWithMLModelError(m)
		_, _ = naturallanguage.NewNLModelWithMLModelError(ptr)
		_, _ = naturallanguage.NewNLModelWithMLModelError(sub)

		_, _ = naturallanguage.NewModelWithMLModelError(nil)
		_, _ = naturallanguage.NewModelWithMLModelError(typedNil)
		_, _ = naturallanguage.NewModelWithMLModelError(m)
		_, _ = naturallanguage.NewModelWithMLModelError(ptr)
		_, _ = naturallanguage.NewModelWithMLModelError(sub)
	}
}
