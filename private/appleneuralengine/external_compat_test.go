//go:build darwin

package appleneuralengine_test

import (
	"testing"

	"github.com/tmc/apple/iosurface"
	"github.com/tmc/apple/private/appleneuralengine"
)

type mockInMemoryModelDescriptor struct {
	appleneuralengine.ANEInMemoryModelDescriptor
	milModel bool
}

func (m mockInMemoryModelDescriptor) IsMILModel() bool {
	return m.milModel
}

type mockModel struct {
	appleneuralengine.ANEModel
	key string
}

func (m mockModel) Key() string {
	return m.key
}

type mockWeight struct {
	appleneuralengine.ANEWeight
	symbol string
}

func (m mockWeight) WeightSymbol() string {
	return m.symbol
}

// Compile-time checks that external mocks embedding concrete ANE wrappers
// satisfy the unfrozen IANE* interfaces and that CreateIOSurfaceWithWidth*
// accepts uint32 arguments.
var (
	_ appleneuralengine.IANEInMemoryModelDescriptor = mockInMemoryModelDescriptor{}
	_ appleneuralengine.IANEInMemoryModelDescriptor = (*mockInMemoryModelDescriptor)(nil)
	_ appleneuralengine.IANEModel                   = mockModel{}
	_ appleneuralengine.IANEModel                   = (*mockModel)(nil)
	_ appleneuralengine.IANEWeight                  = mockWeight{}
	_ appleneuralengine.IANEWeight                  = (*mockWeight)(nil)

	_ = appleneuralengine.IANEInMemoryModelDescriptor.PerFileHashes
	_ = appleneuralengine.IANEModel.NumInputs
	_ = appleneuralengine.IANEModel.ProceduresCount
	_ = appleneuralengine.IANEModel.ExternConstants
	_ = appleneuralengine.IANEWeight.InitWithWeightSymbol

	_ func(appleneuralengine.ANEIOSurfaceObjectClass, uint32, uint32, uint32) iosurface.IOSurfaceRef         = appleneuralengine.ANEIOSurfaceObjectClass.CreateIOSurfaceWithWidthPixel_sizeHeight
	_ func(appleneuralengine.ANEIOSurfaceObjectClass, uint32, uint32, uint32, uint32) iosurface.IOSurfaceRef = appleneuralengine.ANEIOSurfaceObjectClass.CreateIOSurfaceWithWidthPixel_sizeHeightBytesPerElement
)

func TestExternalIANEMocksAndIOSurfaceCallers(t *testing.T) {
	var desc appleneuralengine.IANEInMemoryModelDescriptor = mockInMemoryModelDescriptor{milModel: true}
	if !desc.IsMILModel() {
		t.Error("mockInMemoryModelDescriptor.IsMILModel() = false, want true")
	}
	if got := desc.PerFileHashes(); got != nil && got.GetID() != 0 {
		t.Errorf("zero embedded descriptor PerFileHashes() = %#x, want 0", got.GetID())
	}

	var model appleneuralengine.IANEModel = mockModel{key: "main"}
	if got := model.Key(); got != "main" {
		t.Errorf("mockModel.Key() = %q, want %q", got, "main")
	}
	if got := model.ProceduresCount(); got != 0 {
		t.Errorf("zero embedded model ProceduresCount() = %d, want 0", got)
	}

	var weight appleneuralengine.IANEWeight = mockWeight{symbol: "@model_path/weights/w.bin"}
	if got := weight.WeightSymbol(); got != "@model_path/weights/w.bin" {
		t.Errorf("mockWeight.WeightSymbol() = %q, want %q", got, "@model_path/weights/w.bin")
	}
	if got := weight.WeightURL(); got.GetID() != 0 {
		t.Errorf("zero embedded weight WeightURL() = %#x, want 0", got.GetID())
	}

	// Zero-value class verifies uint32 caller dispatch without allocating a native surface.
	var zeroClass appleneuralengine.ANEIOSurfaceObjectClass
	if ref := zeroClass.CreateIOSurfaceWithWidthPixel_sizeHeight(uint32(64), uint32(2), uint32(1)); ref != 0 {
		t.Errorf("zero ANEIOSurfaceObjectClass.CreateIOSurfaceWithWidthPixel_sizeHeight = %#x, want 0", ref)
	}
	if ref := zeroClass.CreateIOSurfaceWithWidthPixel_sizeHeightBytesPerElement(uint32(64), uint32(2), uint32(1), uint32(2)); ref != 0 {
		t.Errorf("zero ANEIOSurfaceObjectClass.CreateIOSurfaceWithWidthPixel_sizeHeightBytesPerElement = %#x, want 0", ref)
	}
}
