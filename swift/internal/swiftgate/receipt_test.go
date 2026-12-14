package swiftgate

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	manifestFile = "swiftgen.manifest.gen.json"
	receiptFile  = "swiftgate.gen.json"
)

var createReceipts = flag.Bool("create-receipts", false, "create missing SwiftGen receipts in the staging tree")

// Match applegen's version 1 receipt, including field order and JSON spelling.
type receipt struct {
	Version       int
	Framework     string
	MacOS         string
	Baseline      packageBaseline
	Documentation documentation
	SHA256        map[string]string
}

type documentation struct {
	ExportedDeclarations int `json:"exportedDeclarations"`
	WithComments         int `json:"withComments"`
	WithDocCLinks        int `json:"withDocCLinks"`
}

type generated struct {
	fset     *token.FileSet
	files    []*ast.File
	hashes   map[string]string
	modules  []census
	coverage ledger
}

func checkManifest(data []byte, sources []string) error {
	var listed []string
	if err := json.Unmarshal(data, &listed); err != nil {
		return fmt.Errorf("%s: %w", manifestFile, err)
	}
	slices.Sort(listed)
	if len(sources) == 0 || !slices.Equal(listed, sources) {
		return fmt.Errorf("%s must list each generated Go file exactly once", manifestFile)
	}
	return nil
}

// Only open paths found on disk. Neither the manifest nor the receipt
// gets to choose which files are read.
func readGenerated(dir, pkg string) (*generated, error) {
	info, err := os.Lstat(dir)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%s is not a package directory", dir)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var sources []string
	for _, entry := range entries {
		name := entry.Name()
		switch {
		case strings.HasSuffix(name, ".gen.go"):
			sources = append(sources, name)
		case name == manifestFile, name == receiptFile, name == "census.gen.json", name == "ledger.gen.json":
		case strings.HasSuffix(name, ".gen.json"):
			return nil, fmt.Errorf("unexpected generated file %s", name)
		default:
			continue
		}
		if !entry.Type().IsRegular() {
			return nil, fmt.Errorf("%s is not a regular file", name)
		}
	}

	g := &generated{fset: token.NewFileSet(), hashes: make(map[string]string)}
	for _, name := range append(sources, manifestFile, "census.gen.json", "ledger.gen.json") {
		path := filepath.Join(dir, name)
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		g.hashes[name] = fmt.Sprintf("%x", sha256.Sum256(data))
		switch {
		case name == "census.gen.json":
			g.modules, err = decodeCensus(data)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", path, err)
			}
		case name == "ledger.gen.json":
			if err := json.Unmarshal(data, &g.coverage); err != nil {
				return nil, fmt.Errorf("%s: %w", path, err)
			}
		case name == manifestFile:
			if err := checkManifest(data, sources); err != nil {
				return nil, err
			}
		case strings.HasSuffix(name, ".gen.go"):
			f, err := parser.ParseFile(g.fset, path, data, parser.SkipObjectResolution|parser.ParseComments)
			if err != nil {
				return nil, err
			}
			if f.Name.Name != pkg || !ast.IsGenerated(f) {
				return nil, fmt.Errorf("%s is not a generated file for package %s", path, pkg)
			}
			g.files = append(g.files, f)
		}
	}
	return g, nil
}

func checkReceipt(dir string, pin packageBaseline, g *generated, create bool) error {
	if len(pin.Interfaces) == 0 {
		return fmt.Errorf("missing interface pin")
	}
	first := pin.Interfaces[0]
	docs, err := countDocs(g.files, first.Module)
	if err != nil {
		return err
	}
	r := receipt{
		Version: 1, Framework: first.Module, MacOS: first.MacOSFilter,
		Baseline: pin, Documentation: docs, SHA256: g.hashes,
	}
	want, err := json.Marshal(r)
	if err != nil {
		return err
	}
	want = append(want, '\n')
	path := filepath.Join(dir, receiptFile)
	got, err := os.ReadFile(path)
	if create && os.IsNotExist(err) {
		// Never overwrite evidence produced by applegen.
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if err != nil {
			return err
		}
		_, err = f.Write(want)
		if closeErr := f.Close(); err == nil {
			err = closeErr
		}
		return err
	}
	if err != nil {
		return err
	}
	// Compare the canonical encoding to reject duplicate keys, unexpected
	// fields and stale pins as well as missing or altered hashes.
	if bytes.Equal(got, want) {
		return nil
	}
	var recorded receipt
	if err := json.Unmarshal(got, &recorded); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	for name, hash := range g.hashes {
		if recorded.SHA256[name] != hash {
			return fmt.Errorf("%s: missing or incorrect SHA-256 for %s", path, name)
		}
	}
	for name := range recorded.SHA256 {
		if _, ok := g.hashes[name]; !ok {
			return fmt.Errorf("%s: unexpected SHA-256 for %s", path, name)
		}
	}
	return fmt.Errorf("%s differs from the canonical receipt for %s", path, pin.Directory)
}

// Count generated declarations the same way as applegen swift verify.
func countDocs(files []*ast.File, framework string) (documentation, error) {
	const docURL = "https://developer.apple.com/documentation/"
	link := "See " + docURL + strings.ToLower(framework) + " for the Swift documentation."
	var docs documentation
	var linked bool
	count := func(name *ast.Ident, doc *ast.CommentGroup) {
		if !name.IsExported() {
			return
		}
		docs.ExportedDeclarations++
		text := doc.Text()
		if text != "" {
			docs.WithComments++
		}
		if strings.Contains(text, docURL) {
			docs.WithDocCLinks++
		}
	}
	for _, file := range files {
		linked = linked || strings.Contains(file.Doc.Text(), link)
		for _, decl := range file.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				count(d.Name, d.Doc)
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					switch s := spec.(type) {
					case *ast.TypeSpec:
						count(s.Name, cmp.Or(s.Doc, d.Doc))
					case *ast.ValueSpec:
						for _, name := range s.Names {
							count(name, cmp.Or(s.Doc, d.Doc))
						}
					}
				}
			}
		}
	}
	if !linked {
		return documentation{}, fmt.Errorf("package comment lacks the %s documentation link", framework)
	}
	return docs, nil
}
