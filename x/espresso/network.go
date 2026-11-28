//go:build darwin

package espresso

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"slices"
	"sort"
	"strings"
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/private/espresso"
)

// Network is a loaded Espresso neural network ready for execution.
type Network struct {
	net      espresso.EspressoNetwork
	plan     *Plan
	pnet     *PlanNetwork
	cnet     espresso.EspressoNetworkCStruct
	ctx      *Context
	binder   espresso.EspressoDataFrameExecutor
	storExec espresso.EspressoDataFrameStorageExecutor
	irJSON   []byte // original IR JSON for introspection

	mu     sync.Mutex
	closed bool
}

// objcPointer converts an Objective-C object ID (a C heap pointer) into an
// unsafe.Pointer without triggering go vet's unsafeptr check.
func objcPointer(id objc.ID) unsafe.Pointer {
	p := uintptr(id)
	return *(*unsafe.Pointer)(unsafe.Pointer(&p))
}

type networkConfig struct {
	computePath     int
	binSerializerID []byte
}

// NetworkOption configures network loading.
type NetworkOption func(*networkConfig)

// WithComputePath sets the compute path for network loading.
func WithComputePath(path int) NetworkOption {
	return func(c *networkConfig) {
		c.computePath = path
	}
}

// WithBinSerializerID sets the binary serializer ID for weight loading.
func WithBinSerializerID(id []byte) NetworkOption {
	return func(c *networkConfig) {
		c.binSerializerID = id
	}
}

// LoadNetwork loads a network from Espresso IR (JSON bytes) with optional binary weights.
//
// Note: The underlying EspressoNetwork.initWithJSFile:context:computePath: method
// is an internal CoreML framework entry point that requires the full CoreML model
// loading context (coremldata.bin, metadata.json, etc.). It cannot be called
// standalone with raw Espresso IR JSON. Use CompileAndLoadPackage for a
// package-backed model instead.
func (c *Context) LoadNetwork(ir []byte, opts ...NetworkOption) (*Network, error) {
	if c.isClosed() {
		return nil, ErrClosed
	}

	var cfg networkConfig
	for _, o := range opts {
		o(&cfg)
	}

	var net espresso.EspressoNetwork
	if cfg.binSerializerID != nil {
		net = espresso.NewEspressoNetworkWithJSFileBinSerializerIdContextComputePath(
			string(ir), string(cfg.binSerializerID), c.ctx, int32(cfg.computePath),
		)
	} else {
		net = espresso.NewEspressoNetworkWithJSFileContextComputePath(
			string(ir), c.ctx, int32(cfg.computePath),
		)
	}

	if net.GetID() == 0 {
		return nil, ErrNilNetwork
	}

	// The constructor can return a non-nil ObjC ID even when IR parsing
	// fails internally, leaving members uninitialized. Verify the network
	// populated its internal state before exposing it to callers.
	if !networkInitialized(net) {
		objc.Send[struct{}](net.GetID(), objc.Sel("release"))
		return nil, &Error{Op: "load", Err: fmt.Errorf("network object created but internal state is nil (IR parse may have failed)")}
	}

	binder := espresso.NewEspressoDataFrameExecutor()
	storExec := espresso.NewEspressoDataFrameStorageExecutor()

	n := &Network{
		net:      net,
		ctx:      c,
		binder:   binder,
		storExec: storExec,
		irJSON:   ir,
	}
	runtime.SetFinalizer(n, (*Network).Close)
	return n, nil
}

// LoadNetworkFromFile loads an Espresso network from a .espresso.net file
// using a C-API execution plan on the context's platform.
func (c *Context) LoadNetworkFromFile(path string, opts ...NetworkOption) (*Network, error) {
	if c.isClosed() {
		return nil, ErrClosed
	}

	ir, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("espresso load: %w", err)
	}

	plan, err := openPlanForPlatform(c.resolvedPlatform)
	if err != nil {
		return nil, err
	}
	pnet, err := plan.AddNetwork(path, StorageFP32)
	if err != nil {
		_ = plan.Close()
		return nil, err
	}
	if err := plan.Build(); err != nil {
		_ = plan.Close()
		return nil, err
	}

	binder := espresso.NewEspressoDataFrameExecutor()
	storExec := espresso.NewEspressoDataFrameStorageExecutor()

	n := &Network{
		plan:     plan,
		pnet:     pnet,
		cnet:     pnet.cnet,
		ctx:      c,
		binder:   binder,
		storExec: storExec,
		irJSON:   ir,
	}
	runtime.SetFinalizer(n, (*Network).Close)
	return n, nil
}

// outputNames returns the terminal output blob names declared in n.irJSON
// (top blobs not consumed as bottom by any layer, falling back to all top blobs).
func (n *Network) outputNames() []string {
	if len(n.irJSON) == 0 {
		return nil
	}
	var ir struct {
		Layers json.RawMessage `json:"layers"`
	}
	if err := json.Unmarshal(n.irJSON, &ir); err != nil || len(ir.Layers) == 0 {
		return nil
	}

	type rawLayer struct {
		Bottom json.RawMessage `json:"bottom"`
		Top    json.RawMessage `json:"top"`
	}
	var layers []rawLayer
	if err := json.Unmarshal(ir.Layers, &layers); err != nil {
		var layerMap map[string]rawLayer
		if err := json.Unmarshal(ir.Layers, &layerMap); err != nil {
			return nil
		}
		for _, l := range layerMap {
			layers = append(layers, l)
		}
	}

	parseBlobs := func(raw json.RawMessage) []string {
		if len(raw) == 0 {
			return nil
		}
		var s string
		if err := json.Unmarshal(raw, &s); err == nil {
			var out []string
			for _, part := range strings.Split(s, ",") {
				if part = strings.TrimSpace(part); part != "" {
					out = append(out, part)
				}
			}
			return out
		}
		var ss []string
		if err := json.Unmarshal(raw, &ss); err == nil {
			return ss
		}
		return nil
	}

	consumed := make(map[string]bool)
	var allTops []string
	seenTop := make(map[string]bool)
	for _, l := range layers {
		for _, b := range parseBlobs(l.Bottom) {
			consumed[b] = true
		}
		for _, top := range parseBlobs(l.Top) {
			if !seenTop[top] {
				seenTop[top] = true
				allTops = append(allTops, top)
			}
		}
	}

	var terminal []string
	for _, top := range allTops {
		if !consumed[top] {
			terminal = append(terminal, top)
		}
	}
	if len(terminal) > 0 {
		return terminal
	}
	return allTops
}

// LayerCount returns the number of layers in the network.
func (n *Network) LayerCount() int {
	if n.net.GetID() != 0 {
		return int(n.net.Layers_size())
	}
	return len(n.LayerNames())
}

// Close releases network resources.
func (n *Network) Close() error {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.closed {
		return nil
	}
	n.closed = true
	if n.binder.GetID() != 0 {
		n.binder.FreeTemporaryResources()
		objc.Send[struct{}](n.binder.GetID(), objc.Sel("release"))
		n.binder = espresso.EspressoDataFrameExecutor{}
	}
	if n.storExec.GetID() != 0 {
		objc.Send[struct{}](n.storExec.GetID(), objc.Sel("release"))
		n.storExec = espresso.EspressoDataFrameStorageExecutor{}
	}
	if n.net.GetID() != 0 {
		n.net.Wipe_layers_blobs()
		objc.Send[struct{}](n.net.GetID(), objc.Sel("release"))
		n.net = espresso.EspressoNetwork{}
	}
	var planErr error
	if n.plan != nil {
		planErr = n.plan.Close()
		n.plan = nil
		n.pnet = nil
	}
	n.cnet = espresso.EspressoNetworkCStruct{}
	runtime.SetFinalizer(n, nil)
	return planErr
}

// LayerNames returns the names of all layers in topological order when
// represented as a JSON array, or sorted keys when represented as a map.
func (n *Network) LayerNames() []string {
	if len(n.irJSON) == 0 {
		return nil
	}
	var arrIR struct {
		Layers []struct {
			Name string `json:"name"`
		} `json:"layers"`
	}
	if err := json.Unmarshal(n.irJSON, &arrIR); err == nil && len(arrIR.Layers) > 0 {
		names := make([]string, 0, len(arrIR.Layers))
		for _, l := range arrIR.Layers {
			if l.Name != "" {
				names = append(names, l.Name)
			}
		}
		return names
	}
	var mapIR struct {
		Layers map[string]json.RawMessage `json:"layers"`
	}
	if err := json.Unmarshal(n.irJSON, &mapIR); err != nil {
		return nil
	}
	names := make([]string, 0, len(mapIR.Layers))
	for k := range mapIR.Layers {
		names = append(names, k)
	}
	sort.Strings(names)
	return names
}

// HasLayer reports whether the network contains a layer with the given name.
func (n *Network) HasLayer(name string) bool {
	return slices.Contains(n.LayerNames(), name)
}

// networkInitialized checks that an EspressoNetwork has populated internal
// state after construction. The ObjC init can succeed (non-nil ID) but
// leave members uninitialized when IR parsing fails silently — accessing
// those members via objc_msgSend dereferences nil and causes a fatal
// SIGSEGV (not recoverable in Go).
//
// EspressoNetwork has a single ivar: _net (shared_ptr<Espresso::net>) at
// offset 8. The shared_ptr layout is {__ptr_, __cntrl_} — two pointers.
// If init fails, __ptr_ (the first pointer in the shared_ptr, at the ivar
// offset) will be nil. We read it directly via the ObjC runtime API,
// avoiding objc_msgSend entirely.
// networkNetPointer reads the raw Espresso::net* pointer from the _net
// (std::shared_ptr<Espresso::net>) ivar of an EspressoNetwork without invoking
// the C++ by-value -net accessor.
func networkNetPointer(net espresso.EspressoNetwork) (ptr unsafe.Pointer, foundIvar bool) {
	id := net.GetID()
	if id == 0 {
		return nil, true
	}
	obj := objectivec.Object{ID: id}
	cls := objectivec.Object_getClass(obj)
	if uintptr(cls) == 0 {
		return nil, true
	}

	// Look up the _net ivar (shared_ptr<Espresso::net>) on EspressoNetwork.
	// This reads class metadata, not instance memory, so it's always safe.
	ivar := objectivec.Class_getInstanceVariable(cls, "_net")
	if ivar == 0 {
		return nil, false
	}

	// Read the first pointer in the shared_ptr (__ptr_) at the ivar's offset.
	// This is a direct memory read from alloc'd memory — no objc_msgSend.
	offset := objectivec.Ivar_getOffset(ivar)
	raw := *(*uintptr)(unsafe.Add(objcPointer(id), offset))
	if raw == 0 {
		return nil, true
	}
	return *(*unsafe.Pointer)(unsafe.Pointer(&raw)), true
}

func networkInitialized(net espresso.EspressoNetwork) bool {
	ptr, foundIvar := networkNetPointer(net)
	if !foundIvar {
		// Ivar not found — can't validate; assume OK to avoid
		// breaking on future framework versions that rename the ivar.
		return true
	}
	return ptr != nil
}
