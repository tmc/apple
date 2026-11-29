//go:build darwin

package audiocodec_test

import (
	"fmt"
	"log"
	"math"

	"github.com/tmc/apple/x/audiocodec"
)

func Example() {
	cfg := audiocodec.Config{
		Codec:      audiocodec.Opus,
		SampleRate: 48000,
		Channels:   1,
		BitRate:    48000,
	}
	enc, err := audiocodec.NewEncoder(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer enc.Close()

	cfg.MagicCookie = enc.MagicCookie()
	dec, err := audiocodec.NewDecoder(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer dec.Close()

	// Synthesize 100 ms of a 440 Hz sine wave.
	pcm := make([]float32, 4800)
	for i := range pcm {
		pcm[i] = 0.5 * float32(math.Sin(2*math.Pi*440*float64(i)/48000))
	}

	packets, err := enc.Encode(pcm)
	if err != nil {
		log.Fatal(err)
	}

	var decoded int
	for _, pkt := range packets {
		out, err := dec.Decode(pkt)
		if err != nil {
			log.Fatal(err)
		}
		decoded += len(out)
	}
	fmt.Printf("codec=%s packets=%d decoded_ok=%v\n", cfg.Codec, len(packets), decoded >= 4000)
	// Output:
	// codec=Opus packets=5 decoded_ok=true
}
