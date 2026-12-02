package ane

import (
	"bytes"
	"fmt"
	"path"
	"strings"
	"unicode/utf8"

	"github.com/tmc/apple/x/ane/mil"
)

// PreflightMIL validates the text encoding, weight paths, and MIL Blob Storage
// structure of a raw MIL model offline. Syntax, operators, and weight
// references are resolved by the compiler.
func PreflightMIL(opts CompileOptions) error {
	_, err := preflightMIL(opts)
	return err
}

func preflightMIL(opts CompileOptions) ([]WeightFile, error) {
	if opts.ModelType != ModelTypeMIL {
		return nil, fmt.Errorf("%w: expected raw MIL model options", ErrInvalidMIL)
	}
	if len(bytes.TrimSpace(opts.MILText)) == 0 || !utf8.Valid(opts.MILText) || bytes.IndexByte(opts.MILText, 0) >= 0 {
		return nil, fmt.Errorf("%w: expected nonempty UTF-8 text without NUL", ErrInvalidMIL)
	}
	files, err := compileWeightFiles(opts)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidMIL, err)
	}
	for _, file := range files {
		if err := mil.ValidateBlob(file.Blob); err != nil {
			return nil, fmt.Errorf("%w: weight file %q: %v", ErrInvalidWeightBlob, file.Path, err)
		}
	}
	return files, nil
}

func compileWeightFiles(opts CompileOptions) ([]WeightFile, error) {
	files := make([]WeightFile, 0, len(opts.WeightFiles)+1)
	if len(opts.WeightBlob) > 0 {
		path := opts.WeightPath
		if path == "" {
			path = "@model_path/weights/weight.bin"
		}
		files = append(files, WeightFile{Path: path, Blob: opts.WeightBlob})
	}
	files = append(files, opts.WeightFiles...)

	seen := make(map[string]struct{}, len(files))
	for i := range files {
		wf := &files[i]
		if wf.Blob == nil || len(wf.Blob) == 0 {
			return nil, fmt.Errorf("weight file %q has empty blob", wf.Path)
		}
		rel, err := cleanWeightPath(wf.Path)
		if err != nil {
			return nil, fmt.Errorf("weight file %q: %w", wf.Path, err)
		}
		canonical := strings.ToLower(rel)
		if _, ok := seen[canonical]; ok {
			return nil, fmt.Errorf("duplicate weight path %q", wf.Path)
		}
		seen[canonical] = struct{}{}
	}
	return files, nil
}

func cleanWeightPath(p string) (string, error) {
	if p == "" {
		return "", fmt.Errorf("empty path")
	}
	const prefix = "@model_path/"
	if !strings.HasPrefix(p, prefix) {
		return "", fmt.Errorf("must start with %q", prefix)
	}
	rel := p[len(prefix):]
	if rel == "" {
		return "", fmt.Errorf("path points to root")
	}
	if !utf8.ValidString(rel) || strings.IndexByte(rel, 0) >= 0 || path.IsAbs(rel) {
		return "", fmt.Errorf("invalid relative path")
	}
	if strings.Contains(rel, "\\") {
		return "", fmt.Errorf("path contains backslashes")
	}
	cleaned := path.Clean(rel)
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return "", fmt.Errorf("path escapes root")
	}
	parts := strings.Split(cleaned, "/")
	for _, part := range parts {
		if part == "" || part == "." || part == ".." {
			return "", fmt.Errorf("invalid path segment %q", part)
		}
	}
	return cleaned, nil
}
