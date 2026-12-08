//go:build darwin && arm64

package metal_test

import (
	"context"
	"fmt"
	"testing"
	"time"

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

		const kernel = "wave_c_test"
		libraryDesc := applemetal.NewMTL4LibraryDescriptor()
		defer swiftobjc.Release(uintptr(libraryDesc.GetID()))
		libraryDesc.SetSource("#include <metal_stdlib>\nusing namespace metal; kernel void " + kernel + "() {}")

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		library, err := lib.MTL4CompilerMakeLibrary(ctx, compiler, libraryDesc)
		if library != nil && library.GetID() != 0 {
			defer swiftobjc.Release(uintptr(library.GetID()))
		}
		if err != nil || library == nil || library.GetID() == 0 {
			return fmt.Errorf("compile library returned object %v and error %v", library, err)
		}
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
		pipeline, err := lib.MTL4CompilerMakeComputePipelineStateDescriptorDynamicLinkingDescriptorCompilerTaskOptions(compiler, pipelineDesc, nil, nil)
		if pipeline != nil && pipeline.GetID() != 0 {
			defer swiftobjc.Release(uintptr(pipeline.GetID()))
		}
		if err != nil || pipeline == nil || pipeline.GetID() == 0 {
			return fmt.Errorf("compile pipeline returned object %v and error %v", pipeline, err)
		}
		if pipeline.ThreadExecutionWidth() == 0 {
			return fmt.Errorf("pipeline has zero execution width")
		}

		libraryDesc.SetSource("not valid metal source")
		if got, err := lib.MTL4CompilerMakeLibrary(ctx, compiler, libraryDesc); (got != nil && got.GetID() != 0) || err == nil {
			if got != nil && got.GetID() != 0 {
				_ = swiftobjc.Release(uintptr(got.GetID()))
			}
			return fmt.Errorf("invalid source returned object %v and error %v", got, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}
