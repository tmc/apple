package quant

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
)

// DType identifies a safetensors element data type.
type DType string

const (
	DTypeF8E4M3 DType = "F8_E4M3"
	DTypeBF16   DType = "BF16"
	DTypeF16    DType = "F16"
	DTypeF32    DType = "F32"
	DTypeF64    DType = "F64"
	DTypeU2     DType = "U2"
	DTypeI4     DType = "I4"
	DTypeU4     DType = "U4"
	DTypeI8     DType = "I8"
	DTypeU8     DType = "U8"
	DTypeI16    DType = "I16"
	DTypeU16    DType = "U16"
	DTypeI32    DType = "I32"
	DTypeU32    DType = "U32"
	DTypeI64    DType = "I64"
	DTypeU64    DType = "U64"
	DTypeBool   DType = "BOOL"
)

// Bits returns the bit width of a single element of d, or 0 if unknown.
func (d DType) Bits() int {
	switch d {
	case DTypeU2:
		return 2
	case DTypeI4, DTypeU4:
		return 4
	case DTypeF8E4M3, DTypeI8, DTypeU8, DTypeBool:
		return 8
	case DTypeBF16, DTypeF16, DTypeI16, DTypeU16:
		return 16
	case DTypeF32, DTypeI32, DTypeU32:
		return 32
	case DTypeF64, DTypeI64, DTypeU64:
		return 64
	default:
		return 0
	}
}

// TensorMeta describes one tensor entry in a safetensors header.
type TensorMeta struct {
	Name        string
	DType       DType
	Shape       []int
	DataOffsets [2]int64 // byte range [start, end) relative to the data section
}

// NumBytes returns the byte length of the tensor payload.
func (m TensorMeta) NumBytes() int64 {
	return m.DataOffsets[1] - m.DataOffsets[0]
}

// NumElements returns the product of the tensor shape dimensions (1 for scalars).
func (m TensorMeta) NumElements() int64 {
	n := int64(1)
	for _, d := range m.Shape {
		n *= int64(d)
	}
	return n
}

// FileOffset returns the absolute byte offset of the tensor payload within the
// safetensors file given the file's dataOffset (8 + headerSize).
func (m TensorMeta) FileOffset(dataOffset int64) int64 {
	return dataOffset + m.DataOffsets[0]
}

const maxSafetensorsHeaderBytes = 256 << 20 // 256 MiB sanity limit

// SafetensorsFile provides zero-copy, mmap-backed read access to a Hugging Face
// safetensors weight file using syscall.Mmap and the standard library only.
//
// Slices returned by TensorBytes alias the read-only memory mapping directly and
// remain valid only until Close is called.
type SafetensorsFile struct {
	path       string
	fileSize   int64
	headerSize int64
	dataOffset int64
	metadata   map[string]string
	tensors    map[string]TensorMeta
	names      []string

	mu     sync.RWMutex
	mapped []byte
}

type rawTensorHeader struct {
	DType       DType    `json:"dtype"`
	Shape       []int    `json:"shape"`
	DataOffsets [2]int64 `json:"data_offsets"`
}

// OpenSafetensors memory-maps path read-only and parses its JSON header without
// copying any tensor payload bytes. Call Close when finished to unmap the file.
func OpenSafetensors(path string) (*SafetensorsFile, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("quant: open safetensors %q: %w", path, err)
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return nil, fmt.Errorf("quant: stat safetensors %q: %w", path, err)
	}
	fileSize := info.Size()
	if fileSize < 8 {
		return nil, fmt.Errorf("quant: safetensors %q too small (%d bytes)", path, fileSize)
	}

	mapped, err := syscall.Mmap(int(f.Fd()), 0, int(fileSize), syscall.PROT_READ, syscall.MAP_SHARED)
	if err != nil {
		return nil, fmt.Errorf("quant: mmap safetensors %q (%d bytes): %w", path, fileSize, err)
	}

	sf, err := parseSafetensorsMapping(path, mapped)
	if err != nil {
		_ = syscall.Munmap(mapped)
		return nil, err
	}
	return sf, nil
}

func parseSafetensorsMapping(path string, mapped []byte) (*SafetensorsFile, error) {
	fileSize := int64(len(mapped))
	headerSize := binary.LittleEndian.Uint64(mapped[:8])
	if headerSize == 0 || headerSize > maxSafetensorsHeaderBytes || int64(headerSize) > fileSize-8 {
		return nil, fmt.Errorf("quant: safetensors %q invalid header size %d (file size %d)", path, headerSize, fileSize)
	}

	dataOffset := int64(8 + headerSize)
	dataLen := fileSize - dataOffset

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(mapped[8:dataOffset], &raw); err != nil {
		return nil, fmt.Errorf("quant: parse safetensors header %q: %w", path, err)
	}

	metadata := make(map[string]string)
	tensors := make(map[string]TensorMeta, len(raw))
	names := make([]string, 0, len(raw))

	for k, v := range raw {
		if k == "__metadata__" {
			if err := json.Unmarshal(v, &metadata); err != nil {
				return nil, fmt.Errorf("quant: parse safetensors __metadata__ %q: %w", path, err)
			}
			continue
		}
		var rt rawTensorHeader
		if err := json.Unmarshal(v, &rt); err != nil {
			return nil, fmt.Errorf("quant: parse tensor %q header in %q: %w", k, path, err)
		}
		start, end := rt.DataOffsets[0], rt.DataOffsets[1]
		if start < 0 || end < start || end > dataLen {
			return nil, fmt.Errorf("quant: tensor %q offsets [%d, %d) out of data range [0, %d)", k, start, end, dataLen)
		}
		for _, d := range rt.Shape {
			if d < 0 {
				return nil, fmt.Errorf("quant: tensor %q has negative shape dimension %d", k, d)
			}
		}
		tensors[k] = TensorMeta{
			Name:        k,
			DType:       rt.DType,
			Shape:       rt.Shape,
			DataOffsets: rt.DataOffsets,
		}
		names = append(names, k)
	}
	slices.Sort(names)

	return &SafetensorsFile{
		path:       path,
		fileSize:   fileSize,
		headerSize: int64(headerSize),
		dataOffset: dataOffset,
		metadata:   metadata,
		tensors:    tensors,
		names:      names,
		mapped:     mapped,
	}, nil
}

// Close releases the underlying memory mapping. Calling Close more than once is a no-op.
func (sf *SafetensorsFile) Close() error {
	if sf == nil {
		return nil
	}
	sf.mu.Lock()
	defer sf.mu.Unlock()
	if sf.mapped == nil {
		return nil
	}
	err := syscall.Munmap(sf.mapped)
	sf.mapped = nil
	if err != nil {
		return fmt.Errorf("quant: munmap safetensors %q: %w", sf.path, err)
	}
	return nil
}

// Path returns the filesystem path of the opened safetensors file.
func (sf *SafetensorsFile) Path() string { return sf.path }

// FileSize returns the total size in bytes of the safetensors file.
func (sf *SafetensorsFile) FileSize() int64 { return sf.fileSize }

// HeaderSize returns the byte length of the JSON header.
func (sf *SafetensorsFile) HeaderSize() int64 { return sf.headerSize }

// DataOffset returns the absolute byte offset where the tensor data section begins (8 + HeaderSize).
func (sf *SafetensorsFile) DataOffset() int64 { return sf.dataOffset }

// TensorCount returns the number of tensors declared in the header.
func (sf *SafetensorsFile) TensorCount() int { return len(sf.names) }

// TensorNames returns a sorted copy of all tensor names in the file.
func (sf *SafetensorsFile) TensorNames() []string {
	out := make([]string, len(sf.names))
	copy(out, sf.names)
	return out
}

// Metadata returns a shallow copy of the __metadata__ string map.
func (sf *SafetensorsFile) Metadata() map[string]string {
	out := make(map[string]string, len(sf.metadata))
	for k, v := range sf.metadata {
		out[k] = v
	}
	return out
}

// MetadataValue returns a single value from the __metadata__ header section.
func (sf *SafetensorsFile) MetadataValue(key string) (string, bool) {
	v, ok := sf.metadata[key]
	return v, ok
}

// Tensor returns metadata for the named tensor.
func (sf *SafetensorsFile) Tensor(name string) (TensorMeta, bool) {
	m, ok := sf.tensors[name]
	return m, ok
}

// TensorBytes returns a zero-copy read-only byte slice directly backed by the
// mmap region for the named tensor. The slice must not be mutated and is only
// valid until Close is called.
func (sf *SafetensorsFile) TensorBytes(name string) ([]byte, TensorMeta, error) {
	m, ok := sf.tensors[name]
	if !ok {
		return nil, TensorMeta{}, fmt.Errorf("quant: tensor %q not found in %q", name, sf.path)
	}
	sf.mu.RLock()
	mapped := sf.mapped
	sf.mu.RUnlock()
	if mapped == nil {
		return nil, TensorMeta{}, fmt.Errorf("quant: safetensors %q is closed", sf.path)
	}
	start := sf.dataOffset + m.DataOffsets[0]
	end := sf.dataOffset + m.DataOffsets[1]
	// Cap the slice to its exact length so callers cannot append into adjacent tensors.
	return mapped[start:end:end], m, nil
}

// ReadInt32 decodes an I32 tensor into a newly allocated []int32 slice.
func (sf *SafetensorsFile) ReadInt32(name string) ([]int32, TensorMeta, error) {
	raw, meta, err := sf.TensorBytes(name)
	if err != nil {
		return nil, TensorMeta{}, err
	}
	if meta.DType != DTypeI32 {
		return nil, meta, fmt.Errorf("quant: tensor %q dtype %s, want I32", name, meta.DType)
	}
	if len(raw)%4 != 0 {
		return nil, meta, fmt.Errorf("quant: tensor %q byte len %d not divisible by 4", name, len(raw))
	}
	out := make([]int32, len(raw)/4)
	for i := range out {
		out[i] = int32(binary.LittleEndian.Uint32(raw[4*i : 4*i+4]))
	}
	return out, meta, nil
}

// ReadFloat32 decodes an F32, BF16, or F16 tensor into a newly allocated []float32 slice.
func (sf *SafetensorsFile) ReadFloat32(name string) ([]float32, TensorMeta, error) {
	raw, meta, err := sf.TensorBytes(name)
	if err != nil {
		return nil, TensorMeta{}, err
	}
	switch meta.DType {
	case DTypeF32:
		if len(raw)%4 != 0 {
			return nil, meta, fmt.Errorf("quant: tensor %q byte len %d not divisible by 4", name, len(raw))
		}
		out := make([]float32, len(raw)/4)
		for i := range out {
			out[i] = math.Float32frombits(binary.LittleEndian.Uint32(raw[4*i : 4*i+4]))
		}
		return out, meta, nil
	case DTypeBF16:
		if len(raw)%2 != 0 {
			return nil, meta, fmt.Errorf("quant: tensor %q byte len %d not divisible by 2", name, len(raw))
		}
		out := make([]float32, len(raw)/2)
		for i := range out {
			out[i] = BF16ToFloat32(binary.LittleEndian.Uint16(raw[2*i : 2*i+2]))
		}
		return out, meta, nil
	case DTypeF16:
		if len(raw)%2 != 0 {
			return nil, meta, fmt.Errorf("quant: tensor %q byte len %d not divisible by 2", name, len(raw))
		}
		out := make([]float32, len(raw)/2)
		for i := range out {
			out[i] = F16ToFloat32(binary.LittleEndian.Uint16(raw[2*i : 2*i+2]))
		}
		return out, meta, nil
	default:
		return nil, meta, fmt.Errorf("quant: tensor %q dtype %s cannot be decoded as float32", name, meta.DType)
	}
}

// BF16ToFloat32 converts an IEEE bfloat16 bit pattern to float32.
func BF16ToFloat32(bits uint16) float32 {
	return math.Float32frombits(uint32(bits) << 16)
}

// Float32ToBF16 converts a float32 to IEEE bfloat16 using round-to-nearest-even.
func Float32ToBF16(f float32) uint16 {
	u := math.Float32bits(f)
	if (u & 0x7FFFFFFF) > 0x7F800000 {
		// NaN: quieten and preserve payload.
		return uint16((u >> 16) | 0x0040)
	}
	roundingBias := uint32(0x7FFF) + ((u >> 16) & 1)
	return uint16((u + roundingBias) >> 16)
}

// F16ToFloat32 converts an IEEE 754 binary16 bit pattern to float32.
func F16ToFloat32(h uint16) float32 {
	sign := uint32(h>>15) << 31
	exp := uint32((h >> 10) & 0x1F)
	frac := uint32(h & 0x03FF)
	switch exp {
	case 0:
		if frac == 0 {
			return math.Float32frombits(sign)
		}
		// Subnormal.
		for (frac & 0x0400) == 0 {
			frac <<= 1
			exp--
		}
		exp++
		frac &= ^uint32(0x0400)
		return math.Float32frombits(sign | ((exp + 112) << 23) | (frac << 13))
	case 31:
		return math.Float32frombits(sign | 0x7F800000 | (frac << 13))
	default:
		return math.Float32frombits(sign | ((exp + 112) << 23) | (frac << 13))
	}
}

// Tree returns a ParameterTree rooted at the top of sf.
func (sf *SafetensorsFile) Tree() *ParameterTree {
	return &ParameterTree{sf: sf}
}

// ParameterTree provides Uzu-compatible dotted-prefix navigation over a
// SafetensorsFile's tensors and __metadata__ entries.
type ParameterTree struct {
	sf     *SafetensorsFile
	prefix string
}

// Subtree returns a child ParameterTree with "<name>." appended to its prefix.
func (t *ParameterTree) Subtree(name string) *ParameterTree {
	return &ParameterTree{
		sf:     t.sf,
		prefix: t.prefix + name + ".",
	}
}

// Prefix returns the current dotted prefix (e.g. "transformer.layers.0.mlp.body.").
func (t *ParameterTree) Prefix() string { return t.prefix }

// HasMetadata reports whether the named key exists in __metadata__ under this subtree.
func (t *ParameterTree) HasMetadata(name string) bool {
	_, ok := t.sf.MetadataValue(t.prefix + name)
	return ok
}

// MetadataJSON parses a JSON-encoded string from __metadata__ under this subtree into dst.
func (t *ParameterTree) MetadataJSON(name string, dst any) error {
	key := t.prefix + name
	raw, ok := t.sf.MetadataValue(key)
	if !ok {
		return fmt.Errorf("quant: metadata key %q not found", key)
	}
	if err := json.Unmarshal([]byte(raw), dst); err != nil {
		return fmt.Errorf("quant: decode metadata %q: %w", key, err)
	}
	return nil
}

// TensorBytes returns a zero-copy slice for the named tensor under this subtree,
// validating dtype and (when wantShape is non-nil) exact shape.
func (t *ParameterTree) TensorBytes(name string, wantShape []int, wantDType DType) ([]byte, TensorMeta, error) {
	key := t.prefix + name
	raw, meta, err := t.sf.TensorBytes(key)
	if err != nil {
		return nil, TensorMeta{}, err
	}
	if wantDType != "" && meta.DType != wantDType {
		return nil, meta, fmt.Errorf("quant: tensor %q dtype %s, want %s", key, meta.DType, wantDType)
	}
	if wantShape != nil && !slices.Equal(meta.Shape, wantShape) {
		return nil, meta, fmt.Errorf("quant: tensor %q shape %v, want %v", key, meta.Shape, wantShape)
	}
	return raw, meta, nil
}

// ReadInt32 reads and validates an I32 tensor under this subtree.
func (t *ParameterTree) ReadInt32(name string, wantShape []int) ([]int32, error) {
	key := t.prefix + name
	vals, meta, err := t.sf.ReadInt32(key)
	if err != nil {
		return nil, err
	}
	if wantShape != nil && !slices.Equal(meta.Shape, wantShape) {
		return nil, fmt.Errorf("quant: tensor %q shape %v, want %v", key, meta.Shape, wantShape)
	}
	return vals, nil
}

// ReadFloat32 reads and validates an F32/BF16/F16 tensor under this subtree.
func (t *ParameterTree) ReadFloat32(name string, wantShape []int) ([]float32, error) {
	key := t.prefix + name
	vals, meta, err := t.sf.ReadFloat32(key)
	if err != nil {
		return nil, err
	}
	if wantShape != nil && !slices.Equal(meta.Shape, wantShape) {
		return nil, fmt.Errorf("quant: tensor %q shape %v, want %v", key, meta.Shape, wantShape)
	}
	return vals, nil
}

// SafetensorsWriteEntry describes one tensor to serialize with WriteSafetensors.
type SafetensorsWriteEntry struct {
	Name  string
	DType DType
	Shape []int
	Data  []byte
}

// WriteSafetensors writes a valid safetensors file to path. It is intended for
// unit tests, synthetic fixtures, and mutation-testing harnesses.
func WriteSafetensors(path string, metadata map[string]string, entries []SafetensorsWriteEntry) error {
	headerMap := make(map[string]any, len(entries)+1)
	if len(metadata) > 0 {
		headerMap["__metadata__"] = metadata
	}
	var offset int64
	for _, e := range entries {
		end := offset + int64(len(e.Data))
		headerMap[e.Name] = rawTensorHeader{
			DType:       e.DType,
			Shape:       e.Shape,
			DataOffsets: [2]int64{offset, end},
		}
		offset = end
	}
	headerJSON, err := json.Marshal(headerMap)
	if err != nil {
		return fmt.Errorf("quant: marshal safetensors header: %w", err)
	}
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("quant: create safetensors %q: %w", path, err)
	}
	var lenBuf [8]byte
	binary.LittleEndian.PutUint64(lenBuf[:], uint64(len(headerJSON)))
	if _, err := f.Write(lenBuf[:]); err != nil {
		f.Close()
		return err
	}
	if _, err := f.Write(headerJSON); err != nil {
		f.Close()
		return err
	}
	for _, e := range entries {
		if _, err := f.Write(e.Data); err != nil {
			f.Close()
			return err
		}
	}
	return f.Close()
}

// FindHFSnapshot locates the local Hugging Face hub snapshot directory for
// repoID (e.g. "trymirai/Qwen4-35B-A3B-S") under $HF_HUB_CACHE or
// ~/.cache/huggingface/hub. It returns an error if no snapshot is present.
func FindHFSnapshot(repoID string) (string, error) {
	cacheDir := os.Getenv("HF_HUB_CACHE")
	if cacheDir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("quant: resolve home dir: %w", err)
		}
		cacheDir = filepath.Join(home, ".cache", "huggingface", "hub")
	}
	repoDir := filepath.Join(cacheDir, "models--"+strings.ReplaceAll(repoID, "/", "--"))
	refPath := filepath.Join(repoDir, "refs", "main")
	if refBytes, err := os.ReadFile(refPath); err == nil {
		rev := strings.TrimSpace(string(refBytes))
		if rev != "" {
			snap := filepath.Join(repoDir, "snapshots", rev)
			if st, err := os.Stat(filepath.Join(snap, "model.safetensors")); err == nil && !st.IsDir() {
				return snap, nil
			}
		}
	}
	snapsDir := filepath.Join(repoDir, "snapshots")
	entries, err := os.ReadDir(snapsDir)
	if err != nil {
		return "", fmt.Errorf("quant: HF snapshot for %q not found in %q: %w", repoID, repoDir, err)
	}
	for _, e := range entries {
		if e.IsDir() {
			snap := filepath.Join(snapsDir, e.Name())
			if _, err := os.Stat(filepath.Join(snap, "model.safetensors")); err == nil {
				return snap, nil
			}
		}
	}
	return "", fmt.Errorf("quant: no complete HF snapshot with model.safetensors for %q in %q", repoID, snapsDir)
}
