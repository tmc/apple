//go:build darwin

package objc

import (
	"fmt"
	"reflect"
	"sync"
	"testing"

	purego "github.com/ebitengine/purego"
)

type testDelegateConfig struct {
	value  int
	notify func(ID)
}

// newTestDelegateClass returns a DelegateClass for a protocol the runtime
// does not know, so its methods take their encodings from the Go signatures.
func newTestDelegateClass(protocol string) *DelegateClass {
	return NewDelegateClass(protocol,
		DelegateMethod{
			Selector: "valueWithOffset:",
			Fn: func(self ID, _ SEL, offset int) int {
				config, _ := DelegateConfig(self).(*testDelegateConfig)
				if config == nil {
					return -1
				}
				return config.value + offset
			},
		},
		DelegateMethod{
			Selector: "notify:",
			Fn: func(self ID, _ SEL, arg ID) {
				config, _ := DelegateConfig(self).(*testDelegateConfig)
				if config != nil && config.notify != nil {
					config.notify(arg)
				}
			},
		},
	)
}

var (
	classListOnce    sync.Once
	objcGetClassList func(buffer uintptr, count int32) int32
)

func runtimeClassCount() int {
	classListOnce.Do(func() {
		ensureLibObjC()
		purego.RegisterLibFunc(&objcGetClassList, libobjc, "objc_getClassList")
	})
	return int(objcGetClassList(0, 0))
}

func delegateConfigCount() int {
	count := 0
	delegateConfigs.Range(func(_, _ any) bool {
		count++
		return true
	})
	return count
}

func delegateIMPCount(d *DelegateClass) int {
	delegateIMPs.Lock()
	defer delegateIMPs.Unlock()
	count := 0
	for _, method := range d.methods {
		key := delegateIMPKey{selector: Sel(method.Selector), typ: reflect.TypeOf(method.Fn)}
		if delegateIMPs.items[key] != 0 {
			count++
		}
	}
	return count
}

func release(id ID) {
	Send[struct{}](id, Sel("release"))
}

// TestDelegateClassManyObjects creates more objects than purego has callback
// slots. Registering a class per object, as delegate constructors once did,
// panics long before the loop ends.
func TestDelegateClassManyObjects(t *testing.T) {
	const count = 10000
	d := newTestDelegateClass("GoTestManyObjects")
	implemented := []bool{true, true}

	first, err := d.New(&testDelegateConfig{}, implemented)
	if err != nil {
		t.Fatal(err)
	}
	defer release(first)
	classes := runtimeClassCount()
	configs := delegateConfigCount()

	for i := range count {
		obj, err := d.New(&testDelegateConfig{value: i}, implemented)
		if err != nil {
			t.Fatalf("New #%d: %v", i, err)
		}
		if got := Send[int](obj, Sel("valueWithOffset:"), 0); got != i {
			t.Fatalf("object #%d returned %d", i, got)
		}
		release(obj)
	}

	if got := runtimeClassCount(); got != classes {
		t.Errorf("runtime classes = %d after %d objects, want %d", got, count, classes)
	}
	if got := len(d.classes); got != 1 {
		t.Errorf("delegate classes = %d, want 1", got)
	}
	if got := delegateIMPCount(d); got != 2 {
		t.Errorf("method implementations = %d, want 2", got)
	}
	if got := delegateConfigCount(); got != configs {
		t.Errorf("live configs = %d after releasing every object, want %d", got, configs)
	}
}

func TestDelegateClassRoutesToOwnConfig(t *testing.T) {
	d := newTestDelegateClass("GoTestRouting")
	var gotA, gotB []ID
	a, err := d.New(&testDelegateConfig{value: 100, notify: func(id ID) { gotA = append(gotA, id) }}, []bool{true, true})
	if err != nil {
		t.Fatal(err)
	}
	defer release(a)
	b, err := d.New(&testDelegateConfig{value: 200, notify: func(id ID) { gotB = append(gotB, id) }}, []bool{true, true})
	if err != nil {
		t.Fatal(err)
	}
	defer release(b)

	if Send[Class](a, Sel("class")) != Send[Class](b, Sel("class")) {
		t.Fatal("objects with the same methods have different classes")
	}
	if got := Send[int](a, Sel("valueWithOffset:"), 1); got != 101 {
		t.Errorf("a valueWithOffset:1 = %d, want 101", got)
	}
	if got := Send[int](b, Sel("valueWithOffset:"), 1); got != 201 {
		t.Errorf("b valueWithOffset:1 = %d, want 201", got)
	}
	Send[struct{}](a, Sel("notify:"), ID(1))
	Send[struct{}](b, Sel("notify:"), ID(2))
	Send[struct{}](b, Sel("notify:"), ID(3))
	if fmt.Sprint(gotA) != "[1]" || fmt.Sprint(gotB) != "[2 3]" {
		t.Errorf("notifications a=%v b=%v, want a=[1] b=[2 3]", gotA, gotB)
	}
}

func TestDelegateCallbackRetainsSelf(t *testing.T) {
	entered := make(chan struct{})
	resume := make(chan struct{})
	d := NewDelegateClass("GoTestCallbackRetain", DelegateMethod{
		Selector: "block:",
		Fn: func(ID, SEL, ID) {
			close(entered)
			<-resume
		},
	})
	obj, err := d.New(&testDelegateConfig{}, []bool{true})
	if err != nil {
		t.Fatal(err)
	}
	finished := make(chan struct{})
	go func() {
		Send[struct{}](obj, Sel("block:"), ID(0))
		close(finished)
	}()
	<-entered
	release(obj)
	config := DelegateConfig(obj)
	close(resume)
	<-finished
	if config == nil {
		t.Fatal("config was dropped while callback was running")
	}
	if DelegateConfig(obj) != nil {
		t.Error("config was retained after callback returned and object deallocated")
	}
}

func TestDelegateClassMethodSets(t *testing.T) {
	d := newTestDelegateClass("GoTestMethodSets")
	valueOnly, err := d.New(&testDelegateConfig{}, []bool{true, false})
	if err != nil {
		t.Fatal(err)
	}
	defer release(valueOnly)
	both, err := d.New(&testDelegateConfig{}, []bool{true, true})
	if err != nil {
		t.Fatal(err)
	}
	defer release(both)
	valueOnly2, err := d.New(&testDelegateConfig{}, []bool{true, false})
	if err != nil {
		t.Fatal(err)
	}
	defer release(valueOnly2)

	if RespondsToSelector(valueOnly, Sel("notify:")) {
		t.Error("object without notify: responds to it")
	}
	if !RespondsToSelector(both, Sel("notify:")) {
		t.Error("object with notify: does not respond to it")
	}
	if Send[Class](valueOnly, Sel("class")) != Send[Class](valueOnly2, Sel("class")) {
		t.Error("objects with the same methods have different classes")
	}
	if got := len(d.classes); got != 2 {
		t.Errorf("delegate classes = %d, want 2", got)
	}
	if got := delegateIMPCount(d); got != 2 {
		t.Errorf("method implementations = %d, want 2 shared across classes", got)
	}
	if _, err := d.New(nil, []bool{true}); err == nil {
		t.Error("New accepted the wrong number of implemented flags")
	}
}

func TestDelegateIMPCountAcrossProtocolsAndMethodSets(t *testing.T) {
	if err := ensureDelegateRuntime(); err != nil {
		t.Fatal(err)
	}
	before := delegateCallbackCount.Load()
	const protocols = 20
	for i := range protocols {
		d := NewDelegateClass(fmt.Sprintf("GoTestSharedIMP%d", i),
			DelegateMethod{Selector: "sharedValue:", Fn: func(_ ID, _ SEL, _ int) int { return i }},
			DelegateMethod{Selector: "sharedNotify:", Fn: func(ID, SEL, ID) {}},
		)
		flags := []bool{true, i%2 == 0}
		obj, err := d.New(&testDelegateConfig{}, flags)
		if err != nil {
			t.Fatalf("protocol %d: %v", i, err)
		}
		if got := Send[int](obj, Sel("sharedValue:"), 0); got != i {
			t.Fatalf("protocol %d routed to %d", i, got)
		}
		release(obj)
	}
	got := delegateCallbackCount.Load()
	if got != before+2 {
		t.Fatalf("purego callback count = %d, want %d (two distinct selector/signature pairs)", got, before+2)
	}
}

func TestNewDelegateClassCopiesMethods(t *testing.T) {
	methods := []DelegateMethod{
		{Selector: "first:", Fn: func(ID, SEL, ID) {}},
	}
	d := NewDelegateClass("GoTestMethodCopy", methods...)
	methods[0].Selector = "changed:"
	if got := d.methods[0].Selector; got != "first:" {
		t.Fatalf("stored selector = %q, want first:", got)
	}
}

func TestDelegateClassDeallocDropsConfig(t *testing.T) {
	d := newTestDelegateClass("GoTestDealloc")
	before := delegateConfigCount()
	obj, err := d.New(&testDelegateConfig{value: 7}, []bool{true, false})
	if err != nil {
		t.Fatal(err)
	}
	if DelegateConfig(obj) == nil {
		t.Fatal("new object has no config")
	}
	if got := delegateConfigCount(); got != before+1 {
		t.Fatalf("live configs = %d, want %d", got, before+1)
	}

	weak := Send[ID](ID(GetClass("NSHashTable")), Sel("weakObjectsHashTable"))
	Send[struct{}](weak, Sel("addObject:"), obj)
	release(obj)

	if DelegateConfig(obj) != nil {
		t.Error("deallocated object kept its config")
	}
	if got := delegateConfigCount(); got != before {
		t.Errorf("live configs = %d after dealloc, want %d", got, before)
	}
	objects := Send[ID](weak, Sel("allObjects"))
	if got := Send[uint](objects, Sel("count")); got != 0 {
		t.Errorf("live objects after release = %d, want 0", got)
	}
}

func TestDelegateClassKVODealloc(t *testing.T) {
	observed := NewDelegateClass("GoTestKVOObserved",
		DelegateMethod{Selector: "description", Fn: func(ID, SEL) ID {
			return Send[ID](ID(GetClass("NSString")), Sel("stringWithUTF8String:"), "observed")
		}},
	)
	target, err := observed.New(&testDelegateConfig{}, []bool{true})
	if err != nil {
		t.Fatal(err)
	}
	called := false
	observerClass := NewDelegateClass("GoTestKVOObserver",
		DelegateMethod{Selector: "observeValueForKeyPath:ofObject:change:context:", Fn: func(ID, SEL, ID, ID, ID, uintptr) {
			called = true
		}},
	)
	observer, err := observerClass.New(nil, []bool{true})
	if err != nil {
		release(target)
		t.Fatal(err)
	}
	key := Send[ID](ID(GetClass("NSString")), Sel("stringWithUTF8String:"), "description")
	Send[struct{}](target, Sel("addObserver:forKeyPath:options:context:"), observer, key, uintptr(0), uintptr(0))
	Send[struct{}](target, Sel("willChangeValueForKey:"), key)
	Send[struct{}](target, Sel("didChangeValueForKey:"), key)
	if !called {
		release(target)
		release(observer)
		t.Fatal("KVO did not dispatch to observer")
	}
	if DelegateConfig(target) == nil {
		t.Fatal("target lost config before deallocation")
	}
	release(target)
	if DelegateConfig(target) != nil {
		t.Error("KVO-observed target kept config after deallocation")
	}
	release(observer)
}

func TestDelegateClassConcurrentNew(t *testing.T) {
	d := newTestDelegateClass("GoTestConcurrent")
	const goroutines, each = 8, 500
	var wg sync.WaitGroup
	errs := make(chan error, goroutines)
	for g := range goroutines {
		wg.Go(func() {
			implemented := []bool{true, g%2 == 0}
			for i := range each {
				obj, err := d.New(&testDelegateConfig{value: i}, implemented)
				if err != nil {
					errs <- err
					return
				}
				if got := Send[int](obj, Sel("valueWithOffset:"), 0); got != i {
					errs <- fmt.Errorf("object returned %d, want %d", got, i)
					release(obj)
					return
				}
				release(obj)
			}
		})
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
	if got := len(d.classes); got != 2 {
		t.Errorf("delegate classes = %d, want 2", got)
	}
}

func TestDelegateClassNameCollision(t *testing.T) {
	const protocol = "GoTestCollision"
	foreignCalled := false
	foreign, err := RegisterClass("Go"+protocol+"_1", GetClass("NSObject"), nil, nil, []MethodDef{
		{
			Cmd: Sel("notify:"),
			Fn:  func(ID, SEL, ID) { foreignCalled = true },
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	d := newTestDelegateClass(protocol)
	called := false
	obj, err := d.New(&testDelegateConfig{notify: func(ID) { called = true }}, []bool{false, true})
	if err != nil {
		t.Fatal(err)
	}
	defer release(obj)
	if Send[Class](obj, Sel("class")) == foreign {
		t.Fatal("New reused a foreign class")
	}
	Send[struct{}](obj, Sel("notify:"), ID(0))
	if !called || foreignCalled {
		t.Errorf("called=%v foreignCalled=%v, want true false", called, foreignCalled)
	}
}

func TestProtocolMethodTypes(t *testing.T) {
	if err := ensureDelegateRuntime(); err != nil {
		t.Fatal(err)
	}
	proto := GetProtocol("NSObject")
	if proto == nil {
		t.Skip("NSObject protocol not found")
	}
	if got, want := protocolMethodTypes(proto, Sel("isEqual:")), "B24@0:8@16"; got != want {
		t.Errorf("isEqual: types = %q, want %q", got, want)
	}
	if got := protocolMethodTypes(proto, Sel("notAMethodOfNSObject:")); got != "" {
		t.Errorf("undeclared method types = %q, want empty", got)
	}
	if got := protocolMethodTypes(nil, Sel("isEqual:")); got != "" {
		t.Errorf("nil protocol types = %q, want empty", got)
	}
}

func TestDelegateMethodTypes(t *testing.T) {
	tests := []struct {
		name string
		fn   any
		want string
	}{
		{"void", func(ID, SEL) {}, "v@:"},
		{"object", func(ID, SEL, ID) {}, "v@:@"},
		{"int result", func(ID, SEL, int) int { return 0 }, "q@:q"},
		{"bool uint32", func(ID, SEL, bool, uint32) bool { return false }, "B@:BI"},
		{"uintptr float64", func(ID, SEL, uintptr, float64) {}, "v@:Qd"},
		{"struct", func(ID, SEL, struct{ X, Y float64 }) {}, "v@:{=dd}"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := delegateMethodTypes(tt.fn)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("types = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDelegateMethodTypesRejectFloatReturns(t *testing.T) {
	for _, fn := range []any{
		func(ID, SEL) float32 { return 0 },
		func(ID, SEL) float64 { return 0 },
	} {
		if _, err := delegateMethodTypes(fn); err == nil || err.Error() != "floating-point callback returns are not supported by purego" {
			t.Errorf("delegateMethodTypes(%T) error = %v, want floating-point callback return error", fn, err)
		}
	}
}
