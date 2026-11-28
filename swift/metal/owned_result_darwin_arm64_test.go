//go:build darwin && arm64

package metal_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"
	applemetal "github.com/tmc/apple/metal"
	swiftmetal "github.com/tmc/apple/swift/metal"
	"github.com/tmc/swiftgo/swiftobjc"
	"github.com/tmc/swiftgo/swiftruntime"
)

func TestCompilerOwnedResultsLive(t *testing.T) {
	lib, err := swiftmetal.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer lib.Close()

	if err := swiftruntime.WithAutoreleasePool(func() error {
		device := applemetal.MTLCreateSystemDefaultDevice()
		if device.GetID() == 0 {
			return fmt.Errorf("no default Metal device")
		}
		defer swiftobjc.Release(uintptr(device.GetID()))

		compilerDesc := applemetal.NewMTL4CompilerDescriptor()
		defer swiftobjc.Release(uintptr(compilerDesc.GetID()))
		compiler, err := device.NewCompilerWithDescriptorError(compilerDesc)
		if err != nil {
			return err
		}
		if compiler == nil || compiler.GetID() == 0 {
			return fmt.Errorf("Metal device returned no compiler")
		}
		defer swiftobjc.Release(uintptr(compiler.GetID()))
		compilerID := uintptr(compiler.GetID())

		const kernel = "wave_c_test"
		libraryDesc := applemetal.NewMTL4LibraryDescriptor()
		defer swiftobjc.Release(uintptr(libraryDesc.GetID()))
		libraryDesc.SetSource("#include <metal_stdlib>\nusing namespace metal; kernel void " + kernel + "() {}")

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		libraryID, err := lib.MTL4CompilerMakeLibrary(ctx, compilerID, uintptr(libraryDesc.GetID()))
		if libraryID != 0 {
			defer swiftobjc.Release(libraryID)
		}
		if err != nil || libraryID == 0 {
			return fmt.Errorf("compile library returned object %d and error %v", libraryID, err)
		}
		library := applemetal.MTLLibraryObjectFromID(objc.ID(libraryID))
		if names := library.FunctionNames(); len(names) != 1 || names[0] != kernel {
			return fmt.Errorf("library function names = %v, want [%s]", names, kernel)
		}

		functionDesc := applemetal.NewMTL4LibraryFunctionDescriptor()
		defer swiftobjc.Release(uintptr(functionDesc.GetID()))
		functionDesc.SetLibrary(library)
		functionDesc.SetName(kernel)
		pipelineDesc := applemetal.NewMTL4ComputePipelineDescriptor()
		defer swiftobjc.Release(uintptr(pipelineDesc.GetID()))
		pipelineDesc.SetComputeFunctionDescriptor(functionDesc)
		pipelineID, err := lib.MTL4CompilerMakeComputePipelineStateDescriptorDynamicLinkingDescriptorCompilerTaskOptions(compilerID, uintptr(pipelineDesc.GetID()), 0, 0)
		if pipelineID != 0 {
			defer swiftobjc.Release(pipelineID)
		}
		if err != nil || pipelineID == 0 {
			return fmt.Errorf("compile pipeline returned object %d and error %v", pipelineID, err)
		}
		if applemetal.MTLComputePipelineStateObjectFromID(objc.ID(pipelineID)).ThreadExecutionWidth() == 0 {
			return fmt.Errorf("pipeline has zero execution width")
		}

		libraryDesc.SetSource("not valid metal source")
		if got, err := lib.MTL4CompilerMakeLibrary(ctx, compilerID, uintptr(libraryDesc.GetID())); got != 0 || err == nil {
			if got != 0 {
				_ = swiftobjc.Release(got)
			}
			return fmt.Errorf("invalid source returned object %d and error %v", got, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}
