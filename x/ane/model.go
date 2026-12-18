//go:build darwin

package ane

import (
	"fmt"
	"os"
	"runtime"
	"sync"

	"github.com/ebitengine/purego/objc"
	"github.com/tmc/apple/coregraphics"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/private/appleneuralengine"
)

// Model represents a compiled and loaded model ready for evaluation.
type Model struct {
	client    *Client
	modelType ModelType
	qos       uint32

	// For MIL models.
	inMemModel appleneuralengine.ANEInMemoryModel
	tmpDir     string // staging dir for the Espresso IR translator, removed by Close

	// For package models.
	aneModel  appleneuralengine.ANEModel
	aneClient appleneuralengine.ANEClient

	request       appleneuralengine.ANERequest
	inputs        []coregraphics.IOSurfaceRef
	outputs       []coregraphics.IOSurfaceRef
	perfStatsMask uint32 // driver-converted mask, non-zero when stats are enabled

	// Model-driven tensor layouts parsed from compiled model attributes.
	// The source of truth for strides and channel offsets.
	inputLayouts  []TensorLayout
	outputLayouts []TensorLayout

	procedures      map[string]*procedureState
	mu              sync.Mutex
	mapped          bool // IOSurfaces are mapped
	closed          bool
	sharedEventUsed bool
	objsRetained    bool // retainObjects has claimed the ObjC objects below
}

// retainObjects claims the ObjC objects the Model keeps. They arrive from
// +classWith... factories and are autoreleased, so the compile-time pool's
// drain would otherwise free them out from under the Model. Close balances it.
func (m *Model) retainObjects() {
	for _, id := range m.objcRefs() {
		objectivec.ObjectFromID(id).Retain()
	}
	m.objsRetained = true
}

// objcRefs lists the retained ObjC objects for this model type, skipping nils.
func (m *Model) objcRefs() []objc.ID {
	var ids []objc.ID
	switch m.modelType {
	case ModelTypeMIL:
		ids = []objc.ID{m.inMemModel.ID}
	case ModelTypePackage:
		ids = []objc.ID{m.aneModel.ID, m.aneClient.ID}
	}
	ids = append(ids, m.request.ID)
	out := ids[:0]
	for _, id := range ids {
		if id != 0 {
			out = append(out, id)
		}
	}
	return out
}

// InputSurface returns the i-th input IOSurfaceRef, or 0 if i is out of range.
func (m *Model) InputSurface(i int) coregraphics.IOSurfaceRef {
	if i < 0 || i >= len(m.inputs) {
		return 0
	}
	return m.inputs[i]
}

// OutputSurface returns the i-th output IOSurfaceRef, or 0 if i is out of range.
func (m *Model) OutputSurface(i int) coregraphics.IOSurfaceRef {
	if i < 0 || i >= len(m.outputs) {
		return 0
	}
	return m.outputs[i]
}

// InputSurfaces returns all input IOSurfaceRefs.
func (m *Model) InputSurfaces() []coregraphics.IOSurfaceRef {
	return append([]coregraphics.IOSurfaceRef(nil), m.inputs...)
}

// OutputSurfaces returns all output IOSurfaceRefs.
func (m *Model) OutputSurfaces() []coregraphics.IOSurfaceRef {
	return append([]coregraphics.IOSurfaceRef(nil), m.outputs...)
}

// InputAllocSize returns the IOSurface allocation size in bytes for the i-th input.
// This includes stride padding and is larger than the logical data size.
// Returns 0 if i is out of range.
func (m *Model) InputAllocSize(i int) int {
	if i < 0 || i >= len(m.inputs) {
		return 0
	}
	return surfaceSize(m.inputs[i])
}

// OutputAllocSize returns the IOSurface allocation size in bytes for the i-th output.
// This includes stride padding and is larger than the logical data size.
// Returns 0 if i is out of range.
func (m *Model) OutputAllocSize(i int) int {
	if i < 0 || i >= len(m.outputs) {
		return 0
	}
	return surfaceSize(m.outputs[i])
}

// NumInputs returns the number of input surfaces.
func (m *Model) NumInputs() int { return len(m.inputs) }

// NumOutputs returns the number of output surfaces.
func (m *Model) NumOutputs() int { return len(m.outputs) }

// InputChannels returns the channel count for the i-th input tensor.
// Returns 0 if i is out of range.
func (m *Model) InputChannels(i int) int {
	if i >= 0 && i < len(m.inputLayouts) {
		return m.inputLayouts[i].Channels
	}
	return 0
}

// OutputChannels returns the channel count for the i-th output tensor.
// Returns 0 if i is out of range.
func (m *Model) OutputChannels(i int) int {
	if i >= 0 && i < len(m.outputLayouts) {
		return m.outputLayouts[i].Channels
	}
	return 0
}

// Spatial returns the spatial (width) dimension for the i-th input tensor.
// Returns 0 if i is out of range.
func (m *Model) Spatial(i int) int {
	if i >= 0 && i < len(m.inputLayouts) {
		return m.inputLayouts[i].Width
	}
	return 0
}

// InputLayout returns the tensor layout for the i-th input.
// Returns a zero TensorLayout if i is out of range.
func (m *Model) InputLayout(i int) TensorLayout {
	if i >= 0 && i < len(m.inputLayouts) {
		return m.inputLayouts[i]
	}
	return TensorLayout{}
}

// OutputLayout returns the tensor layout for the i-th output.
// Returns a zero TensorLayout if i is out of range.
func (m *Model) OutputLayout(i int) TensorLayout {
	if i >= 0 && i < len(m.outputLayouts) {
		return m.outputLayouts[i]
	}
	return TensorLayout{}
}

func (m *Model) inputBindings() []SurfaceBinding {
	out := make([]SurfaceBinding, len(m.inputs))
	for i, ref := range m.inputs {
		symbolIndex := i
		if i < len(m.inputLayouts) && m.inputLayouts[i].SymbolIndex >= 0 {
			symbolIndex = m.inputLayouts[i].SymbolIndex
		}
		out[i] = SurfaceBinding{Surface: ref, SymbolIndex: symbolIndex}
	}
	return out
}

func (m *Model) outputBindings() []SurfaceBinding {
	out := make([]SurfaceBinding, len(m.outputs))
	for i, ref := range m.outputs {
		symbolIndex := i
		if i < len(m.outputLayouts) && m.outputLayouts[i].SymbolIndex >= 0 {
			symbolIndex = m.outputLayouts[i].SymbolIndex
		}
		out[i] = SurfaceBinding{Surface: ref, SymbolIndex: symbolIndex}
	}
	return out
}

// InputName returns the compiled input tensor name for the i-th input.
func (m *Model) InputName(i int) string {
	if i >= 0 && i < len(m.inputLayouts) {
		return m.inputLayouts[i].Name
	}
	return ""
}

// OutputName returns the compiled output tensor name for the i-th output.
func (m *Model) OutputName(i int) string {
	if i >= 0 && i < len(m.outputLayouts) {
		return m.outputLayouts[i].Name
	}
	return ""
}

// InputSymbol returns the compiled input tensor symbol for the i-th input.
func (m *Model) InputSymbol(i int) string {
	if i >= 0 && i < len(m.inputLayouts) {
		return m.inputLayouts[i].Symbol
	}
	return ""
}

// OutputSymbol returns the compiled output tensor symbol for the i-th output.
func (m *Model) OutputSymbol(i int) string {
	if i >= 0 && i < len(m.outputLayouts) {
		return m.outputLayouts[i].Symbol
	}
	return ""
}

// InputSymbolIndex returns the compiled symbol index for the i-th input.
func (m *Model) InputSymbolIndex(i int) int {
	if i >= 0 && i < len(m.inputLayouts) {
		return m.inputLayouts[i].SymbolIndex
	}
	return -1
}

// OutputSymbolIndex returns the compiled symbol index for the i-th output.
func (m *Model) OutputSymbolIndex(i int) int {
	if i >= 0 && i < len(m.outputLayouts) {
		return m.outputLayouts[i].SymbolIndex
	}
	return -1
}

// WriteInput copies raw bytes into the i-th input IOSurface.
// len(data) must equal the surface allocation size (InputAllocSize).
// For logical (non-padded) I/O, use WriteInputF32 or WriteInputFP16 instead.
func (m *Model) WriteInput(i int, data []byte) error {
	if i < 0 || i >= len(m.inputs) {
		return fmt.Errorf("ane: input index %d out of range [0,%d)", i, len(m.inputs))
	}
	alloc := surfaceSize(m.inputs[i])
	if len(data) != alloc {
		return fmt.Errorf("ane: input[%d] raw data length %d, want alloc size %d", i, len(data), alloc)
	}
	return writeSurface(m.inputs[i], data)
}

// ReadOutput copies raw bytes from the i-th output IOSurface.
// len(data) must equal the surface allocation size (OutputAllocSize).
// For logical (non-padded) I/O, use ReadOutputF32 or ReadOutputFP16 instead.
func (m *Model) ReadOutput(i int, data []byte) error {
	if i < 0 || i >= len(m.outputs) {
		return fmt.Errorf("ane: output index %d out of range [0,%d)", i, len(m.outputs))
	}
	alloc := surfaceSize(m.outputs[i])
	if len(data) != alloc {
		return fmt.Errorf("ane: output[%d] raw data length %d, want alloc size %d", i, len(data), alloc)
	}
	return readSurface(m.outputs[i], data)
}

// WriteInputF32 writes float32 data into the i-th input IOSurface.
// Data should be in channel-first (NCHW) order: [channels * width] elements.
func (m *Model) WriteInputF32(i int, data []float32) error {
	if i < 0 || i >= len(m.inputs) || i >= len(m.inputLayouts) {
		return fmt.Errorf("ane: input index %d out of range [0,%d)", i, len(m.inputs))
	}
	l := m.inputLayouts[i]
	want := l.Channels * l.Width
	if len(data) != want {
		return fmt.Errorf("ane: input[%d] f32 data length %d, want %d (%d channels x %d width)", i, len(data), want, l.Channels, l.Width)
	}
	return writeStridedF32WithLayout(m.inputs[i], data, l)
}

// ReadOutputF32 reads float32 data from the i-th output IOSurface.
// Data is returned in channel-first (NCHW) order: [channels * width] elements.
func (m *Model) ReadOutputF32(i int, data []float32) error {
	if i < 0 || i >= len(m.outputs) || i >= len(m.outputLayouts) {
		return fmt.Errorf("ane: output index %d out of range [0,%d)", i, len(m.outputs))
	}
	l := m.outputLayouts[i]
	want := l.Channels * l.Width
	if len(data) != want {
		return fmt.Errorf("ane: output[%d] f32 data length %d, want %d (%d channels x %d width)", i, len(data), want, l.Channels, l.Width)
	}
	return readStridedF32WithLayout(m.outputs[i], data, l)
}

// WriteInputFP16 writes float32 data as float16 into the i-th input IOSurface.
// Data should be in channel-first (NCHW) order: [channels * width] elements.
func (m *Model) WriteInputFP16(i int, data []float32) error {
	if i < 0 || i >= len(m.inputs) || i >= len(m.inputLayouts) {
		return fmt.Errorf("ane: input index %d out of range [0,%d)", i, len(m.inputs))
	}
	l := m.inputLayouts[i]
	want := l.Channels * l.Width
	if len(data) != want {
		return fmt.Errorf("ane: input[%d] fp16 data length %d, want %d (%d channels x %d width)", i, len(data), want, l.Channels, l.Width)
	}
	return writeStridedFP16WithLayout(m.inputs[i], data, l)
}

// WriteInputFP16Channels writes float32 data as float16 into a subset of the
// i-th input IOSurface starting at the given channel offset.
func (m *Model) WriteInputFP16Channels(i, channel int, data []float32) error {
	if i < 0 || i >= len(m.inputs) || i >= len(m.inputLayouts) {
		return fmt.Errorf("ane: input index %d out of range [0,%d)", i, len(m.inputs))
	}
	l := m.inputLayouts[i]
	channelElems := l.Height * l.Width
	if channelElems <= 0 {
		return fmt.Errorf("ane: input[%d] has invalid channel size %d", i, channelElems)
	}
	if len(data)%channelElems != 0 {
		return fmt.Errorf("ane: input[%d] fp16 channel data length %d is not a multiple of %d", i, len(data), channelElems)
	}
	channels := len(data) / channelElems
	if channel < 0 || channel+channels > l.Channels {
		return fmt.Errorf("ane: input[%d] channel range [%d,%d) out of range [0,%d)", i, channel, channel+channels, l.Channels)
	}
	return writeStridedFP16ChannelsWithLayout(m.inputs[i], data, l, channel)
}

// ReadOutputFP16 reads float16 data from the i-th output IOSurface into float32s.
// Data is returned in channel-first (NCHW) order: [channels * width] elements.
func (m *Model) ReadOutputFP16(i int, data []float32) error {
	if i < 0 || i >= len(m.outputs) || i >= len(m.outputLayouts) {
		return fmt.Errorf("ane: output index %d out of range [0,%d)", i, len(m.outputs))
	}
	l := m.outputLayouts[i]
	want := l.Channels * l.Width
	if len(data) != want {
		return fmt.Errorf("ane: output[%d] fp16 data length %d, want %d (%d channels x %d width)", i, len(data), want, l.Channels, l.Width)
	}
	return readStridedFP16WithLayout(m.outputs[i], data, l)
}

// ReadOutputFP16Channels reads float16 data from a subset of the i-th output
// IOSurface starting at the given channel offset into float32s.
func (m *Model) ReadOutputFP16Channels(i, channel int, data []float32) error {
	if i < 0 || i >= len(m.outputs) || i >= len(m.outputLayouts) {
		return fmt.Errorf("ane: output index %d out of range [0,%d)", i, len(m.outputs))
	}
	l := m.outputLayouts[i]
	channelElems := l.Height * l.Width
	if channelElems <= 0 {
		return fmt.Errorf("ane: output[%d] has invalid channel size %d", i, channelElems)
	}
	if len(data)%channelElems != 0 {
		return fmt.Errorf("ane: output[%d] fp16 channel data length %d is not a multiple of %d", i, len(data), channelElems)
	}
	channels := len(data) / channelElems
	if channel < 0 || channel+channels > l.Channels {
		return fmt.Errorf("ane: output[%d] channel range [%d,%d) out of range [0,%d)", i, channel, channel+channels, l.Channels)
	}
	return readStridedFP16ChannelsWithLayout(m.outputs[i], data, l, channel)
}

// Eval executes the model on the ANE hardware.
func (m *Model) Eval() error {
	if !m.request.Validate() {
		return &ANEError{Op: "eval", Err: fmt.Errorf("request validation failed")}
	}

	switch m.modelType {
	case ModelTypeMIL:
		return m.evalMIL()
	case ModelTypePackage:
		return m.evalPackage()
	default:
		return &ANEError{Op: "eval", Err: fmt.Errorf("unknown model type %d", m.modelType)}
	}
}

func (m *Model) evalMIL() error {
	emptyOpts := foundation.NewNSMutableDictionary()
	return m.evaluateRequestWithOptions(m.request, emptyOpts, true)
}

func (m *Model) evalPackage() error {
	return m.evaluateRequestWithOptions(m.request, nil, true)
}

var mapRequestHook func(*Model, appleneuralengine.ANERequest) error

func (m *Model) mapModelRequest(req appleneuralengine.ANERequest) error {
	if mapRequestHook != nil {
		return mapRequestHook(m, req)
	}
	switch m.modelType {
	case ModelTypeMIL:
		return mapMILRequest(m.inMemModel, req)
	case ModelTypePackage:
		return mapPackageRequest(m.aneClient, m.aneModel, req)
	default:
		return &ANEError{Op: "map", Err: fmt.Errorf("unknown model type %d", m.modelType)}
	}
}

func (m *Model) unmapModelRequest(req appleneuralengine.ANERequest) {
	if req.ID == 0 {
		return
	}
	switch m.modelType {
	case ModelTypeMIL:
		m.inMemModel.UnmapIOSurfacesWithRequest(req)
	case ModelTypePackage:
		if !m.sharedEventUsed {
			m.aneClient.UnmapIOSurfacesWithModelRequest(m.aneModel, req)
		}
	}
}

// Close releases the model's resources. It reports a failed unload, but
// releases the surfaces, staging directory and ObjC objects either way.
func (m *Model) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return nil
	}
	m.closed = true
	runtime.SetFinalizer(m, nil)

	for _, procedure := range m.procedures {
		procedure.release()
	}
	m.procedures = nil

	if m.mapped {
		m.unmapModelRequest(m.request)
		m.mapped = false
	}

	var unloadErr error
	switch m.modelType {
	case ModelTypeMIL:
		ok, err := m.inMemModel.UnloadWithQoSError(m.qos)
		unloadErr = boolNSError("unload failed", ok, err)
	case ModelTypePackage:
		if m.sharedEventUsed {
			// Package-model unload after a shared-event eval still crashes inside
			// AppleNeuralEngine on this host. Skip unload but still release IOSurfaces below.
		} else {
			ok, err := m.aneClient.UnloadModelOptionsQosError(m.aneModel, nil, m.qos)
			unloadErr = boolNSError("unload failed", ok, err)
		}
	}

	// Release all IOSurface refs. IOSurfaceCreate returns +1; balance here.
	releaseSurfaces(m.inputs)
	releaseSurfaces(m.outputs)
	m.inputs = nil
	m.outputs = nil

	if m.tmpDir != "" {
		os.RemoveAll(m.tmpDir)
		m.tmpDir = ""
	}

	// Balance retainObjects. Skipped after a shared-event eval for the same
	// reason the unload above is: dealloc reaches the code that crashes.
	if m.objsRetained && !m.sharedEventUsed {
		for _, id := range m.objcRefs() {
			objectivec.ObjectFromID(id).Release()
		}
	}
	m.objsRetained = false

	if unloadErr != nil {
		return &ANEError{Op: "unload", Err: unloadErr}
	}
	return nil
}

// ModelObjcID returns the ObjC object pointer for the underlying ANEModel.
// For MIL models this returns the inner model; for package models the direct model.
func (m *Model) ModelObjcID() uintptr {
	switch m.modelType {
	case ModelTypeMIL:
		if inner := m.inMemModel.Model(); inner != nil {
			return uintptr(inner.GetID())
		}
		return uintptr(m.inMemModel.ID)
	case ModelTypePackage:
		return uintptr(m.aneModel.ID)
	}
	return 0
}

// InMemModelObjcID returns the ObjC object pointer for the ANEInMemoryModel wrapper.
// Returns 0 for non-MIL models.
func (m *Model) InMemModelObjcID() uintptr { return uintptr(m.inMemModel.ID) }

// CompileModelType returns the model type used during compilation.
func (m *Model) CompileModelType() ModelType { return m.modelType }

// RawRequest returns the ObjC object pointer for the underlying ANERequest.
func (m *Model) RawRequest() uintptr { return uintptr(m.request.ID) }

// RawPerfStatsMask returns the driver-converted performance stats mask.
func (m *Model) RawPerfStatsMask() uint32 { return m.perfStatsMask }

// Float32ToFP16 converts a float32 to IEEE 754 half-precision, rounding to
// nearest even.
func Float32ToFP16(f float32) uint16 { return float32ToFP16(f) }

// FP16ToFloat32 converts an IEEE 754 half-precision value to float32.
func FP16ToFloat32(h uint16) float32 { return fp16ToFloat32(h) }
