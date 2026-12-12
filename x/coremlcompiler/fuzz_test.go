package coremlcompiler

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"testing"
)

// Build a complete model so the wire, signature and text checks all see
// the same function, even as its shape and feature names vary.
func fuzzRelu(in, out string, width uint8) *Model {
	n := int64(width) + 1
	return reluModel(
		NamedValueType{Name: in, Type: tt(DataTypeFloat32, 1, uint64(n))},
		NamedValueType{Name: out, Type: tt(DataTypeFloat32, 1, uint64(n))},
		ModelDescription{
			Inputs:  []FeatureDescription{arrayFeature(in, ArrayDataTypeFloat32, 1, n)},
			Outputs: []FeatureDescription{arrayFeature(out, ArrayDataTypeFloat32, 1, n)},
		})
}

func FuzzDecodeModel(f *testing.F) {
	f.Add(uint8(3), uint16(0), false)
	f.Add(uint8(15), uint16(42), true)
	f.Fuzz(func(t *testing.T, width uint8, id uint16, multi bool) {
		m := fuzzRelu(fmt.Sprintf("x%d", id), fmt.Sprintf("y%d", id), width)
		if multi {
			m.SpecVersion = 9
			m.Description = ModelDescription{
				DefaultFunctionName: "main",
				Functions: []FunctionDescription{{
					Name:    "main",
					Inputs:  m.Description.Inputs,
					Outputs: m.Description.Outputs,
				}},
			}
		}
		wire := EncodeModel(m)
		got, err := decodeModel(wire)
		if err != nil {
			t.Fatal(err)
		}
		if err := validateModelInterface(got); err != nil {
			t.Fatal(err)
		}
		if err := validateFunctionDescriptions(got); err != nil {
			t.Fatal(err)
		}
		if err := validateDescriptionSignature(got); err != nil {
			t.Fatal(err)
		}
		if err := ValidateProgram(got.MLProgram); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(EncodeModel(got), wire) {
			t.Error("model did not round trip")
		}
		if emitMILText(got.MLProgram) != emitMILText(m.MLProgram) {
			t.Error("MIL changed during round trip")
		}

		// Changing only the advertised shape must break the signature.
		inputs := got.Description.Inputs
		if multi {
			inputs = got.Description.Functions[0].Inputs
		}
		inputs[0].Type.MultiArrayType.Shape[1]++
		if validateDescriptionSignature(got) == nil {
			t.Error("accepted a different input shape")
		}
		got.SpecVersion = 0
		if validateModelInterface(got) == nil {
			t.Error("accepted an unset specification version")
		}
	})
}

func FuzzFloat16RoundTrip(f *testing.F) {
	f.Add(uint16(0x0000), float32(0))
	f.Add(uint16(0x8000), math.Float32frombits(1<<31))
	f.Add(uint16(0x3c00), float32(1.0))
	f.Add(uint16(0x7bff), float32(65504.0))
	f.Add(uint16(0x7c00), float32(math.Inf(1)))
	f.Add(uint16(0xfc00), float32(math.Inf(-1)))
	f.Add(uint16(0x7e00), float32(math.NaN()))

	f.Fuzz(func(t *testing.T, h uint16, x float32) {
		f32 := Float16frombits(h)
		h2 := Float16bits(f32)
		if math.IsNaN(float64(f32)) {
			// NaN must stay NaN (exp == 0x1f and mant != 0).
			if (h2&0x7c00) != 0x7c00 || (h2&0x03ff) == 0 {
				t.Fatalf("Float16bits(Float16frombits(%#04x)) = %#04x, want NaN", h, h2)
			}
		} else if h2 != h {
			t.Fatalf("Float16bits(Float16frombits(%#04x)) = %#04x (f32=%g)", h, h2, f32)
		}

		// Arbitrary float32 -> float16 -> float32 must preserve sign bit for non-NaN.
		hx := Float16bits(x)
		fx := Float16frombits(hx)
		if !math.IsNaN(float64(x)) && math.Signbit(float64(x)) != math.Signbit(float64(fx)) {
			t.Fatalf("sign bit lost for %g: hx=%#04x fx=%g", x, hx, fx)
		}
	})
}

func FuzzParseDataType(f *testing.F) {
	for _, s := range []string{"", "fp16", "fp32", "int32", "bool", "string", "uint8", "int8", "INVALID"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		dt, err := ParseDataType(s)
		if err != nil {
			return
		}
		if dt.String() != s {
			t.Fatalf("parsed %q as %s", s, dt)
		}
		field, err := dt.FieldForDataType()
		if (field == 0) != (err != nil) {
			t.Fatalf("inconsistent immediate field for %s: %d, %v", dt, field, err)
		}
	})
}

func FuzzSanitizeProgram(f *testing.F) {
	f.Add("conv/1", "conv_1", false)
	f.Add("tensor", "out:0", true)
	f.Fuzz(func(t *testing.T, in, out string, multi bool) {
		if in == "" || out == "" || in == out || len(in)+len(out) > 128 {
			return
		}
		m := fuzzRelu(in, out, 7)
		if multi {
			fn := m.MLProgram.Functions["main"]
			m.MLProgram.Functions = map[string]*Function{"run/0": fn}
			m.Description = ModelDescription{
				DefaultFunctionName: "run/0",
				Functions: []FunctionDescription{{
					Name:    "run/0",
					Inputs:  m.Description.Inputs,
					Outputs: m.Description.Outputs,
				}},
			}
		}
		SanitizeProgram(m)
		if err := ValidateNames(m.MLProgram); err != nil {
			t.Fatal(err)
		}
		if err := ValidateProgram(m.MLProgram); err != nil {
			t.Fatal(err)
		}
		if err := validateFunctionDescriptions(m); err != nil {
			t.Fatal(err)
		}
		if err := validateDescriptionSignature(m); err != nil {
			t.Fatal(err)
		}
		before := emitMILText(m.MLProgram)
		SanitizeProgram(m)
		if emitMILText(m.MLProgram) != before {
			t.Fatal("sanitization changed the program twice")
		}
	})
}

func FuzzBuildWeights(f *testing.F) {
	f.Add([]byte{1, 2, 3}, false)
	f.Add([]byte{9, 8}, true)
	f.Fuzz(func(t *testing.T, data []byte, split bool) {
		if len(data) == 0 || len(data) > 4096 {
			return
		}
		tensors := []WeightTensor{
			{Name: "a", DType: BlobDataTypeUInt8, Data: data},
			{Name: "b", DType: BlobDataTypeFloat16, Data: Float16Bytes([]float32{1, -1})},
		}
		layout := BlobLayoutSingleFile
		if split {
			layout = BlobLayoutFilePerConst
		}
		files, refs, err := BuildWeights(tensors, layout)
		if err != nil {
			t.Fatal(err)
		}
		for i, x := range tensors {
			file := files[0]
			if split {
				file = files[i]
			}
			r := refs[x.Name]
			meta := file.Blob[r.Offset:]
			start := binary.LittleEndian.Uint64(meta[16:])
			size := binary.LittleEndian.Uint64(meta[8:])
			if r.Path != file.Path || r.Offset%64 != 0 || start != r.Offset+64 || !bytes.Equal(file.Blob[start:start+size], x.Data) {
				t.Fatalf("wrong weight reference for %s: %+v", x.Name, r)
			}
		}
	})
}

func FuzzQuantizeAffine(f *testing.F) {
	f.Add([]byte{0, 1, 255, 127, 128, 3}, uint8(2), true, false)
	f.Fuzz(func(t *testing.T, data []byte, rows uint8, columns, signed bool) {
		if len(data) == 0 || len(data) > 1024 {
			return
		}
		h := 1 + int(rows)%len(data)
		w := len(data) / h
		values := make([]float32, h*w)
		for i := range values {
			values[i] = float32(int8(data[i])) / 16
		}
		var axis int32
		if columns {
			axis = 1
		}
		dt := DataTypeUInt8
		if signed {
			dt = DataTypeInt8
		}
		q, packed, err := QuantizeAffinePerChannel(values, []int64{int64(h), int64(w)}, axis, dt)
		if err != nil {
			t.Fatal(err)
		}
		got, err := q.Dequantize(packed)
		if err != nil {
			t.Fatal(err)
		}
		for i, v := range values {
			c := i / w
			if columns {
				c = i % w
			}
			// Nearest rounding costs half a step plus fp32 arithmetic error.
			if math.Abs(float64(got[i]-v)) > float64(q.Scale[c])/2+1e-6 {
				t.Fatalf("element %d: %g became %g with scale %g", i, v, got[i], q.Scale[c])
			}
		}
	})
}
