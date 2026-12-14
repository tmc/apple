package swiftgate

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type baseline struct {
	Version  int
	Packages []packageBaseline
}

type packageBaseline struct {
	Directory         string
	GeneratorRevision string
	GenerationTarget  string
	MinimumMacOS      string
	Interfaces        []interfacePin
	Population        int // All public declarations, including unavailable declarations.
	Available         int // Public declarations admitted by the census availability filter.
	Counts            map[string]int
	MatchedOperations int
	Availability      []requirement
}

type interfacePin struct {
	Module          string
	Target          string
	MacOSFilter     string
	InterfaceSHA256 string
	Compiler        string
}

type declaration struct {
	ID              string
	Name            string
	Kind            string
	Verdict         string
	Reason          string
	Public          bool
	IntroducedMacOS string
}

type census struct {
	interfacePin
	DeclarationIdentityVersion int
	GeneratorRevision          string
	GeneratorModified          bool
	Declarations               []declaration
}

type operation struct {
	Name           string
	Symbol         string
	BindingSymbols []string
	InlineWrapper  *inlineWrapper
}

type ledgerRow struct {
	declaration
	Module         string
	Generation     string
	GoType         string
	MetadataSymbol string
	GoMember       string
	Operations     []operation
	SkipReasons    []string
}

type ledger struct {
	DeclarationIdentityVersion int
	Target                     string
	Interfaces                 []interfacePin
	Counts                     map[string]int
	Declarations               []ledgerRow
	OperationCounts            struct {
		Matched         int
		OutsideCensus   int
		NoDeclarationID int
	}
}

func readJSON(path string, dst any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, dst); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

func readCensus(path string) ([]census, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var modules []census
	if bytes.HasPrefix(bytes.TrimSpace(data), []byte("{")) {
		modules = make([]census, 1)
		err = json.Unmarshal(data, &modules[0])
	} else {
		err = json.Unmarshal(data, &modules)
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return modules, nil
}

func validDigest(s string, size int) bool {
	digest, err := hex.DecodeString(s)
	return err == nil && len(digest) == size
}

func checkCoverage(pin packageBaseline, modules []census, coverage ledger) (map[string]ledgerRow, error) {
	const identityVersion = 1
	if coverage.DeclarationIdentityVersion != identityVersion {
		return nil, fmt.Errorf("ledger declaration identity version %d, want %d", coverage.DeclarationIdentityVersion, identityVersion)
	}
	if !validDigest(pin.GeneratorRevision, 20) || pin.GenerationTarget == "" || coverage.Target != pin.GenerationTarget {
		return nil, fmt.Errorf("generator revision or generation target mismatch")
	}
	if len(pin.Interfaces) == 0 || len(modules) != len(pin.Interfaces) || len(coverage.Interfaces) != len(pin.Interfaces) {
		return nil, fmt.Errorf("interface count mismatch: census %d, ledger %d, baseline %d", len(modules), len(coverage.Interfaces), len(pin.Interfaces))
	}
	wants := make(map[string]interfacePin)
	for _, want := range pin.Interfaces {
		if want.Module == "" || want.Target == "" || want.Compiler == "" || want.MacOSFilter == "" || !validDigest(want.InterfaceSHA256, 32) {
			return nil, fmt.Errorf("incomplete interface pin for %q", want.Module)
		}
		if _, ok := wants[want.Module]; ok {
			return nil, fmt.Errorf("duplicate interface pin %q", want.Module)
		}
		wants[want.Module] = want
	}
	type publicDecl struct {
		module string
		decl   declaration
	}
	decls := make(map[string]publicDecl)
	censusModules := make(map[string]bool)
	for _, module := range modules {
		if module.DeclarationIdentityVersion != identityVersion {
			return nil, fmt.Errorf("census %q declaration identity version %d, want %d", module.Module, module.DeclarationIdentityVersion, identityVersion)
		}
		if module.interfacePin != wants[module.Module] || censusModules[module.Module] {
			return nil, fmt.Errorf("wrong or duplicate census interface %q", module.Module)
		}
		if module.GeneratorModified || module.GeneratorRevision != pin.GeneratorRevision || len(module.Declarations) == 0 {
			return nil, fmt.Errorf("census %q has wrong generator revision or lacks declaration details", module.Module)
		}
		censusModules[module.Module] = true
		for _, decl := range module.Declarations {
			if !decl.Public {
				continue
			}
			if _, duplicate := decls[decl.ID]; duplicate || decl.ID == "" {
				return nil, fmt.Errorf("missing or duplicate census declaration ID %q in %s.%s", decl.ID, module.Module, decl.Name)
			}
			decls[decl.ID] = publicDecl{module.Module, decl}
		}
	}
	ledgerModules := make(map[string]bool)
	for _, iface := range coverage.Interfaces {
		if iface != wants[iface.Module] || ledgerModules[iface.Module] {
			return nil, fmt.Errorf("wrong or duplicate ledger interface %q", iface.Module)
		}
		ledgerModules[iface.Module] = true
	}
	if len(decls) == 0 || len(decls) != pin.Population || len(coverage.Declarations) != len(decls) {
		return nil, fmt.Errorf("public declaration population mismatch: census %d, ledger %d, baseline %d", len(decls), len(coverage.Declarations), pin.Population)
	}
	rows := make(map[string]ledgerRow)
	counts := make(map[string]int)
	matched := 0
	for _, row := range coverage.Declarations {
		input, ok := decls[row.ID]
		if !ok || row.Module != input.module || row.declaration != input.decl {
			return nil, fmt.Errorf("ledger row %q does not match census", row.ID)
		}
		if _, duplicate := rows[row.ID]; duplicate {
			return nil, fmt.Errorf("duplicate ledger declaration ID %q", row.ID)
		}
		if (row.Verdict == "unavailable") != (row.Generation == "unavailable") {
			return nil, fmt.Errorf("availability status mismatch for %q", row.ID)
		}
		if err := checkDisposition(row); err != nil {
			return nil, fmt.Errorf("%s.%s (%s): %w", row.Module, row.Name, row.ID, err)
		}
		rows[row.ID] = row
		counts[row.Generation]++
		matched += len(row.Operations)
	}
	if available := len(rows) - counts["unavailable"]; available != pin.Available {
		return nil, fmt.Errorf("available declaration population %d, baseline %d", available, pin.Available)
	}
	if !maps.Equal(counts, coverage.Counts) || !maps.Equal(counts, pin.Counts) {
		return nil, fmt.Errorf("disposition counts %v, ledger %v, baseline %v", counts, coverage.Counts, pin.Counts)
	}
	ops := coverage.OperationCounts
	if ops.NoDeclarationID != 0 || ops.OutsideCensus != 0 || matched != ops.Matched || matched != pin.MatchedOperations {
		return nil, fmt.Errorf("operation counts %+v, counted %d, baseline matched %d", ops, matched, pin.MatchedOperations)
	}
	return rows, nil
}

func checkDisposition(row ledgerRow) error {
	switch row.Generation {
	case "generated":
		if len(row.Operations) == 0 {
			return fmt.Errorf("generated declaration lacks operations")
		}
		for _, op := range row.Operations {
			if op.InlineWrapper != nil {
				if err := checkInlineEvidence(op); err != nil {
					return err
				}
				continue
			}
			if op.Name == "" || op.Symbol == "" || len(op.bindingSymbols()) == 0 {
				return fmt.Errorf("incomplete operation %+v", op)
			}
			seen := make(map[string]bool)
			for _, symbol := range op.BindingSymbols {
				if symbol == "" || seen[symbol] {
					return fmt.Errorf("empty or duplicate binding symbol for %s", op.Name)
				}
				seen[symbol] = true
			}
		}
		return nil
	case "generated type":
		if row.GoType != "" {
			return nil
		}
	case "generated member":
		if row.GoMember != "" {
			return nil
		}
	case "unavailable":
		return nil
	case "not callable":
		if row.Kind == "macro" && strings.TrimSpace(row.Reason) != "" {
			return nil
		}
	case "skipped":
		if len(row.SkipReasons) != 0 {
			for _, reason := range row.SkipReasons {
				if strings.TrimSpace(reason) == "" {
					return fmt.Errorf("empty skip reason")
				}
			}
			return nil
		}
	}
	return fmt.Errorf("unaccounted or unsupported disposition %q", row.Generation)
}

func TestSwiftCoverageAndBindings(t *testing.T) {
	var pins baseline
	if err := readJSON("baseline.json", &pins); err != nil {
		t.Fatal(err)
	}
	if pins.Version != 1 || len(pins.Packages) == 0 {
		t.Fatalf("unsupported or empty Swift baseline version %d", pins.Version)
	}
	const moduleRoot = "../.."
	seen := make(map[string]bool)
	for _, pin := range pins.Packages {
		dir := pin.Directory
		if dir == "" || dir == "." || dir == ".." || filepath.Base(dir) != dir || seen[dir] {
			t.Fatalf("invalid or duplicate package directory %q", dir)
		}
		seen[dir] = true
		t.Run(dir, func(t *testing.T) {
			path := filepath.Join(moduleRoot, dir)
			modules, err := readCensus(filepath.Join(path, "census.gen.json"))
			if err != nil {
				t.Fatal(err)
			}
			var coverage ledger
			if err := readJSON(filepath.Join(path, "ledger.gen.json"), &coverage); err != nil {
				t.Fatal(err)
			}
			rows, err := checkCoverage(pin, modules, coverage)
			if err != nil {
				t.Error(err)
			}
			for _, err := range checkBindings(path, pin, rows) {
				t.Error(err)
			}
		})
	}
	entries, err := os.ReadDir(moduleRoot)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if !entry.IsDir() || seen[entry.Name()] {
			continue
		}
		files, err := filepath.Glob(filepath.Join(moduleRoot, entry.Name(), "*.gen.go"))
		if err != nil {
			t.Fatal(err)
		}
		if len(files) != 0 {
			t.Errorf("generated package %q has no Swift coverage baseline", entry.Name())
		}
	}
}
