package coremlcompiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// TestDarwinNonDarwinAPIParity verifies that every exported type, function,
// method, const, and var declared in darwin-only files has a matching
// declaration in coreml_other.go for cross-platform compilation parity.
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
