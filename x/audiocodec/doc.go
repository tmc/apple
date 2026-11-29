//go:build darwin

// Package audiocodec encodes and decodes float32 PCM audio using macOS
// AudioToolbox AudioConverter with native Opus and AAC codecs without cgo.
//
// Supported codecs:
//
//   - [Opus] (kAudioFormatOpus): low-latency speech and general audio at
//     8, 12, 16, 24, or 48 kHz (20 ms frames by default).
//   - [AAC] (kAudioFormatMPEG4AAC): MPEG-4 AAC-LC at standard sample rates
//     (1024-sample frames).
//
// Zero values of [Encoder] and [Decoder] are not usable; construct them with
// [NewEncoder] and [NewDecoder]. Call [Encoder.Close] and [Decoder.Close] to
// release the underlying AudioConverterRef.
//
// Basic usage:
//
//	cfg := audiocodec.Config{
//		Codec:      audiocodec.Opus,
//		SampleRate: 48000,
//		Channels:   1,
//		BitRate:    48000,
//	}
//	enc, err := audiocodec.NewEncoder(cfg)
//	if err != nil {
//		log.Fatal(err)
//	}
//	defer enc.Close()
//
//	dec, err := audiocodec.NewDecoder(cfg)
//	if err != nil {
//		log.Fatal(err)
//	}
//	defer dec.Close()
//
//	packets, err := enc.Encode(pcm)
//	if err != nil {
//		log.Fatal(err)
//	}
//	for _, pkt := range packets {
//		out, err := dec.Decode(pkt)
//		if err != nil {
//			log.Fatal(err)
//		}
//		_ = out
//	}
package audiocodec
