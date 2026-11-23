//go:build darwin

package espresso

import (
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestNewSGD(t *testing.T) {
	opt := NewSGD(SGDConfig{
		LearningRate: 0.001,
		Momentum:     0.9,
		WeightDecay:  0.0001,
	})
	if opt == nil {
		t.Fatal("NewSGD returned nil")
	}
	if got := opt.LearningRate(); got != 0.001 {
		t.Errorf("LearningRate() = %v, want 0.001", got)
	}
	if got := opt.Momentum(); got != 0.9 {
		t.Errorf("Momentum() = %v, want 0.9", got)
	}
	if got := opt.WeightDecay(); got != 0.0001 {
		t.Errorf("WeightDecay() = %v, want 0.0001", got)
	}
}

func TestNewSGDDefaults(t *testing.T) {
	opt := NewSGD(SGDConfig{})
	if opt == nil {
		t.Fatal("NewSGD returned nil")
	}
	if got := opt.LearningRate(); got != 0.01 {
		t.Errorf("default LearningRate() = %v, want 0.01", got)
	}
}

func TestCrossEntropyLoss(t *testing.T) {
	loss := CrossEntropyLoss("output", "label", "loss")
	if loss == nil {
		t.Fatal("CrossEntropyLoss returned nil")
	}
	if got := loss.InputName(); got != "output" {
		t.Errorf("InputName() = %q, want %q", got, "output")
	}
	if got := loss.TargetName(); got != "label" {
		t.Errorf("TargetName() = %q, want %q", got, "label")
	}
	if got := loss.LossOutputName(); got != "loss" {
		t.Errorf("LossOutputName() = %q, want %q", got, "loss")
	}
	if err := loss.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if err := loss.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
	if got := loss.InputName(); got != "" {
		t.Errorf("InputName() after Close = %q, want empty", got)
	}
}

func TestL2Loss(t *testing.T) {
	loss := L2Loss("pred", "target", "mse")
	if loss == nil {
		t.Fatal("L2Loss returned nil")
	}
	defer loss.Close()
	if got := loss.InputName(); got != "pred" {
		t.Errorf("InputName() = %q, want %q", got, "pred")
	}
	if got := loss.TargetName(); got != "target" {
		t.Errorf("TargetName() = %q, want %q", got, "target")
	}
	if got := loss.LossOutputName(); got != "mse" {
		t.Errorf("LossOutputName() = %q, want %q", got, "mse")
	}
}

func TestNewMLP(t *testing.T) {
	model, err := NewMLP(MLPConfig{
		InputSize:  784,
		HiddenSize: 128,
		OutputSize: 10,
	})
	if err != nil {
		t.Fatal(err)
	}
	if model == nil {
		t.Fatal("NewMLP returned nil model")
	}
	// Verify dimension setters took effect.
	if got := model.mlp.Input_size(); got != 784 {
		t.Errorf("input_size = %d, want 784", got)
	}
	if got := model.mlp.Hidden_size(); got != 128 {
		t.Errorf("hidden_size = %d, want 128", got)
	}
	if got := model.mlp.Output_size(); got != 10 {
		t.Errorf("output_size = %d, want 10", got)
	}
}

func TestNewBufferDataSource(t *testing.T) {
	ds := NewBufferDataSource()
	if ds == nil {
		t.Fatal("NewBufferDataSource returned nil")
	}
	if got := ds.Count(); got != 0 {
		t.Errorf("Count() = %d, want 0", got)
	}
}

func TestTrainerInit(t *testing.T) {
	netPath := writeMinimalReluNet(t)
	model, err := FromNetworkPath(netPath)
	if err != nil {
		t.Fatalf("FromNetworkPath: %v", err)
	}
	opt := NewSGD(SGDConfig{LearningRate: 0.01})

	tr, err := NewTrainer(TrainerConfig{
		Model:     model,
		Optimizer: opt,
	})
	if err != nil {
		t.Fatalf("NewTrainer: %v", err)
	}
	if tr == nil {
		t.Fatal("NewTrainer returned nil")
	}
	if err := tr.Close(); err != nil {
		t.Fatalf("Trainer.Close: %v", err)
	}
}

// writeMinimalTrainableNet writes a 1-layer inner_product Espresso network
// (x [1,4,1,1] -> y [1,2,1,1]) with valid float32 weights and biases so
// ETTask can construct a real backward pass with a loss function.
func writeMinimalTrainableNet(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	netPath := filepath.Join(dir, "model.espresso.net")
	shapePath := filepath.Join(dir, "model.espresso.shape")
	weightsPath := filepath.Join(dir, "model.espresso.weights")

	netJSON := `{
  "storage": "model.espresso.weights",
  "format_version": 200,
  "layers": [
    {
      "name": "fc0",
      "type": "inner_product",
      "bottom": "x",
      "top": "y",
      "nB": 4,
      "nC": 2,
      "has_biases": 1,
      "has_relu": 0,
      "has_tanh": 0,
      "has_prelu": 0,
      "blob_weights": 1,
      "blob_biases": 2,
      "is_updatable": 1,
      "attributes": {
        "is_updatable": 1
      },
      "weights": {}
    },
    {
      "name": "sm0",
      "type": "softmax",
      "bottom": "y",
      "top": "prob",
      "C": 2,
      "weights": {}
    }
  ]
}
`
	shapeJSON := `{
  "layer_shapes": {
    "x": {
      "k": 4,
      "w": 1,
      "n": 1,
      "h": 1,
      "_rank": 4
    },
    "y": {
      "k": 2,
      "w": 1,
      "n": 1,
      "h": 1,
      "_rank": 4
    },
    "prob": {
      "k": 2,
      "w": 1,
      "n": 1,
      "h": 1,
      "_rank": 4
    }
  }
}
`
	// Espresso weights binary: uint32(num_blobs), uint32(0),
	// num_blobs * (uint64(blob_id), uint64(byte_size)), then raw float32 payloads.
	weights := []float32{0.1, 0.2, 0.3, 0.4, 0.5, 0.6, 0.7, 0.8} // 2x4
	biases := []float32{0.01, 0.02}                               // 2
	wBytes := len(weights) * 4
	bBytes := len(biases) * 4
	buf := make([]byte, 8+2*16+wBytes+bBytes)
	binary.LittleEndian.PutUint32(buf[0:4], 2)
	binary.LittleEndian.PutUint32(buf[4:8], 0)
	binary.LittleEndian.PutUint64(buf[8:16], 1)
	binary.LittleEndian.PutUint64(buf[16:24], uint64(wBytes))
	binary.LittleEndian.PutUint64(buf[24:32], 2)
	binary.LittleEndian.PutUint64(buf[32:40], uint64(bBytes))
	off := 40
	for _, v := range weights {
		binary.LittleEndian.PutUint32(buf[off:off+4], math.Float32bits(v))
		off += 4
	}
	for _, v := range biases {
		binary.LittleEndian.PutUint32(buf[off:off+4], math.Float32bits(v))
		off += 4
	}

	if err := os.WriteFile(netPath, []byte(netJSON), 0o600); err != nil {
		t.Fatalf("write net: %v", err)
	}
	if err := os.WriteFile(shapePath, []byte(shapeJSON), 0o600); err != nil {
		t.Fatalf("write shape: %v", err)
	}
	if err := os.WriteFile(weightsPath, buf, 0o600); err != nil {
		t.Fatalf("write weights: %v", err)
	}
	return netPath
}

func TestTrainerInitWithLoss(t *testing.T) {
	netPath := writeMinimalTrainableNet(t)
	model, err := FromNetworkPath(netPath)
	if err != nil {
		t.Fatalf("FromNetworkPath: %v", err)
	}
	opt := NewSGD(SGDConfig{LearningRate: 0.01})
	loss := CrossEntropyLoss("prob", "label", "loss")
	defer loss.Close()

	tr, err := NewTrainer(TrainerConfig{
		Model:     model,
		Optimizer: opt,
		Loss:      loss,
	})
	if err != nil {
		t.Fatalf("NewTrainer with CrossEntropyLoss: %v", err)
	}
	if tr == nil {
		t.Fatal("NewTrainer returned nil")
	}
	if err := tr.Close(); err != nil {
		t.Fatalf("Trainer.Close: %v", err)
	}
}

func TestTrainerCloseIdempotent(t *testing.T) {
	netPath := writeMinimalReluNet(t)
	model, err := FromNetworkPath(netPath)
	if err != nil {
		t.Fatalf("FromNetworkPath: %v", err)
	}
	opt := NewSGD(SGDConfig{LearningRate: 0.01})

	tr, err := NewTrainer(TrainerConfig{
		Model:     model,
		Optimizer: opt,
	})
	if err != nil {
		t.Fatalf("NewTrainer: %v", err)
	}
	if err := tr.Close(); err != nil {
		t.Fatalf("first Close: %v", err)
	}
	if err := tr.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
	if err := tr.MoveToGPU(0); err != ErrClosed {
		t.Errorf("MoveToGPU after Close = %v, want ErrClosed", err)
	}
	ds := NewBufferDataSource()
	if err := tr.Fit(1, ds, nil); err != ErrClosed {
		t.Errorf("Fit after Close = %v, want ErrClosed", err)
	}
	if err := tr.FitBatches(1, ds, nil); err != ErrClosed {
		t.Errorf("FitBatches after Close = %v, want ErrClosed", err)
	}
	if err := tr.Predict(ds, nil); err != ErrClosed {
		t.Errorf("Predict after Close = %v, want ErrClosed", err)
	}
}
