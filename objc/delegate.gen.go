// Code generated from internal/generator/templates/runtime/objc.txtar by applegen. DO NOT EDIT.

package objc

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"

	purego "github.com/ebitengine/purego"
)

// A DelegateMethod is one method of a [DelegateClass].
type DelegateMethod struct {
	// Selector names the method, such as "windowWillClose:".
	Selector string

	// Fn implements the method. Like a function passed to NewIMP, it takes
	// (ID, SEL) followed by the method's arguments. Every object of the
	// DelegateClass shares Fn, so Fn finds the receiver's own state with
	// [DelegateConfig].
	Fn any
}

// A DelegateClass creates Objective-C objects that implement a protocol with
// Go functions.
//
// The objects that implement the same subset of the methods share one
// Objective-C class, registered the first time that subset is used, and each
// method has one implementation shared by every object. Creating an object
// therefore registers no class and no purego callback once its subset has
// been seen. Objective-C classes cannot be unregistered and purego callbacks
// cannot be freed, so this is what lets a program create delegates without
// bound.
//
// Runtime changes to a shared class, including method addition and swizzling,
// affect every delegate with the same method set. A DelegateClass is safe for
// concurrent use.
type DelegateClass struct {
	protocol string
	methods  []DelegateMethod

	mu      sync.Mutex
	types   []string         // types[i] is the type encoding of methods[i]
	classes map[string]Class // keyed by delegateMethodSet
	next    int              // suffix of the last class name tried
}

// NewDelegateClass returns a DelegateClass for the named protocol with the
// given methods. It does not touch the Objective-C runtime; classes are
// registered by [DelegateClass.New] as they are needed.
func NewDelegateClass(protocol string, methods ...DelegateMethod) *DelegateClass {
	methods = append([]DelegateMethod(nil), methods...)
	return &DelegateClass{
		protocol: protocol,
		methods:  methods,
		types:    make([]string, len(methods)),
		classes:  make(map[string]Class),
	}
}

// New returns a new object, owned by the caller, that conforms to the
// protocol and implements the methods i for which implemented[i] is true.
// The object responds to no other method of the protocol, so
// respondsToSelector: reports optional methods accurately.
//
// The object's methods find config with [DelegateConfig] until the object
// deallocates, when config is dropped.
func (d *DelegateClass) New(config any, implemented []bool) (ID, error) {
	if len(implemented) != len(d.methods) {
		return 0, fmt.Errorf("delegate %s: %d implemented flags for %d methods", d.protocol, len(implemented), len(d.methods))
	}
	implemented = append([]bool(nil), implemented...)
	cls, err := d.class(implemented)
	if err != nil {
		return 0, err
	}
	obj := Send[ID](Send[ID](ID(cls), Sel("alloc")), Sel("init"))
	if obj == 0 {
		return 0, fmt.Errorf("delegate %s: %w", d.protocol, ErrInitFailed)
	}
	methods := make(map[SEL]reflect.Value)
	for i, method := range d.methods {
		if implemented[i] {
			methods[Sel(method.Selector)] = reflect.ValueOf(method.Fn)
		}
	}
	delegateConfigs.Store(obj, &delegateInstance{config: config, methods: methods})
	return obj, nil
}

// DelegateConfig returns the config passed to [DelegateClass.New] for the
// object self, or nil if self was not created by New or has deallocated.
func DelegateConfig(self ID) any {
	instance, _ := delegateConfigs.Load(self)
	if instance == nil {
		return nil
	}
	return instance.(*delegateInstance).config
}

type delegateInstance struct {
	config  any
	methods map[SEL]reflect.Value
}

// delegateConfigs maps each live DelegateClass object to its config. An
// object's dealloc deletes its entry before the memory is freed, so a later
// object allocated at the same address never sees a stale config.
var delegateConfigs sync.Map // ID → *delegateInstance
var delegateCallbackCount atomic.Uint64

type delegateIMPKey struct {
	selector SEL
	typ      reflect.Type
}

var delegateIMPs = struct {
	sync.Mutex
	items map[delegateIMPKey]IMP
}{items: make(map[delegateIMPKey]IMP)}

// delegateMethodSet returns the key under which the class implementing the
// flagged methods is cached.
func delegateMethodSet(implemented []bool) string {
	b := make([]byte, len(implemented))
	for i, ok := range implemented {
		b[i] = '0'
		if ok {
			b[i] = '1'
		}
	}
	return string(b)
}

func (d *DelegateClass) class(implemented []bool) (Class, error) {
	key := delegateMethodSet(implemented)
	d.mu.Lock()
	defer d.mu.Unlock()
	if cls, ok := d.classes[key]; ok {
		return cls, nil
	}
	cls, err := d.register(implemented)
	if err != nil {
		return 0, fmt.Errorf("delegate %s: %w", d.protocol, err)
	}
	d.classes[key] = cls
	return cls, nil
}

// register registers a class implementing the flagged methods. d.mu is held.
func (d *DelegateClass) register(implemented []bool) (Class, error) {
	if err := ensureDelegateRuntime(); err != nil {
		return 0, err
	}
	proto := GetProtocol(d.protocol)

	// A second linked copy of the package defining this DelegateClass
	// registers the same names. Skip past them rather than reusing one: a
	// foreign class would dispatch into the other copy's functions.
	var cls Class
	var name string
	for {
		d.next++
		name = fmt.Sprintf("Go%s_%d", d.protocol, d.next)
		cls = objc_allocateClassPair(delegateSuperclass, name, 0)
		if cls != 0 {
			break
		}
		if GetClass(name) == 0 {
			return 0, fmt.Errorf("allocate class %s", name)
		}
	}
	fail := func(err error) (Class, error) {
		objc_disposeClassPair(cls)
		return 0, fmt.Errorf("class %s: %w", name, err)
	}

	if proto != nil && !class_addProtocol(cls, proto) {
		return fail(errors.New("add protocol"))
	}
	for i, m := range d.methods {
		if !implemented[i] {
			continue
		}
		imp, types, err := d.method(i, proto)
		if err != nil {
			return fail(err)
		}
		if !class_addMethod(cls, Sel(m.Selector), uintptr(imp), types) {
			return fail(fmt.Errorf("add method %s", m.Selector))
		}
	}
	if !class_addMethod(cls, Sel("dealloc"), uintptr(delegateDeallocIMP), "v@:") {
		return fail(errors.New("add method dealloc"))
	}
	objc_registerClassPair(cls)
	return cls, nil
}

// method returns the shared implementation of methods[i] and its type
// encoding, creating the implementation on first use. d.mu is held.
func (d *DelegateClass) method(i int, proto *Protocol) (IMP, string, error) {
	m := d.methods[i]
	// The protocol records the encoding its compiler produced, which is
	// more precise than one derived from Go types: it names structs and
	// distinguishes pointers from integers.
	types := protocolMethodTypes(proto, Sel(m.Selector))
	if types == "" {
		var err error
		if types, err = delegateMethodTypes(m.Fn); err != nil {
			return 0, "", fmt.Errorf("method %s: %w", m.Selector, err)
		}
	}
	imp, err := sharedDelegateIMP(m.Selector, m.Fn)
	if err != nil {
		return 0, "", fmt.Errorf("method %s: %w", m.Selector, err)
	}
	d.types[i] = types
	return imp, types, nil
}

func sharedDelegateIMP(selector string, fn any) (IMP, error) {
	typ := reflect.TypeOf(fn)
	if typ == nil || typ.Kind() != reflect.Func || typ.NumIn() < 2 {
		return 0, errors.New("implementation must be a function taking self and selector")
	}
	key := delegateIMPKey{selector: Sel(selector), typ: typ}
	delegateIMPs.Lock()
	defer delegateIMPs.Unlock()
	if imp := delegateIMPs.items[key]; imp != 0 {
		return imp, nil
	}
	dispatch := reflect.MakeFunc(typ, func(args []reflect.Value) []reflect.Value {
		self := ID(args[0].Uint())
		cmd := SEL(args[1].Uint())
		Send[ID](self, Sel("retain"))
		defer Send[struct{}](self, Sel("release"))
		value, ok := delegateConfigs.Load(self)
		if !ok {
			return zeroResults(typ)
		}
		instance := value.(*delegateInstance)
		method, ok := instance.methods[cmd]
		if !ok {
			return zeroResults(typ)
		}
		return method.Call(args)
	})
	imp, err := newDelegateIMP(dispatch.Interface())
	if err != nil {
		return 0, err
	}
	delegateIMPs.items[key] = imp
	return imp, nil
}

func zeroResults(typ reflect.Type) []reflect.Value {
	results := make([]reflect.Value, typ.NumOut())
	for i := range results {
		results[i] = reflect.Zero(typ.Out(i))
	}
	return results
}

func newDelegateIMP(fn any) (imp IMP, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("create implementation: %v", r)
		}
	}()
	imp = NewIMP(fn)
	delegateCallbackCount.Add(1)
	return imp, nil
}

// objcMethodDescription is struct objc_method_description.
type objcMethodDescription struct {
	name  SEL
	types *byte
}

// objcSuper is struct objc_super.
type objcSuper struct {
	receiver ID
	class    Class
}

var (
	delegateRuntimeOnce sync.Once
	delegateRuntimeErr  error

	delegateSuperclass Class
	delegateDeallocIMP IMP

	objc_allocateClassPair        func(superclass Class, name string, extraBytes uintptr) Class
	objc_disposeClassPair         func(cls Class)
	class_addProtocol             func(cls Class, proto *Protocol) bool
	protocol_getMethodDescription func(proto *Protocol, sel SEL, isRequired, isInstance bool) objcMethodDescription
	objc_msgSendSuperVoid         func(super *objcSuper, sel SEL)
)

// ensureDelegateRuntime resolves the runtime functions DelegateClass uses and
// creates the dealloc implementation that every delegate class shares.
func ensureDelegateRuntime() error {
	delegateRuntimeOnce.Do(func() {
		ensureLibObjC()
		purego.RegisterLibFunc(&objc_allocateClassPair, libobjc, "objc_allocateClassPair")
		purego.RegisterLibFunc(&objc_disposeClassPair, libobjc, "objc_disposeClassPair")
		purego.RegisterLibFunc(&class_addProtocol, libobjc, "class_addProtocol")
		purego.RegisterLibFunc(&protocol_getMethodDescription, libobjc, "protocol_getMethodDescription")
		purego.RegisterLibFunc(&objc_msgSendSuperVoid, libobjc, "objc_msgSendSuper")
		delegateSuperclass = GetClass("NSObject")
		if delegateSuperclass == 0 {
			delegateRuntimeErr = errors.New("NSObject class not found")
			return
		}
		delegateDeallocIMP, delegateRuntimeErr = newDelegateIMP(delegateDealloc)
	})
	return delegateRuntimeErr
}

// delegateDealloc drops the object's config and then deallocates it as
// NSObject does. It names NSObject as the superclass directly rather than
// deriving it from the receiver's class, which would recurse if the receiver
// had been given a subclass, as key-value observing does.
func delegateDealloc(self ID, cmd SEL) {
	delegateConfigs.Delete(self)
	objc_msgSendSuperVoid(&objcSuper{receiver: self, class: delegateSuperclass}, cmd)
}

// protocolMethodTypes returns the type encoding proto records for the
// instance method sel, or "" if proto is nil or does not declare it.
func protocolMethodTypes(proto *Protocol, sel SEL) string {
	if proto == nil {
		return ""
	}
	for _, required := range []bool{true, false} {
		desc := protocol_getMethodDescription(proto, sel, required, true)
		if desc.types != nil {
			return GoString(desc.types)
		}
	}
	return ""
}

// delegateMethodTypes derives a type encoding from a method implementation's
// Go signature, for a method its protocol does not describe.
func delegateMethodTypes(fn any) (string, error) {
	typ := reflect.TypeOf(fn)
	if typ == nil || typ.Kind() != reflect.Func {
		return "", errors.New("implementation is not a function")
	}
	var b strings.Builder
	switch typ.NumOut() {
	case 0:
		b.WriteByte('v')
	case 1:
		if typ.Out(0).Kind() == reflect.Float32 || typ.Out(0).Kind() == reflect.Float64 {
			return "", errors.New("floating-point callback returns are not supported by purego")
		}
		enc, err := delegateTypeEncoding(typ.Out(0), false)
		if err != nil {
			return "", err
		}
		b.WriteString(enc)
	default:
		return "", errors.New("implementation has more than one result")
	}
	for i := range typ.NumIn() {
		enc, err := delegateTypeEncoding(typ.In(i), false)
		if err != nil {
			return "", err
		}
		b.WriteString(enc)
	}
	return b.String(), nil
}

func delegateTypeEncoding(typ reflect.Type, insidePointer bool) (string, error) {
	switch typ {
	case reflect.TypeFor[Class]():
		return "#", nil
	case reflect.TypeFor[ID]():
		return "@", nil
	case reflect.TypeFor[Block]():
		return "@?", nil
	case reflect.TypeFor[SEL]():
		return ":", nil
	}
	switch typ.Kind() {
	case reflect.Bool:
		return "B", nil
	case reflect.Int, reflect.Int64:
		return "q", nil
	case reflect.Int8:
		return "c", nil
	case reflect.Int16:
		return "s", nil
	case reflect.Int32:
		return "i", nil
	case reflect.Uint, reflect.Uint64, reflect.Uintptr:
		return "Q", nil
	case reflect.Uint8:
		return "C", nil
	case reflect.Uint16:
		return "S", nil
	case reflect.Uint32:
		return "I", nil
	case reflect.Float32:
		return "f", nil
	case reflect.Float64:
		return "d", nil
	case reflect.UnsafePointer:
		return "^v", nil
	case reflect.String:
		return "*", nil
	case reflect.Pointer:
		enc, err := delegateTypeEncoding(typ.Elem(), true)
		return "^" + enc, err
	case reflect.Struct:
		if insidePointer {
			return "{" + typ.Name() + "}", nil
		}
		var b strings.Builder
		b.WriteString("{" + typ.Name() + "=")
		for i := range typ.NumField() {
			enc, err := delegateTypeEncoding(typ.Field(i).Type, false)
			if err != nil {
				return "", err
			}
			b.WriteString(enc)
		}
		b.WriteByte('}')
		return b.String(), nil
	}
	return "", fmt.Errorf("unsupported type %v", typ)
}
