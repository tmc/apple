//go:build darwin

package metal4

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStageMetalBuilder(t *testing.T) {
	metal, xcode, stage := t.TempDir(), t.TempDir(), t.TempDir()
	const builder = "Metal.xctoolchain/usr/bin/metal-package-builder"
	const compiler = "XcodeDefault.xctoolchain/usr/bin/coremlcompiler"
	files := map[string]string{
		builder:                             metal,
		compiler:                            xcode,
		"Metal.xctoolchain/usr/lib/library": metal,
		"Metal.xctoolchain/System/Library/framework": metal,
	}
	for name, root := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(name), 0700); err != nil {
			t.Fatal(err)
		}
	}
	tool, err := stageMetalBuilder(stage, filepath.Join(metal, builder), filepath.Join(xcode, compiler))
	if err != nil {
		t.Fatal(err)
	}
	fi, err := os.Lstat(tool)
	if err != nil {
		t.Fatal(err)
	}
	if !fi.Mode().IsRegular() || fi.Mode()&0100 == 0 {
		t.Fatalf("builder must be an executable file, got %v", fi.Mode())
	}
	for name := range files {
		got, err := os.ReadFile(filepath.Join(stage, name))
		if err != nil || string(got) != name {
			t.Errorf("reading %s: got %q, %v", name, got, err)
		}
	}
}
