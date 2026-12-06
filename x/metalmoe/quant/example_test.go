package quant_test

import (
	"fmt"

	"github.com/tmc/apple/x/metalmoe/quant"
)

func ExampleMoESpec_Footprint() {
	spec := quant.Qwen35BA3B()
	rep := spec.Footprint(quant.PrecisionPlan{
		Name:               "Mirai-S_2.5bpw",
		Embedding:          quant.SchemeMiraiM,
		LMHead:             quant.SchemeMiraiM,
		Attention:          quant.SchemeMiraiM,
		Router:             quant.SchemeBF16,
		SharedExperts:      quant.SchemeMiraiSTrellis(8.0),
		RoutedExperts:      quant.SchemeMiraiSTrellis(5.0),
		KVCacheBytesPerTok: 65536,
		ContextLen:         2048,
	})
	fmt.Printf("under_13GiB=%v effective_bpw=%.2f\n", float64(rep.TotalWeightBytes)/float64(1<<30) < 13.0, rep.EffectiveBPW)
	// Output:
	// under_13GiB=true effective_bpw=2.65
}
