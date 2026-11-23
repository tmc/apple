//go:build darwin

package espresso_test

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/tmc/apple/x/espresso"
)

func writeExampleReluNet() (dir, netPath string, err error) {
	dir, err = os.MkdirTemp("", "espresso-example-*")
	if err != nil {
		return "", "", err
	}
	netPath = filepath.Join(dir, "model.espresso.net")
	netJSON := `{"storage":"model.espresso.weights","format_version":200,"layers":[{"name":"relu0","type":"activation","mode":0,"bottom":"x","top":"y","weights":{}}]}`
	shapeJSON := `{"layer_shapes":{"x":{"k":1,"w":4,"n":1,"h":1,"_rank":4},"y":{"k":1,"w":4,"n":1,"h":1,"_rank":4}}}`
	if err := os.WriteFile(netPath, []byte(netJSON), 0o600); err != nil {
		os.RemoveAll(dir)
		return "", "", err
	}
	if err := os.WriteFile(filepath.Join(dir, "model.espresso.shape"), []byte(shapeJSON), 0o600); err != nil {
		os.RemoveAll(dir)
		return "", "", err
	}
	if err := os.WriteFile(filepath.Join(dir, "model.espresso.weights"), make([]byte, 16), 0o600); err != nil {
		os.RemoveAll(dir)
		return "", "", err
	}
	return dir, netPath, nil
}

func Example() {
	dir, netPath, err := writeExampleReluNet()
	if err != nil {
		fmt.Println("setup error:", err)
		return
	}
	defer os.RemoveAll(dir)

	plan, err := espresso.OpenPlan(espresso.WithPlatform(espresso.PlatformCPU))
	if err != nil {
		fmt.Println("open plan error:", err)
		return
	}
	defer plan.Close()

	net, err := plan.AddNetwork(netPath, espresso.StorageFP32)
	if err != nil {
		fmt.Println("add network error:", err)
		return
	}
	if err := plan.Build(); err != nil {
		fmt.Println("build error:", err)
		return
	}

	inBuf, err := net.BindInputBuffer("x")
	if err != nil {
		fmt.Println("bind input error:", err)
		return
	}
	outBuf, err := net.BindOutputBuffer("y")
	if err != nil {
		fmt.Println("bind output error:", err)
		return
	}

	copy(inBuf.Float32(), []float32{-2.5, -0.25, 0.0, 3.75})
	if err := plan.ExecuteSync(); err != nil {
		fmt.Println("execute error:", err)
		return
	}

	out := outBuf.Float32()[:4]
	fmt.Printf("%.2f %.2f %.2f %.2f\n", out[0], out[1], out[2], out[3])
	// Output:
	// 0.00 0.00 0.00 3.75
}

func ExampleNetwork_Eval() {
	dir, netPath, err := writeExampleReluNet()
	if err != nil {
		fmt.Println("setup error:", err)
		return
	}
	defer os.RemoveAll(dir)

	ctx, err := espresso.Open(espresso.WithPlatform(espresso.PlatformCPU))
	if err != nil {
		fmt.Println("open error:", err)
		return
	}
	defer ctx.Close()

	net, err := ctx.LoadNetworkFromFile(netPath)
	if err != nil {
		fmt.Println("load error:", err)
		return
	}
	defer net.Close()

	f := espresso.NewFrame()
	shape := espresso.Shape{Batch: 1, Channels: 1, Height: 1, Width: 4}
	if err := f.SetInput("x", []float32{-1.5, 0.5, -0.25, 2.25}, shape); err != nil {
		fmt.Println("set input error:", err)
		return
	}
	if err := net.Eval(f); err != nil {
		fmt.Println("eval error:", err)
		return
	}

	out, err := f.Output("y")
	if err != nil {
		fmt.Println("output error:", err)
		return
	}
	fmt.Printf("%.2f %.2f %.2f %.2f\n", out[0], out[1], out[2], out[3])
	// Output:
	// 0.00 0.50 0.00 2.25
}

func Example_types() {
	fmt.Println(espresso.PlatformAuto)
	fmt.Println(espresso.PlatformCPU)
	fmt.Println(espresso.PlatformGPU)
	fmt.Println(espresso.PlatformANE)

	s := espresso.Shape{Batch: 1, Channels: 3, Height: 224, Width: 224}
	fmt.Println(s.Elements())

	fmt.Println(espresso.EngineCPU)
	fmt.Println(espresso.EngineGPU)
	fmt.Println(espresso.EngineANE)

	// Output:
	// auto
	// cpu
	// gpu
	// ane
	// 150528
	// cpu
	// gpu
	// ane
}

func Example_argmax() {
	data := []float32{0.1, 0.7, 0.2}
	fmt.Println(espresso.Argmax(data))
	// Output:
	// 1
}

func Example_softmax() {
	data := []float32{1.0, 2.0, 3.0}
	result := espresso.Softmax(data)
	fmt.Printf("%.4f %.4f %.4f\n", result[0], result[1], result[2])
	// Output:
	// 0.0900 0.2447 0.6652
}

func Example_topK() {
	data := []float32{0.1, 0.9, 0.3, 0.7, 0.5}
	top3 := espresso.TopK(data, 3)
	fmt.Println(top3)
	// Output:
	// [1 3 4]
}

func ExampleBuilder() {
	b := espresso.NewBuilder()
	b.InnerProduct("fc1", 128, espresso.WithBottom("data"))
	b.Activation("relu1", "relu")
	b.InnerProduct("fc2", 10)
	b.Softmax("softmax")

	netJSON, shapeJSON, err := b.Build()
	if err != nil {
		fmt.Println("build error:", err)
		return
	}
	fmt.Println("net JSON generated:", len(netJSON) > 0)
	fmt.Println("shape JSON generated:", len(shapeJSON) > 0)

	// Output:
	// net JSON generated: true
	// shape JSON generated: true
}
