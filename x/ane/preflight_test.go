package ane_test

import (
	"encoding/binary"
	"errors"
	"fmt"
	"testing"

	"github.com/tmc/apple/x/ane"
	"github.com/tmc/apple/x/ane/mil"
)

func TestPreflightMIL(t *testing.T) {
	w := mil.NewBlobWriter()
	w.AddFloat16([]float32{1})
	w.AddFloat16([]float32{2})
	aligned, err := w.Build()
	if err != nil {
		t.Fatal(err)
	}
	// Remove the alignment padding and adjust the second record's data offset.
	packed := append(append([]byte(nil), aligned[:130]...), aligned[192:]...)
	binary.LittleEndian.PutUint64(packed[146:], 194)
	text := []byte(mil.GenIdentity(1, 1))
	path := "@model_path/weights/weight.bin"
	tests := []struct {
		name  string
		text  []byte
		files []ane.WeightFile
		want  error
	}{
		{"aligned", text, []ane.WeightFile{{Path: path, Blob: aligned}}, nil},
		{"packed", text, []ane.WeightFile{{Path: path, Blob: packed}}, nil},
		{"invalid_utf8", []byte{0xff}, nil, ane.ErrInvalidMIL},
		{"embedded_nul", []byte("program\x00"), nil, ane.ErrInvalidMIL},
		{"duplicate_case", text, []ane.WeightFile{
			{Path: path, Blob: aligned},
			{Path: "@model_path/Weights/WEIGHT.bin", Blob: aligned},
		}, ane.ErrInvalidMIL},
		{"truncated_record", text, []ane.WeightFile{{Path: path, Blob: packed[:len(packed)-1]}}, ane.ErrInvalidWeightBlob},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := ane.CompileOptions{ModelType: ane.ModelTypeMIL, MILText: tt.text, WeightFiles: tt.files}
			if err := ane.PreflightMIL(opts); !errors.Is(err, tt.want) {
				t.Fatalf("PreflightMIL: %v, want %v", err, tt.want)
			}
		})
	}
}

func ExamplePreflightMIL() {
	opts := ane.CompileOptions{MILText: []byte{0xff}}
	fmt.Println(errors.Is(ane.PreflightMIL(opts), ane.ErrInvalidMIL))
	// Output: true
}
