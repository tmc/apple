//go:build darwin && kernelsdk

package kernel

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"
	"testing"
)

// Every purego fallback should be covered by the runtime binding audit.
func TestRegistrationCoverage(t *testing.T) {
	files := token.NewFileSet()
	parse := func(name string) *ast.File {
		f, err := parser.ParseFile(files, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	covered := map[string]bool{}
	ast.Inspect(parse("functions_audit_test.go"), func(n ast.Node) bool {
		lit, ok := n.(*ast.CompositeLit)
		if ok && len(lit.Elts) == 3 {
			if s, ok := lit.Elts[0].(*ast.BasicLit); ok {
				covered[s.Value] = true
			}
		}
		return true
	})
	n := 0
	ast.Inspect(parse("functions.gen.go"), func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}
		id, ok := call.Fun.(*ast.Ident)
		if !ok || id.Name != "registerFunc" {
			return true
		}
		n++
		s := call.Args[3].(*ast.BasicLit)
		if !covered[s.Value] {
			t.Errorf("%s missing from TestFunctionRegistration", s.Value)
		}
		return true
	})
	if n == 0 {
		t.Fatal("no registrations found")
	}
}

func TestKernelEnums(t *testing.T) {
	// A missing constant group is just as important as an all-zero one.
	for _, tc := range []struct {
		name      string
		got, want int
	}{
		{"AVB state", int(KIOEthernetControllerAVBStateAVBEnabled), 3},
		{"AVB event", int(KIOEthernetControllerAVBStateEventStopStreaming), 5},
		{"AVB time sync", int(KIOEthernetControllerAVBTimeSyncSupportSoftware), 3},
		{"PCI reset", int(KIOPCIResetHot), 1},
		{"KPC", int(KPC_CAPTURED_PC), 8},
		{"USB hub", int(KHubPortIndicatorOff), 3},
	} {
		if tc.got != tc.want {
			t.Errorf("%s = %d, want %d", tc.name, tc.got, tc.want)
		}
	}

	f, err := parser.ParseFile(token.NewFileSet(), "enums.gen.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, decl := range f.Decls {
		g, ok := decl.(*ast.GenDecl)
		if !ok || g.Tok != token.CONST || len(g.Specs) < 2 {
			continue
		}
		allZero := true
		for _, s := range g.Specs {
			v := s.(*ast.ValueSpec)
			if len(v.Values) != 1 {
				allZero = false
				break
			}
			lit, ok := v.Values[0].(*ast.BasicLit)
			if !ok || lit.Kind != token.INT {
				allZero = false
				break
			}
			if n, err := strconv.ParseUint(lit.Value, 0, 64); err != nil || n != 0 {
				allZero = false
				break
			}
		}
		if allZero {
			t.Errorf("all-zero group beginning with %s", g.Specs[0].(*ast.ValueSpec).Names[0])
		}
	}
}
