//go:build darwin

package ane

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidatePackageBundle(t *testing.T) {
	t.Run("mil_only_rejected", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "identity.mlmodelc")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "model.mil"), []byte("program(1.3) {}"), 0o644); err != nil {
			t.Fatal(err)
		}
		err := validatePackageBundle(dir)
		if err == nil {
			t.Fatal("validatePackageBundle() = nil, want error for MIL-only bundle")
		}
		for _, want := range []string{"model.mil", "model.espresso.net", "ModelTypeMIL", "nnproto", "CompileMLModelAtURL"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("error %q missing %q", err.Error(), want)
			}
		}
	})

	t.Run("espresso_only_allowed", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "net.mlmodelc")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "model.espresso.net"), []byte("{}"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := validatePackageBundle(dir); err != nil {
			t.Fatalf("validatePackageBundle() = %v, want nil", err)
		}
	})

	t.Run("mil_and_espresso_allowed", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "hybrid.mlmodelc")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "model.mil"), []byte("program(1.3) {}"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "model.espresso.net"), []byte("{}"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := validatePackageBundle(dir); err != nil {
			t.Fatalf("validatePackageBundle() = %v, want nil", err)
		}
	})

	t.Run("missing_dir_ignored", func(t *testing.T) {
		if err := validatePackageBundle(filepath.Join(t.TempDir(), "nonexistent.mlmodelc")); err != nil {
			t.Fatalf("validatePackageBundle() = %v, want nil", err)
		}
	})
}

func TestCompilePackageRejectsMILOnlyBundle(t *testing.T) {
	c := openOrSkip(t)
	defer c.Close()

	dir := filepath.Join(t.TempDir(), "milonly.mlmodelc")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "model.mil"), []byte("program(1.3) {}"), 0o644); err != nil {
		t.Fatal(err)
	}

	opts := CompileOptions{
		ModelType:   ModelTypePackage,
		PackagePath: dir,
	}

	if _, err := c.Compile(opts); err == nil {
		t.Fatal("Compile(ModelTypePackage) succeeded on MIL-only bundle, want error")
	} else {
		for _, want := range []string{"model.espresso.net", "ModelTypeMIL", "CompileMLModelAtURL"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("Compile error %q missing %q", err.Error(), want)
			}
		}
	}

	if _, _, err := c.CompileWithStats(opts); err == nil {
		t.Fatal("CompileWithStats(ModelTypePackage) succeeded on MIL-only bundle, want error")
	} else {
		for _, want := range []string{"model.espresso.net", "ModelTypeMIL", "CompileMLModelAtURL"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("CompileWithStats error %q missing %q", err.Error(), want)
			}
		}
	}
}
