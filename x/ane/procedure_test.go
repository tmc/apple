//go:build darwin

package ane

import (
	"errors"
	"fmt"
	"log"
	"slices"
	"testing"
)

const procedureMIL = `program(1.3)
{
    func main<ios18>(tensor<fp16, [1, 1, 1, 8]> x) {
        tensor<fp16, [1, 1, 1, 8]> y = relu(x = x)[name = string("y")];
    } -> (y);
    func square<ios18>(tensor<fp16, [1, 1, 1, 8]> operand) {
        tensor<fp16, [1, 1, 1, 8]> result = mul(x = operand, y = operand)[name = string("result")];
    } -> (result);
    func wide<ios18>(tensor<fp16, [1, 1, 1, 64]> input) {
        tensor<fp16, [1, 1, 1, 64]> output = relu(x = input)[name = string("output")];
    } -> (output);
}`

func TestNamedMILProcedures(t *testing.T) {
	c := openOrSkip(t)
	defer c.Close()
	for _, withStats := range []bool{false, true} {
		name := "Compile"
		if withStats {
			name = "CompileWithStats"
		}
		t.Run(name, func(t *testing.T) {
			opts := CompileOptions{MILText: []byte(procedureMIL)}
			var m *Model
			var err error
			if withStats {
				m, _, err = c.CompileWithStats(opts)
			} else {
				m, err = c.Compile(opts)
			}
			if err != nil {
				t.Fatal(err)
			}
			defer m.Close()
			names, err := m.ProcedureNames()
			if err != nil || !slices.Equal(names, []string{"main", "square", "wide"}) {
				t.Fatalf("ProcedureNames = %v, %v", names, err)
			}
			if _, err := m.Procedure("missing"); err == nil {
				t.Fatal("missing procedure lookup succeeded")
			}
			get := func(name string) *Procedure {
				t.Helper()
				p, err := m.Procedure(name)
				if err != nil {
					t.Fatal(err)
				}
				return p
			}
			main, square, wide := get("main"), get("square"), get("wide")
			if got := square.InputLayouts(); len(got) != 1 || got[0].Name != "operand" {
				t.Fatalf("square inputs = %+v", got)
			}
			if got := square.OutputLayouts(); len(got) != 1 || got[0].Name != "result@output" {
				t.Fatalf("square outputs = %+v", got)
			}

			check := func(err error) {
				t.Helper()
				if err != nil {
					t.Fatal(err)
				}
			}
			link := ProcedureLink{Source: main, Output: 0, Input: 0}
			check(square.WriteInput(0, []float32{1, 2, 2, 2, 2, 2, 2, 2}))
			check(main.WriteInput(0, []float32{-2, 3, 3, 3, 3, 3, 3, 3}))
			if err := square.Eval(link); err == nil {
				t.Fatal("link from an unevaluated producer succeeded")
			}
			check(main.Eval())
			if err := wide.Eval(link); !errors.Is(err, ErrUnsupportedLayout) {
				t.Fatalf("link across different widths and pitches: %v", err)
			}
			check(square.Eval(link))
			got := make([]float32, 8)
			check(square.ReadOutput(0, got))
			if want := []float32{0, 9, 9, 9, 9, 9, 9, 9}; !slices.Equal(got, want) {
				t.Fatalf("linked output = %v, want %v", got, want)
			}
			square = get("square")
			check(square.Eval())
			check(square.ReadOutput(0, got))
			if want := []float32{1, 4, 4, 4, 4, 4, 4, 4}; !slices.Equal(got, want) {
				t.Fatalf("stored input output = %v, want %v", got, want)
			}
			check(main.WriteInput(0, []float32{4, 0, 0, 0, 0, 0, 0, 0}))
			if err := square.Eval(link); err == nil {
				t.Fatal("link from a stale producer succeeded")
			}
			check(m.Close())
			if err := square.Eval(); err == nil {
				t.Fatal("procedure still runs after closing its model")
			}
		})
	}
}

func ExampleModel_Procedure() {
	check := func(err error) {
		if err != nil {
			log.Fatal(err)
		}
	}
	c, err := Open()
	check(err)
	defer c.Close()
	m, err := c.Compile(CompileOptions{MILText: []byte(procedureMIL)})
	check(err)
	defer m.Close()

	names, err := m.ProcedureNames()
	check(err)
	producer, err := m.Procedure("main")
	check(err)
	consumer, err := m.Procedure("square")
	check(err)
	check(producer.WriteInput(0, []float32{-2, 3, 0, 0, 0, 0, 0, 0}))
	check(producer.Eval())
	check(consumer.Eval(ProcedureLink{Source: producer, Output: 0, Input: 0}))
	output := make([]float32, consumer.OutputLayouts()[0].LogicalElements())
	check(consumer.ReadOutput(0, output))
	fmt.Println(names)
	fmt.Println(output[:2])
	// Output:
	// [main square wide]
	// [0 9]
}
