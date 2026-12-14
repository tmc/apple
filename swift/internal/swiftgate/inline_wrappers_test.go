package swiftgate

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

type inlineWrapper struct {
	Receiver     string
	MinimumMacOS string
}

type inlineMethod struct {
	receiver string
	name     string
	pointer  bool
}

func checkInlineWrappers(files []*ast.File, min version, rows map[string]ledgerRow) []error {
	type check struct {
		row ledgerRow
		op  operation
	}
	var pending []check
	for _, row := range rows {
		for _, op := range row.Operations {
			if op.InlineWrapper != nil {
				pending = append(pending, check{row, op})
			}
		}
	}
	if len(pending) == 0 {
		return nil
	}
	methods := make(map[inlineMethod][]*ast.FuncDecl)
	for _, file := range files {
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv == nil || len(fn.Recv.List) != 1 || fn.Body == nil {
				continue
			}
			typ := fn.Recv.List[0].Type
			ptr, pointer := typ.(*ast.StarExpr)
			if pointer {
				typ = ptr.X
			}
			id, ok := typ.(*ast.Ident)
			if !ok {
				continue
			}
			key := inlineMethod{id.Name, fn.Name.Name, pointer}
			methods[key] = append(methods[key], fn)
		}
	}

	var errs []error
	for _, c := range pending {
		if err := checkInlineWrapper(c.row, c.op, min, methods); err != nil {
			errs = append(errs, err)
		}
	}
	return errs
}

func checkInlineEvidence(op operation) error {
	if !token.IsIdentifier(op.Name) || op.Symbol != "" || op.BindingSymbols == nil || len(op.BindingSymbols) != 0 {
		return fmt.Errorf("inline operation %q has contradictory native evidence", op.Name)
	}
	return nil
}

func checkInlineWrapper(row ledgerRow, op operation, min version, methods map[inlineMethod][]*ast.FuncDecl) error {
	receipt := op.InlineWrapper
	key := inlineMethod{receiver: receipt.Receiver, name: op.Name}
	if receipt.Receiver == "" {
		key.receiver, key.pointer = "Library", true
	}
	if len(methods[key]) != 1 {
		return fmt.Errorf("%s inline method %s.%s has %d definitions, want one", row.ID, key.receiver, key.name, len(methods[key]))
	}
	fn := methods[key][0]
	if len(fn.Body.List) == 0 {
		return fmt.Errorf("%s inline method %s.%s has an empty body", row.ID, key.receiver, key.name)
	}

	expected := min
	if receipt.MinimumMacOS != "" {
		v, err := parseVersion(receipt.MinimumMacOS)
		if err != nil || v.compare(min) <= 0 {
			return fmt.Errorf("%s inline method %s.%s has invalid minimum %q", row.ID, key.receiver, key.name, receipt.MinimumMacOS)
		}
		expected = v
		if actual, ok := inlineMethodGuard(fn.Body.List[0]); !ok || actual != expected {
			return fmt.Errorf("%s inline method %s.%s requires a leading macOS %s guard", row.ID, key.receiver, key.name, expected)
		}
	}
	if row.IntroducedMacOS != "" {
		introduced, err := parseVersion(row.IntroducedMacOS)
		if err != nil || expected.compare(introduced) < 0 {
			return fmt.Errorf("%s inline method %s.%s has minimum macOS %s below introduction %q", row.ID, key.receiver, key.name, expected, row.IntroducedMacOS)
		}
	}
	return nil
}

func inlineMethodGuard(stmt ast.Stmt) (version, bool) {
	v, ok := negativeGuard(stmt)
	if !ok {
		return version{}, false
	}
	check := stmt.(*ast.IfStmt)
	if len(check.Body.List) != 1 {
		return version{}, false
	}
	ret := check.Body.List[0].(*ast.ReturnStmt)
	return v, len(ret.Results) == 2 && selected(ret.Results[1], "swiftgo", "ErrUnavailable")
}

func TestInlineWrappers(t *testing.T) {
	const pkg = `package demo
var opts = []swiftgo.Option{swiftgo.WithMinimumMacOS("14.0")}
`
	const guard = "if !swiftgo.MacOSAtLeast(26, 0) { return 0, swiftgo.ErrUnavailable }"
	const method = "func (v Vector) Dot() (float32, error) { " + guard + "; return v.X, nil }"
	const library = "\nfunc (l *Library) InlineAtFloor() (float32, error) { return 0, nil }"
	ops := []operation{
		{Name: "Dot", BindingSymbols: []string{}, InlineWrapper: &inlineWrapper{Receiver: "Vector", MinimumMacOS: "26.0"}},
		{Name: "Legacy", Symbol: "$sLegacy", BindingSymbols: []string{}},
	}
	for _, tc := range []struct{ name, fragment, introduced, need string }{
		{"intact and legacy", method, "26.0", ""},
		{"missing", "", "26.0", "0 definitions"},
		{"duplicate", method + "\n" + method, "26.0", "2 definitions"},
		{"receiver", strings.Replace(method, "v Vector", "v Other", 1), "26.0", "0 definitions"},
		{"pointer", strings.Replace(method, "v Vector", "v *Vector", 1), "26.0", "0 definitions"},
		{"missing guard", strings.Replace(method, guard+"; ", "", 1), "26.0", "requires a leading"},
		{"weak guard", strings.Replace(method, "26, 0", "25, 0", 1), "26.0", "requires a leading"},
		{"late guard", strings.Replace(method, guard, "x := v.X; _ = x; "+guard, 1), "26.0", "requires a leading"},
		{"fake guard", strings.Replace(method, "swiftgo.ErrUnavailable", "nil", 1), "26.0", "requires a leading"},
		{"older receipt", method, "26.1", "below introduction"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rows := map[string]ledgerRow{
				"method": {declaration: declaration{ID: "method", IntroducedMacOS: tc.introduced}, Operations: ops},
				"library": {declaration: declaration{ID: "library", IntroducedMacOS: "14.0"}, Operations: []operation{{
					Name: "InlineAtFloor", BindingSymbols: []string{}, InlineWrapper: &inlineWrapper{},
				}}},
			}
			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, "inline.gen.go", pkg+tc.fragment+library, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			errs := checkSyntax(fset, []*ast.File{file}, version{major: 14}, nil, rows)
			if tc.need == "" {
				if len(errs) != 0 {
					t.Fatal(errs)
				}
			} else if len(errs) != 1 || !strings.Contains(errs[0].Error(), tc.need) {
				t.Fatalf("got %v, want one error containing %q", errs, tc.need)
			}
		})
	}
}
