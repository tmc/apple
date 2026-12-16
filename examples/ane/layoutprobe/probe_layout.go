//go:build darwin

package main

import (
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/tmc/apple/x/ane"
	"github.com/tmc/apple/x/ane/mil"
)

var layoutWidths = []int{1, 16, 31, 32, 33, 64}

type layoutCaseResult struct {
	Sweep         string        `json:"sweep"`
	Channels      int           `json:"channels"`
	InWidth       int           `json:"in_width"`
	OutWidth      int           `json:"out_width"`
	CompileStatus string        `json:"compile_status"`
	CompileMS     float64       `json:"compile_ms"`
	CompileErr    string        `json:"compile_err,omitempty"`
	LoadStatus    string        `json:"load_status"`
	LoadMS        float64       `json:"load_ms"`
	LoadErr       string        `json:"load_err,omitempty"`
	EvalStatus    string        `json:"eval_status"`
	EvalMS        float64       `json:"eval_ms"`
	EvalErr       string        `json:"eval_err,omitempty"`
	InRowStride   int           `json:"in_row_stride,omitempty"`
	OutRowStride  int           `json:"out_row_stride,omitempty"`
	InAllocBytes  int           `json:"in_alloc_bytes,omitempty"`
	OutAllocBytes int           `json:"out_alloc_bytes,omitempty"`
	Parity        parityMetrics `json:"parity"`
}

type layoutReport struct {
	Channels  int                `json:"channels"`
	Widths    []int              `json:"widths"`
	AnchorOK  bool               `json:"anchor_ok"`
	Cases     []layoutCaseResult `json:"cases"`
	PassedAll int                `json:"passed_cases"`
	Total     int                `json:"total_cases"`
}

func runLayoutProbe(c *ane.Client, cfg probeConfig) (*layoutReport, error) {
	ch := cfg.layoutDim
	w := randomSlice(ch*ch, 1.0/math.Sqrt(float64(ch)), uint64(cfg.seed)+101)
	wBlob, err := mil.BuildWeightBlob(w, ch, ch)
	if err != nil {
		return nil, fmt.Errorf("layout weight blob: %w", err)
	}

	const anchorW = 64
	rep := &layoutReport{
		Channels: ch,
		Widths:   append([]int(nil), layoutWidths...),
	}

	// 1. Symmetric sweep: inW == outW.
	for _, width := range layoutWidths {
		res := evalLayoutCase(c, "symmetric", ch, width, width, w, wBlob, cfg.seed)
		rep.Cases = append(rep.Cases, res)
		if width == anchorW && res.EvalStatus == "ok" && res.Parity.OK {
			rep.AnchorOK = true
		}
	}

	// 2. Output-width sweep: fixed safe input width 64, varying output width.
	for _, outW := range layoutWidths {
		res := evalLayoutCase(c, "output_width", ch, anchorW, outW, w, wBlob, cfg.seed+1)
		rep.Cases = append(rep.Cases, res)
	}

	// 3. Input-width sweep: varying input width, fixed safe output width 64.
	for _, inW := range layoutWidths {
		res := evalLayoutCase(c, "input_width", ch, inW, anchorW, w, wBlob, cfg.seed+2)
		rep.Cases = append(rep.Cases, res)
	}

	rep.Total = len(rep.Cases)
	for _, cs := range rep.Cases {
		if cs.CompileStatus == "ok" && cs.LoadStatus == "ok" && cs.EvalStatus == "ok" && cs.Parity.OK {
			rep.PassedAll++
		}
	}

	if !rep.AnchorOK {
		return rep, fmt.Errorf("layout anchor case (symmetric in=%d out=%d) failed", anchorW, anchorW)
	}
	return rep, nil
}

func evalLayoutCase(c *ane.Client, sweep string, ch, inW, outW int, w []float32, wBlob []byte, seed int64) layoutCaseResult {
	res := layoutCaseResult{
		Sweep:      sweep,
		Channels:   ch,
		InWidth:    inW,
		OutWidth:   outW,
		LoadStatus: "skipped",
		EvalStatus: "skipped",
	}

	var milText string
	weightFiles := []ane.WeightFile{
		{Path: "@model_path/weights/weight.bin", Blob: wBlob},
	}
	switch sweep {
	case "symmetric":
		milText = genConvFP16(ch, ch, inW)
	case "output_width":
		milText = genConvSliceWidthFP16(ch, ch, inW, outW)
	case "input_width":
		milText = genConvPadWidthFP16(ch, ch, inW, outW)
		if inW < outW {
			padW := outW - inW
			zBlob, err := mil.BuildWeightBlob(make([]float32, ch*padW), ch, padW)
			if err != nil {
				res.CompileStatus = "error"
				res.CompileErr = fmt.Sprintf("build zero pad blob: %v", err)
				return res
			}
			weightFiles = append(weightFiles, ane.WeightFile{
				Path: "@model_path/weights/zpad.bin",
				Blob: zBlob,
			})
		}
	default:
		res.CompileStatus = "error"
		res.CompileErr = fmt.Sprintf("unknown sweep %q", sweep)
		return res
	}

	wallStart := time.Now()
	m, stats, err := c.CompileWithStats(ane.CompileOptions{
		ModelType:   ane.ModelTypeMIL,
		MILText:     []byte(milText),
		WeightFiles: weightFiles,
	})
	wallMS := float64(time.Since(wallStart).Nanoseconds()) / 1e6
	if err != nil {
		var aneErr *ane.ANEError
		if errors.As(err, &aneErr) && (aneErr.Op == "load" || aneErr.Op == "map") {
			res.CompileStatus = "ok"
			res.LoadStatus = "error"
			res.LoadMS = wallMS
			res.LoadErr = err.Error()
		} else {
			res.CompileStatus = "error"
			res.CompileMS = wallMS
			res.CompileErr = err.Error()
		}
		return res
	}
	defer m.Close()

	res.CompileStatus = "ok"
	res.CompileMS = float64(stats.CompileNS) / 1e6
	res.LoadStatus = "ok"
	res.LoadMS = float64(stats.LoadNS) / 1e6

	inL := m.InputLayout(0)
	outL := m.OutputLayout(0)
	res.InRowStride = inL.RowStride
	res.OutRowStride = outL.RowStride
	res.InAllocBytes = inL.AllocSize()
	res.OutAllocBytes = outL.AllocSize()

	input := randomSlice(ch*inW, 1.0, uint64(seed)*31+uint64(inW*7+outW))
	if err := m.WriteInputFP16(0, input); err != nil {
		res.EvalStatus = "error"
		res.EvalErr = fmt.Sprintf("write input: %v", err)
		return res
	}

	evalStart := time.Now()
	if err := m.Eval(); err != nil {
		res.EvalStatus = "error"
		res.EvalMS = float64(time.Since(evalStart).Nanoseconds()) / 1e6
		res.EvalErr = err.Error()
		return res
	}
	res.EvalMS = float64(time.Since(evalStart).Nanoseconds()) / 1e6

	got := make([]float32, ch*outW)
	if err := m.ReadOutputFP16(0, got); err != nil {
		res.EvalStatus = "error"
		res.EvalErr = fmt.Sprintf("read output: %v", err)
		return res
	}
	res.EvalStatus = "ok"

	want := layoutOracle(sweep, input, w, ch, inW, outW)
	res.Parity = compareOracle(got, want)
	return res
}

func layoutOracle(sweep string, input, w []float32, ch, inW, outW int) []float64 {
	full := cpuProject(input, w, ch, ch, inW)
	switch sweep {
	case "symmetric":
		return full
	case "output_width":
		out := make([]float64, ch*outW)
		for c := range ch {
			copy(out[c*outW:(c+1)*outW], full[c*inW:c*inW+outW])
		}
		return out
	case "input_width":
		out := make([]float64, ch*outW)
		for c := range ch {
			copy(out[c*outW:c*outW+inW], full[c*inW:(c+1)*inW])
		}
		return out
	default:
		return full
	}
}

func printLayoutReport(rep *layoutReport) {
	fmt.Printf("=== Mode 1: Per-Host Layout Matrix (channels=%d) ===\n", rep.Channels)
	fmt.Printf("%-13s %4s %4s  %-7s %8s  %-7s %8s  %-7s %8s  %-6s %10s  %s\n",
		"sweep", "inW", "outW", "compile", "comp_ms", "load", "load_ms", "eval", "eval_ms", "parity", "max_err", "strides(in/out)")
	for _, cs := range rep.Cases {
		parityStr := "-"
		errStr := "-"
		if cs.EvalStatus == "ok" {
			if cs.Parity.OK {
				parityStr = "PASS"
			} else {
				parityStr = "FAIL"
			}
			errStr = fmt.Sprintf("%.5f", cs.Parity.MaxAbsErr)
		}
		strides := "-"
		if cs.InRowStride > 0 || cs.OutRowStride > 0 {
			strides = fmt.Sprintf("%d/%d", cs.InRowStride, cs.OutRowStride)
		}
		fmt.Printf("%-13s %4d %4d  %-7s %8.2f  %-7s %8.2f  %-7s %8.2f  %-6s %10s  %s\n",
			cs.Sweep, cs.InWidth, cs.OutWidth,
			cs.CompileStatus, cs.CompileMS,
			cs.LoadStatus, cs.LoadMS,
			cs.EvalStatus, cs.EvalMS,
			parityStr, errStr, strides)
		if cs.CompileErr != "" {
			fmt.Printf("    compile_err: %s\n", cs.CompileErr)
		}
		if cs.LoadErr != "" {
			fmt.Printf("    load_err: %s\n", cs.LoadErr)
		}
		if cs.EvalErr != "" {
			fmt.Printf("    eval_err: %s\n", cs.EvalErr)
		}
	}
	fmt.Printf("Summary: %d/%d layout cases passed compile+load+eval+parity (anchor 64x64 ok=%v)\n\n",
		rep.PassedAll, rep.Total, rep.AnchorOK)
}
