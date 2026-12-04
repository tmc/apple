//go:build darwin

package metal

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"sync"

	apple "github.com/tmc/apple/metal"
	"github.com/tmc/apple/objectivec"
)

type compilerKey struct {
	sourceHash [32]byte
	kernelName string
}

// Compiler owns compute pipelines compiled for one Metal device. Pipelines
// returned by [Compiler.Compile] are borrowed and remain valid until
// [Compiler.Close]. The device must outlive the Compiler. The zero value is
// not usable. Compiler methods are safe for concurrent use.
type Compiler struct {
	mu     sync.Mutex
	dev    apple.MTLDevice
	cache  map[compilerKey]apple.MTLComputePipelineState
	closed bool
}

// NewCompiler returns a pipeline compiler bound to dev.
func NewCompiler(dev apple.MTLDevice) (*Compiler, error) {
	if dev == nil || dev.GetID() == 0 {
		return nil, errors.New("metal: nil or uninitialized Metal device")
	}
	return &Compiler{
		dev:   dev,
		cache: make(map[compilerKey]apple.MTLComputePipelineState),
	}, nil
}

// Compile compiles source and returns the named compute pipeline, caching the
// result by the SHA-256 digest of source and kernelName. Cache identity is
// scoped to the Compiler's Metal device.
func (c *Compiler) Compile(source, kernelName string) (apple.MTLComputePipelineState, error) {
	if c == nil {
		return nil, errors.New("metal: nil compiler")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return nil, ErrClosed
	}
	if c.dev == nil || c.dev.GetID() == 0 {
		return nil, errors.New("metal: uninitialized compiler")
	}

	key := compilerKey{
		sourceHash: sha256.Sum256([]byte(source)),
		kernelName: kernelName,
	}
	if pso := c.cache[key]; pso != nil {
		return pso, nil
	}

	lib, err := c.dev.NewLibraryWithSourceOptionsError(source, apple.MTLCompileOptions{})
	if err != nil {
		return nil, fmt.Errorf("metal: compile MSL library: %w", err)
	}
	if lib == nil || lib.GetID() == 0 {
		return nil, errors.New("metal: compile MSL library: nil library")
	}
	defer objectivec.ObjectFromID(lib.GetID()).Release()

	fn := lib.NewFunctionWithName(kernelName)
	if fn == nil || fn.GetID() == 0 {
		return nil, fmt.Errorf("metal: kernel function %q not found in library", kernelName)
	}
	defer objectivec.ObjectFromID(fn.GetID()).Release()

	pso, err := c.dev.NewComputePipelineStateWithFunctionError(fn)
	if err != nil {
		return nil, fmt.Errorf("metal: create compute pipeline %q: %w", kernelName, err)
	}
	if pso == nil || pso.GetID() == 0 {
		return nil, fmt.Errorf("metal: create compute pipeline %q: nil pipeline", kernelName)
	}

	c.cache[key] = pso
	return pso, nil
}

// Close releases cached pipelines and prevents new compilation. It is
// idempotent and waits for an in-progress [Compiler.Compile] call. Callers
// must finish submitted work using borrowed pipelines before calling Close.
func (c *Compiler) Close() error {
	if c == nil {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return nil
	}
	for _, pso := range c.cache {
		if pso != nil && pso.GetID() != 0 {
			objectivec.ObjectFromID(pso.GetID()).Release()
		}
	}
	c.closed = true
	c.cache = nil
	c.dev = nil
	return nil
}
