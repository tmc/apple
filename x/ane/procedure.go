//go:build darwin

package ane

import (
	"fmt"
	"slices"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/private/appleneuralengine"
)

// Procedure is a named entry point in a loaded MIL model. Its inputs and
// outputs are separate from the Model's default request. The Model owns the
// Procedure and releases its resources at Close. The zero value is unusable.
type Procedure struct {
	model *Model
	*procedureState
}

type procedureState struct {
	id      int
	inputs  []SurfaceBinding
	outputs []SurfaceBinding
	in      []TensorLayout
	out     []TensorLayout
	written []bool
	ready   bool

	request   appleneuralengine.ANERequest
	keepAlive []objectivec.IObject
	unmap     func()
}

// ProcedureNames returns the compiled procedure names in lexical order for a
// loaded MIL model.
func (m *Model) ProcedureNames() ([]string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	defer drainPool(newPool())
	_, names, err := m.procedureMetadata()
	if err != nil {
		return nil, err
	}
	keys := names.AllKeys()
	out := make([]string, len(keys))
	for i, key := range keys {
		out[i] = foundation.NSStringFromID(key.GetID()).String()
	}
	slices.Sort(out)
	return out, nil
}

// Procedure returns the named entry point of a loaded MIL model. Subsequent
// lookups share the same procedure state and preserve its inputs. Serialize
// procedure operations with operations on the Model's default request.
func (m *Model) Procedure(name string) (*Procedure, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return nil, fmt.Errorf("ane: model is closed")
	}
	if p := m.procedures[name]; p != nil {
		return &Procedure{model: m, procedureState: p}, nil
	}

	defer drainPool(newPool())
	attrs, names, err := m.procedureMetadata()
	if err != nil {
		return nil, err
	}
	idObj := dictGet(names, name)
	if idObj == 0 {
		return nil, fmt.Errorf("ane: no procedure named %q", name)
	}
	id := foundation.NSNumberFromID(idObj).IntValue()
	if id < 0 {
		return nil, fmt.Errorf("ane: invalid procedure ID %d for %q", id, name)
	}
	networks := foundation.NSArrayFromID(dictGet(attrs, "NetworkStatusList"))
	for i := uint(0); i < networks.Count(); i++ {
		network := networks.ObjectAtIndex(i)
		if dictGetString(network, "Name") != name {
			continue
		}
		inSymbols, outSymbols, err := parseProcedureSymbolMaps(attrs)
		if err != nil {
			return nil, err
		}
		in, out, err := parseProcedureLayouts(network, inSymbols, outSymbols)
		if err != nil {
			return nil, fmt.Errorf("ane: procedure %q layouts: %w", name, err)
		}
		p, err := m.newProcedure(int(id), in, out)
		if err != nil {
			return nil, fmt.Errorf("ane: procedure %q: %w", name, err)
		}
		if m.procedures == nil {
			m.procedures = make(map[string]*procedureState)
		}
		m.procedures[name] = p
		return &Procedure{model: m, procedureState: p}, nil
	}
	return nil, fmt.Errorf("ane: no compiled layouts for procedure %q", name)
}

func (m *Model) procedureMetadata() (foundation.INSDictionary, foundation.NSDictionary, error) {
	if m.closed || m.modelType != ModelTypeMIL || m.inMemModel.ID == 0 {
		return nil, foundation.NSDictionary{}, fmt.Errorf("ane: procedures require a loaded MIL model")
	}
	base := m.inMemModel.Model()
	if base == nil || base.GetID() == 0 {
		return nil, foundation.NSDictionary{}, fmt.Errorf("ane: MIL model has no compiled metadata")
	}
	attrs := base.ModelAttributes()
	if attrs == nil || attrs.GetID() == 0 {
		return nil, foundation.NSDictionary{}, fmt.Errorf("ane: MIL model has no compiled attributes")
	}
	desc := objectivec.ObjectFromID(dictGet(attrs, "ANEFModelDescription"))
	names := foundation.NSDictionaryFromID(dictGet(desc, "kANEFModelProcedureNameToIDMapKey"))
	if names.ID == 0 || names.Count() == 0 {
		return nil, foundation.NSDictionary{}, fmt.Errorf("ane: MIL model has no procedure names")
	}
	return attrs, names, nil
}

func (m *Model) newProcedure(id int, in, out []TensorLayout) (*procedureState, error) {
	p := &procedureState{id: id, in: in, out: out, written: make([]bool, len(in))}
	var err error
	p.inputs, err = newProcedureBindings(in)
	if err != nil {
		return nil, err
	}
	p.outputs, err = newProcedureBindings(out)
	if err != nil {
		p.release()
		return nil, err
	}
	p.request, p.keepAlive, err = createRequestFromBindingsWithSharedEvents(p.inputs, p.outputs, id, nil)
	if err != nil {
		p.release()
		return nil, err
	}
	objectivec.ObjectFromID(p.request.ID).Retain()
	p.unmap, err = m.mapRequestWithFallback(p.request)
	if err != nil {
		p.release()
		return nil, err
	}
	return p, nil
}

func newProcedureBindings(layouts []TensorLayout) ([]SurfaceBinding, error) {
	surfaces, err := createSurfaces(layouts)
	if err != nil {
		return nil, err
	}
	bindings := make([]SurfaceBinding, len(layouts))
	for i, ref := range surfaces {
		bindings[i] = SurfaceBinding{Surface: ref, SymbolIndex: layouts[i].SymbolIndex}
	}
	return bindings, nil
}

func (p *procedureState) release() {
	if p.unmap != nil {
		p.unmap()
	}
	if p.request.ID != 0 {
		objectivec.ObjectFromID(p.request.ID).Release()
	}
	for _, obj := range p.keepAlive {
		objectivec.ObjectFromID(obj.GetID()).Release()
	}
	for _, b := range p.inputs {
		cfRelease(uintptr(b.Surface))
	}
	for _, b := range p.outputs {
		cfRelease(uintptr(b.Surface))
	}
	p.inputs, p.outputs, p.keepAlive, p.unmap = nil, nil, nil, nil
	p.request = appleneuralengine.ANERequest{}
}

// InputLayouts returns a copy of the compiled input layouts.
func (p *Procedure) InputLayouts() []TensorLayout { return slices.Clone(p.in) }

// OutputLayouts returns a copy of the compiled output layouts.
func (p *Procedure) OutputLayouts() []TensorLayout { return slices.Clone(p.out) }

// WriteInput copies channel-first float32 values to input i, converting to
// float16 if required by its compiled layout. A write invalidates the output.
func (p *Procedure) WriteInput(i int, data []float32) error {
	m := p.model
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return fmt.Errorf("ane: model is closed")
	}
	if i < 0 || i >= len(p.in) || len(data) != p.in[i].LogicalElements() {
		return fmt.Errorf("ane: invalid procedure input index or length")
	}
	p.ready = false
	p.written[i] = false
	write := writeStridedF32WithLayout
	if p.in[i].ElemSize == 2 {
		write = writeStridedFP16WithLayout
	}
	if err := write(p.inputs[i].Surface, data, p.in[i]); err != nil {
		return err
	}
	p.written[i] = true
	return nil
}

// ReadOutput copies output i from the last evaluation into channel-first
// float32 values.
func (p *Procedure) ReadOutput(i int, data []float32) error {
	m := p.model
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed || !p.ready {
		return fmt.Errorf("ane: procedure has no current output")
	}
	if i < 0 || i >= len(p.out) || len(data) != p.out[i].LogicalElements() {
		return fmt.Errorf("ane: invalid procedure output index or length")
	}
	read := readStridedF32WithLayout
	if p.out[i].ElemSize == 2 {
		read = readStridedFP16WithLayout
	}
	return read(p.outputs[i].Surface, data, p.out[i])
}

// Eval executes the procedure synchronously. Each input must have been
// written or supplied by a link for this call. Links preserve stored inputs.
func (p *Procedure) Eval(links ...ProcedureLink) error {
	m := p.model
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return fmt.Errorf("ane: model is closed")
	}
	defer drainPool(newPool())

	req := p.request
	if len(links) != 0 {
		inputs, err := p.linkedInputs(links)
		if err != nil {
			return err
		}
		var keepAlive []objectivec.IObject
		req, keepAlive, err = createRequestFromBindingsWithSharedEvents(inputs, p.outputs, p.id, nil)
		if err != nil {
			return err
		}
		defer func() {
			for _, obj := range keepAlive {
				objectivec.ObjectFromID(obj.GetID()).Release()
			}
		}()
		unmap, err := m.mapRequest(req, false)
		if err != nil {
			return err
		}
		defer unmap()
	} else if slices.Contains(p.written, false) {
		return fmt.Errorf("ane: missing procedure input")
	}
	if !req.Validate() {
		return fmt.Errorf("ane: invalid procedure request")
	}
	opts := foundation.NewNSMutableDictionary()
	defer opts.Release()
	p.ready = false
	if err := m.evaluateRequestWithOptions(req, opts, true); err != nil {
		return &ANEError{Op: "eval", Err: err}
	}
	p.ready = true
	return nil
}

func (p *Procedure) linkedInputs(links []ProcedureLink) ([]SurfaceBinding, error) {
	inputs := slices.Clone(p.inputs)
	written := slices.Clone(p.written)
	linked := make([]bool, len(inputs))
	for _, link := range links {
		src := link.Source
		if src == nil || src.model != p.model || src.procedureState == p.procedureState ||
			link.Input < 0 || link.Input >= len(inputs) || linked[link.Input] ||
			link.Output < 0 || link.Output >= len(src.outputs) {
			return nil, fmt.Errorf("ane: invalid procedure link")
		}
		a, b := src.out[link.Output], p.in[link.Input]
		if a.Channels != b.Channels || a.Height != b.Height || a.Width != b.Width ||
			a.ElemSize != b.ElemSize || a.RowStride != b.RowStride || a.PlaneStride != b.PlaneStride {
			return nil, fmt.Errorf("%w: linked procedure tensors differ", ErrUnsupportedLayout)
		}
		if !src.ready {
			return nil, fmt.Errorf("ane: linked procedure has no current output")
		}
		inputs[link.Input].Surface = src.outputs[link.Output].Surface
		linked[link.Input], written[link.Input] = true, true
	}
	if slices.Contains(written, false) {
		return nil, fmt.Errorf("ane: missing procedure input")
	}
	return inputs, nil
}
