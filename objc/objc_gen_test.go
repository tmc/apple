//go:build darwin

package objc

import (
	"errors"
	"sync"
	"testing"

	pobjc "github.com/ebitengine/purego/objc"
)

var _ func(Class, SEL, IMP, string) bool = AddMethod

func TestEnsureLibObjCConcurrent(t *testing.T) {
	var wg sync.WaitGroup
	for range 32 {
		wg.Go(ensureLibObjC)
	}
	wg.Wait()
}

func TestGetClassIsExact(t *testing.T) {
	const (
		exactName = "_GoGetClassExactTest"
		otherName = "GoGetClassExactTest"
	)
	class, err := pobjc.RegisterClass(exactName, pobjc.GetClass("NSObject"), nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := GetClass(exactName); got != class {
		t.Fatalf("GetClass(%q) = %d, want %d", exactName, got, class)
	}
	// Generated bindings pass the name the runtime reports, underscore
	// included, so a near miss must stay a miss rather than resolve to a
	// class the caller did not name.
	if got := GetClass(otherName); got != 0 {
		t.Fatalf("GetClass(%q) = %d, want 0", otherName, got)
	}
}

func TestObjCError(t *testing.T) {
	AutoreleasePool(func() {
		const (
			description = "operation failed"
			domain      = "GoNSErrorTestDomain"
			code        = 7
		)
		userInfo := Send[ID](ID(GetClass("NSDictionary")), Sel("dictionaryWithObject:forKey:"),
			String(description), String("NSLocalizedDescription"))
		errorID := Send[ID](ID(GetClass("NSError")), Sel("errorWithDomain:code:userInfo:"),
			String(domain), code, userInfo)

		sel := Sel("failWithError:")
		class, err := pobjc.RegisterClass("GoNSErrorOutTest", pobjc.GetClass("NSObject"), nil, nil, []pobjc.MethodDef{
			{
				Cmd: sel,
				Fn: func(_ ID, _ SEL, out *ID) bool {
					*out = errorID
					return false
				},
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		object := Send[ID](ID(class), Sel("new"))
		defer Send[struct{}](object, Sel("release"))

		ok, gotErr := SendWithError[bool](object, sel)
		if ok {
			t.Fatal("SendWithError returned true")
		}
		var objcError ObjCError
		if !errors.As(gotErr, &objcError) {
			t.Fatalf("error type = %T, want ObjCError", gotErr)
		}
		if objcError.ID != errorID {
			t.Fatalf("ObjCError.ID = %d, want %d", objcError.ID, errorID)
		}
		if got, want := objcError.Error(), description+" ("+domain+" error 7)"; got != want {
			t.Fatalf("ObjCError.Error() = %q, want %q", got, want)
		}
	})
}

func TestSetBlockSignatureCopyOnMutate(t *testing.T) {
	if SetBlockSignature(0, nsErrorBlockSignature) {
		t.Fatal("SetBlockSignature(0, ...) = true, want false")
	}

	b1 := NewBlock(func(Block, ID) {})
	defer b1.Release()
	b2 := NewBlock(func(Block, ID) {})
	defer b2.Release()
	b3 := NewBlock(func(Block, ID) {})
	defer b3.Release()

	if SetBlockSignature(b1, nil) {
		t.Fatal("SetBlockSignature(b1, nil) = true, want false")
	}

	origDesc := blockLayout(b1).descriptor
	if origDesc == nil {
		t.Fatal("b1 descriptor is nil")
	}
	if blockLayout(b2).descriptor != origDesc || blockLayout(b3).descriptor != origDesc {
		t.Fatal("blocks of the same Go function type did not start with a shared descriptor")
	}
	origSig := GoString(origDesc.signature)

	if !SetNSErrorBlockSignature(b1) {
		t.Fatal("SetNSErrorBlockSignature(b1) = false, want true")
	}
	desc1 := blockLayout(b1).descriptor
	if desc1 == origDesc {
		t.Fatal("SetBlockSignature mutated shared descriptor in place")
	}
	if got, want := GoString(desc1.signature), `v@?@"NSError"`; got != want {
		t.Fatalf("b1 signature = %q, want %q", got, want)
	}
	if desc1.size != origDesc.size || desc1.dispose != origDesc.dispose || desc1.copy != origDesc.copy || desc1.reserved != origDesc.reserved {
		t.Fatalf("b1 descriptor metadata changed: got %+v, orig %+v", *desc1, *origDesc)
	}
	if got := GoString(origDesc.signature); got != origSig {
		t.Fatalf("shared descriptor signature mutated to %q, want %q", got, origSig)
	}
	if blockLayout(b2).descriptor != origDesc || GoString(blockLayout(b2).descriptor.signature) != origSig {
		t.Fatalf("sibling block b2 signature = %q, want %q", GoString(blockLayout(b2).descriptor.signature), origSig)
	}

	// Mutating the caller's slice after SetBlockSignature must not corrupt the descriptor,
	// and a signature without a trailing NUL byte is safely NUL-terminated.
	callerSig := []byte(`v@?@"NSString"`)
	if !SetBlockSignature(b2, callerSig) {
		t.Fatal("SetBlockSignature(b2, ...) = false, want true")
	}
	callerSig[0] = 'X'

	desc2 := blockLayout(b2).descriptor
	if desc2 == origDesc || desc2 == desc1 {
		t.Fatal("b2 did not receive a distinct copied descriptor")
	}
	if got, want := GoString(desc2.signature), `v@?@"NSString"`; got != want {
		t.Fatalf("b2 signature = %q, want %q", got, want)
	}
	if got, want := GoString(blockLayout(b1).descriptor.signature), `v@?@"NSError"`; got != want {
		t.Fatalf("b1 signature changed to %q, want %q", got, want)
	}
	if got := GoString(blockLayout(b3).descriptor.signature); got != origSig {
		t.Fatalf("untouched block b3 signature changed to %q, want %q", got, origSig)
	}
}

func TestSetBlockSignatureConcurrent(t *testing.T) {
	base := NewBlock(func(Block, ID) {})
	defer base.Release()
	origDesc := blockLayout(base).descriptor
	origSig := GoString(origDesc.signature)

	sigData := []byte(`v@?@"NSData"` + "\x00")
	sigStr := []byte(`v@?@"NSString"` + "\x00")

	var wg sync.WaitGroup
	for range 16 {
		wg.Go(func() {
			for range 64 {
				bDefault := NewBlock(func(Block, ID) {})
				bErr := NewBlock(func(Block, ID) {})
				bData := NewBlock(func(Block, ID) {})
				bStr := NewBlock(func(Block, ID) {})

				if !SetNSErrorBlockSignature(bErr) {
					t.Errorf("SetNSErrorBlockSignature failed")
				}
				if !SetBlockSignature(bData, sigData) {
					t.Errorf("SetBlockSignature(NSData) failed")
				}
				if !SetBlockSignature(bStr, sigStr) {
					t.Errorf("SetBlockSignature(NSString) failed")
				}

				if blockLayout(bDefault).descriptor != origDesc || GoString(blockLayout(bDefault).descriptor.signature) != origSig {
					t.Errorf("default block signature = %q, want %q", GoString(blockLayout(bDefault).descriptor.signature), origSig)
				}
				if got, want := GoString(blockLayout(bErr).descriptor.signature), `v@?@"NSError"`; got != want {
					t.Errorf("error block signature = %q, want %q", got, want)
				}
				if got, want := GoString(blockLayout(bData).descriptor.signature), `v@?@"NSData"`; got != want {
					t.Errorf("data block signature = %q, want %q", got, want)
				}
				if got, want := GoString(blockLayout(bStr).descriptor.signature), `v@?@"NSString"`; got != want {
					t.Errorf("string block signature = %q, want %q", got, want)
				}

				bDefault.Release()
				bErr.Release()
				bData.Release()
				bStr.Release()
			}
		})
	}
	wg.Wait()

	if got := GoString(origDesc.signature); got != origSig {
		t.Fatalf("shared descriptor signature mutated under concurrency to %q, want %q", got, origSig)
	}
}

// growStack forces Go stack growth inside a reentrant ObjC callback to prove
// appleffi's pooled heap syscallArgs survive stack relocation mid-call.
//
//go:noinline
func growStack(depth int) byte {
	var buf [4096]byte
	buf[0] = byte(depth)
	if depth <= 0 {
		return buf[0]
	}
	return buf[0] ^ growStack(depth-1)
}

var (
	reentrantProbeOnce  sync.Once
	reentrantProbeClass Class
	reentrantProbeErr   error
)

func ensureReentrantProbeClass(t *testing.T) Class {
	t.Helper()
	reentrantProbeOnce.Do(func() {
		reentrantProbeClass, reentrantProbeErr = pobjc.RegisterClass(
			"GoSendReentrantProbe",
			pobjc.GetClass("NSObject"),
			nil,
			nil,
			[]pobjc.MethodDef{
				{
					Cmd: Sel("nop"),
					Fn:  func(_ ID, _ SEL) {},
				},
				{
					Cmd: Sel("reenter:number:"),
					Fn: func(self ID, cmd SEL, depth int64, num ID) int64 {
						// Force stack growth while a parent Send is in flight.
						_ = growStack(4)
						if got := Send[ID](self, Sel("self")); got != self {
							return -1
						}
						Send[struct{}](self, Sel("nop"))
						if got := Send[float64](num, Sel("doubleValue")); got != 3.25 {
							return -2
						}
						if depth <= 0 {
							return 0
						}
						return depth + Send[int64](self, cmd, depth-1, num)
					},
				},
			},
		)
	})
	if reentrantProbeErr != nil {
		t.Fatal(reentrantProbeErr)
	}
	return reentrantProbeClass
}

// TestSendReentrantCallback exercises nested Go -> objc_msgSend -> NewIMP ->
// Go -> objc_msgSend calls (depth >= 4) with mid-call stack growth across ID,
// int64, float64, and struct{} returns, both serially and concurrently under -race.
func TestSendReentrantCallback(t *testing.T) {
	cls := ensureReentrantProbeClass(t)
	nsNumber := ID(GetClass("NSNumber"))
	if nsNumber == 0 {
		t.Skip("NSNumber unavailable")
	}

	const depth = int64(5)
	const wantSum = depth * (depth + 1) / 2 // 15

	runOnce := func() error {
		var err error
		AutoreleasePool(func() {
			obj := Send[ID](ID(cls), Sel("new"))
			defer Send[struct{}](obj, Sel("release"))

			num := Send[ID](nsNumber, Sel("numberWithDouble:"), 3.25)
			if got := Send[float64](num, Sel("doubleValue")); got != 3.25 {
				err = errors.New("doubleValue mismatch")
				return
			}
			num32 := Send[ID](nsNumber, Sel("numberWithFloat:"), float32(1.5))
			if got := Send[float32](num32, Sel("floatValue")); got != 1.5 {
				err = errors.New("floatValue mismatch")
				return
			}
			if got := Send[int64](obj, Sel("reenter:number:"), depth, num); got != wantSum {
				err = errors.New("reentrant sum mismatch")
				return
			}
		})
		return err
	}

	if err := runOnce(); err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	errs := make(chan error, 8)
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 10 {
				if err := runOnce(); err != nil {
					errs <- err
					return
				}
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
}
