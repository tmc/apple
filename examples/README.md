# Examples

Standalone macOS command-line tools and desktop demos built with `github.com/tmc/apple`
(both generated framework bindings and higher-level `x/` packages).

## Binary Naming Convention (`go install`)

When installing examples with `go install ./examples/<domain>/<name>`, Go names
the installed binary after the leaf directory. To avoid colliding with system
commands or unrelated tools in `$GOBIN`, **new examples must use a prefixed
`<domain>-<tool>` directory name**:

- `examples/coreml/coreml-inspect` → `coreml-inspect`
- `examples/ui/ax-space-inspector` → `ax-space-inspector`
- `examples/appkit/swiftui-audio-meter` → `swiftui-audio-meter`
- `examples/appkit/swiftui-host` → `swiftui-host`
- `examples/metal/metal4-ml-compute` → `metal4-ml-compute`

Several older examples still use short, unprefixed directory names that can
collide in `$GOBIN` (such as `alert`, `counter`, `pbd`, `keychain`, `fsevents`,
`blackhole`, `searchfs`, `plaintcp`, and `txtrecord`). Prefer `go run` for those
or install with `go build -o ...` until they are aliased or migrated.

## Example Domains

### UI, AppKit & Windowing
| Domain | Highlights |
| --- | --- |
| [`appkit/`](appkit/) | `swiftui-host`, `swiftui-audio-meter`, `hello-window`, `menubar-clock`, `file-picker`, `sf-symbols`, `todo-app`, `alert-dialog` |
| [`ui/`](ui/) | `ax-space-inspector` (`x/axuiautomation` + `x/skylight`) |
| [`coregraphics/`](coregraphics/) | `displays` |
| [`coretext/`](coretext/) | `glyphruns` |
| [`spritekit/`](spritekit/) | `bounce`, `spritekit-sound-physics` |
| [`webkit/`](webkit/) | `minibrowser`, `webkit-pdf-snap` |
| [`usernotifications/`](usernotifications/) | `notify` |

### Audio, Video & Media
| Domain | Highlights |
| --- | --- |
| [`audiotoolbox/`](audiotoolbox/) | `opus-aac-stream`, `rtsynth` |
| [`avfaudio/`](avfaudio/) | `audiosay`, `inputtap`, `speechbuffers` |
| [`avfoundation/`](avfoundation/) | `audiomix` |
| [`coreaudio/`](coreaudio/) | `systap`, `voltap`, `switchaudio`, `blackhole` |
| [`coremidi/`](coremidi/) | `coremidi-dls-synth`, `midimon` |
| [`media/`](media/) | `duplex-voice-loop`, `screen-vlm-stream`, `vt-metal-vlm` |
| [`screencapturekit/`](screencapturekit/) | `screenshot`, `streamframes`, `windowlist`, `gpucompute` |
| [`soundanalysis/`](soundanalysis/) | `listen` |
| [`videotoolbox/`](videotoolbox/) | `codecs` |

### Machine Learning, GPU & Compute
| Domain | Highlights |
| --- | --- |
| [`accelerate/`](accelerate/) | `bnns-amx-draft`, `matmul` |
| [`ane/`](ane/) | `e5rtprobe`, `e5rtdispatch`, `surfaceffn`, `modelchain`, `slotgauge`, `statecache` |
| [`compute/`](compute/) | `ane_fwtofw`, `threeaccel`, `zerocopy-handoff` |
| [`coreml/`](coreml/) | `coreml-inspect`, `gomodel`, `multiarray-bytes` |
| [`espresso/`](espresso/) | `espresso-infer` |
| [`gpu/`](gpu/) | `iogpucensus`, `unified-trace` |
| [`iosurface/`](iosurface/) | `ane-metal-pingpong`, `tensorshare` |
| [`metal/`](metal/) | `icb-decode-graph`, `metal-energy-roofline`, `metal4-ml-compute`, `metal4-ml-network`, `metal4-triangle`, `dispatch-profiler`, `surfacecompute` |
| [`metalperformanceshaders/`](metalperformanceshaders/) | `copyallocator`, `imagefilter`, `matrixmultiply` |
| [`metalperformanceshadersgraph/`](metalperformanceshadersgraph/) | `flash-sdpa-bench`, `mnistdraw`, `mnisttrain`, `mpsgraph` |
| [`rdma/`](rdma/) | `metal-rdma-allreduce`, `rdmainfo`, `rdmaperf` |

### Vision, Speech, Search & NLP
| Domain | Highlights |
| --- | --- |
| [`vision/`](vision/) | `face-detect`, `ocr`, `redact`, `screenctx`, `vision-subject-cutout`, `vlm-ocr-prefilter`, `vndetect`, `vnocr` |
| [`speech/`](speech/) | `live-dictation` |
| [`naturallanguage/`](naturallanguage/) | `embedding`, `ngrep`, `nlp`, `nsort` |
| [`corespotlight/`](corespotlight/) | `index`, `semantic-index` |
| [`coreimage/`](coreimage/) | `imgfilter` |
| [`imageio/`](imageio/) | `imgprops` |
| [`pdfkit/`](pdfkit/) | `pdfinfo` |

### System, Kernel, Virtualization & IPC
| Domain | Highlights |
| --- | --- |
| [`kernel/`](kernel/) | `apfs-cow-sandbox`, `apfs-cow-timemachine`, `apfs-extent-xray`, `apfs-sync-bench`, `apfs-weight-checkpoint`, `apfs-weight-clone`, `git-cow`, `kv-vm-snapshot`, `machexc`, `machportkevent`, `purgeable-kv-pool`, `searchfs`, `vmremap` |
| [`mach/`](mach/) | `modelservice` |
| [`hypervisor/`](hypervisor/) | `hvinfo` |
| [`virtualization/`](virtualization/) | `agent-microvm`, `vminfo` |
| [`dispatch/`](dispatch/) | `memorysqueeze`, `parallel-work`, `queues` |
| [`os/`](os/) | `daemon-activity`, `os-silicon-top`, `shm-tensor-ring`, `signpostweb`, `thermal-governor`, `workgroup-decode` |
| [`oslog/`](oslog/) | `logread` |
| [`xpc/`](xpc/) | `addclient`, `addservice`, `machdemo`, `swiftinterop`, `tensor-broker` |
| [`diskarbitration/`](diskarbitration/) | `lsdisks` |

### Networking, Security & Services
| Domain | Highlights |
| --- | --- |
| [`network/`](network/) | `cluster-discovery`, `netperfbench`, `plaintcp`, `txtrecord`, `udpbatchbench` |
| [`networkextension/`](networkextension/) | `networkextension-*-demo` (10 demos) |
| [`security/`](security/) | `auth-dialog`, `enclave-model-seal`, `keychain`, `security-gpu-attest` |
| [`localauthentication/`](localauthentication/) | `authcheck` |
| [`coreservices/`](coreservices/) | `fsevents`, `workspace-watch` |
| [`corebluetooth/`](corebluetooth/) | `blescan` |
| [`corelocation/`](corelocation/) | `whereami` |
| [`corewlan/`](corewlan/) | `wifiinfo` |
| [`systemconfiguration/`](systemconfiguration/) | `reachability` |
| [`gamecontroller/`](gamecontroller/) | `padstate` |
| [`appstoreconnect/`](appstoreconnect/) | `appstoreconnect` CLI |

### Foundation & Runtime
| Domain | Highlights |
| --- | --- |
| [`foundation/`](foundation/) | `appnap`, `http-fetch`, `nsdefaults`, `nsxpc-roundtrip`, `process-info`, `sysinfo`, `user-defaults`, `uuid-date` |
| [`javascriptcore/`](javascriptcore/) | `jseval` |
| [`objc/`](objc/) | `exception-handler` |
| [`uniformtypeidentifiers/`](uniformtypeidentifiers/) | `file-types`, `typeid` |
