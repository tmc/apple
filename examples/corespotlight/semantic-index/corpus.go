//go:build darwin

package main

// Document represents a synthetic developer note or architecture document.
type Document struct {
	ID             string
	Title          string
	Path           string
	Category       string
	Tags           []string
	Summary        string
	Body           string
	UpdatedAgoDays int
}

// EvalQuery is a semantic evaluation query paired with its expected target document ID.
type EvalQuery struct {
	Query    string
	TargetID string
	Category string // optional metadata filter; empty means unfiltered
	Note     string
}

// defaultCorpus returns a 30-document multi-topic corpus covering Apple Silicon
// and macOS systems engineering domains.
func defaultCorpus() []Document {
	return []Document{
		// Metal GPU (5)
		{
			ID:             "metal-indirect-buffers",
			Title:          "GPU-Driven Indirect Command Buffers in Metal",
			Path:           "docs/metal/indirect-command-buffers.md",
			Category:       "metal",
			Tags:           []string{"metal", "gpu", "icb", "rendering", "compute"},
			Summary:        "Encode draw and dispatch commands from a compute shader without CPU round-trips.",
			Body:           "Indirect command buffers let a compute kernel populate draw and dispatch arguments directly in device memory. By culling geometry and scheduling work on the GPU, applications avoid CPU submission bottlenecks and keep command queues saturated across frames.",
			UpdatedAgoDays: 2,
		},
		{
			ID:             "metal-unified-memory",
			Title:          "Zero-Copy Unified Memory Residency on Apple Silicon",
			Path:           "docs/metal/unified-memory.md",
			Category:       "metal",
			Tags:           []string{"metal", "memory", "storage-mode", "silicon"},
			Summary:        "Share MTLResourceStorageModeShared buffers between CPU and GPU with no PCIe copies.",
			Body:           "Apple Silicon shares a single physical memory pool between CPU cores and the GPU. Allocating buffers with shared storage mode allows direct pointer writes from Go or C followed by immediate shader reads after a lightweight memory barrier, removing staging uploads.",
			UpdatedAgoDays: 14,
		},
		{
			ID:             "metal-shader-precompile",
			Title:          "Binary Archives and Pipeline State Caching",
			Path:           "docs/metal/binary-archives.md",
			Category:       "metal",
			Tags:           []string{"metal", "shaders", "pipeline", "startup"},
			Summary:        "Eliminate first-frame hitching by harvesting compiled GPU machine code into MTLBinaryArchive.",
			Body:           "Compiling Metal shading language libraries into hardware ISA at launch stalls rendering. Harvesting pipeline descriptors into an on-disk binary archive lets subsequent launches load pre-compiled GPU binaries directly with minimal startup delay.",
			UpdatedAgoDays: 45,
		},
		{
			ID:             "metal-mpsgraph-fusion",
			Title:          "Operator Fusion in MPSGraph Tensor Pipelines",
			Path:           "docs/metal/mpsgraph-fusion.md",
			Category:       "metal",
			Tags:           []string{"metal", "mpsgraph", "tensors", "fusion"},
			Summary:        "Fuse elementwise activations and matrix multiplications to cut DRAM bandwidth.",
			Body:           "MPSGraph lowers high-level tensor graphs into fused Metal compute kernels. Combining matrix multiplication, bias addition, and GELU activation into a single threadgroup pass keeps intermediate activations in tile registers instead of spilling to main memory.",
			UpdatedAgoDays: 7,
		},
		{
			ID:             "metal-counters-profiling",
			Title:          "GPU Timestamp Sampling and Occupancy Counters",
			Path:           "docs/metal/gpu-counters.md",
			Category:       "metal",
			Tags:           []string{"metal", "profiling", "counters", "occupancy"},
			Summary:        "Measure per-pass shader duration and ALU utilization with MTLCounterSampleBuffer.",
			Body:           "Hardware counter sample buffers capture GPU timestamps at encoder boundaries without stalling the command queue. Resolving counter sets reveals whether a kernel is bound by arithmetic throughput, texture sampling, or threadgroup register pressure.",
			UpdatedAgoDays: 30,
		},

		// ANE / ML Acceleration (4)
		{
			ID:             "ane-iosurface-tensors",
			Title:          "Zero-Copy IOSurface Tensor Exchange for the Neural Engine",
			Path:           "docs/ane/iosurface-tensors.md",
			Category:       "ane",
			Tags:           []string{"ane", "iosurface", "neural-engine", "ml"},
			Summary:        "Pass planar FP16 activation buffers directly to ANE hardware via page-aligned IOSurface.",
			Body:           "The Apple Neural Engine reads and writes activation tensors through page-aligned IOSurface allocations. Locking the surface base address exposes raw half-precision lanes to CPU or Metal code, enabling pipelined inference with zero intermediate tensor copies.",
			UpdatedAgoDays: 3,
		},
		{
			ID:             "ane-mil-lowering",
			Title:          "Compiling MIL Intermediate Representation for ANE",
			Path:           "docs/ane/mil-compilation.md",
			Category:       "ane",
			Tags:           []string{"ane", "mil", "compiler", "graph"},
			Summary:        "Lower linear layers and convolutions into hardware-scheduled Neural Engine programs.",
			Body:           "Model Intermediate Language expresses neural network operators in a static typed SSA form. The ANE compiler tiles convolutions and matrix products to fit on-chip SRAM, fusing transpose and cast operations ahead of execution.",
			UpdatedAgoDays: 19,
		},
		{
			ID:             "bnnsgraph-amx-cpu",
			Title:          "Low-Latency CPU and AMX Inference with BNNSGraph",
			Path:           "docs/ane/bnnsgraph-amx.md",
			Category:       "ane",
			Tags:           []string{"accelerate", "bnnsgraph", "amx", "coreml"},
			Summary:        "Execute compiled .mlmodelc graphs synchronously on Apple AMX matrix coprocessors.",
			Body:           "Accelerate BNNSGraph compiles CoreML packages into immutable execution graphs that run on CPU and AMX hardware. Passing a caller-owned page-aligned workspace slice yields deterministic microsecond inference with zero heap allocations per step.",
			UpdatedAgoDays: 1,
		},
		{
			ID:             "ane-int4-quantization",
			Title:          "Palettized Weight Compression and INT4 Quantization",
			Path:           "docs/ane/quantization.md",
			Category:       "ane",
			Tags:           []string{"ane", "quantization", "compression", "weights"},
			Summary:        "Shrink transformer memory footprint using block-wise 4-bit weights and lookup tables.",
			Body:           "Memory bandwidth limits autoregressive token generation on laptops. Compressing linear projection weights into 4-bit lookup palettization or per-channel affine scales cuts model size by nearly fourfold while preserving downstream accuracy.",
			UpdatedAgoDays: 11,
		},

		// RDMA & Networking (4)
		{
			ID:             "rdma-thunderbolt-fabric",
			Title:          "RDMA Over Thunderbolt 5 Interconnects on macOS",
			Path:           "docs/rdma/thunderbolt-fabric.md",
			Category:       "rdma",
			Tags:           []string{"rdma", "thunderbolt", "ibverbs", "cluster"},
			Summary:        "Link Mac Studio nodes with kernel-bypass remote memory transfers over Thunderbolt.",
			Body:           "Remote Direct Memory Access over Thunderbolt exposes queue pairs and registered memory regions between directly attached Macs. One-sided RDMA writes bypass the TCP stack and deliver multi-gigabyte-per-second throughput with single-digit microsecond latency.",
			UpdatedAgoDays: 4,
		},
		{
			ID:             "rdma-ring-allreduce",
			Title:          "Distributed Ring All-Reduce for Multi-Mac Inference",
			Path:           "docs/rdma/ring-allreduce.md",
			Category:       "rdma",
			Tags:           []string{"rdma", "collective", "allreduce", "distributed"},
			Summary:        "Synchronize tensor-parallel activations across clustered Apple Silicon hosts.",
			Body:           "Tensor parallelism shards attention heads and feed-forward weights across multiple machines. A pipelined ring all-reduce overlaps scatter-reduce and all-gather chunks over RDMA completions to minimize collective synchronization bubbles.",
			UpdatedAgoDays: 9,
		},
		{
			ID:             "network-framework-quic",
			Title:          "User-Space QUIC Streams with Network.framework",
			Path:           "docs/network/nw-quic.md",
			Category:       "rdma",
			Tags:           []string{"network", "quic", "tls", "transport"},
			Summary:        "Multiplex encrypted streams without head-of-line blocking using NWConnection.",
			Body:           "Network.framework runs a user-space transport stack that supports QUIC and TLS 1.3 natively. Multiplexing independent bidirectional streams over a single UDP association avoids TCP head-of-line stalls on lossy wireless links.",
			UpdatedAgoDays: 22,
		},
		{
			ID:             "network-bonjour-discovery",
			Title:          "Zero-Configuration Peer Discovery with Bonjour",
			Path:           "docs/network/bonjour-discovery.md",
			Category:       "rdma",
			Tags:           []string{"network", "bonjour", "mdns", "discovery"},
			Summary:        "Advertise and browse local cluster services using multicast DNS.",
			Body:           "NWBrowser and NWListener integrate multicast DNS service advertisement directly into macOS networking. Peer nodes on the same local subnet discover endpoints, TXT metadata records, and port bindings automatically without static IP tables.",
			UpdatedAgoDays: 38,
		},

		// APFS & Storage (4)
		{
			ID:             "apfs-cow-clones",
			Title:          "Instant Copy-on-Write File Clones in APFS",
			Path:           "docs/apfs/cow-clones.md",
			Category:       "apfs",
			Tags:           []string{"apfs", "clonefile", "storage", "filesystem"},
			Summary:        "Duplicate multi-gigabyte model checkpoints instantaneously using clonefile.",
			Body:           "APFS copy-on-write cloning creates a new directory entry referencing the same underlying storage extents. Calling clonefile duplicates large dataset snapshots in microseconds without consuming additional disk blocks until a block is modified.",
			UpdatedAgoDays: 15,
		},
		{
			ID:             "apfs-fsevents-watcher",
			Title:          "Coalesced Directory Monitoring with FSEvents",
			Path:           "docs/apfs/fsevents-watcher.md",
			Category:       "apfs",
			Tags:           []string{"apfs", "fsevents", "watcher", "indexing"},
			Summary:        "Observe recursive workspace edits with low overhead for incremental re-indexing.",
			Body:           "CoreServices FSEvents aggregates filesystem notifications across entire directory trees without opening a file descriptor per file. Combining a short latency window with debounce coalescing turns editor save bursts into single re-index triggers.",
			UpdatedAgoDays: 5,
		},
		{
			ID:             "apfs-mmap-weights",
			Title:          "Memory-Mapped Model Loading with Virtual Memory Hints",
			Path:           "docs/apfs/mmap-weights.md",
			Category:       "apfs",
			Tags:           []string{"apfs", "mmap", "vm", "nvme"},
			Summary:        "Stream gigabytes of safetensors directly from NVMe using mmap and madvise.",
			Body:           "Mapping immutable weight files into virtual address space lets the Darwin VM pager demand-load pages straight from SSD into unified memory. Issuing sequential read-ahead hints via madvise maximizes NVMe queue depth during cold model startup.",
			UpdatedAgoDays: 28,
		},
		{
			ID:             "apfs-sparse-snapshots",
			Title:          "Local APFS Volume Snapshots for Safe Rollbacks",
			Path:           "docs/apfs/snapshots.md",
			Category:       "apfs",
			Tags:           []string{"apfs", "snapshots", "backup", "rollback"},
			Summary:        "Freeze a read-only point-in-time filesystem state before risky migrations.",
			Body:           "APFS volume snapshots capture an immutable filesystem root in milliseconds. Build systems and database upgrade scripts can mount a snapshot read-only to inspect prior state or roll back cleanly if a migration fails midway.",
			UpdatedAgoDays: 52,
		},

		// XPC & Diagnostics (4)
		{
			ID:             "xpc-mach-services",
			Title:          "Privilege-Separated Daemons with XPC and Mach Ports",
			Path:           "docs/xpc/mach-services.md",
			Category:       "xpc",
			Tags:           []string{"xpc", "mach", "ipc", "launchd"},
			Summary:        "Isolate crash-prone parsers in on-demand launchd helper processes.",
			Body:           "XPC serializes structured dictionaries, file descriptors, and shared memory regions over Mach ports managed by launchd. Splitting untrusted document parsing into an unprivileged XPC service contains crashes and enforces least-privilege sandboxing.",
			UpdatedAgoDays: 12,
		},
		{
			ID:             "oslog-signposts-tracing",
			Title:          "Structured Telemetry and Signpost Intervals with os_log",
			Path:           "docs/xpc/oslog-signposts.md",
			Category:       "xpc",
			Tags:           []string{"oslog", "signposts", "instruments", "tracing"},
			Summary:        "Emit near-zero-overhead latency intervals visible in Instruments.",
			Body:           "Unified logging stores compressed binary format strings in ring buffers until collected. Instrumenting critical loops with os_signpost begin and end events exposes exact phase durations in Xcode Instruments without formatting strings on the hot path.",
			UpdatedAgoDays: 8,
		},
		{
			ID:             "dispatch-gcd-queues",
			Title:          "Workgroup QoS and Serial Queues in Grand Central Dispatch",
			Path:           "docs/xpc/gcd-queues.md",
			Category:       "xpc",
			Tags:           []string{"dispatch", "gcd", "concurrency", "qos"},
			Summary:        "Steer latency-sensitive tasks onto performance cores with quality-of-service classes.",
			Body:           "Grand Central Dispatch schedules blocks onto kernel-managed thread pools guided by QoS classes. Interactive work runs on high-frequency performance cores while background indexing yields automatically to efficiency cores to preserve battery life.",
			UpdatedAgoDays: 34,
		},
		{
			ID:             "sandbox-entitlements",
			Title:          "App Sandbox Seatbelt Profiles and Entitlements",
			Path:           "docs/xpc/sandbox-entitlements.md",
			Category:       "xpc",
			Tags:           []string{"sandbox", "entitlements", "security", "darwin"},
			Summary:        "Restrict filesystem and network access with signed plist entitlements.",
			Body:           "macOS enforces mandatory access control through kernel Seatbelt profiles derived from embedded code-signing entitlements. Declaring minimal read-only bookmarks and specific Mach lookup names limits blast radius if a component is compromised.",
			UpdatedAgoDays: 41,
		},

		// Audio & Media (4)
		{
			ID:             "coreaudio-hal-ringbuffer",
			Title:          "Lock-Free Real-Time Audio Callbacks on CoreAudio HAL",
			Path:           "docs/audio/coreaudio-ringbuffer.md",
			Category:       "audio",
			Tags:           []string{"coreaudio", "audio", "realtime", "dsp"},
			Summary:        "Prevent audible glitches by avoiding heap allocation and mutexes on the render thread.",
			Body:           "CoreAudio invokes hardware render callbacks on a real-time priority thread with tight deadline budgets. Communicating between the audio callback and background DSP workers through a single-producer single-consumer atomic ring buffer eliminates priority inversions and clicks.",
			UpdatedAgoDays: 6,
		},
		{
			ID:             "videotoolbox-hevc-encode",
			Title:          "Hardware-Accelerated H.265 Encoding via VideoToolbox",
			Path:           "docs/media/videotoolbox-hevc.md",
			Category:       "audio",
			Tags:           []string{"videotoolbox", "hevc", "video", "encoder"},
			Summary:        "Compress 4K pixel buffers on dedicated Apple Media Engine silicon.",
			Body:           "VideoToolbox drives fixed-function media engines to compress CVPixelBuffer frames into HEVC or ProRes bitstreams at a fraction of CPU power. Feeding IOSurface-backed textures directly from GPU rendering avoids color-space copies before encoding.",
			UpdatedAgoDays: 18,
		},
		{
			ID:             "screencapturekit-frames",
			Title:          "Low-Overhead Display Streaming with ScreenCaptureKit",
			Path:           "docs/media/screencapturekit.md",
			Category:       "audio",
			Tags:           []string{"screencapturekit", "display", "capture", "frames"},
			Summary:        "Capture high-refresh desktop windows as GPU-resident sample buffers.",
			Body:           "ScreenCaptureKit delivers window and display updates as CMSampleBuffer frames backed by IOSurface textures. Filtering excluded windows and setting minimum frame intervals keeps capture overhead minimal during screen sharing and recording.",
			UpdatedAgoDays: 25,
		},
		{
			ID:             "avaudioengine-spatial",
			Title:          "Spatial Mixing and Voice Processing in AVAudioEngine",
			Path:           "docs/audio/avaudioengine-spatial.md",
			Category:       "audio",
			Tags:           []string{"audio", "avaudioengine", "spatial", "aec"},
			Summary:        "Enable acoustic echo cancellation and 3D environment nodes in audio graphs.",
			Body:           "AVAudioEngine connects player, mixer, and effect nodes into a pull-based audio graph. Enabling voice processing on the input node activates hardware acoustic echo cancellation and noise suppression for full-duplex speech pipelines.",
			UpdatedAgoDays: 49,
		},

		// Security & Virtualization (3)
		{
			ID:             "secure-enclave-keys",
			Title:          "Hardware-Backed Cryptographic Keys in the Secure Enclave",
			Path:           "docs/security/secure-enclave.md",
			Category:       "security",
			Tags:           []string{"security", "keychain", "enclave", "ecdsa"},
			Summary:        "Generate non-exportable P-256 signing keys gated by Touch ID.",
			Body:           "The Secure Enclave coprocessor isolates elliptic-curve private key material from the main macOS kernel. Applications request ECDSA signatures through Security.framework while private bytes never leave dedicated hardware memory, optionally requiring biometric presence.",
			UpdatedAgoDays: 10,
		},
		{
			ID:             "virtualization-linux-vm",
			Title:          "Booting ARM64 Linux Guests with Virtualization.framework",
			Path:           "docs/virtualization/linux-vm.md",
			Category:       "virtualization",
			Tags:           []string{"virtualization", "linux", "vm", "virtiofs"},
			Summary:        "Run lightweight container sandboxes with VirtioFS directory sharing and Rosetta.",
			Body:           "Virtualization.framework boots native ARM64 Linux kernels in under a second using Apple Hypervisor extensions. Attaching a VirtioFS device exposes host source directories to the guest, while Rosetta registration translates x86_64 binaries seamlessly.",
			UpdatedAgoDays: 16,
		},
		{
			ID:             "notarization-codesign",
			Title:          "Hardened Runtime Signing and Apple Notarization",
			Path:           "docs/security/notarization.md",
			Category:       "security",
			Tags:           []string{"security", "codesign", "notarization", "gatekeeper"},
			Summary:        "Ship standalone macOS binaries that pass Gatekeeper verification cleanly.",
			Body:           "Distributing command-line tools outside the App Store requires Developer ID signatures with hardened runtime enabled. Submitting the archive to the notarization service staples a cryptographic ticket so Gatekeeper verifies provenance offline.",
			UpdatedAgoDays: 60,
		},

		// Search & NaturalLanguage (2)
		{
			ID:             "corespotlight-domain-index",
			Title:          "Scoped App Content Indexing with Core Spotlight",
			Path:           "docs/search/corespotlight-index.md",
			Category:       "search",
			Tags:           []string{"corespotlight", "spotlight", "search", "metadata"},
			Summary:        "Publish searchable metadata items grouped by domain identifier for clean teardown.",
			Body:           "Core Spotlight lets macOS applications push structured attribute sets—titles, descriptions, keywords, and timestamps—into the system index. Tagging each searchable item with a domain identifier enables bulk deletion of stale or ephemeral scopes.",
			UpdatedAgoDays: 1,
		},
		{
			ID:             "naturallanguage-embeddings",
			Title:          "On-Device Dense Text Embeddings with NaturalLanguage",
			Path:           "docs/search/naturallanguage-embeddings.md",
			Category:       "search",
			Tags:           []string{"naturallanguage", "embeddings", "nlp", "semantic"},
			Summary:        "Compute local semantic similarity vectors using NLEmbedding and NLTokenizer.",
			Body:           "Apple NaturalLanguage ships pre-trained on-device word and sentence embedding tables alongside script-aware tokenizers. Mapping prose into dense unit vectors enables private offline semantic retrieval without calling remote inference APIs.",
			UpdatedAgoDays: 2,
		},
	}
}

// defaultEvalQueries returns natural-language semantic queries crafted to share
// ZERO exact content words with their target documents (verified by tests),
// demonstrating semantic retrieval where pure lexical BM25 scores zero.
func defaultEvalQueries() []EvalQuery {
	return []EvalQuery{
		{
			Query:    "stopping sound distortion and stereo playback dropouts",
			TargetID: "coreaudio-hal-ringbuffer",
			Note:     "Acoustic dropouts -> CoreAudio lock-free real-time render thread",
		},
		{
			Query:    "keeping a secret asymmetric password locked behind fingerprint authentication",
			TargetID: "secure-enclave-keys",
			Note:     "Biometric key protection -> Secure Enclave cryptographic keys",
		},
		{
			Query:    "instantly replicating massive documents on hard drives saving capacity",
			TargetID: "apfs-cow-clones",
			Note:     "Zero-space file duplication -> APFS copy-on-write clonefile",
		},
		{
			Query:    "fixing dropped cellular packets on concurrent internet socket connections",
			TargetID: "network-framework-quic",
			Note:     "Packet loss head-of-line -> Network.framework QUIC",
		},
		{
			Query:    "shrinking cinema film footage into smaller broadcast clips",
			TargetID: "videotoolbox-hevc-encode",
			Note:     "Hardware video compression -> VideoToolbox HEVC encode",
		},
		{
			Query:    "saving laptop electricity by moving slow maintenance jobs to quieter processors",
			TargetID: "dispatch-gcd-queues",
			Note:     "Power-aware scheduling -> GCD QoS classes",
		},
		{
			Query:    "reducing slow boot latency by preloading graphics instructions",
			TargetID: "metal-shader-precompile",
			Note:     "Launch hitching -> Metal binary archive shader caching",
		},
		{
			Query:    "running debian unix operating systems inside isolated virtual machines",
			TargetID: "virtualization-linux-vm",
			Note:     "Guest OS boot -> Virtualization.framework Linux VM",
		},
	}
}
