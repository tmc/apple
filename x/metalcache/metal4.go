//go:build darwin

package metalcache

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objectivec"
)

// ErrMetal4Unsupported is returned by [OpenMetal4] when the Metal device does
// not support [metal.MTLGPUFamilyMetal4].
var ErrMetal4Unsupported = errors.New("metalcache: device does not support Metal 4")

// SupportsMetal4 reports whether dev supports Metal 4 pipeline archiving
// ([metal.MTL4PipelineDataSetSerializer] and [metal.MTL4Archive]).
func SupportsMetal4(dev metal.MTLDevice) bool {
	if dev == nil || dev.GetID() == 0 {
		return false
	}
	return dev.SupportsFamily(metal.MTLGPUFamilyMetal4)
}

// Metal4Archive wraps a Metal 4 [metal.MTL4Compiler] paired with an
// [metal.MTL4PipelineDataSetSerializer] (for recording compiled pipelines) and
// an optional on-disk [metal.MTL4Archive] (for fast reloads).
//
// Metal4Archive is safe for concurrent use by multiple goroutines.
type Metal4Archive struct {
	mu          sync.Mutex
	dev         metal.MTLDevice
	serializer  metal.MTL4PipelineDataSetSerializer
	compiler    metal.MTL4Compiler
	archive     metal.MTL4Archive
	dir         string
	archivePath string
	metaPath    string
	key         Key
	loaded      bool
	invalidated bool
	closed      bool
}

// OpenMetal4 opens or creates a Metal 4 pipeline archive in dir keyed by key.
//
// If dev does not support Metal 4, OpenMetal4 returns [ErrMetal4Unsupported].
// When a valid on-disk archive matches key, OpenMetal4 loads it as an
// [metal.MTL4Archive] ([Metal4Archive.Loaded] returns true). Stale or corrupt
// files are automatically removed ([Metal4Archive.Invalidated] returns true).
func OpenMetal4(dev metal.MTLDevice, dir string, key Key) (*Metal4Archive, error) {
	if dev == nil || dev.GetID() == 0 {
		return nil, errors.New("metalcache: nil Metal device")
	}
	if !SupportsMetal4(dev) {
		return nil, ErrMetal4Unsupported
	}
	if dir == "" {
		return nil, errors.New("metalcache: empty cache directory")
	}
	if !key.Valid() {
		return nil, errors.New("metalcache: empty cache key")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("metalcache: create cache dir: %w", err)
	}

	stem := slotName(key.Label) + ".mtl4"
	archivePath := filepath.Join(dir, stem+".metallib")
	metaPath := filepath.Join(dir, stem+".meta.json")

	var (
		arch        metal.MTL4Archive
		loaded      bool
		invalidated bool
	)

	archiveExists := fileExists(archivePath)
	metaExists := fileExists(metaPath)

	if archiveExists && metaExists {
		stored, err := readMeta(metaPath)
		if err == nil && stored.Digest == key.Digest {
			nsURL := foundation.NewURLFileURLWithPath(archivePath)
			if nsURL.GetID() != 0 {
				a, loadErr := dev.NewArchiveWithURLError(nsURL)
				nsURL.Release()
				if loadErr == nil && a != nil && a.GetID() != 0 {
					arch = a
					loaded = true
				} else {
					_ = os.Remove(archivePath)
					_ = os.Remove(metaPath)
					invalidated = true
				}
			}
		} else {
			_ = os.Remove(archivePath)
			_ = os.Remove(metaPath)
			invalidated = true
		}
	} else if archiveExists || metaExists {
		_ = os.Remove(archivePath)
		_ = os.Remove(metaPath)
		invalidated = true
	}

	serDesc := metal.NewMTL4PipelineDataSetSerializerDescriptor()
	if serDesc.GetID() == 0 {
		if arch != nil && arch.GetID() != 0 {
			objectivec.ObjectFromID(arch.GetID()).Release()
		}
		return nil, errors.New("metalcache: allocate MTL4PipelineDataSetSerializerDescriptor failed")
	}
	serDesc.SetConfiguration(metal.MTL4PipelineDataSetSerializerConfigurationCaptureBinaries)
	ser := dev.NewPipelineDataSetSerializerWithDescriptor(serDesc)
	serDesc.Release()
	if ser == nil || ser.GetID() == 0 {
		if arch != nil && arch.GetID() != 0 {
			objectivec.ObjectFromID(arch.GetID()).Release()
		}
		return nil, errors.New("metalcache: newPipelineDataSetSerializerWithDescriptor returned nil")
	}

	compDesc := metal.NewMTL4CompilerDescriptor()
	if compDesc.GetID() == 0 {
		objectivec.ObjectFromID(ser.GetID()).Release()
		if arch != nil && arch.GetID() != 0 {
			objectivec.ObjectFromID(arch.GetID()).Release()
		}
		return nil, errors.New("metalcache: allocate MTL4CompilerDescriptor failed")
	}
	compDesc.SetPipelineDataSetSerializer(ser)
	if key.Label != "" {
		compDesc.SetLabel("metalcache:" + key.Label)
	}
	compiler, err := dev.NewCompilerWithDescriptorError(compDesc)
	compDesc.Release()
	if err != nil || compiler == nil || compiler.GetID() == 0 {
		objectivec.ObjectFromID(ser.GetID()).Release()
		if arch != nil && arch.GetID() != 0 {
			objectivec.ObjectFromID(arch.GetID()).Release()
		}
		if err != nil {
			return nil, fmt.Errorf("metalcache: create Metal 4 compiler: %w", err)
		}
		return nil, errors.New("metalcache: newCompilerWithDescriptor returned nil")
	}

	return &Metal4Archive{
		dev:         dev,
		serializer:  ser,
		compiler:    compiler,
		archive:     arch,
		dir:         dir,
		archivePath: archivePath,
		metaPath:    metaPath,
		key:         key,
		loaded:      loaded,
		invalidated: invalidated,
	}, nil
}

// Key returns the cache key associated with this Metal 4 archive.
func (m *Metal4Archive) Key() Key { return m.key }

// Path returns the on-disk path of the serialized Metal 4 archive.
func (m *Metal4Archive) Path() string { return m.archivePath }

// Loaded reports whether [OpenMetal4] loaded an existing valid archive from disk.
func (m *Metal4Archive) Loaded() bool { return m.loaded }

// Invalidated reports whether [OpenMetal4] discarded a stale or corrupt archive.
func (m *Metal4Archive) Invalidated() bool { return m.invalidated }

// Compiler returns the underlying [metal.MTL4Compiler] attached to the serializer.
func (m *Metal4Archive) Compiler() metal.MTL4Compiler {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.compiler
}

// Archive returns the loaded [metal.MTL4Archive], or nil if none was loaded.
func (m *Metal4Archive) Archive() metal.MTL4Archive {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.archive
}

// NewComputePipeline creates a compute pipeline state from desc.
//
// If an [metal.MTL4Archive] was loaded from disk, it first attempts to
// instantiate the pipeline directly from the archive. On a miss, it compiles
// the pipeline through the Metal 4 compiler (recording the compiled binary into
// the serializer for subsequent [Metal4Archive.Serialize]).
func (m *Metal4Archive) NewComputePipeline(desc metal.IMTL4ComputePipelineDescriptor) (metal.MTLComputePipelineState, error) {
	if desc == nil || desc.GetID() == 0 {
		return nil, errors.New("metalcache: nil Metal 4 compute pipeline descriptor")
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return nil, ErrClosed
	}

	if m.archive != nil && m.archive.GetID() != 0 {
		if pso, err := m.archive.NewComputePipelineStateWithDescriptorError(desc); err == nil && pso != nil && pso.GetID() != 0 {
			return pso, nil
		}
	}

	var taskOpts metal.IMTL4CompilerTaskOptions
	if m.archive != nil && m.archive.GetID() != 0 {
		opts := metal.NewMTL4CompilerTaskOptions()
		if opts.GetID() != 0 {
			defer opts.Release()
			opts.SetLookupArchives([]objectivec.IObject{m.archive})
			taskOpts = opts
		}
	}

	pso, err := m.compiler.NewComputePipelineStateWithDescriptorCompilerTaskOptionsError(desc, taskOpts)
	if err != nil {
		return nil, fmt.Errorf("metalcache: Metal 4 compile compute pipeline: %w", err)
	}
	if pso == nil || pso.GetID() == 0 {
		return nil, errors.New("metalcache: Metal 4 compile compute pipeline returned nil")
	}
	return pso, nil
}

// NewComputePipelineFromArchive instantiates a compute pipeline state strictly
// from the loaded [metal.MTL4Archive] without falling back to compilation.
func (m *Metal4Archive) NewComputePipelineFromArchive(desc metal.IMTL4ComputePipelineDescriptor) (metal.MTLComputePipelineState, error) {
	if desc == nil || desc.GetID() == 0 {
		return nil, errors.New("metalcache: nil Metal 4 compute pipeline descriptor")
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return nil, ErrClosed
	}
	if m.archive == nil || m.archive.GetID() == 0 {
		return nil, errors.New("metalcache: no Metal 4 archive loaded")
	}

	pso, err := m.archive.NewComputePipelineStateWithDescriptorError(desc)
	if err != nil {
		return nil, fmt.Errorf("metalcache: load from Metal 4 archive: %w", err)
	}
	if pso == nil || pso.GetID() == 0 {
		return nil, errors.New("metalcache: load from Metal 4 archive returned nil")
	}
	return pso, nil
}

// Serialize flushes all pipelines compiled by this archive's Metal 4 compiler
// to disk atomically via a temporary file and [os.Rename].
func (m *Metal4Archive) Serialize() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return ErrClosed
	}

	if err := os.MkdirAll(m.dir, 0o755); err != nil {
		return fmt.Errorf("metalcache: ensure cache dir: %w", err)
	}

	tmp, err := os.CreateTemp(m.dir, ".metalcache-mtl4-*.metallib.tmp")
	if err != nil {
		return fmt.Errorf("metalcache: create temp Metal 4 archive: %w", err)
	}
	tmpPath := tmp.Name()
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("metalcache: close temp Metal 4 archive: %w", err)
	}

	nsURL := foundation.NewURLFileURLWithPath(tmpPath)
	if nsURL.GetID() == 0 {
		_ = os.Remove(tmpPath)
		return errors.New("metalcache: create NSURL for temp Metal 4 archive failed")
	}
	ok, err := m.serializer.SerializeAsArchiveAndFlushToURLError(nsURL)
	nsURL.Release()
	if err != nil || !ok {
		_ = os.Remove(tmpPath)
		if err != nil {
			return fmt.Errorf("metalcache: serialize Metal 4 archive: %w", err)
		}
		return errors.New("metalcache: serialize Metal 4 archive returned false")
	}

	if err := os.Rename(tmpPath, m.archivePath); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("metalcache: rename Metal 4 archive: %w", err)
	}

	if err := writeMetaAtomic(m.dir, m.metaPath, m.key); err != nil {
		return err
	}
	return nil
}

// Close releases the underlying Metal 4 compiler, serializer, and archive objects.
// Calling Close more than once is a no-op.
func (m *Metal4Archive) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return nil
	}
	m.closed = true
	if m.archive != nil && m.archive.GetID() != 0 {
		objectivec.ObjectFromID(m.archive.GetID()).Release()
		m.archive = nil
	}
	if m.compiler != nil && m.compiler.GetID() != 0 {
		objectivec.ObjectFromID(m.compiler.GetID()).Release()
		m.compiler = nil
	}
	if m.serializer != nil && m.serializer.GetID() != 0 {
		objectivec.ObjectFromID(m.serializer.GetID()).Release()
		m.serializer = nil
	}
	return nil
}
