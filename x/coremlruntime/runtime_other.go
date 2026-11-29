//go:build !darwin

package coremlruntime

import (
	"fmt"

	"github.com/tmc/apple/x/coremlconfig"
)

var errUnsupported = fmt.Errorf("coremlruntime: only supported on darwin")

// Model wraps a loaded CoreML model with private runtime helpers.
type Model struct{}

// Prediction retains a CoreML prediction result.
type Prediction struct{}

// Load opens a compiled .mlmodelc bundle. Only supported on darwin.
func Load(_ string, _ *coremlconfig.Config) (*Model, error) {
	return nil, errUnsupported
}

// Wrap exposes an existing CoreML model through the runtime helper surface.
func Wrap(_ any) *Model { return nil }

// Close releases the underlying MLModel if owned.
func (m *Model) Close() error { return nil }

// Raw returns the underlying MLModel.
func (m *Model) Raw() any { return nil }

// NewState allocates a new CoreML state handle for a stateful model.
func (m *Model) NewState() any { return nil }

// NewStateWithClientBuffers allocates a new CoreML state handle backed by client-supplied buffers.
func (m *Model) NewStateWithClientBuffers(_ any) any { return nil }

// PrepareWithConcurrencyHint forwards the private preparation hint to the model.
func (m *Model) PrepareWithConcurrencyHint(_ int64) {}

// SupportsConcurrentSubmissions reports whether the model runtime advertises concurrent submission support.
func (m *Model) SupportsConcurrentSubmissions() bool { return false }

// PredictProvider runs inference using a caller-supplied feature provider.
func (m *Model) PredictProvider(_ any) (*Prediction, error) { return nil, errUnsupported }

// PredictFeatureValues runs inference using a map of prebuilt feature values.
func (m *Model) PredictFeatureValues(_ map[string]any) (*Prediction, error) { return nil, errUnsupported }

// PredictProviderWithState runs inference using a caller-supplied state handle.
func (m *Model) PredictProviderWithState(_, _ any) (*Prediction, error) { return nil, errUnsupported }

// PredictProviderWithStateOptions runs inference with optional state and prediction options.
func (m *Model) PredictProviderWithStateOptions(_, _, _ any) (*Prediction, error) {
	return nil, errUnsupported
}

// NewFeatureProvider builds an MLDictionaryFeatureProvider from prebuilt feature values.
func NewFeatureProvider(_ map[string]any) (any, error) { return nil, errUnsupported }

// FeatureNames returns the prediction's feature names.
func (p *Prediction) FeatureNames() []string { return nil }

// FeatureValue returns a named output feature value.
func (p *Prediction) FeatureValue(_ string) any { return nil }

// MultiArrays returns the prediction's multi-array outputs.
func (p *Prediction) MultiArrays() (map[string]any, error) { return nil, errUnsupported }

// Provider returns the retained prediction provider.
func (p *Prediction) Provider() any { return nil }

// Close releases the retained prediction result.
func (p *Prediction) Close() error { return nil }

// PixelBufferPool wraps CoreML's private pixel-buffer pool helper.
type PixelBufferPool struct{}

// InputPortBinder wraps CoreML's private input-port binder.
type InputPortBinder struct{}

// OutputPortBinder wraps CoreML's private output-port binder.
type OutputPortBinder struct{}

// OutputBackingsVerifier wraps CoreML's private output-backing verifier.
type OutputBackingsVerifier struct{}

// NewPixelBufferPool creates a private CoreML pixel-buffer pool wrapper.
func NewPixelBufferPool() PixelBufferPool { return PixelBufferPool{} }

// Raw returns the underlying private pixel-buffer pool object.
func (p PixelBufferPool) Raw() any { return nil }

// CreatePixelBuffer allocates a pixel buffer from the pool.
func (p PixelBufferPool) CreatePixelBuffer(_ any, _ uint32) (uintptr, error) {
	return 0, errUnsupported
}

// Cache returns the pool's internal cache dictionary.
func (p PixelBufferPool) Cache() any { return nil }

// NewInputPortBinder constructs an input-port binder for a port/feature pair.
func NewInputPortBinder(_ uintptr, _ any) InputPortBinder { return InputPortBinder{} }

// Raw returns the underlying private input-port binder object.
func (b InputPortBinder) Raw() any { return nil }

// SetPixelBufferPool routes image binding through the given pixel-buffer pool.
func (b InputPortBinder) SetPixelBufferPool(_ PixelBufferPool) {}

// Reset resets binder state between submissions.
func (b InputPortBinder) Reset() {}

// CopyFeatureValue copies a feature value into the bound port.
func (b InputPortBinder) CopyFeatureValue(_ any) error { return errUnsupported }

// BindMemoryObject binds a feature value directly when the runtime supports it.
func (b InputPortBinder) BindMemoryObject(_ any) error { return errUnsupported }

// ReusableForFeatureValue reports whether the binder can be reused for the value.
func (b InputPortBinder) ReusableForFeatureValue(_ any) (bool, bool) { return false, false }

// NewOutputPortBinder constructs an output-port binder for a port/feature pair.
func NewOutputPortBinder(_ uintptr, _ any) OutputPortBinder { return OutputPortBinder{} }

// Raw returns the underlying private output-port binder object.
func (b OutputPortBinder) Raw() any { return nil }

// SetPixelBufferPool routes image output binding through the given pool.
func (b OutputPortBinder) SetPixelBufferPool(_ PixelBufferPool) {}

// SetOutputBacking sets the output backing object on the binder.
func (b OutputPortBinder) SetOutputBacking(_ any) {}

// Bind binds the currently configured output backing.
func (b OutputPortBinder) Bind() error { return errUnsupported }

// DirectlyBindOutputBacking asks the runtime to directly bind the output backing.
func (b OutputPortBinder) DirectlyBindOutputBacking(_ any) error { return errUnsupported }

// MakeFeatureValue materializes a feature value from the current output binding.
func (b OutputPortBinder) MakeFeatureValue() (any, error) { return nil, errUnsupported }

// MakeFeatureValueFromOutputBacking materializes a feature value from a backing object.
func (b OutputPortBinder) MakeFeatureValueFromOutputBacking(_ any) (any, error) {
	return nil, errUnsupported
}

// Reset resets binder state between submissions.
func (b OutputPortBinder) Reset() {}

// ReusableForOutputBacking reports whether the binder can be reused for the backing.
func (b OutputPortBinder) ReusableForOutputBacking(_ any) (bool, bool) { return false, false }

// NewOutputBackingsVerifier constructs a verifier for a model's output descriptions.
func NewOutputBackingsVerifier(_ any) OutputBackingsVerifier { return OutputBackingsVerifier{} }

// VerifyOutputBackings verifies a dictionary of output backings against the descriptions.
func (v OutputBackingsVerifier) VerifyOutputBackings(_ any, _ bool) error { return errUnsupported }

// VerifyOutputBacking verifies a single output backing object.
func (v OutputBackingsVerifier) VerifyOutputBacking(_, _ any) error { return errUnsupported }

// VerifyPixelBufferOutputBacking verifies a pixel-buffer output backing.
func (v OutputBackingsVerifier) VerifyPixelBufferOutputBacking(_ uintptr, _ any) error {
	return errUnsupported
}

// OutputBackingsDictionary builds an NSDictionary suitable for MLPredictionOptions output backings.
func OutputBackingsDictionary(_ map[string]any) (any, error) { return nil, errUnsupported }
