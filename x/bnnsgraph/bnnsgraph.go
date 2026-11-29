//go:build darwin

package bnnsgraph

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/accelerate"
)

const sizeMax = ^uintptr(0)

// CompileOptions configures [CompileFromFile].
// A nil *CompileOptions uses BNNSGraph's defaults (multi-threaded, optimize
// for performance, compile in memory).
type CompileOptions struct {
	// Function restricts compilation to a single named function in the model.
	// Empty compiles all functions.
	Function string

	// SingleThread compiles the graph to execute on a single thread.
	SingleThread bool

	// GenerateDebugInfo includes debug metadata in the compiled graph.
	GenerateDebugInfo bool

	// OptimizationPreference selects performance (default, 0) or IR size.
	OptimizationPreference accelerate.BNNSGraphOptimizationPreference

	// OutputPath, when non-empty, writes the compiled graph directly to disk
	// and memory-maps it read-only instead of holding it in heap memory.
	OutputPath string
}

// Argument is one input or output binding passed to [Context.Execute].
//
// Its layout matches C's bnns_graph_argument_t: either a raw data pointer
// and byte length (for [accelerate.BNNSGraphArgumentTypePointer], the default)
// or a pointer to an [accelerate.BNNSTensor] (for
// [accelerate.BNNSGraphArgumentTypeTensor]).
type Argument struct {
	Data unsafe.Pointer
	Size uintptr
}

// PointerArg builds a raw-pointer [Argument] referencing the backing memory of s.
func PointerArg[T any](s []T) Argument {
	if len(s) == 0 {
		return Argument{}
	}
	var zero T
	return Argument{
		Data: unsafe.Pointer(&s[0]),
		Size: uintptr(len(s)) * unsafe.Sizeof(zero),
	}
}

// Float32Arg builds a raw-pointer [Argument] for a float32 slice.
func Float32Arg(s []float32) Argument {
	return PointerArg(s)
}

// BytesArg builds a raw-pointer [Argument] for a byte slice.
func BytesArg(b []byte) Argument {
	return PointerArg(b)
}

// TensorArg builds a tensor [Argument] pointing at t.
// Requires [Context.SetArgumentType](accelerate.BNNSGraphArgumentTypeTensor).
func TensorArg(t *accelerate.BNNSTensor) Argument {
	return Argument{Data: unsafe.Pointer(t)}
}

// NewWorkspace allocates a page-aligned scratch buffer of at least size bytes
// suitable for [Context.Execute]. If size <= 0, it returns nil.
func NewWorkspace(size int) []byte {
	if size <= 0 {
		return nil
	}
	pageSize := os.Getpagesize()
	raw := make([]byte, size+pageSize)
	addr := uintptr(unsafe.Pointer(&raw[0]))
	rem := int(addr % uintptr(pageSize))
	off := 0
	if rem != 0 {
		off = pageSize - rem
	}
	return raw[off : off+size : off+size]
}

// Graph is an immutable compiled BNNSGraph ready to create execution contexts.
// The zero value is not usable; create one with [CompileFromFile].
type Graph struct {
	syms   *abiSyms
	data   uintptr
	size   uintptr
	mmaped bool

	fnName      string
	fnBytes     []byte
	inputNames  []string
	outputNames []string
	argNames    []string
	argPos      map[string]int
	funcNames   []string
}

// CompileFromFile compiles the .mlmodelc bundle at mlmodelcPath into a [Graph].
func CompileFromFile(mlmodelcPath string, opts *CompileOptions) (*Graph, error) {
	if mlmodelcPath == "" {
		return nil, errors.New("bnnsgraph: empty mlmodelc path")
	}
	syms, err := loadABI()
	if err != nil {
		return nil, err
	}

	optData, optSize, _ := purego.SyscallN(syms.compileOptionsMakeDefault)
	if optData == 0 {
		return nil, errors.New("bnnsgraph: BNNSGraphCompileOptionsMakeDefault failed")
	}
	defer purego.SyscallN(syms.compileOptionsDestroy, optData, optSize)

	var fnName string
	var mmaped bool
	if opts != nil {
		fnName = opts.Function
		if opts.SingleThread {
			purego.SyscallN(syms.compileOptionsSetTargetSingleThread, optData, optSize, 1)
		}
		if opts.GenerateDebugInfo {
			purego.SyscallN(syms.compileOptionsSetGenerateDebugInfo, optData, optSize, 1)
		}
		if opts.OptimizationPreference != 0 {
			purego.SyscallN(syms.compileOptionsSetOptimizationPref, optData, optSize, uintptr(opts.OptimizationPreference))
		}
		if opts.OutputPath != "" {
			outBytes := cStringBytes(opts.OutputPath)
			purego.SyscallN(syms.compileOptionsSetOutputPath, optData, optSize, cStringPtr(outBytes))
			runtime.KeepAlive(outBytes)
			mmaped = true
		}
	}

	pathBytes := cStringBytes(mlmodelcPath)
	fnBytes := cStringBytes(fnName)
	gData, gSize, _ := purego.SyscallN(
		syms.compileFromFile,
		cStringPtr(pathBytes),
		cStringPtr(fnBytes),
		optData,
		optSize,
	)
	runtime.KeepAlive(pathBytes)
	runtime.KeepAlive(fnBytes)

	if gData == 0 || gSize == 0 {
		return nil, fmt.Errorf("bnnsgraph: compile %q failed", mlmodelcPath)
	}

	g := &Graph{
		syms:    syms,
		data:    gData,
		size:    gSize,
		mmaped:  mmaped,
		fnName:  fnName,
		fnBytes: fnBytes,
	}

	if err := g.populateMetadata(); err != nil {
		_ = g.Close()
		return nil, err
	}
	return g, nil
}

func (g *Graph) populateMetadata() error {
	fnPtr := cStringPtr(g.fnBytes)

	// Query function names.
	fnCount, _, _ := purego.SyscallN(g.syms.getFunctionCount, g.data, g.size)
	if fnCount == sizeMax {
		return errors.New("bnnsgraph: query function count failed")
	}
	if fnCount > 0 {
		ptrs := make([]*byte, fnCount)
		rc, _, _ := purego.SyscallN(
			g.syms.getFunctionNames,
			g.data, g.size,
			fnCount,
			uintptr(unsafe.Pointer(&ptrs[0])),
		)
		runtime.KeepAlive(ptrs)
		if int32(rc) != 0 {
			return fmt.Errorf("bnnsgraph: query function names failed: %d", int32(rc))
		}
		g.funcNames = make([]string, fnCount)
		for i, p := range ptrs {
			g.funcNames[i] = goString(p)
		}
	}

	// If no specific function was requested and multiple exist, default to the
	// first function so metadata queries succeed.
	if len(g.fnBytes) == 0 && len(g.funcNames) > 1 {
		g.fnName = g.funcNames[0]
		g.fnBytes = cStringBytes(g.fnName)
		fnPtr = cStringPtr(g.fnBytes)
	}

	var err error
	g.inputNames, err = g.queryNames(g.syms.getInputCount, g.syms.getInputNames, fnPtr, "input")
	if err != nil {
		return err
	}
	g.outputNames, err = g.queryNames(g.syms.getOutputCount, g.syms.getOutputNames, fnPtr, "output")
	if err != nil {
		return err
	}
	g.argNames, err = g.queryNames(g.syms.getArgumentCount, g.syms.getArgumentNames, fnPtr, "argument")
	if err != nil {
		return err
	}

	g.argPos = make(map[string]int, len(g.argNames))
	for _, name := range g.argNames {
		nb := cStringBytes(name)
		pos, _, _ := purego.SyscallN(g.syms.getArgumentPos, g.data, g.size, fnPtr, cStringPtr(nb))
		runtime.KeepAlive(nb)
		if pos != sizeMax {
			g.argPos[name] = int(pos)
		}
	}
	runtime.KeepAlive(g.fnBytes)
	return nil
}

func (g *Graph) queryNames(countSym, namesSym, fnPtr uintptr, kind string) ([]string, error) {
	n, _, _ := purego.SyscallN(countSym, g.data, g.size, fnPtr)
	if n == sizeMax {
		return nil, fmt.Errorf("bnnsgraph: query %s count failed", kind)
	}
	if n == 0 {
		return nil, nil
	}
	ptrs := make([]*byte, n)
	rc, _, _ := purego.SyscallN(
		namesSym,
		g.data, g.size,
		fnPtr,
		n,
		uintptr(unsafe.Pointer(&ptrs[0])),
	)
	runtime.KeepAlive(ptrs)
	if int32(rc) != 0 {
		return nil, fmt.Errorf("bnnsgraph: query %s names failed: %d", kind, int32(rc))
	}
	names := make([]string, n)
	for i, p := range ptrs {
		names[i] = goString(p)
	}
	return names, nil
}

// Size returns the compiled graph size in bytes.
func (g *Graph) Size() int {
	if g == nil {
		return 0
	}
	return int(g.size)
}

// FunctionNames returns the callable function names in the graph.
func (g *Graph) FunctionNames() []string {
	if g == nil || len(g.funcNames) == 0 {
		return nil
	}
	out := make([]string, len(g.funcNames))
	copy(out, g.funcNames)
	return out
}

// InputNames returns the input argument names for the graph's function.
func (g *Graph) InputNames() []string {
	if g == nil || len(g.inputNames) == 0 {
		return nil
	}
	out := make([]string, len(g.inputNames))
	copy(out, g.inputNames)
	return out
}

// OutputNames returns the output argument names for the graph's function.
func (g *Graph) OutputNames() []string {
	if g == nil || len(g.outputNames) == 0 {
		return nil
	}
	out := make([]string, len(g.outputNames))
	copy(out, g.outputNames)
	return out
}

// ArgumentNames returns all argument names in the order expected by
// [Context.Execute] (outputs followed by inputs).
func (g *Graph) ArgumentNames() []string {
	if g == nil || len(g.argNames) == 0 {
		return nil
	}
	out := make([]string, len(g.argNames))
	copy(out, g.argNames)
	return out
}

// ArgumentPosition returns the index into the args slice of [Context.Execute]
// for the named input or output argument.
func (g *Graph) ArgumentPosition(name string) (int, bool) {
	if g == nil {
		return 0, false
	}
	pos, ok := g.argPos[name]
	return pos, ok
}

// NewContext creates an execution [Context] bound to g.
// The graph g must remain open for the lifetime of the returned context.
func (g *Graph) NewContext() (*Context, error) {
	if g == nil || g.data == 0 {
		return nil, errors.New("bnnsgraph: graph is closed")
	}
	cData, cSize, _ := purego.SyscallN(g.syms.contextMake, g.data, g.size)
	if cData == 0 || cSize == 0 {
		return nil, errors.New("bnnsgraph: BNNSGraphContextMake failed")
	}
	ctx := &Context{
		graph:    g,
		syms:     g.syms,
		data:     cData,
		size:     cSize,
		fnBytes:  g.fnBytes,
		fnPtr:    cStringPtr(g.fnBytes),
		pageMask: uintptr(os.Getpagesize() - 1),
	}
	wsSize, _, _ := purego.SyscallN(ctx.syms.contextGetWorkspaceSize, ctx.data, ctx.size, ctx.fnPtr)
	if wsSize != sizeMax {
		ctx.workspaceSize = int(wsSize)
	} else {
		ctx.workspaceSize = -1
	}
	return ctx, nil
}

// Close releases the compiled graph resources. It is safe to call multiple times.
func (g *Graph) Close() error {
	if g == nil || g.data == 0 {
		return nil
	}
	data, size := g.data, g.size
	g.data = 0
	g.size = 0
	if g.mmaped {
		rc, _, _ := purego.SyscallN(g.syms.cMunmap, data, size)
		if int32(rc) != 0 {
			return fmt.Errorf("bnnsgraph: munmap failed: %d", int32(rc))
		}
		return nil
	}
	purego.SyscallN(g.syms.cFree, data)
	return nil
}

// Context holds mutable execution state for a [Graph].
// A Context must only be used by one goroutine at a time, and must be closed
// before its parent [Graph].
type Context struct {
	graph         *Graph
	syms          *abiSyms
	data          uintptr
	size          uintptr
	fnBytes       []byte
	fnPtr         uintptr
	workspaceSize int
	pageMask      uintptr
	execArgs      [7]uintptr
}

// WorkspaceSize returns the minimum workspace size in bytes required by
// [Context.Execute], or -1 if the graph has unresolved dynamic shapes.
func (c *Context) WorkspaceSize() int {
	if c == nil || c.data == 0 {
		return 0
	}
	return c.workspaceSize
}

// SetBatchSize sets the dynamic batch dimension for the context and refreshes
// [Context.WorkspaceSize].
func (c *Context) SetBatchSize(batchSize uint64) error {
	if c == nil || c.data == 0 {
		return errors.New("bnnsgraph: context is closed")
	}
	rc, _, _ := purego.SyscallN(c.syms.contextSetBatchSize, c.data, c.size, c.fnPtr, uintptr(batchSize))
	if int32(rc) != 0 {
		return fmt.Errorf("bnnsgraph: set batch size %d failed: %d", batchSize, int32(rc))
	}
	wsSize, _, _ := purego.SyscallN(c.syms.contextGetWorkspaceSize, c.data, c.size, c.fnPtr)
	if wsSize != sizeMax {
		c.workspaceSize = int(wsSize)
	} else {
		c.workspaceSize = -1
	}
	return nil
}

// SetArgumentType selects whether [Context.Execute] interprets [Argument] as
// raw data pointers ([accelerate.BNNSGraphArgumentTypePointer], default) or
// [accelerate.BNNSTensor] descriptors ([accelerate.BNNSGraphArgumentTypeTensor]).
func (c *Context) SetArgumentType(argType accelerate.BNNSGraphArgumentType) error {
	if c == nil || c.data == 0 {
		return errors.New("bnnsgraph: context is closed")
	}
	rc, _, _ := purego.SyscallN(c.syms.contextSetArgumentType, c.data, c.size, uintptr(argType))
	if int32(rc) != 0 {
		return fmt.Errorf("bnnsgraph: set argument type failed: %d", int32(rc))
	}
	return nil
}

// Tensor returns the [accelerate.BNNSTensor] metadata (data type, rank, shape,
// stride) for the named input or output argument.
func (c *Context) Tensor(name string) (accelerate.BNNSTensor, error) {
	var t accelerate.BNNSTensor
	if c == nil || c.data == 0 {
		return t, errors.New("bnnsgraph: context is closed")
	}
	nb := cStringBytes(name)
	rc, _, _ := purego.SyscallN(
		c.syms.contextGetTensor,
		c.data, c.size,
		c.fnPtr,
		cStringPtr(nb),
		1, // fill_known_dynamic_shapes = true
		uintptr(unsafe.Pointer(&t)),
	)
	runtime.KeepAlive(nb)
	if int32(rc) != 0 {
		return t, fmt.Errorf("bnnsgraph: get tensor %q failed: %d", name, int32(rc))
	}
	return t, nil
}

// Execute runs the graph synchronously using args and workspace.
//
// args must match the graph's argument order (outputs first, then inputs; see
// [Graph.ArgumentNames] and [Graph.ArgumentPosition]).
//
// workspace must be page-aligned (use [NewWorkspace]) and at least
// [Context.WorkspaceSize] bytes when non-nil. Passing nil lets BNNS allocate a
// temporary workspace internally. When workspace is preallocated and all output
// buffers are provided in args, Execute performs zero Go heap allocations.
func (c *Context) Execute(args []Argument, workspace []byte) error {
	if c == nil || c.data == 0 {
		return errContextClosed
	}
	if len(args) == 0 {
		return errEmptyArgs
	}
	var wsPtr, wsSize uintptr
	if len(workspace) > 0 {
		wsPtr = uintptr(unsafe.Pointer(&workspace[0]))
		if wsPtr&c.pageMask != 0 {
			return errUnalignedWorkspace
		}
		if c.workspaceSize > 0 && len(workspace) < c.workspaceSize {
			return errSmallWorkspace
		}
		wsSize = uintptr(len(workspace))
	}
	c.execArgs[0] = c.data
	c.execArgs[1] = c.size
	c.execArgs[2] = c.fnPtr
	c.execArgs[3] = uintptr(len(args))
	c.execArgs[4] = uintptr(unsafe.Pointer(&args[0]))
	c.execArgs[5] = wsSize
	c.execArgs[6] = wsPtr
	rc, _, _ := purego.SyscallN(c.syms.contextExecute, c.execArgs[:]...)
	runtime.KeepAlive(args)
	runtime.KeepAlive(workspace)
	runtime.KeepAlive(c.fnBytes)
	runtime.KeepAlive(c.graph)
	if int32(rc) != 0 {
		return fmt.Errorf("bnnsgraph: execute failed: %d", int32(rc))
	}
	return nil
}

var (
	errContextClosed      = errors.New("bnnsgraph: context is closed")
	errEmptyArgs          = errors.New("bnnsgraph: empty arguments")
	errUnalignedWorkspace = errors.New("bnnsgraph: workspace must be page-aligned")
	errSmallWorkspace     = errors.New("bnnsgraph: workspace smaller than WorkspaceSize")
)

// Close destroys the execution context. It is safe to call multiple times.
func (c *Context) Close() error {
	if c == nil || c.data == 0 {
		return nil
	}
	data, size := c.data, c.size
	c.data = 0
	c.size = 0
	purego.SyscallN(c.syms.contextDestroy, data, size)
	runtime.KeepAlive(c.graph)
	return nil
}
