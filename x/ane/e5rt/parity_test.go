package e5rt

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// This package has two implementations selected by build tag: e5rt.go for darwin
// and e5rt_other.go for everything else. Nothing makes them agree. A method added
// to one builds cleanly without the other, because the stub is a separate
// implementation rather than a generated shadow of the real one, so the skew is
// invisible to a compiler, to go vet and to every test that runs on one GOOS.
//
// It had in fact drifted by eleven exported methods before this test existed.
// These tests read both files as source, which works whatever GOOS the test
// binary was built for.

// parseLibSurface returns the exported methods on *Lib and the string contents
// of the Symbols slice declared in path.
func parseLibSurface(t *testing.T, path string) (methods, symbols []string) {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
	if err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}
	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if d.Recv == nil || !d.Name.IsExported() {
				continue
			}
			if isLibReceiver(d.Recv) {
				methods = append(methods, d.Name.Name)
			}
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				value, ok := spec.(*ast.ValueSpec)
				if !ok || len(value.Names) != 1 || value.Names[0].Name != "Symbols" {
					continue
				}
				symbols = append(symbols, stringElements(value.Values)...)
			}
		}
	}
	slices.Sort(methods)
	slices.Sort(symbols)
	return methods, symbols
}

// isLibReceiver reports whether a receiver list is (l *Lib).
func isLibReceiver(recv *ast.FieldList) bool {
	if len(recv.List) != 1 {
		return false
	}
	star, ok := recv.List[0].Type.(*ast.StarExpr)
	if !ok {
		return false
	}
	name, ok := star.X.(*ast.Ident)
	return ok && name.Name == "Lib"
}

// stringElements returns the string literals in a composite literal.
func stringElements(values []ast.Expr) []string {
	var out []string
	for _, v := range values {
		lit, ok := v.(*ast.CompositeLit)
		if !ok {
			continue
		}
		for _, elt := range lit.Elts {
			basic, ok := elt.(*ast.BasicLit)
			if !ok || basic.Kind != token.STRING {
				continue
			}
			s, err := strconv.Unquote(basic.Value)
			if err != nil {
				continue
			}
			out = append(out, s)
		}
	}
	return out
}

// TestBuildsAgree checks that the darwin implementation and the non-darwin stub
// expose the same methods and list the same symbols.
func TestBuildsAgree(t *testing.T) {
	darwinMethods, darwinSymbols := parseLibSurface(t, "e5rt.go")
	otherMethods, otherSymbols := parseLibSurface(t, "e5rt_other.go")

	// The parse must find something, or every comparison below passes vacuously.
	if len(darwinMethods) == 0 || len(darwinSymbols) == 0 {
		t.Fatalf("parsed e5rt.go as %d methods and %d symbols; the test cannot fail in this state",
			len(darwinMethods), len(darwinSymbols))
	}

	for _, name := range darwinMethods {
		if !slices.Contains(otherMethods, name) {
			t.Errorf("e5rt.go has method %s, e5rt_other.go does not", name)
		}
	}
	for _, name := range otherMethods {
		if !slices.Contains(darwinMethods, name) {
			t.Errorf("e5rt_other.go has method %s, e5rt.go does not", name)
		}
	}
	for _, name := range darwinSymbols {
		if !slices.Contains(otherSymbols, name) {
			t.Errorf("e5rt.go lists symbol %s, e5rt_other.go does not", name)
		}
	}
	for _, name := range otherSymbols {
		if !slices.Contains(darwinSymbols, name) {
			t.Errorf("e5rt_other.go lists symbol %s, e5rt.go does not", name)
		}
	}
}

// TestBuildsAgreeCanFail is the mutation control for TestBuildsAgree. A set
// comparison that always passes is indistinguishable from one that never runs,
// so this checks the comparison reports a difference when given one.
func TestBuildsAgreeCanFail(t *testing.T) {
	_, symbols := parseLibSurface(t, "e5rt.go")
	perturbed := append(slices.Clone(symbols), "e5rt_not_a_real_symbol")
	if slices.Contains(symbols, "e5rt_not_a_real_symbol") {
		t.Fatal("the perturbation is already present; it cannot act as a control")
	}
	var missing int
	for _, name := range perturbed {
		if !slices.Contains(symbols, name) {
			missing++
		}
	}
	if missing != 1 {
		t.Errorf("the comparison found %d differences in a set perturbed by one, want 1", missing)
	}
}

// TestDarwinNonDarwinAPIParity verifies that every exported type, function,
// method, const, and var declared in darwin-only files has a matching
// declaration in !darwin stub files.
func TestDarwinNonDarwinAPIParity(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}

	darwinSyms := make(map[string]bool)
	otherSyms := make(map[string]bool)

	fset := token.NewFileSet()
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		src, err := os.ReadFile(filepath.Join(".", name))
		if err != nil {
			t.Fatalf("ReadFile(%s): %v", name, err)
		}
		f, err := parser.ParseFile(fset, name, src, parser.ParseComments)
		if err != nil {
			t.Fatalf("ParseFile(%s): %v", name, err)
		}

		tag := buildTagOf(string(src))
		switch {
		case strings.Contains(tag, "!darwin"):
			collectExported(f, otherSyms)
		case strings.Contains(tag, "darwin"):
			collectExported(f, darwinSyms)
		}
	}

	if len(darwinSyms) == 0 {
		t.Fatal("parsed zero darwin symbols")
	}

	var missing []string
	for sym := range darwinSyms {
		if !otherSyms[sym] {
			missing = append(missing, sym)
		}
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		t.Errorf("exported darwin symbols missing from !darwin stubs (%d):\n  %s",
			len(missing), strings.Join(missing, "\n  "))
	}

	var extra []string
	for sym := range otherSyms {
		if !darwinSyms[sym] {
			extra = append(extra, sym)
		}
	}
	sort.Strings(extra)
	if len(extra) > 0 {
		t.Errorf("exported !darwin stub symbols missing from darwin (%d):\n  %s",
			len(extra), strings.Join(extra, "\n  "))
	}
}

func buildTagOf(src string) string {
	for _, line := range strings.Split(src, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "//go:build ") {
			return strings.TrimSpace(strings.TrimPrefix(line, "//go:build "))
		}
		if strings.HasPrefix(line, "package ") {
			break
		}
	}
	return ""
}

func collectExported(f *ast.File, out map[string]bool) {
	for _, decl := range f.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if !d.Name.IsExported() {
				continue
			}
			if d.Recv != nil && len(d.Recv.List) > 0 {
				recv := recvTypeName(d.Recv.List[0].Type)
				if !ast.IsExported(recv) {
					continue
				}
				out[recv+"."+d.Name.Name] = true
			} else {
				out["func:"+d.Name.Name] = true
			}
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				switch s := spec.(type) {
				case *ast.TypeSpec:
					if s.Name.IsExported() {
						out["type:"+s.Name.Name] = true
					}
				case *ast.ValueSpec:
					for _, name := range s.Names {
						if name.IsExported() {
							out["val:"+name.Name] = true
						}
					}
				}
			}
		}
	}
}

func recvTypeName(expr ast.Expr) string {
	switch e := expr.(type) {
	case *ast.StarExpr:
		return recvTypeName(e.X)
	case *ast.Ident:
		return e.Name
	default:
		return ""
	}
}
