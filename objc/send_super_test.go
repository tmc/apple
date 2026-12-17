//go:build darwin

package objc_test

import (
	"strings"
	"sync/atomic"
	"testing"

	_ "github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

func TestSendSuper2KVOSwizzledAndSubclass(t *testing.T) {
	nsObject := objc.GetClass("NSObject")
	selDesc := objc.Sel("description")

	var depth atomic.Int64
	var baseCls objc.Class
	var err error
	baseCls, err = objc.RegisterClass("TmcAppleSendSuper2Base", nsObject, nil, nil, []objc.MethodDef{{
		Cmd: selDesc,
		Fn: func(self objc.ID, _cmd objc.SEL) objc.ID {
			if depth.Add(1) > 10 {
				t.Errorf("SendSuper2 recursed >10 levels on %#x", self)
				return objc.String("recursed")
			}
			return objc.SendSuper2[objc.ID](self, baseCls, _cmd)
		},
	}})
	if err != nil {
		t.Fatalf("RegisterClass base: %v", err)
	}

	t.Run("DirectInstance", func(t *testing.T) {
		depth.Store(0)
		obj := objc.Send[objc.ID](objc.Send[objc.ID](objc.ID(baseCls), objc.Sel("alloc")), objc.Sel("init"))
		defer objc.Send[objc.ID](obj, objc.Sel("release"))

		got := objc.IDToString(objc.Send[objc.ID](obj, selDesc))
		if !strings.Contains(got, "TmcAppleSendSuper2Base") {
			t.Errorf("description = %q, want TmcAppleSendSuper2Base", got)
		}
		if d := depth.Load(); d != 1 {
			t.Errorf("recursion depth = %d, want 1", d)
		}
	})

	t.Run("KVOSwizzledInstance", func(t *testing.T) {
		depth.Store(0)
		obj := objc.Send[objc.ID](objc.Send[objc.ID](objc.ID(baseCls), objc.Sel("alloc")), objc.Sel("init"))
		defer objc.Send[objc.ID](obj, objc.Sel("release"))

		observer := objc.Send[objc.ID](objc.Send[objc.ID](objc.ID(nsObject), objc.Sel("alloc")), objc.Sel("init"))
		defer objc.Send[objc.ID](observer, objc.Sel("release"))

		// Trigger Foundation KVO isa-swizzling to NSKVONotifying_TmcAppleSendSuper2Base.
		objc.Send[objc.ID](obj, objc.Sel("addObserver:forKeyPath:options:context:"),
			observer, objc.String("hash"), uint64(0), uintptr(0))
		defer objc.Send[objc.ID](obj, objc.Sel("removeObserver:forKeyPath:"),
			observer, objc.String("hash"))

		got := objc.IDToString(objc.Send[objc.ID](obj, selDesc))
		if !strings.Contains(got, "TmcAppleSendSuper2Base") {
			t.Errorf("description on KVO-swizzled instance = %q, want TmcAppleSendSuper2Base", got)
		}
		if d := depth.Load(); d != 1 {
			t.Errorf("recursion depth on KVO-swizzled instance = %d, want 1", d)
		}
	})

	t.Run("FurtherSubclass", func(t *testing.T) {
		depth.Store(0)
		subCls, err := objc.RegisterClass("TmcAppleSendSuper2Sub", baseCls, nil, nil, nil)
		if err != nil {
			t.Fatalf("RegisterClass sub: %v", err)
		}
		obj := objc.Send[objc.ID](objc.Send[objc.ID](objc.ID(subCls), objc.Sel("alloc")), objc.Sel("init"))
		defer objc.Send[objc.ID](obj, objc.Sel("release"))

		got := objc.IDToString(objc.Send[objc.ID](obj, selDesc))
		if !strings.Contains(got, "TmcAppleSendSuper2Sub") {
			t.Errorf("description on subclass = %q, want TmcAppleSendSuper2Sub", got)
		}
		if d := depth.Load(); d != 1 {
			t.Errorf("recursion depth on subclass = %d, want 1", d)
		}
	})
}
