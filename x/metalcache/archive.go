//go:build darwin

package metalcache

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objectivec"
)

// ErrClosed is returned when an operation is attempted on a closed archive.
var ErrClosed = errors.New("metalcache: archive closed")

// Archive wraps an [metal.MTLBinaryArchive] backed by a keyed file on disk.
//
// Archive is safe for concurrent use by multiple goroutines.
type Archive struct {
	mu          sync.Mutex
	dev         metal.MTLDevice
	raw         metal.MTLBinaryArchive
	dir         string
	archivePath string
	metaPath    string
	key         Key
	loaded      bool
	invalidated bool
	closed      bool
}

// Open opens or creates a binary pipeline archive in dir keyed by key.
//
// If an archive exists in dir for key's slot and its metadata matches key,
// Open loads it from disk ([Archive.Loaded] returns true). If the metadata does
// not match key (for example after an MSL edit, GPU change, or macOS update) or
// the archive file is corrupt, Open removes the stale files, marks
// [Archive.Invalidated], and creates a fresh empty archive.
func Open(dev metal.MTLDevice, dir string, key Key) (*Archive, error) {
	if dev == nil || dev.GetID() == 0 {
		return nil, errors.New("metalcache: nil Metal device")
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

	stem := slotName(key.Label)
	archivePath := filepath.Join(dir, stem+".metallib")
	metaPath := filepath.Join(dir, stem+".meta.json")

	var (
		raw         metal.MTLBinaryArchive
		loaded      bool
		invalidated bool
	)

	archiveExists := fileExists(archivePath)
	metaExists := fileExists(metaPath)

	if archiveExists && metaExists {
		stored, err := readMeta(metaPath)
		if err == nil && stored.Digest == key.Digest {
			loadedArch, loadErr := openRawBinaryArchive(dev, archivePath)
			if loadErr == nil {
				raw = loadedArch
				loaded = true
			} else {
				// Archive file is unreadable or rejected by the driver; invalidate.
				_ = os.Remove(archivePath)
				_ = os.Remove(metaPath)
				invalidated = true
			}
		} else {
			// Key mismatch or corrupt metadata; invalidate stale cache.
			_ = os.Remove(archivePath)
			_ = os.Remove(metaPath)
			invalidated = true
		}
	} else if archiveExists || metaExists {
		// Incomplete cache pair; clean up and start fresh.
		_ = os.Remove(archivePath)
		_ = os.Remove(metaPath)
		invalidated = true
	}

	if raw == nil {
		emptyArch, err := openRawBinaryArchive(dev, "")
		if err != nil {
			return nil, fmt.Errorf("metalcache: create binary archive: %w", err)
		}
		raw = emptyArch
	}

	if key.Label != "" {
		raw.SetLabel("metalcache:" + key.Label)
	}

	return &Archive{
		dev:         dev,
		raw:         raw,
		dir:         dir,
		archivePath: archivePath,
		metaPath:    metaPath,
		key:         key,
		loaded:      loaded,
		invalidated: invalidated,
	}, nil
}

func openRawBinaryArchive(dev metal.MTLDevice, path string) (metal.MTLBinaryArchive, error) {
	desc := metal.NewMTLBinaryArchiveDescriptor()
	if desc.GetID() == 0 {
		return nil, errors.New("allocate MTLBinaryArchiveDescriptor failed")
	}
	defer desc.Release()

	if path != "" {
		nsURL := foundation.NewURLFileURLWithPath(path)
		if nsURL.GetID() == 0 {
			return nil, fmt.Errorf("create NSURL for %q failed", path)
		}
		defer nsURL.Release()
		desc.SetUrl(nsURL)
	}

	arch, err := dev.NewBinaryArchiveWithDescriptorError(desc)
	if err != nil {
		return nil, err
	}
	if arch == nil || arch.GetID() == 0 {
		return nil, errors.New("newBinaryArchiveWithDescriptor returned nil")
	}
	return arch, nil
}

// Key returns the cache key associated with this archive.
func (a *Archive) Key() Key { return a.key }

// Path returns the on-disk path of the serialized binary archive.
func (a *Archive) Path() string { return a.archivePath }

// Loaded reports whether [Open] loaded an existing valid archive from disk.
func (a *Archive) Loaded() bool { return a.loaded }

// Invalidated reports whether [Open] discarded a stale or corrupt archive
// before creating a fresh one.
func (a *Archive) Invalidated() bool { return a.invalidated }

// Raw returns the underlying [metal.MTLBinaryArchive].
func (a *Archive) Raw() metal.MTLBinaryArchive {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.raw
}

// AddComputePipeline compiles and adds the compute pipeline described by desc
// to the archive in memory. Call [Archive.Serialize] to persist added pipelines
// to disk.
func (a *Archive) AddComputePipeline(desc metal.IMTLComputePipelineDescriptor) error {
	if desc == nil || desc.GetID() == 0 {
		return errors.New("metalcache: nil compute pipeline descriptor")
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	if a.closed {
		return ErrClosed
	}

	ok, err := a.raw.AddComputePipelineFunctionsWithDescriptorError(desc)
	if err != nil {
		return fmt.Errorf("metalcache: add compute pipeline: %w", err)
	}
	if !ok {
		return errors.New("metalcache: add compute pipeline returned false")
	}
	return nil
}

// Serialize writes the archive and its key metadata to disk atomically using
// a temporary file in the cache directory followed by [os.Rename].
func (a *Archive) Serialize() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.closed {
		return ErrClosed
	}

	if err := os.MkdirAll(a.dir, 0o755); err != nil {
		return fmt.Errorf("metalcache: ensure cache dir: %w", err)
	}

	tmp, err := os.CreateTemp(a.dir, ".metalcache-*.metallib.tmp")
	if err != nil {
		return fmt.Errorf("metalcache: create temp archive: %w", err)
	}
	tmpPath := tmp.Name()
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("metalcache: close temp archive: %w", err)
	}

	nsURL := foundation.NewURLFileURLWithPath(tmpPath)
	if nsURL.GetID() == 0 {
		_ = os.Remove(tmpPath)
		return errors.New("metalcache: create NSURL for temp archive failed")
	}
	ok, err := a.raw.SerializeToURLError(nsURL)
	nsURL.Release()
	if err != nil || !ok {
		_ = os.Remove(tmpPath)
		if err != nil {
			return fmt.Errorf("metalcache: serialize archive: %w", err)
		}
		return errors.New("metalcache: serialize archive returned false")
	}

	if err := os.Rename(tmpPath, a.archivePath); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("metalcache: rename archive: %w", err)
	}

	if err := writeMetaAtomic(a.dir, a.metaPath, a.key); err != nil {
		return err
	}
	return nil
}

// NewComputePipeline creates a compute pipeline state from desc using this
// archive as a binary lookup cache. If the pipeline is not present in the
// archive, Metal compiles it normally.
func (a *Archive) NewComputePipeline(desc metal.IMTLComputePipelineDescriptor) (metal.MTLComputePipelineState, error) {
	return a.newComputePipeline(desc, metal.MTLPipelineOptionNone)
}

// NewComputePipelineStrict creates a compute pipeline state from desc and
// fails with an error if the compiled binary is not present in the archive
// ([metal.MTLPipelineOptionFailOnBinaryArchiveMiss]).
func (a *Archive) NewComputePipelineStrict(desc metal.IMTLComputePipelineDescriptor) (metal.MTLComputePipelineState, error) {
	return a.newComputePipeline(desc, metal.MTLPipelineOptionFailOnBinaryArchiveMiss)
}

func (a *Archive) newComputePipeline(desc metal.IMTLComputePipelineDescriptor, opts metal.MTLPipelineOption) (metal.MTLComputePipelineState, error) {
	if desc == nil || desc.GetID() == 0 {
		return nil, errors.New("metalcache: nil compute pipeline descriptor")
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	if a.closed {
		return nil, ErrClosed
	}

	desc.SetBinaryArchives([]objectivec.IObject{a.raw})

	pso, err := a.dev.NewComputePipelineStateWithDescriptorOptionsReflectionError(desc, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("metalcache: new compute pipeline: %w", err)
	}
	if pso == nil || pso.GetID() == 0 {
		return nil, errors.New("metalcache: new compute pipeline returned nil")
	}
	return pso, nil
}

// Close releases the underlying [metal.MTLBinaryArchive]. Calling Close more
// than once is a no-op.
func (a *Archive) Close() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.closed {
		return nil
	}
	a.closed = true
	if a.raw != nil && a.raw.GetID() != 0 {
		objectivec.ObjectFromID(a.raw.GetID()).Release()
		a.raw = nil
	}
	return nil
}

func fileExists(path string) bool {
	fi, err := os.Stat(path)
	return err == nil && !fi.IsDir()
}

func readMeta(path string) (Key, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Key{}, err
	}
	var k Key
	if err := json.Unmarshal(data, &k); err != nil {
		return Key{}, err
	}
	return k, nil
}

func writeMetaAtomic(dir, metaPath string, key Key) error {
	data, err := json.MarshalIndent(key, "", "  ")
	if err != nil {
		return fmt.Errorf("metalcache: marshal metadata: %w", err)
	}
	data = append(data, '\n')

	tmp, err := os.CreateTemp(dir, ".metalcache-*.meta.tmp")
	if err != nil {
		return fmt.Errorf("metalcache: create temp metadata: %w", err)
	}
	tmpPath := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
		return fmt.Errorf("metalcache: write temp metadata: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
		return fmt.Errorf("metalcache: sync temp metadata: %w", err)
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("metalcache: close temp metadata: %w", err)
	}
	if err := os.Rename(tmpPath, metaPath); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("metalcache: rename metadata: %w", err)
	}
	return nil
}
