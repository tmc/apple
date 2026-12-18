// Code generated from Apple documentation for gtshaderprofiler. DO NOT EDIT.

package gtshaderprofiler

import (
	"context"
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTShaderProfilerAnalyzer] class.
var (
	_GTShaderProfilerAnalyzerClass     GTShaderProfilerAnalyzerClass
	_GTShaderProfilerAnalyzerClassOnce sync.Once
)

func getGTShaderProfilerAnalyzerClass() GTShaderProfilerAnalyzerClass {
	_GTShaderProfilerAnalyzerClassOnce.Do(func() {
		_GTShaderProfilerAnalyzerClass = GTShaderProfilerAnalyzerClass{class: objc.GetClass("GTShaderProfilerAnalyzer")}
	})
	return _GTShaderProfilerAnalyzerClass
}

// GetGTShaderProfilerAnalyzerClass returns the class object for GTShaderProfilerAnalyzer.
func GetGTShaderProfilerAnalyzerClass() GTShaderProfilerAnalyzerClass {
	return getGTShaderProfilerAnalyzerClass()
}

type GTShaderProfilerAnalyzerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTShaderProfilerAnalyzerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTShaderProfilerAnalyzerClass) Alloc() GTShaderProfilerAnalyzer {
	rv := objc.SendIfResponds[GTShaderProfilerAnalyzer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTShaderProfilerAnalyzer._executeTaskArgumentsEnvironmentStandardOutputWorkingDirectoryDescriptionError]
//   - [GTShaderProfilerAnalyzer._generateMCAOutputSync]
//   - [GTShaderProfilerAnalyzer.Binary]
//   - [GTShaderProfilerAnalyzer.GenerateFullMCAReport]
//   - [GTShaderProfilerAnalyzer.GenerateMCAOutputCallback]
//   - [GTShaderProfilerAnalyzer.GenerateRegisterPressureView]
//   - [GTShaderProfilerAnalyzer.InitWithToolchainBinaryGpu]
type GTShaderProfilerAnalyzer struct {
	objectivec.Object
}

// GTShaderProfilerAnalyzerFromID constructs a [GTShaderProfilerAnalyzer] from an objc.ID.
func GTShaderProfilerAnalyzerFromID(id objc.ID) GTShaderProfilerAnalyzer {
	return GTShaderProfilerAnalyzer{objectivec.Object{ID: id}}
}

// Ensure GTShaderProfilerAnalyzer implements IGTShaderProfilerAnalyzer.
var _ IGTShaderProfilerAnalyzer = GTShaderProfilerAnalyzer{}

// An interface definition for the [GTShaderProfilerAnalyzer] class.
//
// # Methods
//
//   - [IGTShaderProfilerAnalyzer._executeTaskArgumentsEnvironmentStandardOutputWorkingDirectoryDescriptionError]
//   - [IGTShaderProfilerAnalyzer._generateMCAOutputSync]
//   - [IGTShaderProfilerAnalyzer.Binary]
//   - [IGTShaderProfilerAnalyzer.GenerateFullMCAReport]
//   - [IGTShaderProfilerAnalyzer.GenerateMCAOutputCallback]
//   - [IGTShaderProfilerAnalyzer.GenerateRegisterPressureView]
//   - [IGTShaderProfilerAnalyzer.InitWithToolchainBinaryGpu]
type IGTShaderProfilerAnalyzer interface {
	objectivec.IObject

	// Topic: Methods

	_executeTaskArgumentsEnvironmentStandardOutputWorkingDirectoryDescriptionError(task objectivec.IObject, arguments objectivec.IObject, environment objectivec.IObject, output *objc.ID, directory objectivec.IObject, description objectivec.IObject) (bool, error)
	_generateMCAOutputSync(sync bool) MCAOutput
	Binary() unsafe.Pointer
	GenerateFullMCAReport(mCAReport VoidHandler)
	GenerateMCAOutputCallback(mCAOutput bool, callback VoidHandler)
	GenerateRegisterPressureView(view VoidHandler)
	InitWithToolchainBinaryGpu(toolchain objectivec.IObject, binary objectivec.IObject, gpu uint32) GTShaderProfilerAnalyzer
}

// Init initializes the instance.
func (g GTShaderProfilerAnalyzer) Init() GTShaderProfilerAnalyzer {
	rv := objc.SendIfResponds[GTShaderProfilerAnalyzer](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTShaderProfilerAnalyzer) Autorelease() GTShaderProfilerAnalyzer {
	rv := objc.SendIfResponds[GTShaderProfilerAnalyzer](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTShaderProfilerAnalyzer creates a new GTShaderProfilerAnalyzer instance.
func NewGTShaderProfilerAnalyzer() GTShaderProfilerAnalyzer {
	class := getGTShaderProfilerAnalyzerClass()
	rv := objc.SendIfResponds[GTShaderProfilerAnalyzer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTShaderProfilerAnalyzerWithToolchainBinaryGpu(toolchain objectivec.IObject, binary objectivec.IObject, gpu uint32) GTShaderProfilerAnalyzer {
	instance := getGTShaderProfilerAnalyzerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithToolchain:binary:gpu:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTShaderProfilerAnalyzer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithToolchain:binary:gpu:"), toolchain, binary, gpu)
	return GTShaderProfilerAnalyzerFromID(rv)
}

func (g GTShaderProfilerAnalyzer) _executeTaskArgumentsEnvironmentStandardOutputWorkingDirectoryDescriptionError(task objectivec.IObject, arguments objectivec.IObject, environment objectivec.IObject, output *objc.ID, directory objectivec.IObject, description objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("_executeTask:arguments:environment:standardOutput:workingDirectory:description:error:"), task, arguments, environment, unsafe.Pointer(output), directory, description, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("_executeTask:arguments:environment:standardOutput:workingDirectory:description:error: returned NO with nil NSError")
	}
	return rv, nil

}

// ExecuteTaskArgumentsEnvironmentStandardOutputWorkingDirectoryDescriptionError is an exported wrapper for the private method _executeTaskArgumentsEnvironmentStandardOutputWorkingDirectoryDescriptionError.
func (g GTShaderProfilerAnalyzer) ExecuteTaskArgumentsEnvironmentStandardOutputWorkingDirectoryDescriptionError(task objectivec.IObject, arguments objectivec.IObject, environment objectivec.IObject, output *objc.ID, directory objectivec.IObject, description objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_executeTask:arguments:environment:standardOutput:workingDirectory:description:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_executeTask:arguments:environment:standardOutput:workingDirectory:description:error:"}
		return false, err
	}
	return g._executeTaskArgumentsEnvironmentStandardOutputWorkingDirectoryDescriptionError(task, arguments, environment, output, directory, description)
}

// CanExecuteTaskArgumentsEnvironmentStandardOutputWorkingDirectoryDescriptionError reports whether the receiver responds to the private selector _executeTask:arguments:environment:standardOutput:workingDirectory:description:error:.
func (g GTShaderProfilerAnalyzer) CanExecuteTaskArgumentsEnvironmentStandardOutputWorkingDirectoryDescriptionError() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_executeTask:arguments:environment:standardOutput:workingDirectory:description:error:"))
}
func (g GTShaderProfilerAnalyzer) _generateMCAOutputSync(sync bool) MCAOutput {
	rv := objc.SendIfResponds[MCAOutput](g.ID, objc.Sel("_generateMCAOutputSync:"), sync)
	return MCAOutput(rv)
}

// GenerateMCAOutputSync is an exported wrapper for the private method _generateMCAOutputSync.
func (g GTShaderProfilerAnalyzer) GenerateMCAOutputSync(sync bool) (MCAOutput, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_generateMCAOutputSync:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_generateMCAOutputSync:"}
		return MCAOutput{}, err
	}
	return g._generateMCAOutputSync(sync), nil
}

// CanGenerateMCAOutputSync reports whether the receiver responds to the private selector _generateMCAOutputSync:.
func (g GTShaderProfilerAnalyzer) CanGenerateMCAOutputSync() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_generateMCAOutputSync:"))
}
func (g GTShaderProfilerAnalyzer) GenerateFullMCAReport(mCAReport VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(mCAReport)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("generateFullMCAReport:"), _block0)
}
func (g GTShaderProfilerAnalyzer) GenerateMCAOutputCallback(mCAOutput bool, callback VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(callback)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("generateMCAOutput:callback:"), mCAOutput, _block1)
}
func (g GTShaderProfilerAnalyzer) GenerateRegisterPressureView(view VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(view)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("generateRegisterPressureView:"), _block0)
}
func (g GTShaderProfilerAnalyzer) InitWithToolchainBinaryGpu(toolchain objectivec.IObject, binary objectivec.IObject, gpu uint32) GTShaderProfilerAnalyzer {
	rv := objc.SendIfResponds[GTShaderProfilerAnalyzer](g.ID, objc.Sel("initWithToolchain:binary:gpu:"), toolchain, binary, gpu)
	return rv
}

func (g GTShaderProfilerAnalyzer) Binary() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("binary"))
	return rv
}

// GenerateFullMCAReportSync is a synchronous wrapper around [GTShaderProfilerAnalyzer.GenerateFullMCAReport].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTShaderProfilerAnalyzer) GenerateFullMCAReportSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	g.GenerateFullMCAReport(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// GenerateMCAOutputCallbackSync is a synchronous wrapper around [GTShaderProfilerAnalyzer.GenerateMCAOutputCallback].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTShaderProfilerAnalyzer) GenerateMCAOutputCallbackSync(ctx context.Context, mCAOutput bool) error {
	done := objcresult.New(func(*struct{}) {})
	g.GenerateMCAOutputCallback(mCAOutput, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// GenerateRegisterPressureViewSync is a synchronous wrapper around [GTShaderProfilerAnalyzer.GenerateRegisterPressureView].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTShaderProfilerAnalyzer) GenerateRegisterPressureViewSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	g.GenerateRegisterPressureView(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
