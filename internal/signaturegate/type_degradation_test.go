// Copyright 2026 The tmc/apple Authors. All rights reserved.

package signaturegate

import (
	"bufio"
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"io"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// A regeneration can replace a type with a wider or emptier one and still
// compile, still pass every test, and still look like noise in git diff --stat.
// The regen that produced kernel/types.gen.go with Timespec.Tv_sec as
// unsafe.Pointer changed 198 files; the build noticed only because one example
// assigns an integer to that one field.
//
// This gate compares the generated tree against a baseline revision and reports
// three degradations, none of which a build catches on its own:
//
//   - an integer struct field that is now unsafe.Pointer, which is an ABI
//     change and, for a 4-byte member, a size change as well;
//   - a named type that is now a builtin or a byte array, which keeps the
//     size and loses the identity;
//   - an enum constant whose value is now zero, which is what an SDK that
//     does not declare the symbol produces — two constants collapse onto one
//     value and the String method silently loses a case.
//
// The baseline is a fixed revision, and it has to be. A relative baseline —
// HEAD~1 — measures what the last commit introduced rather than what the tree
// carries, so every commit launders the previous commit's degradations into
// the baseline and the gate's answer changes meaning when unrelated work
// lands. Written against HEAD~1 this gate reported 3 findings one hour and 4
// the next, and Backtrace_control.Btc_flags disappeared from the list while
// still being degraded in the tree.
//
// Moving baselineRev is therefore a deliberate act: it declares that
// everything the tree carries up to that revision is accepted.
//
// Set APPLE_GATE_BASE to compare against something else for a one-off.

// baselineRev is v0.6.17. It answers, going forward, "what has degraded since
// v0.6.17".
//
// A pin MUST satisfy `git merge-base --is-ancestor <pin> HEAD`. This is the
// rule, not an observation about the current value: a revision that is not an
// ancestor makes the gate diff across a fork, so it reports the difference
// between two lines of history and calls it degradation. v0.6.17 is the newest
// tag that satisfies it. Both previous pins failed it, one at 16 commits of
// divergence, and neither failure was visible from the constant.
//
// Two superseded values, described rather than spelled, because a hash written
// in prose gets read as the value -- that misreading has already cost a
// reviewer half a session:
//
//   - The first was mid-branch, and a revision inside a branch that may be
//     rewritten is a pin that dangles. The history reconstruction of
//     2026-08-22 collapsed 233 commits to 19 and left it unreachable. The
//     object survives locally, so rev-parse keeps resolving it and the gate
//     keeps passing on the machine that did the rewrite -- while hard-failing
//     on a fresh clone, or here after a gc. A gate that works only where it
//     was written is worse than one that is merely absent.
//   - The second claimed to be "the v0.7.0 tip". No v0.7* tag exists, so that
//     intent named a revision that could not exist, and the pin fell back to
//     19 commits past v0.6.15 -- the same mid-branch failure, relocated. An
//     aspiration in a comment does not become true by being pinned to
//     something.
//
// Three things this pin does NOT fix:
//
//   - It is blind to a symbol introduced AND removed between the pin and HEAD.
//     Any single-revision comparison is: the symbol is absent at both edges,
//     so nothing changed as far as the diff can tell. Worked example:
//     E5rtTensorUtilsDequantizeFromS8ToFp32 was bound on 2026-08-22 and
//     dropped on 2026-08-31, and reads as absent at every baseline considered
//     here. Choosing a better pin does not narrow this; a second arm against
//     HEAD~ or the golden manifest below is what closes it.
//   - The applicationservices/QD.framework damage predates every usable
//     baseline. CMDeviceInfo, CMMultiFunctLutType, CMDeviceProfileArray and
//     CMDeviceScope render every field as unsafe.Pointer at v0.6.17 and at
//     HEAD alike -- 9 of 9 for CMDeviceInfo, measured at both -- so no
//     baseline arm can see it. TestNoAllOpaqueRecords holds it instead, taking
//     no baseline at all. Moving the pin neither caused this nor recovers it.
//   - A revision pin is still a pin. The replacement is an in-tree golden
//     manifest: regenerating a file shows the damage as a reviewable diff,
//     where moving a hash is a one-line change that reveals nothing. Today the
//     most consequential act is the least visible one.
const baselineRev = "7b66b9767d1b39c5565beaed0c06361b586a8103"

// knownFindings are the degradations the tree carried when the baseline was
// pinned, each recorded exactly as the gate reports it — never a pattern, so
// nothing else can hide behind an entry.
//
// An entry that no longer reproduces is a failure, not a pass. An allowlist
// that only ever suppresses becomes permanent; one that goes red when a
// finding is fixed forces its own cleanup.
// It is empty at v0.6.17, and that is a consequence of where the pin sits
// rather than a claim that the tree is clean. Every entry it held was a
// constant that
// collapsed to zero BEFORE this revision, so against this baseline the value
// reads 0 on both sides and the comparison can no longer see it. Emptying the
// map is forced -- the stale-entry rule below would fail on all three.
//
// The three findings are not thereby resolved, and are recorded here because
// deleting the entries would otherwise delete the knowledge:
//
//   - appkit NSViewExclusiveGestureBehaviorExclusive (1 -> 0) and
//     NSViewExclusiveGestureBehaviorNotExclusive (2 -> 0), 2026-08-14.
//   - metal MTLFloatingPointConversionRoundingModeTowardZero (1 -> 0),
//     2026-08-17. This one has a runtime consequence, not merely a cosmetic
//     one: the collision leaves TowardZero equal to ToNearestEven, so a caller
//     asking for truncation silently rounds. Measured, not assumed --
//     MTLFloatingPointConversionRoundingMode appears nowhere under the 25F70
//     SDK's System/Library/Frameworks, and the generated String lost its
//     TowardZero case because a duplicate case would not compile.
//
// All three are SDK skew: the release SDK does not declare the symbol, so it
// takes 0 rather than being omitted. The fix belongs with SDK-skew handling.
//
// This class needs an absolute check for the same reason TestNoAllOpaqueRecords
// exists -- a comparison cannot see a constant that was already wrong on both
// sides. 278 enum types in the tree currently have more than one zero-valued
// constant, and that population is UNMEASURED: it is not known how many are
// benign (a legitimate zero plus a genuinely absent symbol) and how many are
// collisions like the metal one. Sizing it is v0.7.1 work.
// The gtshaderprofiler entries below are a second, distinct category:
// corrections made after the baseline, not degradations carried at it. An
// arity change is the shape a signature fix takes when the old declaration
// passed too few arguments, so the gate cannot tell the two apart and each
// one has to be adjudicated by reading the evidence. All were read out of
// GTShaderProfiler's own disassembly; the reason strings name the address.
// The thirteen corrections made against image 9806CB17 (Xcode 26.6) are
// recorded as claims in appledocs' GTShaderProfiler manifest, which the
// generator checks every row against.
//
// The remaining six came from regenerating fourteen private packages with
// their sibling packages visible. The diskimages2 pair is deliberate: appledocs
// 12451cb8cdf renders a class out-parameter as a pointer to its wrapper,
// because a callee cannot write through an interface. The AudioSession pairs
// are a small real loss. Both properties are typed AVAudioSession, which has
// no binding in this tree, so the old and new spellings are equally untyped
// and only the objectivec wrapper is gone.
var knownFindings = map[string]string{
	"private/xcode/gtshaderprofiler/functions.gen.go: AgxpsGPUCreate(arity): 3 params, 2 results -> 4 params, 2 results (signature arity changed)":                                                                                                                                       "correction, not degradation: 0x49b528 reads a fourth argument into x23 and 0x49b5a8 tests its bit 0. Three parameters left x3 holding whatever the previous call put there, so the revision fallback ran at random",
	"private/xcode/gtshaderprofiler/functions.gen.go: tryAgxpsGPUCreate(arity): 3 params, 2 results -> 4 params, 2 results (signature arity changed)":                                                                                                                                    "the unexported binder for AgxpsGPUCreate; same correction",
	"private/xcode/gtshaderprofiler/functions.gen.go: AgxpsApsParserParse(arity): 4 params, 2 results -> 5 params, 2 results (signature arity changed)":                                                                                                                                  "correction, not degradation: 0x4ea634 preserves x0..x4 and stores the error through x4. The four-parameter form passed profileDataOut in x3, which the callee reads as flags, and left x4 wild",
	"private/xcode/gtshaderprofiler/functions.gen.go: tryAgxpsApsParserParse(arity): 4 params, 2 results -> 5 params, 2 results (signature arity changed)":                                                                                                                               "the unexported binder for AgxpsApsParserParse; same correction",
	"private/xcode/gtshaderprofiler/functions.gen.go: AgxpsApsCliqueInstructionTraceGetExecutionEvents(arity): 1 params, 2 results -> 5 params, 2 results (signature arity changed)":                                                                                                     "correction, not degradation: 0x506164 null-checks x0 and x2 and its copy reads x3 and x4; the old form returned a pointer the callee never produces",
	"private/xcode/gtshaderprofiler/functions.gen.go: AgxpsApsCliqueInstructionTraceGetExecutionEventsNum(arity): 1 params, 2 results -> 2 params, 2 results (signature arity changed)":                                                                                                  "correction, not degradation: 0x506198 reads x1 as a position (and x8,x1,#0xff; lsr x1,x1,#8)",
	"private/xcode/gtshaderprofiler/functions.gen.go: AgxpsApsCliqueInstructionTraceGetPCAdvances(arity): 1 params, 2 results -> 5 params, 2 results (signature arity changed)":                                                                                                          "correction, not degradation: 0x505d50 null-checks x0 and x2 and reads x3 and x4 (mov x20,x4; add x1,x3,x8)",
	"private/xcode/gtshaderprofiler/functions.gen.go: AgxpsApsCliqueInstructionTraceGetPCAdvancesNum(arity): 1 params, 2 results -> 2 params, 2 results (signature arity changed)":                                                                                                       "correction, not degradation: 0x505e94 reads x1 as a position (and x8,x1,#0xff; lsr x1,x1,#8)",
	"private/xcode/gtshaderprofiler/functions.gen.go: AgxpsApsCliqueInstructionTraceGetTimestampReferences(arity): 1 params, 2 results -> 5 params, 2 results (signature arity changed)":                                                                                                 "correction, not degradation: 0x506100 null-checks x0 and x2 and its copy reads x3 and x4",
	"private/xcode/gtshaderprofiler/functions.gen.go: AgxpsApsCliqueInstructionTraceGetTimestampReferencesNum(arity): 1 params, 2 results -> 2 params, 2 results (signature arity changed)":                                                                                              "correction, not degradation: 0x506134 reads x1 as a position (and x8,x1,#0xff; lsr x1,x1,#8)",
	"private/xcode/gtshaderprofiler/functions.gen.go: AgxpsApsGPUIsSupported(arity): 1 params, 2 results -> 3 params, 2 results (signature arity changed)":                                                                                                                               "correction, not degradation: 0x502e8c reads w0, w1 and w2 as gen, variant and rev; a probe returned true for (15,4,1) and false for (999,0,0), where the one-handle form returned false for a supported GPU",
	"private/xcode/gtshaderprofiler/functions.gen.go: AgxpsApsTimingAnalyzerGetNumCommands(arity): 1 params, 2 results -> 2 params, 2 results (signature arity changed)":                                                                                                                 "correction, not degradation: 0x4f6268 reads w1 as a kind (cmp w1,#1); the one-argument form left it wild",
	"private/xcode/gtshaderprofiler/functions.gen.go: AgxpsApsTimingAnalyzerGetNumWorkCliques(arity): 1 params, 2 results -> 5 params, 2 results (signature arity changed)":                                                                                                              "correction, not degradation: 0x4f6724 is a bulk copy: reads w1, stores 64 bits per record through x2 from index x3 for x4 records, returns and w0,w8,#1",
	"private/xcode/gtshaderprofiler/functions.gen.go: AgxpsApsTimingAnalyzerGetWorkCliquesAverageDuration(arity): 1 params, 2 results -> 5 params, 2 results (signature arity changed)":                                                                                                  "correction, not degradation: 0x4f6524 is the same bulk copy (field +0x28); it returns a bool in w0, not a double in d0",
	"private/xcode/gtshaderprofiler/functions.gen.go: AgxpsApsTimingAnalyzerGetWorkCliquesMaxDuration(arity): 1 params, 2 results -> 5 params, 2 results (signature arity changed)":                                                                                                      "correction, not degradation: 0x4f6624 is the same bulk copy (field +0x40); it returns a bool in w0, not a double in d0",
	"private/xcode/gtshaderprofiler/functions.gen.go: AgxpsApsTimingAnalyzerGetWorkCliquesMinDuration(arity): 1 params, 2 results -> 5 params, 2 results (signature arity changed)":                                                                                                      "correction, not degradation: 0x4f65a4 is the same bulk copy (field +0x38); it returns a bool in w0, not a double in d0",
	"private/xcode/gtshaderprofiler/functions.gen.go: AgxpsInitialize(arity): 0 params, 2 results -> 4 params, 2 results (signature arity changed)":                                                                                                                                      "correction, not degradation: 0x4c45a0 saves x0..x3 before any call and 0x4c48f4 returns a byte (GTShaderProfiler 9806CB17)",
	"private/xcode/gtshaderprofiler/functions.gen.go: tryAgxpsApsCliqueInstructionTraceGetExecutionEvents(arity): 1 params, 2 results -> 5 params, 2 results (signature arity changed)":                                                                                                  "the unexported binder for AgxpsApsCliqueInstructionTraceGetExecutionEvents; same correction",
	"private/xcode/gtshaderprofiler/functions.gen.go: tryAgxpsApsCliqueInstructionTraceGetExecutionEventsNum(arity): 1 params, 2 results -> 2 params, 2 results (signature arity changed)":                                                                                               "the unexported binder for AgxpsApsCliqueInstructionTraceGetExecutionEventsNum; same correction",
	"private/xcode/gtshaderprofiler/functions.gen.go: tryAgxpsApsCliqueInstructionTraceGetPCAdvances(arity): 1 params, 2 results -> 5 params, 2 results (signature arity changed)":                                                                                                       "the unexported binder for AgxpsApsCliqueInstructionTraceGetPCAdvances; same correction",
	"private/xcode/gtshaderprofiler/functions.gen.go: tryAgxpsApsCliqueInstructionTraceGetPCAdvancesNum(arity): 1 params, 2 results -> 2 params, 2 results (signature arity changed)":                                                                                                    "the unexported binder for AgxpsApsCliqueInstructionTraceGetPCAdvancesNum; same correction",
	"private/xcode/gtshaderprofiler/functions.gen.go: tryAgxpsApsCliqueInstructionTraceGetTimestampReferences(arity): 1 params, 2 results -> 5 params, 2 results (signature arity changed)":                                                                                              "the unexported binder for AgxpsApsCliqueInstructionTraceGetTimestampReferences; same correction",
	"private/xcode/gtshaderprofiler/functions.gen.go: tryAgxpsApsCliqueInstructionTraceGetTimestampReferencesNum(arity): 1 params, 2 results -> 2 params, 2 results (signature arity changed)":                                                                                           "the unexported binder for AgxpsApsCliqueInstructionTraceGetTimestampReferencesNum; same correction",
	"private/xcode/gtshaderprofiler/functions.gen.go: tryAgxpsApsGPUIsSupported(arity): 1 params, 2 results -> 3 params, 2 results (signature arity changed)":                                                                                                                            "the unexported binder for AgxpsApsGPUIsSupported; same correction",
	"private/xcode/gtshaderprofiler/functions.gen.go: tryAgxpsApsTimingAnalyzerGetNumCommands(arity): 1 params, 2 results -> 2 params, 2 results (signature arity changed)":                                                                                                              "the unexported binder for AgxpsApsTimingAnalyzerGetNumCommands; same correction",
	"private/xcode/gtshaderprofiler/functions.gen.go: tryAgxpsApsTimingAnalyzerGetNumWorkCliques(arity): 1 params, 2 results -> 5 params, 2 results (signature arity changed)":                                                                                                           "the unexported binder for AgxpsApsTimingAnalyzerGetNumWorkCliques; same correction",
	"private/xcode/gtshaderprofiler/functions.gen.go: tryAgxpsApsTimingAnalyzerGetWorkCliquesAverageDuration(arity): 1 params, 2 results -> 5 params, 2 results (signature arity changed)":                                                                                               "the unexported binder for AgxpsApsTimingAnalyzerGetWorkCliquesAverageDuration; same correction",
	"private/xcode/gtshaderprofiler/functions.gen.go: tryAgxpsApsTimingAnalyzerGetWorkCliquesMaxDuration(arity): 1 params, 2 results -> 5 params, 2 results (signature arity changed)":                                                                                                   "the unexported binder for AgxpsApsTimingAnalyzerGetWorkCliquesMaxDuration; same correction",
	"private/xcode/gtshaderprofiler/functions.gen.go: tryAgxpsApsTimingAnalyzerGetWorkCliquesMinDuration(arity): 1 params, 2 results -> 5 params, 2 results (signature arity changed)":                                                                                                   "the unexported binder for AgxpsApsTimingAnalyzerGetWorkCliquesMinDuration; same correction",
	"private/xcode/gtshaderprofiler/functions.gen.go: tryAgxpsInitialize(arity): 0 params, 2 results -> 4 params, 2 results (signature arity changed)":                                                                                                                                   "the unexported binder for AgxpsInitialize; same correction",
	"private/avfaudio/avvc_session_manager.gen.go: AVVCSessionManager.AudioSession(result 0): objectivec.IObject -> objc.ID (named type lost its identity)":                                                                                                                              "AVAudioSession has no binding; both spellings are untyped",
	"private/avfaudio/avvc_session_manager.gen.go: AVVCSessionManager.SetAudioSession(param 0): objectivec.IObject -> objc.ID (named type lost its identity)":                                                                                                                            "AVAudioSession has no binding; both spellings are untyped",
	"private/texttospeech/tts_speech_manager.gen.go: TTSSpeechManager.AudioSession(result 0): objectivec.IObject -> objc.ID (named type lost its identity)":                                                                                                                              "AVAudioSession has no binding; both spellings are untyped",
	"private/texttospeech/tts_speech_manager.gen.go: TTSSpeechManager.SetAudioSession(param 0): objectivec.IObject -> objc.ID (named type lost its identity)":                                                                                                                            "AVAudioSession has no binding; both spellings are untyped",
	"private/avfaudio/avvc_audio_buffer.gen.go: AVVCAudioBuffer.PacketDescriptions(result 0): coreaudiotypes.AudioStreamPacketDescription -> *coreaudiotypes.AudioStreamPacketDescription (named type lost its identity)":                                                                "correction, not degradation: the runtime encoding has ^{AudioStreamPacketDescription}, a pointer; the old by-value form moved the struct's bytes where the other side reads an address",
	"private/avfaudio/avvc_audio_buffer.gen.go: AVVCAudioBuffer.StreamDescription(result 0): coreaudiotypes.AudioStreamBasicDescription -> *coreaudiotypes.AudioStreamBasicDescription (named type lost its identity)":                                                                   "correction, not degradation: the runtime encoding has ^{AudioStreamBasicDescription}, a pointer; the old by-value form moved the struct's bytes where the other side reads an address",
	"private/avfaudio/avvc_metrics_manager.gen.go: AVVCMetricsManager.AdamAnalyzeBufferNumFramesTimeStampShouldAnalyze(param 2): coreaudiotypes.AudioTimeStamp -> *coreaudiotypes.AudioTimeStamp (named type lost its identity)":                                                         "correction, not degradation: the runtime encoding has ^{AudioTimeStamp}, a pointer; the old by-value form moved the struct's bytes where the other side reads an address",
	"private/avfaudio/avvc_metrics_manager.gen.go: AVVCMetricsManager.AudioIssueDetectorAnalyzeBufferNumFramesTimeStampShouldAnalyze(param 2): coreaudiotypes.AudioTimeStamp -> *coreaudiotypes.AudioTimeStamp (named type lost its identity)":                                           "correction, not degradation: the runtime encoding has ^{AudioTimeStamp}, a pointer; the old by-value form moved the struct's bytes where the other side reads an address",
	"private/avfaudio/endpointer_protocol.gen.go: EndpointerObject.ConfigureWithASBDAndFrameRate(param 0): coreaudiotypes.AudioStreamBasicDescription -> *coreaudiotypes.AudioStreamBasicDescription (named type lost its identity)":                                                     "correction, not degradation: the runtime encoding has ^{AudioStreamBasicDescription}, a pointer; the old by-value form moved the struct's bytes where the other side reads an address",
	"private/avfaudio/endpointer_protocol.gen.go: EndpointerObject.GetStatus(param 0): audiotoolbox.AudioQueueBuffer -> *audiotoolbox.AudioQueueBuffer (named type lost its identity)":                                                                                                   "correction, not degradation: the runtime encoding has ^{AudioQueueBuffer}, a pointer; the old by-value form moved the struct's bytes where the other side reads an address",
	"private/avfaudio/speex_endpointer.gen.go: SpeexEndpointer.ConfigureWithASBDAndFrameRate(param 0): coreaudiotypes.AudioStreamBasicDescription -> *coreaudiotypes.AudioStreamBasicDescription (named type lost its identity)":                                                         "correction, not degradation: the runtime encoding has ^{AudioStreamBasicDescription}, a pointer; the old by-value form moved the struct's bytes where the other side reads an address",
	"private/avfaudio/speex_endpointer.gen.go: SpeexEndpointer.GetStatus(param 0): audiotoolbox.AudioQueueBuffer -> *audiotoolbox.AudioQueueBuffer (named type lost its identity)":                                                                                                       "correction, not degradation: the runtime encoding has ^{AudioQueueBuffer}, a pointer; the old by-value form moved the struct's bytes where the other side reads an address",
	"private/avfaudio/voice_verification_endpointer.gen.go: VoiceVerificationEndpointer.ConfigureWithASBDAndFrameRate(param 0): coreaudiotypes.AudioStreamBasicDescription -> *coreaudiotypes.AudioStreamBasicDescription (named type lost its identity)":                                "correction, not degradation: the runtime encoding has ^{AudioStreamBasicDescription}, a pointer; the old by-value form moved the struct's bytes where the other side reads an address",
	"private/avfaudio/voice_verification_endpointer.gen.go: VoiceVerificationEndpointer.GetStatus(param 0): audiotoolbox.AudioQueueBuffer -> *audiotoolbox.AudioQueueBuffer (named type lost its identity)":                                                                              "correction, not degradation: the runtime encoding has ^{AudioQueueBuffer}, a pointer; the old by-value form moved the struct's bytes where the other side reads an address",
	"private/coreml/ml_neural_network_engine.gen.go: MLNeuralNetworkEngine.CopyPixelBufferByApplyingImagePreprocessingToPixelBuffer(param 0): appleneuralengine.Vimage2espressoParam -> *Vimage2espressoParam (named type lost its identity)":                                            "correction, not degradation: the runtime encoding has ^{__CVBuffer}, a pointer to the local coreml struct (replaces prior cross-package appleneuralengine pointer entry)",
	"private/coreml/ml_tree_ensemble_xg_boost_classifier.gen.go: MLTreeEnsembleXGBoostClassifier.InitializeAndvalidateObjectiveAndNumClassesWithConfigurationError(result 0): MLTreeEnsembleXGBoostClassifier -> bool (named type lost its identity)":                                    "correction, not degradation: the runtime encoding returns B, a bool; the old form wrapped it as the receiver's class",
	"private/coreml/ml_tree_ensemble_xg_boost_classifier.gen.go: MLTreeEnsembleXGBoostClassifier.InitializeBoosterIfOneExists(result 0): MLTreeEnsembleXGBoostClassifier -> bool (named type lost its identity)":                                                                         "correction, not degradation: the runtime encoding returns B, a bool; the old form wrapped it as the receiver's class",
	"private/coreml/mlnlp_framework_handle.gen.go: MLNLPFrameworkHandle.InitializeEmbeddingModelWithDataError(result 0): MLNLPFrameworkHandle -> unsafe.Pointer (named type lost its identity)":                                                                                          "correction, not degradation: the runtime encoding returns ^v, a void pointer; the old form wrapped it as the receiver's class",
	"private/coreml/mlnlp_framework_handle.gen.go: MLNLPFrameworkHandle.InitializeGazetteerModelWithDataError(result 0): MLNLPFrameworkHandle -> unsafe.Pointer (named type lost its identity)":                                                                                          "correction, not degradation: the runtime encoding returns ^v, a void pointer; the old form wrapped it as the receiver's class",
	"private/coreml/mlnlp_framework_handle.gen.go: MLNLPFrameworkHandle.InitializeSentenceClassifierModelWithDataError(result 0): MLNLPFrameworkHandle -> unsafe.Pointer (named type lost its identity)":                                                                                 "correction, not degradation: the runtime encoding returns ^v, a void pointer; the old form wrapped it as the receiver's class",
	"private/coreml/mlnlp_framework_handle.gen.go: MLNLPFrameworkHandle.InitializeWordTaggingModelWithDataError(result 0): MLNLPFrameworkHandle -> unsafe.Pointer (named type lost its identity)":                                                                                        "correction, not degradation: the runtime encoding returns ^v, a void pointer; the old form wrapped it as the receiver's class",
	"private/espresso/espresso_fd_overfeat_network.gen.go: EspressoFDOverfeatNetwork.ProcessVimageNoRotationTexDoBGRA2RGBA(param 0): appleneuralengine.VImageBuffer -> *VImageBuffer (named type lost its identity)":                                                                     "correction, not degradation: the runtime encoding has ^{vImage_Buffer}, a pointer to the local espresso struct (replaces prior cross-package appleneuralengine pointer entry)",
	"private/iogpu/iogpu_metal4_command_allocator.gen.go: IOGPUMetal4CommandAllocator.InitAllocatorWithDevice(result 0): IOGPUMetal4CommandAllocator -> bool (named type lost its identity)":                                                                                             "correction, not degradation: the runtime encoding returns B, a bool; the old form wrapped it as the receiver's class",
	"private/iogpu/iogpu_metal_device.gen.go: IOGPUMetalDevice.InitialDebugBufferShmemSize(result 0): IOGPUMetalDevice -> uint32 (named type lost its identity)":                                                                                                                         "correction, not degradation: the runtime encoding returns I, a uint32; the old form wrapped it as the receiver's class",
	"private/iogpu/iogpu_metal_device.gen.go: IOGPUMetalDevice.InitialIOKernelCommandListShmemSize(result 0): IOGPUMetalDevice -> uint32 (named type lost its identity)":                                                                                                                 "correction, not degradation: the runtime encoding returns I, a uint32; the old form wrapped it as the receiver's class",
	"private/iogpu/iogpu_metal_device.gen.go: IOGPUMetalDevice.InitialKernelCommandShmemSize(result 0): IOGPUMetalDevice -> uint32 (named type lost its identity)":                                                                                                                       "correction, not degradation: the runtime encoding returns I, a uint32; the old form wrapped it as the receiver's class",
	"private/iogpu/iogpu_metal_device.gen.go: IOGPUMetalDevice.InitialSegmentListShmemSize(result 0): IOGPUMetalDevice -> uint32 (named type lost its identity)":                                                                                                                         "correction, not degradation: the runtime encoding returns I, a uint32; the old form wrapped it as the receiver's class",
	"private/iogpu/iogpu_metal_device.gen.go: IOGPUMetalDevice.InitialSidebandShmemSize(result 0): IOGPUMetalDevice -> uint32 (named type lost its identity)":                                                                                                                            "correction, not degradation: the runtime encoding returns I, a uint32; the old form wrapped it as the receiver's class",
	"private/iogpu/iogpu_metal_texture.gen.go: IOGPUMetalTextureClass.InitNewTextureDataWithDeviceDescriptorSysMemSizeSysMemRowBytesVidMemSizeVidMemRowBytesArgs(arity): 7 params, 1 results -> 7 params, 0 results (signature arity changed)":                                           "correction, not degradation: the runtime encoding returns v; the old result wrapped whatever x0 held as an object",
	"private/skylight/slsxpc_service.gen.go: SLSXPCService.InitWithConnectionErrorHandlerNotificationBlock(arity): 3 params, 1 results -> 3 params, 0 results (signature arity changed)":                                                                                                 "correction, not degradation: the runtime encoding returns v; the old result wrapped whatever x0 held as an object",
	"private/speechobjects/so_audio_file_utilities.gen.go: SOAudioFileUtilitiesClass.SampleDataFromContentsOfFileStreamDescription(param 1): coreaudiotypes.AudioStreamBasicDescription -> *coreaudiotypes.AudioStreamBasicDescription (named type lost its identity)":                   "correction, not degradation: the runtime encoding has ^{AudioStreamBasicDescription}, a pointer; the old by-value form moved the struct's bytes where the other side reads an address",
	"private/speechobjects/so_audio_file_utilities.gen.go: SOAudioFileUtilitiesClass.WriteSampleDataToFileDataStreamDescriptionFileStreamDescription(param 2): coreaudiotypes.AudioStreamBasicDescription -> *coreaudiotypes.AudioStreamBasicDescription (named type lost its identity)": "correction, not degradation: the runtime encoding has ^{AudioStreamBasicDescription}, a pointer; the old by-value form moved the struct's bytes where the other side reads an address",
	"private/speechobjects/so_audio_file_utilities.gen.go: SOAudioFileUtilitiesClass.WriteSampleDataToFileDataStreamDescriptionFileStreamDescription(param 3): coreaudiotypes.AudioStreamBasicDescription -> *coreaudiotypes.AudioStreamBasicDescription (named type lost its identity)": "correction, not degradation: the runtime encoding has ^{AudioStreamBasicDescription}, a pointer; the old by-value form moved the struct's bytes where the other side reads an address",
	"private/texttospeech/tts_audio_buffer.gen.go: TTSAudioBuffer.MutableAudioBufferList(result 0): coreaudiotypes.AudioBufferList -> *coreaudiotypes.AudioBufferList (named type lost its identity)":                                                                                    "correction, not degradation: the runtime encoding has ^{AudioBufferList}, a pointer; the old by-value form moved the struct's bytes where the other side reads an address",
	"private/texttospeech/tts_wrapped_audio_queue.gen.go: TTSWrappedAudioQueue.BufferCallback(param 0): audiotoolbox.AudioQueueBuffer -> *audiotoolbox.AudioQueueBuffer (named type lost its identity)":                                                                                  "correction, not degradation: the runtime encoding has ^{AudioQueueBuffer}, a pointer; the old by-value form moved the struct's bytes where the other side reads an address",
	"private/texttospeech/tts_wrapped_audio_queue_buffer.gen.go: TTSWrappedAudioQueueBuffer.AqBuffer(result 0): audiotoolbox.AudioQueueBuffer -> *audiotoolbox.AudioQueueBuffer (named type lost its identity)":                                                                          "correction, not degradation: the runtime encoding has ^{AudioQueueBuffer}, a pointer; the old by-value form moved the struct's bytes where the other side reads an address",
	"private/texttospeech/tts_wrapped_audio_queue_buffer.gen.go: TTSWrappedAudioQueueBuffer.SetAqBuffer(param 0): audiotoolbox.AudioQueueBuffer -> *audiotoolbox.AudioQueueBuffer (named type lost its identity)":                                                                        "correction, not degradation: the runtime encoding has ^{AudioQueueBuffer}, a pointer; the old by-value form moved the struct's bytes where the other side reads an address",
	"private/xcode/gtshaderprofiler/gt_mio_non_overlapping_counters.gen.go: GTMioNonOverlappingCounters.InitBatchIDCountersDrawFunctionIndexes(arity): 2 params, 1 results -> 2 params, 0 results (signature arity changed)":                                                             "correction, not degradation: the runtime encoding returns v; the old result wrapped whatever x0 held as an object",
	"private/xcode/gtshaderprofiler/gt_mio_trace_timeline_data.gen.go: GTMioTraceTimelineData.InitializeFromDatabase(arity): 0 params, 1 results -> 0 params, 0 results (signature arity changed)":                                                                                       "correction, not degradation: the runtime encoding returns v; the old result wrapped whatever x0 held as an object",
	"private/xcode/gtshaderprofiler/gtagx2_shader_profiler.gen.go: GTAGX2ShaderProfiler.DumpTraceBufferPacketsInFileUsingTracePacketsWithExtractedSamplesWithTraceBufferCountForTargetIndex(param 0): appleneuralengine.SFILE -> *SFILE (named type lost its identity)":                  "correction, not degradation: the runtime encoding has ^{__sFILE}, a pointer to the local gtshaderprofiler struct (replaces prior cross-package appleneuralengine pointer entry)",
	"private/xcode/gtshaderprofiler/gtagx2_shader_profiler.gen.go: GTAGX2ShaderProfiler._dumpTraceBufferPacketsInFileUsingTracePacketsWithExtractedSamplesWithTraceBufferCountForTargetIndex(param 0): appleneuralengine.SFILE -> *SFILE (named type lost its identity)":                 "correction, not degradation: the runtime encoding has ^{__sFILE}, a pointer to the local gtshaderprofiler struct (replaces prior cross-package appleneuralengine pointer entry)",

	// The regeneration at appledocs 54a1d153b8b changed the rows below, and
	// each was read against the header it cites. A "repair" is a binding the
	// header shows was wrong before; a "neutral" row spells the same type
	// another way. The objc.ID rows come from appledocs 894686c399b, which
	// stopped re-qualifying objc.ID through kernel's id_t typedef; bringing
	// objectivec.IObject back in method and property positions is v0.7.1
	// work.
	"accelerate/functions.gen.go: VS16Divide(param 0): VSInt16 -> [8]int16 (named type lost its identity)":                                                                                                                                                                    "neutral: alias spelling; accelerate declares type VSInt16 = [8]int16, and the header says vSInt16 (vecLib vBasicOps.h:234)",
	"accelerate/functions.gen.go: VS16Divide(param 1): VSInt16 -> [8]int16 (named type lost its identity)":                                                                                                                                                                    "neutral: alias spelling; accelerate declares type VSInt16 = [8]int16, and the header says vSInt16 (vecLib vBasicOps.h:234)",
	"accelerate/functions.gen.go: VS16Divide(result 0): VSInt16 -> [8]int16 (named type lost its identity)":                                                                                                                                                                   "neutral: alias spelling; accelerate declares type VSInt16 = [8]int16, and the header says vSInt16 (vecLib vBasicOps.h:234)",
	"appkit/animatable_property_container_protocol.gen.go: NSAnimatablePropertyContainerObject.Animator(result 0): objectivec.IObject -> objc.ID (named type lost its identity)":                                                                                              "neutral: appledocs 894686c399b preserve runtime type namespaces; both spellings untyped, same id via objc.Send; header: AppKit NSAnimation.h:112 - (instancetype)animator",
	"appkit/browser_delegate_protocol.gen.go: NSBrowserDelegateObject.BrowserValidateDropProposedRowColumnDropOperation(param 4): NSBrowserDropOperation -> *NSBrowserDropOperation (named type lost its identity)":                                                           "repair: header says (NSBrowserDropOperation *), an out-parameter (AppKit NSBrowser.h:407)",
	"appkit/cloud_sharing_service_delegate_protocol.gen.go: NSCloudSharingServiceDelegateObject.SharingServiceSourceWindowForShareItemsSharingContentScope(param 2): NSSharingContentScope -> *NSSharingContentScope (named type lost its identity)":                          "repair: header says (NSSharingContentScope *), an out-parameter (AppKit NSSharingService.h:175)",
	"appkit/collection_view_delegate_flow_layout_protocol.gen.go: NSCollectionViewDelegateFlowLayoutObject.CollectionViewValidateDropProposedIndexDropOperation(param 3): NSCollectionViewDropOperation -> *NSCollectionViewDropOperation (named type lost its identity)":     "repair: header says (NSCollectionViewDropOperation *), an out-parameter (AppKit NSCollectionView.h:537)",
	"appkit/collection_view_delegate_flow_layout_protocol.gen.go: NSCollectionViewDelegateFlowLayoutObject.CollectionViewValidateDropProposedIndexPathDropOperation(param 2): foundation.NSIndexPath -> *foundation.NSIndexPath (named type lost its identity)":               "repair: header says (NSIndexPath * _Nonnull * _Nonnull), an out-parameter (AppKit NSCollectionView.h:534)",
	"appkit/collection_view_delegate_flow_layout_protocol.gen.go: NSCollectionViewDelegateFlowLayoutObject.CollectionViewValidateDropProposedIndexPathDropOperation(param 3): NSCollectionViewDropOperation -> *NSCollectionViewDropOperation (named type lost its identity)": "repair: header says (NSCollectionViewDropOperation *), an out-parameter (AppKit NSCollectionView.h:534)",
	"appkit/collection_view_delegate_protocol.gen.go: NSCollectionViewDelegateObject.CollectionViewValidateDropProposedIndexDropOperation(param 3): NSCollectionViewDropOperation -> *NSCollectionViewDropOperation (named type lost its identity)":                           "repair: header says (NSCollectionViewDropOperation *), an out-parameter (AppKit NSCollectionView.h:537)",
	"appkit/collection_view_delegate_protocol.gen.go: NSCollectionViewDelegateObject.CollectionViewValidateDropProposedIndexPathDropOperation(param 2): foundation.NSIndexPath -> *foundation.NSIndexPath (named type lost its identity)":                                     "repair: header says (NSIndexPath * _Nonnull * _Nonnull), an out-parameter (AppKit NSCollectionView.h:534)",
	"appkit/collection_view_delegate_protocol.gen.go: NSCollectionViewDelegateObject.CollectionViewValidateDropProposedIndexPathDropOperation(param 3): NSCollectionViewDropOperation -> *NSCollectionViewDropOperation (named type lost its identity)":                       "repair: header says (NSCollectionViewDropOperation *), an out-parameter (AppKit NSCollectionView.h:534)",
	"appkit/date_picker_cell_delegate_protocol.gen.go: NSDatePickerCellDelegateObject.DatePickerCellValidateProposedDateValueTimeInterval(param 1): foundation.NSDate -> *foundation.NSDate (named type lost its identity)":                                                   "repair: header says (NSDate * _Nonnull *_Nonnull), an out-parameter (AppKit NSDatePickerCell.h:91)",
	"appkit/layout_manager_delegate_protocol.gen.go: NSLayoutManagerDelegateObject.LayoutManagerShouldGenerateGlyphsPropertiesCharacterIndexesFontForGlyphRange(param 2): NSGlyphProperty -> *NSGlyphProperty (named type lost its identity)":                                 "repair: header says (const NSGlyphProperty *), a C array (AppKit NSLayoutManager.h:391)",
	"appkit/ns_bitmap_image_rep.gen.go: NSBitmapImageRep.GetCompressionFactor(param 0): NSTIFFCompression -> *NSTIFFCompression (named type lost its identity)":                                                                                                               "repair: header says (nullable NSTIFFCompression *), an out-parameter (AppKit NSBitmapImageRep.h:104)",
	"appkit/ns_layout_manager.gen.go: NSLayoutManager.GetGlyphsInRangeGlyphsPropertiesCharacterIndexesBidiLevels(param 2): NSGlyphProperty -> *NSGlyphProperty (named type lost its identity)":                                                                                "repair: header says (nullable NSGlyphProperty *), an out-parameter (AppKit NSLayoutManager.h:203)",
	"appkit/ns_layout_manager.gen.go: NSLayoutManager.SetGlyphsPropertiesCharacterIndexesFontForGlyphRange(param 1): NSGlyphProperty -> *NSGlyphProperty (named type lost its identity)":                                                                                      "repair: header says (const NSGlyphProperty *), a C array (AppKit NSLayoutManager.h:180)",
	"appkit/ns_screen.gen.go: NSScreen.SupportedWindowDepths(result 0): NSWindowDepth -> *NSWindowDepth (named type lost its identity)":                                                                                                                                       "repair: header says @property (readonly) const NSWindowDepth *supportedWindowDepths, a 0-terminated array (AppKit NSScreen.h:39)",
	"appkit/sharing_service_delegate_protocol.gen.go: NSSharingServiceDelegateObject.SharingServiceSourceWindowForShareItemsSharingContentScope(param 2): NSSharingContentScope -> *NSSharingContentScope (named type lost its identity)":                                     "repair: header says (NSSharingContentScope *), an out-parameter (AppKit NSSharingService.h:175)",
	"applicationservices/types.gen.go: ATSUBackgroundData.BackgroundColor(result 0): ATSUBackgroundColor -> *ATSUBackgroundColor (named type lost its identity)":                                                                                                              "repair: header says union ATSUBackgroundData { ATSUBackgroundColor backgroundColor; ... } (ATSUI ATSUnicodeTypes.h:1125); the accessor returns a pointer into the union, so the member is writable",
	"audiotoolbox/types.gen.go: AURenderEvent.Head(result 0): AURenderEventHeader -> *AURenderEventHeader (named type lost its identity)":                                                                                                                                     "repair: header says union AURenderEvent { AURenderEventHeader head; ... } (AudioToolbox AUAudioUnitImplementation.h:177); the accessor returns a pointer into the union, so the member is writable",
	"audiotoolbox/types.gen.go: AURenderEvent.MIDI(result 0): AUMIDIEvent -> *AUMIDIEvent (named type lost its identity)":                                                                                                                                                     "repair: header says union AURenderEvent { AUMIDIEvent MIDI; ... } (AudioToolbox AUAudioUnitImplementation.h:177); the accessor returns a pointer into the union, so the member is writable",
	"audiotoolbox/types.gen.go: AURenderEvent.MIDIEventsList(result 0): AUMIDIEventList -> *AUMIDIEventList (named type lost its identity)":                                                                                                                                   "repair: header says union AURenderEvent { AUMIDIEventList MIDIEventsList; ... } (AudioToolbox AUAudioUnitImplementation.h:177); the accessor returns a pointer into the union, so the member is writable",
	"audiotoolbox/types.gen.go: AURenderEvent.Parameter(result 0): AUParameterEvent -> *AUParameterEvent (named type lost its identity)":                                                                                                                                      "repair: header says union AURenderEvent { AUParameterEvent parameter; ... } (AudioToolbox AUAudioUnitImplementation.h:177); the accessor returns a pointer into the union, so the member is writable",
	"avfoundation/av_asset_ios.gen.go: AVAsset.PreferredDisplayCriteria(result 0): objectivec.IObject -> objc.ID (named type lost its identity)":                                                                                                                              "neutral: appledocs 894686c399b preserve runtime type namespaces; both spellings untyped, same id via objc.Send; header: AVFoundation AVAsset.h:91 AVDisplayCriteria *preferredDisplayCriteria (API_UNAVAILABLE macos)",
	"avfoundation/av_capture_device_ios.gen.go: AVCaptureDevice.DynamicAspectRatio(result 0): objectivec.IObject -> objc.ID (named type lost its identity)":                                                                                                                   "neutral: appledocs 894686c399b preserve runtime type namespaces; both spellings untyped, same id via objc.Send; header: AVFoundation AVCaptureDevice.h:2723 AVCaptureAspectRatio dynamicAspectRatio (typedef NSString * NS_TYPED_ENUM, API_UNAVAILABLE macos)",
	"avfoundation/av_capture_device_ios.gen.go: AVCaptureDevice.SmartFramingMonitor(result 0): objectivec.IObject -> objc.ID (named type lost its identity)":                                                                                                                  "neutral: appledocs 894686c399b preserve runtime type namespaces; both spellings untyped, same id via objc.Send; header: AVFoundation AVCaptureDevice.h:2748 AVCaptureSmartFramingMonitor *smartFramingMonitor",
	"avfoundation/av_capture_device_ios.gen.go: AVCaptureDevice.SystemPressureState(result 0): objectivec.IObject -> objc.ID (named type lost its identity)":                                                                                                                  "neutral: appledocs 894686c399b preserve runtime type namespaces; both spellings untyped, same id via objc.Send; header: AVFoundation AVCaptureDevice.h:696 AVCaptureSystemPressureState *systemPressureState (API_UNAVAILABLE macos)",
	"avfoundation/av_capture_photo_ios.gen.go: AVCapturePhoto.BracketSettings(result 0): objectivec.IObject -> objc.ID (named type lost its identity)":                                                                                                                        "neutral: appledocs 894686c399b preserve runtime type namespaces; both spellings untyped, same id via objc.Send; header: AVFoundation AVCapturePhotoOutput.h:2266 AVCaptureBracketedStillImageSettings *bracketSettings (API_UNAVAILABLE macos)",
	"avfoundation/av_sample_buffer_video_renderer.gen.go: AVSampleBufferVideoRenderer.PresentationTimeExpectation(result 0): objectivec.IObject -> objc.ID (named type lost its identity)":                                                                                    "neutral: appledocs 894686c399b preserve runtime type namespaces; both spellings untyped, same id via objc.Send; header: no ObjC declaration in SDK 25F70; docs give only Swift var presentationTimeExpectation: AVSampleBufferVideoRenderer.PresentationTimeExpectation; class_getInstanceMethod finds no such selector on 25F70 (follow-up)",
	"avfoundation/av_sample_buffer_video_renderer.gen.go: AVSampleBufferVideoRenderer.SetPresentationTimeExpectation(param 0): objectivec.IObject -> objc.ID (named type lost its identity)":                                                                                  "neutral: appledocs 894686c399b preserve runtime type namespaces; both spellings untyped, same id via objc.Send; header: no ObjC declaration in SDK 25F70; docs give only Swift var presentationTimeExpectation: AVSampleBufferVideoRenderer.PresentationTimeExpectation; class_getInstanceMethod finds no such selector on 25F70 (follow-up)",
	"coredata/ns_persistent_cloud_kit_container.gen.go: NSPersistentCloudKitContainer.InitializeCloudKitSchemaWithOptionsError(result 0): NSPersistentCloudKitContainer -> bool (named type lost its identity)":                                                               "repair: header says (BOOL) (CoreData NSPersistentCloudKitContainer.h:63)",
	"coretext/types.gen.go: KerxFormatSpecificHeader.ControlPoint(result 0): KerxControlPointHeader -> *KerxControlPointHeader (named type lost its identity)":                                                                                                                "repair: header says union KerxFormatSpecificHeader { KerxControlPointHeader controlPoint; ... } (CoreText SFNTLayoutTypes.h:1634); the accessor returns a pointer into the union, so the member is writable",
	"coretext/types.gen.go: KerxFormatSpecificHeader.IndexArray(result 0): KerxIndexArrayHeader -> *KerxIndexArrayHeader (named type lost its identity)":                                                                                                                      "repair: header says union KerxFormatSpecificHeader { KerxIndexArrayHeader indexArray; ... } (CoreText SFNTLayoutTypes.h:1634); the accessor returns a pointer into the union, so the member is writable",
	"coretext/types.gen.go: KerxFormatSpecificHeader.OrderedList(result 0): KerxOrderedListHeader -> *KerxOrderedListHeader (named type lost its identity)":                                                                                                                   "repair: header says union KerxFormatSpecificHeader { KerxOrderedListHeader orderedList; ... } (CoreText SFNTLayoutTypes.h:1634); the accessor returns a pointer into the union, so the member is writable",
	"coretext/types.gen.go: KerxFormatSpecificHeader.SimpleArray(result 0): KerxSimpleArrayHeader -> *KerxSimpleArrayHeader (named type lost its identity)":                                                                                                                   "repair: header says union KerxFormatSpecificHeader { KerxSimpleArrayHeader simpleArray; ... } (CoreText SFNTLayoutTypes.h:1634); the accessor returns a pointer into the union, so the member is writable",
	"coretext/types.gen.go: KerxFormatSpecificHeader.StateTable(result 0): KerxStateHeader -> *KerxStateHeader (named type lost its identity)":                                                                                                                                "repair: header says union KerxFormatSpecificHeader { KerxStateHeader stateTable; ... } (CoreText SFNTLayoutTypes.h:1634); the accessor returns a pointer into the union, so the member is writable",
	"coretext/types.gen.go: MorxSpecificSubtable.Contextual(result 0): MorxContextualSubtable -> *MorxContextualSubtable (named type lost its identity)":                                                                                                                      "repair: header says union MorxSpecificSubtable { MorxContextualSubtable contextual; ... } (CoreText SFNTLayoutTypes.h:1165); the accessor returns a pointer into the union, so the member is writable",
	"coretext/types.gen.go: MorxSpecificSubtable.Insertion(result 0): MorxInsertionSubtable -> *MorxInsertionSubtable (named type lost its identity)":                                                                                                                         "repair: header says union MorxSpecificSubtable { MorxInsertionSubtable insertion; ... } (CoreText SFNTLayoutTypes.h:1165); the accessor returns a pointer into the union, so the member is writable",
	"coretext/types.gen.go: MorxSpecificSubtable.Ligature(result 0): MorxLigatureSubtable -> *MorxLigatureSubtable (named type lost its identity)":                                                                                                                            "repair: header says union MorxSpecificSubtable { MorxLigatureSubtable ligature; ... } (CoreText SFNTLayoutTypes.h:1165); the accessor returns a pointer into the union, so the member is writable",
	"coretext/types.gen.go: MorxSpecificSubtable.Rearrangement(result 0): MorxRearrangementSubtable -> *MorxRearrangementSubtable (named type lost its identity)":                                                                                                             "repair: header says union MorxSpecificSubtable { MorxRearrangementSubtable rearrangement; ... } (CoreText SFNTLayoutTypes.h:1165); the accessor returns a pointer into the union, so the member is writable",
	"coretext/types.gen.go: MorxSpecificSubtable.Swash(result 0): MortSwashSubtable -> *MortSwashSubtable (named type lost its identity)":                                                                                                                                     "repair: header says union MorxSpecificSubtable { MortSwashSubtable swash; ... } (CoreText SFNTLayoutTypes.h:1165); the accessor returns a pointer into the union, so the member is writable",
	"foundation/ns_bundle.gen.go: Bundle.ImageForResource(result 0): objectivec.IObject -> objc.ID (named type lost its identity)":                                                                                                                                            "neutral: appledocs 894686c399b preserve runtime type namespaces; both spellings untyped, same id via objc.Send; header: AppKit NSImage.h:269 - (nullable NSImage *)imageForResource:",
	"foundation/ns_energy_formatter.gen.go: EnergyFormatter.UnitStringFromJoulesUsedUnit(param 1): NSEnergyFormatterUnit -> *NSEnergyFormatterUnit (named type lost its identity)":                                                                                            "repair: header says (nullable NSEnergyFormatterUnit *), an out-parameter (Foundation NSEnergyFormatter.h:33)",
	"foundation/ns_file_manager.gen.go: FileManager.GetRelationshipOfDirectoryAtURLToItemAtURLError(param 0): NSURLRelationship -> *NSURLRelationship (named type lost its identity)":                                                                                         "repair: header says (NSURLRelationship *), an out-parameter (Foundation NSFileManager.h:131)",
	"foundation/ns_file_manager.gen.go: FileManager.GetRelationshipOfDirectoryInDomainToItemAtURLError(param 0): NSURLRelationship -> *NSURLRelationship (named type lost its identity)":                                                                                      "repair: header says (NSURLRelationship *), an out-parameter (Foundation NSFileManager.h:135)",
	"foundation/ns_file_wrapper.gen.go: FileWrapper.Icon(result 0): objectivec.IObject -> objc.ID (named type lost its identity)":                                                                                                                                             "neutral: appledocs 894686c399b preserve runtime type namespaces; both spellings untyped, same id via objc.Send; header: AppKit NSFileWrapperExtensions.h NSImage *icon",
	"foundation/ns_file_wrapper.gen.go: FileWrapper.SetIcon(param 0): objectivec.IObject -> objc.ID (named type lost its identity)":                                                                                                                                           "neutral: appledocs 894686c399b preserve runtime type namespaces; both spellings untyped, same id via objc.Send; header: AppKit NSFileWrapperExtensions.h NSImage *icon",
	"foundation/ns_index_path.gen.go: NSIndexPath.IndexPathByAddingIndex(result 0): objectivec.IObject -> objc.ID (named type lost its identity)":                                                                                                                             "neutral: appledocs 894686c399b preserve runtime type namespaces; both spellings untyped, same id via objc.Send; header: Foundation NSIndexPath.h:20 - (NSIndexPath *)indexPathByAddingIndex:",
	"foundation/ns_index_path.gen.go: NSIndexPath.IndexPathByRemovingLastIndex(result 0): objectivec.IObject -> objc.ID (named type lost its identity)":                                                                                                                       "neutral: appledocs 894686c399b preserve runtime type namespaces; both spellings untyped, same id via objc.Send; header: Foundation NSIndexPath.h:21 - (NSIndexPath *)indexPathByRemovingLastIndex",
	"foundation/ns_length_formatter.gen.go: LengthFormatter.UnitStringFromMetersUsedUnit(param 1): NSLengthFormatterUnit -> *NSLengthFormatterUnit (named type lost its identity)":                                                                                            "repair: header says (nullable NSLengthFormatterUnit *), an out-parameter (Foundation NSLengthFormatter.h:38)",
	"foundation/ns_mass_formatter.gen.go: MassFormatter.UnitStringFromKilogramsUsedUnit(param 1): NSMassFormatterUnit -> *NSMassFormatterUnit (named type lost its identity)":                                                                                                 "repair: header says (nullable NSMassFormatterUnit *), an out-parameter (Foundation NSMassFormatter.h:36)",
	"foundation/ns_property_list_serialization.gen.go: PropertyListSerializationClass.PropertyListWithDataOptionsFormatError(param 2): NSPropertyListFormat -> *NSPropertyListFormat (named type lost its identity)":                                                          "repair: header says (nullable NSPropertyListFormat *), an out-parameter (Foundation NSPropertyList.h:45)",
	"foundation/ns_property_list_serialization.gen.go: PropertyListSerializationClass.PropertyListWithStreamOptionsFormatError(param 2): NSPropertyListFormat -> *NSPropertyListFormat (named type lost its identity)":                                                        "repair: header says (nullable NSPropertyListFormat *), an out-parameter (Foundation NSPropertyList.h:50)",
	"localauthentication/la_environment.gen.go: LAEnvironment.State(result 0): objectivec.IObject -> objc.ID (named type lost its identity)":                                                                                                                                  "neutral: appledocs 894686c399b preserve runtime type namespaces; both spellings untyped, same id via objc.Send; header: LocalAuthentication LAEnvironment.h:33 LAEnvironmentState *state",
	"metalkit/mtk_mesh.gen.go: MTKMesh.VertexDescriptor(result 0): objectivec.IObject -> objc.ID (named type lost its identity)":                                                                                                                                              "neutral: appledocs 894686c399b preserve runtime type namespaces; both spellings untyped, same id via objc.Send; header: MetalKit MTKModel.h:229 MDLVertexDescriptor *vertexDescriptor",
	"metalperformanceshaders/cnn_batch_normalization_data_source_protocol.gen.go: MPSCNNBatchNormalizationDataSourceObject.CopyWithZoneDevice(result 0): objectivec.IObject -> objc.ID (named type lost its identity)":                                                        "neutral: appledocs 894686c399b preserve runtime type namespaces; both spellings untyped, same id via objc.Send; header: MPSNeuralNetwork MPSCNNBatchNormalization.h:276 - (nonnull instancetype)copyWithZone:device:",
	"metalperformanceshaders/cnn_convolution_data_source_protocol.gen.go: MPSCNNConvolutionDataSourceObject.CopyWithZoneDevice(result 0): objectivec.IObject -> objc.ID (named type lost its identity)":                                                                       "neutral: appledocs 894686c399b preserve runtime type namespaces; both spellings untyped, same id via objc.Send; header: MPSNeuralNetwork MPSCNNConvolution.h:825 - (nonnull instancetype)copyWithZone:device:",
	"metalperformanceshaders/cnn_group_normalization_data_source_protocol.gen.go: MPSCNNGroupNormalizationDataSourceObject.CopyWithZoneDevice(result 0): objectivec.IObject -> objc.ID (named type lost its identity)":                                                        "neutral: appledocs 894686c399b preserve runtime type namespaces; both spellings untyped, same id via objc.Send; header: MPSNeuralNetwork MPSCNNGroupNormalization.h:181 - (nonnull instancetype)copyWithZone:device:",
	"metalperformanceshaders/cnn_instance_normalization_data_source_protocol.gen.go: MPSCNNInstanceNormalizationDataSourceObject.CopyWithZoneDevice(result 0): objectivec.IObject -> objc.ID (named type lost its identity)":                                                  "neutral: appledocs 894686c399b preserve runtime type namespaces; both spellings untyped, same id via objc.Send; header: MPSNeuralNetwork MPSCNNInstanceNormalization.h:174 - (nonnull instancetype)copyWithZone:device:",
	"metalperformanceshaders/padding_protocol.gen.go: MPSNNPaddingObject.Inverse(result 0): objectivec.IObject -> objc.ID (named type lost its identity)":                                                                                                                     "neutral: appledocs 894686c399b preserve runtime type namespaces; both spellings untyped, same id via objc.Send; header: MPSNeuralNetwork MPSNeuralNetworkTypes.h:453 - (instancetype __nullable)inverse",
	"objectivec/object_protocol.gen.go: NSObjectObject.Retain(result 0): IObject -> objc.ID (named type lost its identity)":                                                                                                                                                   "neutral: appledocs 894686c399b preserve runtime type namespaces; both spellings untyped, same id via objc.Send; header: objc/NSObject.h - (instancetype)retain",
	"objectivec/object_protocol.gen.go: NSObjectObject.Self(result 0): IObject -> objc.ID (named type lost its identity)":                                                                                                                                                     "neutral: appledocs 894686c399b preserve runtime type namespaces; both spellings untyped, same id via objc.Send; header: objc/NSObject.h - (instancetype)self",
	"pdfkit/pdf_view_delegate_protocol.gen.go: PDFViewDelegateObject.PDFViewParentViewController(result 0): objectivec.IObject -> objc.ID (named type lost its identity)":                                                                                                     "neutral: appledocs 894686c399b preserve runtime type namespaces; both spellings untyped, same id via objc.Send; header: PDFKit PDFView.h:390 - (PDFKitPlatformViewController *)PDFViewParentViewController (PDFKitPlatform.h:47 #define NSViewController)",
	"webkit/ui_delegate_protocol.gen.go: WKUIDelegateObject.WebViewPreviewingViewControllerForElementDefaultActions(result 0): objectivec.IObject -> objc.ID (named type lost its identity)":                                                                                  "neutral: appledocs 894686c399b preserve runtime type namespaces; both spellings untyped, same id via objc.Send; header: WebKit WKUIDelegate.h:201 - (nullable UIViewController *)webView:previewingViewControllerForElement:defaultActions:",
	"webkit/wk_web_extension_action_ios.gen.go: WKWebExtensionAction.PopupViewController(result 0): objectivec.IObject -> objc.ID (named type lost its identity)":                                                                                                             "neutral: appledocs 894686c399b preserve runtime type namespaces; both spellings untyped, same id via objc.Send; header: WebKit WKWebExtensionAction.h:132 UIViewController *popupViewController",

	// The macOS 26 (v0.7.0) cold regeneration at appledocs 708bfd423d
	// (generation/macos26-arm64.json, SDK 26.5 build 25F70, target
	// arm64-apple-macosx26.0) produced the rows below.
	"applicationservices/types.gen.go: GDevice.GdCCXData(result 0): kernel.Pointer -> uintptr (named type lost its identity)":                                                                                                                                                                               "repair: QuickDraw Handle field is a raw address in packed storage, not Mach kernel.Pointer; now accessed safely via binary.NativeEndian.Uint64",
	"applicationservices/types.gen.go: GDevice.GdCCXMask(result 0): kernel.Pointer -> uintptr (named type lost its identity)":                                                                                                                                                                               "repair: QuickDraw Handle field is a raw address in packed storage, not Mach kernel.Pointer; now accessed safely via binary.NativeEndian.Uint64",
	"applicationservices/types.gen.go: GDevice.GdCompProc(result 0): kernel.Pointer -> uintptr (named type lost its identity)":                                                                                                                                                                              "repair: QuickDraw Handle field is a raw address in packed storage, not Mach kernel.Pointer; now accessed safely via binary.NativeEndian.Uint64",
	"applicationservices/types.gen.go: GDevice.GdExt(result 0): kernel.Pointer -> uintptr (named type lost its identity)":                                                                                                                                                                                   "repair: QuickDraw Handle field is a raw address in packed storage, not Mach kernel.Pointer; now accessed safely via binary.NativeEndian.Uint64",
	"applicationservices/types.gen.go: GDevice.GdITable(result 0): kernel.Pointer -> uintptr (named type lost its identity)":                                                                                                                                                                                "repair: QuickDraw Handle field is a raw address in packed storage, not Mach kernel.Pointer; now accessed safely via binary.NativeEndian.Uint64",
	"applicationservices/types.gen.go: GDevice.GdSearchProc(result 0): kernel.Pointer -> uintptr (named type lost its identity)":                                                                                                                                                                            "repair: QuickDraw Handle field is a raw address in packed storage, not Mach kernel.Pointer; now accessed safely via binary.NativeEndian.Uint64",
	"applicationservices/types.gen.go: GDevice.SetGdCCXData(param 0): kernel.Pointer -> uintptr (named type lost its identity)":                                                                                                                                                                             "repair: QuickDraw Handle field is a raw address in packed storage, not Mach kernel.Pointer; now written safely via binary.NativeEndian.PutUint64",
	"applicationservices/types.gen.go: GDevice.SetGdCCXMask(param 0): kernel.Pointer -> uintptr (named type lost its identity)":                                                                                                                                                                             "repair: QuickDraw Handle field is a raw address in packed storage, not Mach kernel.Pointer; now written safely via binary.NativeEndian.PutUint64",
	"applicationservices/types.gen.go: GDevice.SetGdCompProc(param 0): kernel.Pointer -> uintptr (named type lost its identity)":                                                                                                                                                                            "repair: QuickDraw Handle field is a raw address in packed storage, not Mach kernel.Pointer; now written safely via binary.NativeEndian.PutUint64",
	"applicationservices/types.gen.go: GDevice.SetGdExt(param 0): kernel.Pointer -> uintptr (named type lost its identity)":                                                                                                                                                                                 "repair: QuickDraw Handle field is a raw address in packed storage, not Mach kernel.Pointer; now written safely via binary.NativeEndian.PutUint64",
	"applicationservices/types.gen.go: GDevice.SetGdITable(param 0): kernel.Pointer -> uintptr (named type lost its identity)":                                                                                                                                                                              "repair: QuickDraw Handle field is a raw address in packed storage, not Mach kernel.Pointer; now written safely via binary.NativeEndian.PutUint64",
	"applicationservices/types.gen.go: GDevice.SetGdSearchProc(param 0): kernel.Pointer -> uintptr (named type lost its identity)":                                                                                                                                                                          "repair: QuickDraw Handle field is a raw address in packed storage, not Mach kernel.Pointer; now written safely via binary.NativeEndian.PutUint64",
	"applicationservices/types.gen.go: PixPat.PatData(result 0): kernel.Pointer -> uintptr (named type lost its identity)":                                                                                                                                                                                  "repair: QuickDraw Handle field is a raw address in packed storage, not Mach kernel.Pointer; now accessed safely via binary.NativeEndian.Uint64",
	"applicationservices/types.gen.go: PixPat.PatXData(result 0): kernel.Pointer -> uintptr (named type lost its identity)":                                                                                                                                                                                 "repair: QuickDraw Handle field is a raw address in packed storage, not Mach kernel.Pointer; now accessed safely via binary.NativeEndian.Uint64",
	"applicationservices/types.gen.go: PixPat.PatXMap(result 0): kernel.Pointer -> uintptr (named type lost its identity)":                                                                                                                                                                                  "repair: QuickDraw Handle field is a raw address in packed storage, not Mach kernel.Pointer; now accessed safely via binary.NativeEndian.Uint64",
	"applicationservices/types.gen.go: PixPat.SetPatData(param 0): kernel.Pointer -> uintptr (named type lost its identity)":                                                                                                                                                                                "repair: QuickDraw Handle field is a raw address in packed storage, not Mach kernel.Pointer; now written safely via binary.NativeEndian.PutUint64",
	"applicationservices/types.gen.go: PixPat.SetPatXData(param 0): kernel.Pointer -> uintptr (named type lost its identity)":                                                                                                                                                                               "repair: QuickDraw Handle field is a raw address in packed storage, not Mach kernel.Pointer; now written safely via binary.NativeEndian.PutUint64",
	"applicationservices/types.gen.go: PixPat.SetPatXMap(param 0): kernel.Pointer -> uintptr (named type lost its identity)":                                                                                                                                                                                "repair: QuickDraw Handle field is a raw address in packed storage, not Mach kernel.Pointer; now written safely via binary.NativeEndian.PutUint64",
	"audiotoolbox/au_audio_unit.gen.go: AUAudioUnitClass.InstantiateWithComponentDescriptionOptions(result 0): AudioComponentInstance -> *AUAudioUnit (named type lost its identity)":                                                                                                                       "repair: +[AUAudioUnit instantiateWithComponentDescription:options:completionHandler:] delivers (AUAudioUnit *, NSError *), not AudioComponentInstance",
	"iousbhost/iousb_host_device.gen.go: IOUSBHostDevice.ConfigurationDescriptor(result 0): objectivec.IObject -> *kernel.IOUSBConfigurationDescriptor (named type lost its identity)":                                                                                                                      "repair: returns typed *kernel.IOUSBConfigurationDescriptor instead of untyped objectivec.IObject",
	"iousbhost/iousb_host_interface.gen.go: IOUSBHostInterface.ConfigurationDescriptor(result 0): objectivec.IObject -> *kernel.IOUSBConfigurationDescriptor (named type lost its identity)":                                                                                                                "repair: returns typed *kernel.IOUSBConfigurationDescriptor instead of untyped objectivec.IObject",
	"iousbhost/iousb_host_interface.gen.go: IOUSBHostInterface.InterfaceDescriptor(result 0): objectivec.IObject -> *kernel.IOUSBInterfaceDescriptor (named type lost its identity)":                                                                                                                        "repair: returns typed *kernel.IOUSBInterfaceDescriptor instead of untyped objectivec.IObject",
	"iousbhost/iousb_host_object.gen.go: IOUSBHostObject.CapabilityDescriptors(result 0): objectivec.IObject -> *kernel.IOUSBBOSDescriptor (named type lost its identity)":                                                                                                                                  "repair: returns typed *kernel.IOUSBBOSDescriptor instead of untyped objectivec.IObject",
	"iousbhost/iousb_host_object.gen.go: IOUSBHostObject.ConfigurationDescriptorWithConfigurationValueError(result 0): objectivec.IObject -> *kernel.IOUSBConfigurationDescriptor (named type lost its identity)":                                                                                           "repair: returns typed *kernel.IOUSBConfigurationDescriptor instead of untyped objectivec.IObject",
	"iousbhost/iousb_host_object.gen.go: IOUSBHostObject.ConfigurationDescriptorWithIndexError(result 0): objectivec.IObject -> *kernel.IOUSBConfigurationDescriptor (named type lost its identity)":                                                                                                        "repair: returns typed *kernel.IOUSBConfigurationDescriptor instead of untyped objectivec.IObject",
	"iousbhost/iousb_host_object.gen.go: IOUSBHostObject.DeviceDescriptor(result 0): objectivec.IObject -> *kernel.IOUSBDeviceDescriptor (named type lost its identity)":                                                                                                                                    "repair: returns typed *kernel.IOUSBDeviceDescriptor instead of untyped objectivec.IObject",
	"private/espresso/ane_compiler_analytics.gen.go: ANECompilerAnalytics.DataInfoAt(result 0): appleneuralengine.AnalyticsData -> *AnalyticsData (named type lost its identity)":                                                                                                                           "correction, not degradation: runtime encoding returns a pointer to the local espresso Analytics* struct (replaces prior cross-package appleneuralengine pointer entry)",
	"private/espresso/ane_compiler_analytics.gen.go: ANECompilerAnalytics.GroupInfoAt(result 0): appleneuralengine.AnalyticsGroupInfo -> *AnalyticsGroupInfo (named type lost its identity)":                                                                                                                "correction, not degradation: runtime encoding returns a pointer to the local espresso Analytics* struct (replaces prior cross-package appleneuralengine pointer entry)",
	"private/espresso/ane_compiler_analytics.gen.go: ANECompilerAnalytics.LayerInfoAt(result 0): appleneuralengine.AnalyticsLayerInfo -> *AnalyticsLayerInfo (named type lost its identity)":                                                                                                                "correction, not degradation: runtime encoding returns a pointer to the local espresso Analytics* struct (replaces prior cross-package appleneuralengine pointer entry)",
	"private/espresso/ane_compiler_analytics.gen.go: ANECompilerAnalytics.ProcedureInfoAt(result 0): appleneuralengine.AnalyticsProcedureInfo -> *AnalyticsProcedureInfo (named type lost its identity)":                                                                                                    "correction, not degradation: runtime encoding returns a pointer to the local espresso Analytics* struct (replaces prior cross-package appleneuralengine pointer entry)",
	"private/espresso/ane_compiler_analytics.gen.go: ANECompilerAnalytics.TaskInfoAt(result 0): appleneuralengine.AnalyticsTaskInfo -> *AnalyticsTaskInfo (named type lost its identity)":                                                                                                                   "correction, not degradation: runtime encoding returns a pointer to the local espresso Analytics* struct (replaces prior cross-package appleneuralengine pointer entry)",
	"accelerate/types.gen.go: BNNSFilterParameters.Alloc_memory: BNNSAlloc -> uintptr (named type lost its identity)":                                                                                                                                                                                       "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"accelerate/types.gen.go: BNNSFilterParameters.Free_memory: BNNSFree -> uintptr (named type lost its identity)":                                                                                                                                                                                         "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"accelerate/types.gen.go: Quadrature_integrate_function.Fun: Quadrature_function_array -> uintptr (named type lost its identity)":                                                                                                                                                                       "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"appkit/ns_gradient.gen.go: NSGradient.GetColorLocationAtIndex(param 0): INSColor -> *objc.ID (named type lost its identity)":                                                                                                                                                                           "correction, not degradation: ObjC ^@ object out-parameter rendered as writable *objc.ID pointer (appledocs isObjCObjectOutParam)",
	"appkit/ns_spell_checker.gen.go: NSSpellChecker.CheckStringRangeTypesOptionsInSpellDocumentWithTagOrthographyWordCount(param 5): foundation.NSOrthography -> *objc.ID (named type lost its identity)":                                                                                                   "correction, not degradation: ObjC ^@ object out-parameter rendered as writable *objc.ID pointer (appledocs isObjCObjectOutParam)",
	"audiotoolbox/types.gen.go: AUInputSamplesInOutputCallbackStruct.InputToOutputCallback: AUInputSamplesInOutputCallback -> uintptr (named type lost its identity)":                                                                                                                                       "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"audiotoolbox/types.gen.go: AUMIDIOutputCallbackStruct.MidiOutputCallback: AUMIDIOutputCallback -> uintptr (named type lost its identity)":                                                                                                                                                              "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"audiotoolbox/types.gen.go: AURenderCallbackStruct.InputProc: AURenderCallback -> uintptr (named type lost its identity)":                                                                                                                                                                               "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"audiotoolbox/types.gen.go: AudioFileFDFTable.MCountUserDataFDF: CountUserDataFDF -> uintptr (named type lost its identity)":                                                                                                                                                                            "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"audiotoolbox/types.gen.go: AudioFileFDFTable.MGetPropertyFDF: GetPropertyFDF -> uintptr (named type lost its identity)":                                                                                                                                                                                "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"audiotoolbox/types.gen.go: AudioFileFDFTable.MGetPropertyInfoFDF: GetPropertyInfoFDF -> uintptr (named type lost its identity)":                                                                                                                                                                        "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"audiotoolbox/types.gen.go: AudioFileFDFTable.MGetUserDataFDF: GetUserDataFDF -> uintptr (named type lost its identity)":                                                                                                                                                                                "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"audiotoolbox/types.gen.go: AudioFileFDFTable.MGetUserDataSizeFDF: GetUserDataSizeFDF -> uintptr (named type lost its identity)":                                                                                                                                                                        "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"audiotoolbox/types.gen.go: AudioFileFDFTable.MReadBytesFDF: ReadBytesFDF -> uintptr (named type lost its identity)":                                                                                                                                                                                    "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"audiotoolbox/types.gen.go: AudioFileFDFTable.MReadPacketsFDF: ReadPacketsFDF -> uintptr (named type lost its identity)":                                                                                                                                                                                "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"audiotoolbox/types.gen.go: AudioFileFDFTable.MSetPropertyFDF: SetPropertyFDF -> uintptr (named type lost its identity)":                                                                                                                                                                                "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"audiotoolbox/types.gen.go: AudioFileFDFTable.MSetUserDataFDF: SetUserDataFDF -> uintptr (named type lost its identity)":                                                                                                                                                                                "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"audiotoolbox/types.gen.go: AudioFileFDFTable.MWriteBytesFDF: WriteBytesFDF -> uintptr (named type lost its identity)":                                                                                                                                                                                  "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"audiotoolbox/types.gen.go: AudioFileFDFTable.MWritePacketsFDF: WritePacketsFDF -> uintptr (named type lost its identity)":                                                                                                                                                                              "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"audiotoolbox/types.gen.go: AudioFileFDFTableExtended.MCountUserDataFDF: CountUserDataFDF -> uintptr (named type lost its identity)":                                                                                                                                                                    "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"audiotoolbox/types.gen.go: AudioFileFDFTableExtended.MGetPropertyFDF: GetPropertyFDF -> uintptr (named type lost its identity)":                                                                                                                                                                        "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"audiotoolbox/types.gen.go: AudioFileFDFTableExtended.MGetPropertyInfoFDF: GetPropertyInfoFDF -> uintptr (named type lost its identity)":                                                                                                                                                                "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"audiotoolbox/types.gen.go: AudioFileFDFTableExtended.MGetUserDataFDF: GetUserDataFDF -> uintptr (named type lost its identity)":                                                                                                                                                                        "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"audiotoolbox/types.gen.go: AudioFileFDFTableExtended.MGetUserDataSizeFDF: GetUserDataSizeFDF -> uintptr (named type lost its identity)":                                                                                                                                                                "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"audiotoolbox/types.gen.go: AudioFileFDFTableExtended.MReadBytesFDF: ReadBytesFDF -> uintptr (named type lost its identity)":                                                                                                                                                                            "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"audiotoolbox/types.gen.go: AudioFileFDFTableExtended.MReadPacketDataFDF: ReadPacketDataFDF -> uintptr (named type lost its identity)":                                                                                                                                                                  "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"audiotoolbox/types.gen.go: AudioFileFDFTableExtended.MReadPacketsFDF: ReadPacketsFDF -> uintptr (named type lost its identity)":                                                                                                                                                                        "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"audiotoolbox/types.gen.go: AudioFileFDFTableExtended.MSetPropertyFDF: SetPropertyFDF -> uintptr (named type lost its identity)":                                                                                                                                                                        "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"audiotoolbox/types.gen.go: AudioFileFDFTableExtended.MSetUserDataFDF: SetUserDataFDF -> uintptr (named type lost its identity)":                                                                                                                                                                        "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"audiotoolbox/types.gen.go: AudioFileFDFTableExtended.MWriteBytesFDF: WriteBytesFDF -> uintptr (named type lost its identity)":                                                                                                                                                                          "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"audiotoolbox/types.gen.go: AudioFileFDFTableExtended.MWritePacketsFDF: WritePacketsFDF -> uintptr (named type lost its identity)":                                                                                                                                                                      "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"audiotoolbox/types.gen.go: HostCallbackInfo.BeatAndTempoProc: HostCallback_GetBeatAndTempo -> uintptr (named type lost its identity)":                                                                                                                                                                  "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"audiotoolbox/types.gen.go: HostCallbackInfo.MusicalTimeLocationProc: HostCallback_GetMusicalTimeLocation -> uintptr (named type lost its identity)":                                                                                                                                                    "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"audiotoolbox/types.gen.go: HostCallbackInfo.TransportStateProc2: HostCallback_GetTransportState2 -> uintptr (named type lost its identity)":                                                                                                                                                            "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"audiotoolbox/types.gen.go: HostCallbackInfo.TransportStateProc: HostCallback_GetTransportState -> uintptr (named type lost its identity)":                                                                                                                                                              "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"audiotoolbox/types.gen.go: ScheduledAudioFileRegion.MCompletionProc: ScheduledAudioFileRegionCompletionProc -> uintptr (named type lost its identity)":                                                                                                                                                 "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"audiotoolbox/types.gen.go: ScheduledAudioSlice.MCompletionProc: ScheduledAudioSliceCompletionProc -> uintptr (named type lost its identity)":                                                                                                                                                           "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"avfaudio/av_audio_converter.gen.go: AVAudioConverter.ConvertToBufferErrorWithInputFromBlock(param 1): foundation.NSError -> *objc.ID (named type lost its identity)":                                                                                                                                   "correction, not degradation: ObjC ^@ object out-parameter rendered as writable *objc.ID pointer (appledocs isObjCObjectOutParam)",
	"coreaudio/types.gen.go: AudioDriverPlugInHostInfo.MDevicePropertyChangedProc: AudioDriverPlugInDevicePropertyChangedProc -> uintptr (named type lost its identity)":                                                                                                                                    "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"coreaudio/types.gen.go: AudioDriverPlugInHostInfo.MStreamPropertyChangedProc: AudioDriverPlugInStreamPropertyChangedProc -> uintptr (named type lost its identity)":                                                                                                                                    "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"corefoundation/types.gen.go: CFAllocatorContext.Allocate: CFAllocatorAllocateCallBack -> uintptr (named type lost its identity)":                                                                                                                                                                       "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"corefoundation/types.gen.go: CFAllocatorContext.CopyDescription: CFAllocatorCopyDescriptionCallBack -> uintptr (named type lost its identity)":                                                                                                                                                         "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"corefoundation/types.gen.go: CFAllocatorContext.Deallocate: CFAllocatorDeallocateCallBack -> uintptr (named type lost its identity)":                                                                                                                                                                   "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"corefoundation/types.gen.go: CFAllocatorContext.PreferredSize: CFAllocatorPreferredSizeCallBack -> uintptr (named type lost its identity)":                                                                                                                                                             "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"corefoundation/types.gen.go: CFAllocatorContext.Reallocate: CFAllocatorReallocateCallBack -> uintptr (named type lost its identity)":                                                                                                                                                                   "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"corefoundation/types.gen.go: CFAllocatorContext.Release: CFAllocatorReleaseCallBack -> uintptr (named type lost its identity)":                                                                                                                                                                         "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"corefoundation/types.gen.go: CFAllocatorContext.Retain: CFAllocatorRetainCallBack -> uintptr (named type lost its identity)":                                                                                                                                                                           "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"corefoundation/types.gen.go: CFArrayCallBacks.CopyDescription: CFArrayCopyDescriptionCallBack -> uintptr (named type lost its identity)":                                                                                                                                                               "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"corefoundation/types.gen.go: CFArrayCallBacks.Equal: CFArrayEqualCallBack -> uintptr (named type lost its identity)":                                                                                                                                                                                   "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"corefoundation/types.gen.go: CFArrayCallBacks.Release: CFArrayReleaseCallBack -> uintptr (named type lost its identity)":                                                                                                                                                                               "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"corefoundation/types.gen.go: CFArrayCallBacks.Retain: CFArrayRetainCallBack -> uintptr (named type lost its identity)":                                                                                                                                                                                 "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"corefoundation/types.gen.go: CFBagCallBacks.CopyDescription: CFBagCopyDescriptionCallBack -> uintptr (named type lost its identity)":                                                                                                                                                                   "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"corefoundation/types.gen.go: CFBagCallBacks.Equal: CFBagEqualCallBack -> uintptr (named type lost its identity)":                                                                                                                                                                                       "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"corefoundation/types.gen.go: CFBagCallBacks.Hash: CFBagHashCallBack -> uintptr (named type lost its identity)":                                                                                                                                                                                         "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"corefoundation/types.gen.go: CFBagCallBacks.Release: CFBagReleaseCallBack -> uintptr (named type lost its identity)":                                                                                                                                                                                   "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"corefoundation/types.gen.go: CFBagCallBacks.Retain: CFBagRetainCallBack -> uintptr (named type lost its identity)":                                                                                                                                                                                     "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"corefoundation/types.gen.go: CFDictionaryKeyCallBacks.CopyDescription: CFDictionaryCopyDescriptionCallBack -> uintptr (named type lost its identity)":                                                                                                                                                  "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"corefoundation/types.gen.go: CFDictionaryKeyCallBacks.Equal: CFDictionaryEqualCallBack -> uintptr (named type lost its identity)":                                                                                                                                                                      "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"corefoundation/types.gen.go: CFDictionaryKeyCallBacks.Hash: CFDictionaryHashCallBack -> uintptr (named type lost its identity)":                                                                                                                                                                        "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"corefoundation/types.gen.go: CFDictionaryKeyCallBacks.Release: CFDictionaryReleaseCallBack -> uintptr (named type lost its identity)":                                                                                                                                                                  "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"corefoundation/types.gen.go: CFDictionaryKeyCallBacks.Retain: CFDictionaryRetainCallBack -> uintptr (named type lost its identity)":                                                                                                                                                                    "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"corefoundation/types.gen.go: CFDictionaryValueCallBacks.CopyDescription: CFDictionaryCopyDescriptionCallBack -> uintptr (named type lost its identity)":                                                                                                                                                "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"corefoundation/types.gen.go: CFDictionaryValueCallBacks.Equal: CFDictionaryEqualCallBack -> uintptr (named type lost its identity)":                                                                                                                                                                    "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"corefoundation/types.gen.go: CFDictionaryValueCallBacks.Release: CFDictionaryReleaseCallBack -> uintptr (named type lost its identity)":                                                                                                                                                                "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"corefoundation/types.gen.go: CFDictionaryValueCallBacks.Retain: CFDictionaryRetainCallBack -> uintptr (named type lost its identity)":                                                                                                                                                                  "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"corefoundation/types.gen.go: CFSetCallBacks.CopyDescription: CFSetCopyDescriptionCallBack -> uintptr (named type lost its identity)":                                                                                                                                                                   "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"corefoundation/types.gen.go: CFSetCallBacks.Equal: CFSetEqualCallBack -> uintptr (named type lost its identity)":                                                                                                                                                                                       "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"corefoundation/types.gen.go: CFSetCallBacks.Hash: CFSetHashCallBack -> uintptr (named type lost its identity)":                                                                                                                                                                                         "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"corefoundation/types.gen.go: CFSetCallBacks.Release: CFSetReleaseCallBack -> uintptr (named type lost its identity)":                                                                                                                                                                                   "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"corefoundation/types.gen.go: CFSetCallBacks.Retain: CFSetRetainCallBack -> uintptr (named type lost its identity)":                                                                                                                                                                                     "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"corefoundation/types.gen.go: CFTreeContext.CopyDescription: CFTreeCopyDescriptionCallBack -> uintptr (named type lost its identity)":                                                                                                                                                                   "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"corefoundation/types.gen.go: CFTreeContext.Release: CFTreeReleaseCallBack -> uintptr (named type lost its identity)":                                                                                                                                                                                   "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"corefoundation/types.gen.go: CFTreeContext.Retain: CFTreeRetainCallBack -> uintptr (named type lost its identity)":                                                                                                                                                                                     "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"corefoundation/types.gen.go: CFXMLParserCallBacks.AddChild: CFXMLParserAddChildCallBack -> uintptr (named type lost its identity)":                                                                                                                                                                     "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"corefoundation/types.gen.go: CFXMLParserCallBacks.CreateXMLStructure: CFXMLParserCreateXMLStructureCallBack -> uintptr (named type lost its identity)":                                                                                                                                                 "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"corefoundation/types.gen.go: CFXMLParserCallBacks.EndXMLStructure: CFXMLParserEndXMLStructureCallBack -> uintptr (named type lost its identity)":                                                                                                                                                       "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"corefoundation/types.gen.go: CFXMLParserCallBacks.HandleError: CFXMLParserHandleErrorCallBack -> uintptr (named type lost its identity)":                                                                                                                                                               "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"corefoundation/types.gen.go: CFXMLParserCallBacks.ResolveExternalEntity: CFXMLParserResolveExternalEntityCallBack -> uintptr (named type lost its identity)":                                                                                                                                           "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"corefoundation/types.gen.go: CFXMLParserContext.CopyDescription: CFXMLParserCopyDescriptionCallBack -> uintptr (named type lost its identity)":                                                                                                                                                         "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"corefoundation/types.gen.go: CFXMLParserContext.Release: CFXMLParserReleaseCallBack -> uintptr (named type lost its identity)":                                                                                                                                                                         "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"corefoundation/types.gen.go: CFXMLParserContext.Retain: CFXMLParserRetainCallBack -> uintptr (named type lost its identity)":                                                                                                                                                                           "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"coregraphics/types.gen.go: CGDataConsumerCallbacks.PutBytes: CGDataConsumerPutBytesCallback -> uintptr (named type lost its identity)":                                                                                                                                                                 "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"coregraphics/types.gen.go: CGDataConsumerCallbacks.ReleaseConsumer: CGDataConsumerReleaseInfoCallback -> uintptr (named type lost its identity)":                                                                                                                                                       "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"coregraphics/types.gen.go: CGDataProviderDirectCallbacks.GetBytePointer: CGDataProviderGetBytePointerCallback -> uintptr (named type lost its identity)":                                                                                                                                               "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"coregraphics/types.gen.go: CGDataProviderDirectCallbacks.GetBytesAtPosition: CGDataProviderGetBytesAtPositionCallback -> uintptr (named type lost its identity)":                                                                                                                                       "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"coregraphics/types.gen.go: CGDataProviderDirectCallbacks.ReleaseBytePointer: CGDataProviderReleaseBytePointerCallback -> uintptr (named type lost its identity)":                                                                                                                                       "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"coregraphics/types.gen.go: CGDataProviderDirectCallbacks.ReleaseInfo: CGDataProviderReleaseInfoCallback -> uintptr (named type lost its identity)":                                                                                                                                                     "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"coregraphics/types.gen.go: CGDataProviderSequentialCallbacks.GetBytes: CGDataProviderGetBytesCallback -> uintptr (named type lost its identity)":                                                                                                                                                       "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"coregraphics/types.gen.go: CGDataProviderSequentialCallbacks.ReleaseInfo: CGDataProviderReleaseInfoCallback -> uintptr (named type lost its identity)":                                                                                                                                                 "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"coregraphics/types.gen.go: CGDataProviderSequentialCallbacks.Rewind: CGDataProviderRewindCallback -> uintptr (named type lost its identity)":                                                                                                                                                           "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"coregraphics/types.gen.go: CGDataProviderSequentialCallbacks.SkipForward: CGDataProviderSkipForwardCallback -> uintptr (named type lost its identity)":                                                                                                                                                 "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"coregraphics/types.gen.go: CGFunctionCallbacks.Evaluate: CGFunctionEvaluateCallback -> uintptr (named type lost its identity)":                                                                                                                                                                         "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"coregraphics/types.gen.go: CGFunctionCallbacks.ReleaseInfo: CGFunctionReleaseInfoCallback -> uintptr (named type lost its identity)":                                                                                                                                                                   "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"coregraphics/types.gen.go: CGPSConverterCallbacks.BeginDocument: CGPSConverterBeginDocumentCallback -> uintptr (named type lost its identity)":                                                                                                                                                         "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"coregraphics/types.gen.go: CGPSConverterCallbacks.BeginPage: CGPSConverterBeginPageCallback -> uintptr (named type lost its identity)":                                                                                                                                                                 "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"coregraphics/types.gen.go: CGPSConverterCallbacks.EndDocument: CGPSConverterEndDocumentCallback -> uintptr (named type lost its identity)":                                                                                                                                                             "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"coregraphics/types.gen.go: CGPSConverterCallbacks.EndPage: CGPSConverterEndPageCallback -> uintptr (named type lost its identity)":                                                                                                                                                                     "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"coregraphics/types.gen.go: CGPSConverterCallbacks.NoteMessage: CGPSConverterMessageCallback -> uintptr (named type lost its identity)":                                                                                                                                                                 "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"coregraphics/types.gen.go: CGPSConverterCallbacks.NoteProgress: CGPSConverterProgressCallback -> uintptr (named type lost its identity)":                                                                                                                                                               "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"coregraphics/types.gen.go: CGPSConverterCallbacks.ReleaseInfo: CGPSConverterReleaseInfoCallback -> uintptr (named type lost its identity)":                                                                                                                                                             "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"coregraphics/types.gen.go: CGPatternCallbacks.DrawPattern: CGPatternDrawPatternCallback -> uintptr (named type lost its identity)":                                                                                                                                                                     "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"coregraphics/types.gen.go: CGPatternCallbacks.ReleaseInfo: CGPatternReleaseInfoCallback -> uintptr (named type lost its identity)":                                                                                                                                                                     "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"coremidi/types.gen.go: MIDISysexSendRequest.CompletionProc: MIDICompletionProc -> uintptr (named type lost its identity)":                                                                                                                                                                              "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"coremidi/types.gen.go: MIDISysexSendRequestUMP.CompletionProc: MIDICompletionProcUMP -> uintptr (named type lost its identity)":                                                                                                                                                                        "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"coretext/types.gen.go: CTRunDelegateCallbacks.Dealloc: CTRunDelegateDeallocateCallback -> uintptr (named type lost its identity)":                                                                                                                                                                      "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"coretext/types.gen.go: CTRunDelegateCallbacks.GetAscent: CTRunDelegateGetAscentCallback -> uintptr (named type lost its identity)":                                                                                                                                                                     "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"coretext/types.gen.go: CTRunDelegateCallbacks.GetDescent: CTRunDelegateGetDescentCallback -> uintptr (named type lost its identity)":                                                                                                                                                                   "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"coretext/types.gen.go: CTRunDelegateCallbacks.GetWidth: CTRunDelegateGetWidthCallback -> uintptr (named type lost its identity)":                                                                                                                                                                       "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"corevideo/types.gen.go: CVFillExtendedPixelsCallBackData.FillCallBack: CVFillExtendedPixelsCallBack -> uintptr (named type lost its identity)":                                                                                                                                                         "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"foundation/ns_calendar.gen.go: NSCalendar.NextWeekendStartDateIntervalOptionsAfterDate(param 0): INSDate -> *objc.ID (named type lost its identity)":                                                                                                                                                   "correction, not degradation: ObjC ^@ object out-parameter rendered as writable *objc.ID pointer (appledocs isObjCObjectOutParam)",
	"foundation/ns_calendar.gen.go: NSCalendar.RangeOfUnitStartDateIntervalForDate(param 1): INSDate -> *objc.ID (named type lost its identity)":                                                                                                                                                            "correction, not degradation: ObjC ^@ object out-parameter rendered as writable *objc.ID pointer (appledocs isObjCObjectOutParam)",
	"foundation/ns_calendar.gen.go: NSCalendar.RangeOfWeekendStartDateIntervalContainingDate(param 0): INSDate -> *objc.ID (named type lost its identity)":                                                                                                                                                  "correction, not degradation: ObjC ^@ object out-parameter rendered as writable *objc.ID pointer (appledocs isObjCObjectOutParam)",
	"foundation/ns_file_coordinator.gen.go: NSFileCoordinator.CoordinateReadingItemAtURLOptionsErrorByAccessor(param 2): INSError -> *objc.ID (named type lost its identity)":                                                                                                                               "correction, not degradation: ObjC ^@ object out-parameter rendered as writable *objc.ID pointer (appledocs isObjCObjectOutParam)",
	"foundation/ns_file_coordinator.gen.go: NSFileCoordinator.CoordinateReadingItemAtURLOptionsErrorByAccessorSync(param 3): INSError -> *objc.ID (named type lost its identity)":                                                                                                                           "correction, not degradation: ObjC ^@ object out-parameter rendered as writable *objc.ID pointer (appledocs isObjCObjectOutParam)",
	"foundation/ns_file_coordinator.gen.go: NSFileCoordinator.CoordinateReadingItemAtURLOptionsWritingItemAtURLOptionsErrorByAccessor(param 4): INSError -> *objc.ID (named type lost its identity)":                                                                                                        "correction, not degradation: ObjC ^@ object out-parameter rendered as writable *objc.ID pointer (appledocs isObjCObjectOutParam)",
	"foundation/ns_file_coordinator.gen.go: NSFileCoordinator.CoordinateWritingItemAtURLOptionsErrorByAccessor(param 2): INSError -> *objc.ID (named type lost its identity)":                                                                                                                               "correction, not degradation: ObjC ^@ object out-parameter rendered as writable *objc.ID pointer (appledocs isObjCObjectOutParam)",
	"foundation/ns_file_coordinator.gen.go: NSFileCoordinator.CoordinateWritingItemAtURLOptionsErrorByAccessorSync(param 3): INSError -> *objc.ID (named type lost its identity)":                                                                                                                           "correction, not degradation: ObjC ^@ object out-parameter rendered as writable *objc.ID pointer (appledocs isObjCObjectOutParam)",
	"foundation/ns_file_coordinator.gen.go: NSFileCoordinator.CoordinateWritingItemAtURLOptionsWritingItemAtURLOptionsErrorByAccessor(param 4): INSError -> *objc.ID (named type lost its identity)":                                                                                                        "correction, not degradation: ObjC ^@ object out-parameter rendered as writable *objc.ID pointer (appledocs isObjCObjectOutParam)",
	"foundation/ns_file_coordinator.gen.go: NSFileCoordinator.PrepareForReadingItemsAtURLsOptionsWritingItemsAtURLsOptionsErrorByAccessor(param 4): INSError -> *objc.ID (named type lost its identity)":                                                                                                    "correction, not degradation: ObjC ^@ object out-parameter rendered as writable *objc.ID pointer (appledocs isObjCObjectOutParam)",
	"foundation/ns_file_manager.gen.go: FileManager.ReplaceItemAtURLWithItemAtURLBackupItemNameOptionsResultingItemURLError(param 4): INSURL -> *objc.ID (named type lost its identity)":                                                                                                                    "correction, not degradation: ObjC ^@ object out-parameter rendered as writable *objc.ID pointer (appledocs isObjCObjectOutParam)",
	"foundation/ns_file_manager.gen.go: FileManager.TrashItemAtURLResultingItemURLError(param 1): INSURL -> *objc.ID (named type lost its identity)":                                                                                                                                                        "correction, not degradation: ObjC ^@ object out-parameter rendered as writable *objc.ID pointer (appledocs isObjCObjectOutParam)",
	"foundation/ns_file_manager.gen.go: FileManager.URLForPublishingUbiquitousItemAtURLExpirationDateError(param 1): INSDate -> *objc.ID (named type lost its identity)":                                                                                                                                    "correction, not degradation: ObjC ^@ object out-parameter rendered as writable *objc.ID pointer (appledocs isObjCObjectOutParam)",
	"foundation/ns_stream.gen.go: StreamClass.GetBoundStreamsWithBufferSizeInputStreamOutputStream(param 1): INSInputStream -> *objc.ID (named type lost its identity)":                                                                                                                                     "correction, not degradation: ObjC ^@ object out-parameter rendered as writable *objc.ID pointer (appledocs isObjCObjectOutParam)",
	"foundation/ns_stream.gen.go: StreamClass.GetBoundStreamsWithBufferSizeInputStreamOutputStream(param 2): INSOutputStream -> *objc.ID (named type lost its identity)":                                                                                                                                    "correction, not degradation: ObjC ^@ object out-parameter rendered as writable *objc.ID pointer (appledocs isObjCObjectOutParam)",
	"foundation/ns_task.gen.go: NSTaskClass.LaunchedTaskWithExecutableURLArgumentsErrorTerminationHandler(param 2): INSError -> *objc.ID (named type lost its identity)":                                                                                                                                    "correction, not degradation: ObjC ^@ object out-parameter rendered as writable *objc.ID pointer (appledocs isObjCObjectOutParam)",
	"iobluetooth/io_bluetooth_device.gen.go: IOBluetoothDevice.OpenL2CAPChannelAsyncWithPSMDelegate(param 0): IIOBluetoothL2CAPChannel -> *objc.ID (named type lost its identity)":                                                                                                                          "correction, not degradation: ObjC ^@ object out-parameter rendered as writable *objc.ID pointer (appledocs isObjCObjectOutParam)",
	"iobluetooth/io_bluetooth_device.gen.go: IOBluetoothDevice.OpenL2CAPChannelAsyncWithPSMWithConfigurationDelegate(param 0): IIOBluetoothL2CAPChannel -> *objc.ID (named type lost its identity)":                                                                                                         "correction, not degradation: ObjC ^@ object out-parameter rendered as writable *objc.ID pointer (appledocs isObjCObjectOutParam)",
	"iobluetooth/io_bluetooth_device.gen.go: IOBluetoothDevice.OpenL2CAPChannelSyncWithPSMDelegate(param 0): IIOBluetoothL2CAPChannel -> *objc.ID (named type lost its identity)":                                                                                                                           "correction, not degradation: ObjC ^@ object out-parameter rendered as writable *objc.ID pointer (appledocs isObjCObjectOutParam)",
	"iobluetooth/io_bluetooth_device.gen.go: IOBluetoothDevice.OpenL2CAPChannelSyncWithPSMWithConfigurationDelegate(param 0): IIOBluetoothL2CAPChannel -> *objc.ID (named type lost its identity)":                                                                                                          "correction, not degradation: ObjC ^@ object out-parameter rendered as writable *objc.ID pointer (appledocs isObjCObjectOutParam)",
	"iobluetooth/io_bluetooth_device.gen.go: IOBluetoothDevice.OpenRFCOMMChannelAsyncWithChannelIDDelegate(param 0): IIOBluetoothRFCOMMChannel -> *objc.ID (named type lost its identity)":                                                                                                                  "correction, not degradation: ObjC ^@ object out-parameter rendered as writable *objc.ID pointer (appledocs isObjCObjectOutParam)",
	"iobluetooth/io_bluetooth_device.gen.go: IOBluetoothDevice.OpenRFCOMMChannelSyncWithChannelIDDelegate(param 0): IIOBluetoothRFCOMMChannel -> *objc.ID (named type lost its identity)":                                                                                                                   "correction, not degradation: ObjC ^@ object out-parameter rendered as writable *objc.ID pointer (appledocs isObjCObjectOutParam)",
	"iousbhost/iousb_host_pipe.gen.go: IOUSBHostPipe.EnqueueIORequestWithDataCompletionTimeoutErrorCompletionHandler(param 2): foundation.NSError -> *objc.ID (named type lost its identity)":                                                                                                               "correction, not degradation: ObjC ^@ object out-parameter rendered as writable *objc.ID pointer (appledocs isObjCObjectOutParam)",
	"iousbhost/iousb_host_pipe.gen.go: IOUSBHostPipe.EnqueueIORequestWithDataTransactionListTransactionListCountFirstFrameNumberOptionsErrorCompletionHandler(param 5): foundation.NSError -> *objc.ID (named type lost its identity)":                                                                      "correction, not degradation: ObjC ^@ object out-parameter rendered as writable *objc.ID pointer (appledocs isObjCObjectOutParam)",
	"iousbhost/iousb_host_stream.gen.go: IOUSBHostStream.EnqueueIORequestWithDataErrorCompletionHandler(param 1): foundation.NSError -> *objc.ID (named type lost its identity)":                                                                                                                            "correction, not degradation: ObjC ^@ object out-parameter rendered as writable *objc.ID pointer (appledocs isObjCObjectOutParam)",
	"javascriptcore/types.gen.go: JSClassDefinition.CallAsConstructor: JSObjectCallAsConstructorCallback -> uintptr (named type lost its identity)":                                                                                                                                                         "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"javascriptcore/types.gen.go: JSClassDefinition.CallAsFunction: JSObjectCallAsFunctionCallback -> uintptr (named type lost its identity)":                                                                                                                                                               "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"javascriptcore/types.gen.go: JSClassDefinition.ConvertToType: JSObjectConvertToTypeCallback -> uintptr (named type lost its identity)":                                                                                                                                                                 "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"javascriptcore/types.gen.go: JSClassDefinition.DeleteProperty: JSObjectDeletePropertyCallback -> uintptr (named type lost its identity)":                                                                                                                                                               "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"javascriptcore/types.gen.go: JSClassDefinition.Finalize: JSObjectFinalizeCallback -> uintptr (named type lost its identity)":                                                                                                                                                                           "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"javascriptcore/types.gen.go: JSClassDefinition.GetProperty: JSObjectGetPropertyCallback -> uintptr (named type lost its identity)":                                                                                                                                                                     "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"javascriptcore/types.gen.go: JSClassDefinition.GetPropertyNames: JSObjectGetPropertyNamesCallback -> uintptr (named type lost its identity)":                                                                                                                                                           "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"javascriptcore/types.gen.go: JSClassDefinition.HasInstance: JSObjectHasInstanceCallback -> uintptr (named type lost its identity)":                                                                                                                                                                     "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"javascriptcore/types.gen.go: JSClassDefinition.HasProperty: JSObjectHasPropertyCallback -> uintptr (named type lost its identity)":                                                                                                                                                                     "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"javascriptcore/types.gen.go: JSClassDefinition.Initialize: JSObjectInitializeCallback -> uintptr (named type lost its identity)":                                                                                                                                                                       "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"javascriptcore/types.gen.go: JSClassDefinition.SetProperty: JSObjectSetPropertyCallback -> uintptr (named type lost its identity)":                                                                                                                                                                     "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"javascriptcore/types.gen.go: JSStaticFunction.CallAsFunction: JSObjectCallAsFunctionCallback -> uintptr (named type lost its identity)":                                                                                                                                                                "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"javascriptcore/types.gen.go: JSStaticValue.GetProperty: JSObjectGetPropertyCallback -> uintptr (named type lost its identity)":                                                                                                                                                                         "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"javascriptcore/types.gen.go: JSStaticValue.SetProperty: JSObjectSetPropertyCallback -> uintptr (named type lost its identity)":                                                                                                                                                                         "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"metal/mtl_rasterization_rate_map_descriptor.gen.go: MTLRasterizationRateMapDescriptorClass.RasterizationRateMapDescriptorWithScreenSizeLayerCountLayers(param 2): IMTLRasterizationRateLayerDescriptor -> *objc.ID (named type lost its identity)":                                                     "correction, not degradation: ObjC ^@ object out-parameter rendered as writable *objc.ID pointer (appledocs isObjCObjectOutParam)",
	"metalperformanceshaders/mps_binary_image_kernel.gen.go: MPSBinaryImageKernel.EncodeToCommandBufferInPlacePrimaryTextureSecondaryTextureFallbackCopyAllocator(param 1): metal.MTLTexture -> *objc.ID (named type lost its identity)":                                                                    "correction, not degradation: ObjC ^@ object out-parameter rendered as writable *objc.ID pointer (appledocs isObjCObjectOutParam)",
	"metalperformanceshaders/mps_binary_image_kernel.gen.go: MPSBinaryImageKernel.EncodeToCommandBufferPrimaryTextureInPlaceSecondaryTextureFallbackCopyAllocator(param 2): metal.MTLTexture -> *objc.ID (named type lost its identity)":                                                                    "correction, not degradation: ObjC ^@ object out-parameter rendered as writable *objc.ID pointer (appledocs isObjCObjectOutParam)",
	"metalperformanceshaders/mps_unary_image_kernel.gen.go: MPSUnaryImageKernel.EncodeToCommandBufferInPlaceTextureFallbackCopyAllocator(param 1): metal.MTLTexture -> *objc.ID (named type lost its identity)":                                                                                             "correction, not degradation: ObjC ^@ object out-parameter rendered as writable *objc.ID pointer (appledocs isObjCObjectOutParam)",
	"metalperformanceshaders/mpscnn_binary_kernel.gen.go: MPSCNNBinaryKernel.EncodeBatchToCommandBufferPrimaryImagesSecondaryImagesDestinationStatesDestinationStateIsTemporary(param 3): MPSStateBatch -> *objc.ID (named type lost its identity)":                                                         "correction, not degradation: ObjC ^@ object out-parameter rendered as writable *objc.ID pointer (appledocs isObjCObjectOutParam)",
	"metalperformanceshaders/mpscnn_binary_kernel.gen.go: MPSCNNBinaryKernel.EncodeToCommandBufferPrimaryImageSecondaryImageDestinationStateDestinationStateIsTemporary(param 3): IMPSState -> *objc.ID (named type lost its identity)":                                                                     "correction, not degradation: ObjC ^@ object out-parameter rendered as writable *objc.ID pointer (appledocs isObjCObjectOutParam)",
	"metalperformanceshaders/mpscnn_convolution_transpose.gen.go: MPSCNNConvolutionTranspose.EncodeBatchToCommandBufferSourceImagesConvolutionGradientStatesDestinationStatesDestinationStateIsTemporary(param 3): MPSCNNConvolutionTransposeGradientStateBatch -> *objc.ID (named type lost its identity)": "correction, not degradation: ObjC ^@ object out-parameter rendered as writable *objc.ID pointer (appledocs isObjCObjectOutParam)",
	"metalperformanceshaders/mpscnn_convolution_transpose.gen.go: MPSCNNConvolutionTranspose.EncodeToCommandBufferSourceImageConvolutionGradientStateDestinationStateDestinationStateIsTemporary(param 3): IMPSCNNConvolutionTransposeGradientState -> *objc.ID (named type lost its identity)":             "correction, not degradation: ObjC ^@ object out-parameter rendered as writable *objc.ID pointer (appledocs isObjCObjectOutParam)",
	"metalperformanceshaders/mpscnn_kernel.gen.go: MPSCNNKernel.EncodeBatchToCommandBufferSourceImagesDestinationStatesDestinationStateIsTemporary(param 2): MPSStateBatch -> *objc.ID (named type lost its identity)":                                                                                      "correction, not degradation: ObjC ^@ object out-parameter rendered as writable *objc.ID pointer (appledocs isObjCObjectOutParam)",
	"metalperformanceshaders/mpscnn_kernel.gen.go: MPSCNNKernel.EncodeToCommandBufferSourceImageDestinationStateDestinationStateIsTemporary(param 2): IMPSState -> *objc.ID (named type lost its identity)":                                                                                                 "correction, not degradation: ObjC ^@ object out-parameter rendered as writable *objc.ID pointer (appledocs isObjCObjectOutParam)",
	"metalperformanceshaders/mpscnn_multiary_kernel.gen.go: MPSCNNMultiaryKernel.EncodeBatchToCommandBufferSourceImagesDestinationStatesDestinationStateIsTemporary(param 2): MPSStateBatch -> *objc.ID (named type lost its identity)":                                                                     "correction, not degradation: ObjC ^@ object out-parameter rendered as writable *objc.ID pointer (appledocs isObjCObjectOutParam)",
	"metalperformanceshaders/mpscnn_multiary_kernel.gen.go: MPSCNNMultiaryKernel.EncodeToCommandBufferSourceImagesDestinationStateDestinationStateIsTemporary(param 2): IMPSState -> *objc.ID (named type lost its identity)":                                                                               "correction, not degradation: ObjC ^@ object out-parameter rendered as writable *objc.ID pointer (appledocs isObjCObjectOutParam)",
	"metalperformanceshaders/mpsnd_array_binary_kernel.gen.go: MPSNDArrayBinaryKernel.EncodeToCommandBufferPrimarySourceArraySecondarySourceArrayResultStateOutputStateIsTemporary(param 3): IMPSState -> *objc.ID (named type lost its identity)":                                                          "correction, not degradation: ObjC ^@ object out-parameter rendered as writable *objc.ID pointer (appledocs isObjCObjectOutParam)",
	"metalperformanceshaders/mpsnd_array_multiary_kernel.gen.go: MPSNDArrayMultiaryKernel.EncodeToCommandBufferSourceArraysResultStateOutputStateIsTemporary(param 2): IMPSState -> *objc.ID (named type lost its identity)":                                                                                "correction, not degradation: ObjC ^@ object out-parameter rendered as writable *objc.ID pointer (appledocs isObjCObjectOutParam)",
	"metalperformanceshaders/mpsnd_array_unary_kernel.gen.go: MPSNDArrayUnaryKernel.EncodeToCommandBufferSourceArrayResultStateOutputStateIsTemporary(param 2): IMPSState -> *objc.ID (named type lost its identity)":                                                                                       "correction, not degradation: ObjC ^@ object out-parameter rendered as writable *objc.ID pointer (appledocs isObjCObjectOutParam)",
	"metalperformanceshaders/mpsnn_forward_loss.gen.go: MPSNNForwardLoss.EncodeBatchToCommandBufferSourceImagesLabelsWeightsDestinationStatesDestinationStateIsTemporary(param 4): MPSStateBatch -> *objc.ID (named type lost its identity)":                                                                "correction, not degradation: ObjC ^@ object out-parameter rendered as writable *objc.ID pointer (appledocs isObjCObjectOutParam)",
	"metalperformanceshaders/mpsnn_reshape.gen.go: MPSNNReshape.EncodeBatchToCommandBufferSourceImagesDestinationStatesDestinationStateIsTemporaryReshapedWidthReshapedHeightReshapedFeatureChannels(param 2): MPSStateBatch -> *objc.ID (named type lost its identity)":                                    "correction, not degradation: ObjC ^@ object out-parameter rendered as writable *objc.ID pointer (appledocs isObjCObjectOutParam)",
	"metalperformanceshaders/mpsnn_reshape.gen.go: MPSNNReshape.EncodeToCommandBufferSourceImageDestinationStateDestinationStateIsTemporaryReshapedWidthReshapedHeightReshapedFeatureChannels(param 2): IMPSState -> *objc.ID (named type lost its identity)":                                               "correction, not degradation: ObjC ^@ object out-parameter rendered as writable *objc.ID pointer (appledocs isObjCObjectOutParam)",
	"metalperformanceshaders/mpssvgf_denoiser.gen.go: MPSSVGFDenoiser.EncodeToCommandBufferSourceTextureDestinationTextureSourceTexture2DestinationTexture2MotionVectorTextureDepthNormalTexturePreviousDepthNormalTexture(param 2): metal.MTLTexture -> *objc.ID (named type lost its identity)":           "correction, not degradation: ObjC ^@ object out-parameter rendered as writable *objc.ID pointer (appledocs isObjCObjectOutParam)",
	"metalperformanceshaders/mpssvgf_denoiser.gen.go: MPSSVGFDenoiser.EncodeToCommandBufferSourceTextureDestinationTextureSourceTexture2DestinationTexture2MotionVectorTextureDepthNormalTexturePreviousDepthNormalTexture(param 4): metal.MTLTexture -> *objc.ID (named type lost its identity)":           "correction, not degradation: ObjC ^@ object out-parameter rendered as writable *objc.ID pointer (appledocs isObjCObjectOutParam)",
	"networkextension/ne_tunnel_provider_session.gen.go: NETunnelProviderSession.SendProviderMessageReturnErrorResponseHandler(param 1): foundation.NSError -> *objc.ID (named type lost its identity)":                                                                                                     "correction, not degradation: ObjC ^@ object out-parameter rendered as writable *objc.ID pointer (appledocs isObjCObjectOutParam)",
	"networkextension/ne_tunnel_provider_session.gen.go: NETunnelProviderSession.SendProviderMessageReturnErrorResponseHandlerSync(param 2): foundation.NSError -> *objc.ID (named type lost its identity)":                                                                                                 "correction, not degradation: ObjC ^@ object out-parameter rendered as writable *objc.ID pointer (appledocs isObjCObjectOutParam)",
	"private/diskimages2/disk_images2.gen.go: DiskImages2Class.AttachWithParamsHandleError(param 1): IDIDeviceHandle -> *objc.ID (named type lost its identity)":                                                                                                                                            "correction, not degradation: ObjC ^@ object out-parameter rendered as writable *objc.ID pointer (appledocs isObjCObjectOutParam)",
	"private/diskimages2/disk_images2.gen.go: DiskImages2Class.ManagedAttachWithParamsHandleError(param 1): IDIDeviceHandle -> *objc.ID (named type lost its identity)":                                                                                                                                     "correction, not degradation: ObjC ^@ object out-parameter rendered as writable *objc.ID pointer (appledocs isObjCObjectOutParam)",
	"security/types.gen.go: Cssm_func_name_addr.Address: CSSM_PROC_ADDR -> uintptr (named type lost its identity)":                                                                                                                                                                                          "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"security/types.gen.go: Cssm_memory_funcs.Calloc_func: CSSM_CALLOC -> uintptr (named type lost its identity)":                                                                                                                                                                                           "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"security/types.gen.go: Cssm_memory_funcs.Free_func: CSSM_FREE -> uintptr (named type lost its identity)":                                                                                                                                                                                               "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"security/types.gen.go: Cssm_memory_funcs.Malloc_func: CSSM_MALLOC -> uintptr (named type lost its identity)":                                                                                                                                                                                           "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"security/types.gen.go: Cssm_memory_funcs.Realloc_func: CSSM_REALLOC -> uintptr (named type lost its identity)":                                                                                                                                                                                         "correction, not degradation: C function-pointer struct field stored as raw uintptr code address instead of unsafe.Pointer (appledocs structFieldCFunctionPointer)",
	"foundation/nsxpc_connection.gen.go: NSXPCConnection.RemoteObjectProxyWithErrorHandlerSync(arity): 1 params, 1 results -> 1 params, 2 results (signature arity changed)":                                                                                                                                "correction, not degradation: sync wrapper now preserves non-void proxy return alongside error",
	"foundation/nsxpc_connection.gen.go: NSXPCConnection.SynchronousRemoteObjectProxyWithErrorHandlerSync(arity): 1 params, 1 results -> 1 params, 2 results (signature arity changed)":                                                                                                                     "correction, not degradation: sync wrapper now preserves non-void proxy return alongside error",
	"foundation/nsxpc_interface.gen.go: NSXPCInterface.Protocol(result 0): objectivec.Protocol -> *objectivec.Protocol (named type lost its identity)":                                                                                                                                                      "correction, not degradation: unified Objective-C Protocol* pointer representation",
	"foundation/nsxpc_interface.gen.go: NSXPCInterface.SetProtocol(param 0): objectivec.Protocol -> *objectivec.Protocol (named type lost its identity)":                                                                                                                                                    "correction, not degradation: unified Objective-C Protocol* pointer representation",
	"objectivec/protocol.gen.go: ProtocolFromID(result 0): Protocol -> *Protocol (named type lost its identity)":                                                                                                                                                                                            "correction, not degradation: unified Objective-C Protocol* pointer representation",
	"private/avfaudio/av_audio_unit_component.gen.go: AVAudioUnitComponent.ValidateWithResultsIn(arity): 2 params, 1 results -> 2 params, 2 results (signature arity changed)":                                                                                                                              "correction, not degradation: sync wrapper now preserves non-void bool return alongside error",
	"private/coreml/ml_model_collection.gen.go: MLModelCollectionClass.BeginAccessingModelCollectionWithIdentifier(arity): 2 params, 1 results -> 2 params, 2 results (signature arity changed)":                                                                                                            "correction, not degradation: sync wrapper now preserves non-void objectivec.IObject return alongside error",
	"private/diskimages2/di_attached_device_info.gen.go: DIAttachedDeviceInfo.InitWithBSDNameError(param 0): objectivec.IObject -> string (named type lost its identity)":                                                                                                                                   "correction, not degradation: appledocs DiskImages2 manifest types BSDName as NSString (Go string)",
	"private/diskimages2/di_attached_device_info.gen.go: DIAttachedDeviceInfoClass.NewDI1DevicesArrayWithError(result 0): objectivec.IObject -> []DIAttachedDeviceInfo (named type lost its identity)":                                                                                                      "correction, not degradation: appledocs DiskImages2 manifest types NSArray<DIAttachedDeviceInfo*> as []DIAttachedDeviceInfo",
	"private/diskimages2/di_attached_device_info.gen.go: DIAttachedDeviceInfoClass.NewDI2DevicesArrayWithError(result 0): objectivec.IObject -> []DIAttachedDeviceInfo (named type lost its identity)":                                                                                                      "correction, not degradation: appledocs DiskImages2 manifest types NSArray<DIAttachedDeviceInfo*> as []DIAttachedDeviceInfo",
	"private/diskimages2/di_attached_device_info.gen.go: DIAttachedDeviceInfoClass.NewDevicesArrayWithError(result 0): objectivec.IObject -> []DIAttachedDeviceInfo (named type lost its identity)":                                                                                                         "correction, not degradation: appledocs DiskImages2 manifest types NSArray<DIAttachedDeviceInfo*> as []DIAttachedDeviceInfo",
	"private/diskimages2/di_attached_device_info.gen.go: NewDIAttachedDeviceInfoWithBSDNameError(param 0): objectivec.IObject -> string (named type lost its identity)":                                                                                                                                     "correction, not degradation: appledocs DiskImages2 manifest types BSDName as NSString (Go string)",
	"private/virtualization/vz_disk_image_format.gen.go: VZDiskImageFormat.CreateDynamicDiskImageWithURLSuggestedSize(arity): 3 params, 1 results -> 3 params, 2 results (signature arity changed)":                                                                                                         "correction, not degradation: sync wrapper now preserves non-void objectivec.IObject return alongside error",
	"private/virtualization/vz_disk_image_format.gen.go: VZDiskImageFormat.CreateFixedDiskImageWithURLSuggestedSize(arity): 3 params, 1 results -> 3 params, 2 results (signature arity changed)":                                                                                                           "correction, not degradation: sync wrapper now preserves non-void objectivec.IObject return alongside error",
}

func TestNoTypeDegradationAgainstBaseline(t *testing.T) {
	// This gate reads every generated file at two revisions and runs about
	// 170s, against a 4m default that the rest of the package eats into. A
	// package that panics on `go test ./...` reports no verdict at all, and a
	// gate that intermittently reports nothing is worse than one that is
	// declared expensive: the first teaches readers to rerun until green.
	if testing.Short() {
		t.Skip("compares every generated file at two revisions; run without -short")
	}
	root := repoRoot(t)
	base := os.Getenv("APPLE_GATE_BASE")
	if base == "" {
		base = baselineRev
	}
	// A baseline that does not resolve is a broken gate, not an empty one.
	if _, err := git(root, "rev-parse", "--verify", base+"^{commit}"); err != nil {
		t.Fatalf("baseline %q does not resolve: %v", base, err)
	}
	// Resolving is not enough. A revision that is not an ancestor of HEAD makes
	// this gate diff across a fork and report the difference between two lines
	// of history as degradation. Both earlier pins resolved cleanly and neither
	// was an ancestor, which is precisely why the defect survived two reviews:
	// nothing here asked the question, so the constant looked fine.
	//
	// Only the committed constant is enforced. APPLE_GATE_BASE exists to
	// compare against an arbitrary revision for a one-off, and requiring
	// ancestry there would defeat it.
	if os.Getenv("APPLE_GATE_BASE") == "" {
		if _, err := git(root, "merge-base", "--is-ancestor", base, "HEAD"); err != nil {
			left, _ := git(root, "rev-list", "--count", base+"..HEAD")
			right, _ := git(root, "rev-list", "--count", "HEAD.."+base)
			t.Fatalf("baselineRev %s is not an ancestor of HEAD: %s commit(s) on HEAD are not in it "+
				"and %s commit(s) in it are not on HEAD, so every comparison crosses a fork. "+
				"Pin a revision on this line of history -- preferably a tag.",
				base, strings.TrimSpace(string(left)), strings.TrimSpace(string(right)))
		}
	}

	files := generatedFiles(t, root)
	if len(files) == 0 {
		t.Fatal("no generated files found; the gate would pass without comparing anything")
	}

	var (
		compared int
		added    int
		removed  int
		unparsed int
		findings []string
	)
	names := make([]string, len(files))
	for i, path := range files {
		names[i] = rel(root, path)
	}
	baseSrc, err := gitBlobs(root, base, names)
	if err != nil {
		t.Fatalf("reading %s: %v", base, err)
	}
	for i, path := range files {
		name := names[i]
		oldSrc, ok := baseSrc[name]
		if !ok {
			added++
			continue
		}
		newSrc, err := os.ReadFile(path)
		if os.IsNotExist(err) {
			// The tree is shared and a regeneration can remove a file between
			// the listing above and this read. A file that is gone carries no
			// types to compare; it is not a degradation and not a broken gate.
			removed++
			continue
		}
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		oldFile, err1 := parseGo(name, oldSrc)
		newFile, err2 := parseGo(name, newSrc)
		if err1 != nil || err2 != nil {
			unparsed++
			continue
		}
		compared++
		findings = append(findings, degradations(name, oldFile, newFile)...)
	}

	t.Logf("compared %d file(s) against %s; %d not in baseline, %d removed since listing, %d unparsable", compared, base, added, removed, unparsed)
	if compared == 0 {
		t.Fatalf("every generated file was skipped; nothing was compared")
	}
	sort.Strings(findings)
	seen := map[string]bool{}
	var unexpected []string
	for _, f := range findings {
		if _, known := knownFindings[f]; known {
			seen[f] = true
			continue
		}
		unexpected = append(unexpected, f)
	}
	// One line that accounts for every finding, because two unrelated counts
	// printed by one run get reconciled by whoever is reading under pressure,
	// and 9-new beside 3-listed has already been read as a total of 3.
	t.Logf("%d degradation(s) found: %d listed in knownFindings, %d new", len(findings), len(seen), len(unexpected))

	if len(unexpected) > 0 {
		t.Errorf("%d of %d degradation(s) against %s are not in knownFindings:\n%s",
			len(unexpected), len(findings), base, strings.Join(unexpected, "\n"))
	}

	// A listed finding that no longer reproduces means the list is stale, and
	// a stale entry is what lets the next real one hide behind it.
	var stale []string
	for f := range knownFindings {
		if !seen[f] {
			stale = append(stale, f)
		}
	}
	if len(stale) > 0 {
		sort.Strings(stale)
		t.Errorf("%d of %d entry(s) in knownFindings no longer reproduce; delete them:\n%s",
			len(stale), len(knownFindings), strings.Join(stale, "\n"))
	}
}

// TestNoUncommittedTypeDegradation compares the working tree against HEAD.
//
// It exists because the fixed baseline above cannot see one whole class of
// regression, and the class is not rare: a repair landed AFTER baselineRev can
// be silently undone, and the gate stays green because both sides of its
// comparison read the pre-repair type. os.OSLogCreate is the worked example —
// objc.ID at the baseline, kernel.Os_log_t once repaired, objc.ID again after
// the 2026-08-18 whole-tree regeneration. Against a baseline pinned before the
// repair, old and new both read objc.ID and nothing is reported.
//
// This is not an argument for a relative baseline; the reasoning above still
// holds and the fixed baseline stays. The two tests answer different questions.
// Fixed baseline: what damage does the tree carry? HEAD: what damage did the
// regeneration I have not committed yet introduce? Neither subsumes the other,
// and tonight only the second one can see the OSLogCreate revert.
//
// A clean tree compares nothing and passes, which is correct: with nothing
// uncommitted there is nothing for this test to be about. That is also this
// test's failure mode, so it does not get to decide on its own that the tree is
// clean — git is asked independently, and a disagreement is a broken gate
// rather than a quiet pass. An instrument whose "nothing to report" and
// "nothing was read" look identical is answering a question nobody asked.
func TestNoUncommittedTypeDegradation(t *testing.T) {
	root := repoRoot(t)

	files := generatedFiles(t, root)
	if len(files) == 0 {
		t.Fatal("no generated files found; the gate would pass without comparing anything")
	}

	// git's own answer, before ours: every tracked generated file that differs
	// from HEAD. Deletions are excluded — they carry no types to compare.
	out, err := git(root, "diff", "--name-only", "--diff-filter=d", "HEAD", "--", "*.gen.go")
	if err != nil {
		t.Fatalf("listing modified files: %v", err)
	}
	expected := map[string]bool{}
	for line := range strings.SplitSeq(strings.TrimSpace(string(out)), "\n") {
		if line != "" && !inNestedModule(root, line) {
			expected[line] = true
		}
	}

	var compared, added int
	var findings []string
	names := make([]string, len(files))
	for i, path := range files {
		names[i] = rel(root, path)
	}
	headSrc, err := gitBlobs(root, "HEAD", names)
	if err != nil {
		t.Fatalf("reading HEAD: %v", err)
	}
	for i, path := range files {
		name := names[i]
		oldSrc, ok := headSrc[name]
		if !ok {
			continue // not tracked at HEAD; a new file degrades nothing
		}
		newSrc, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		if bytes.Equal(oldSrc, newSrc) {
			continue
		}
		oldFile, err1 := parseGo(name, oldSrc)
		newFile, err2 := parseGo(name, newSrc)
		if err1 != nil || err2 != nil {
			continue
		}
		compared++
		delete(expected, name)
		findings = append(findings, degradations(name, oldFile, newFile)...)
		findings = append(findings, removals(name, oldFile, newFile)...)
		// Additions are the opposite direction and not a degradation, so they
		// are counted rather than reported. They are counted because EVERY rule
		// above compares a key present on both sides, which means a function
		// that only exists on the new side is examined by nothing at all.
		//
		// That is not hypothetical. VTFrameSiloCallFunctionForEachSampleBuffer
		// came back in the 2026-08-18 regeneration with three of its four
		// parameters, dropping the callback the function exists to deliver, and
		// no check here could see it: there was no old signature to compare.
		// A restored function is public API arriving unaudited.
		added += len(removals(name, newFile, oldFile))
	}

	// Whatever git listed and we did not compare was skipped by one of the
	// continues above — untracked, unreadable, or unparsable. Each is silent on
	// its own, and silence is what this check exists to break.
	if len(expected) > 0 {
		var missed []string
		for name := range expected {
			missed = append(missed, name)
		}
		sort.Strings(missed)
		t.Errorf("git reports %d modified generated file(s) this test did not compare:\n%s",
			len(missed), strings.Join(missed, "\n"))
	}

	sort.Strings(findings)
	t.Logf("compared %d modified file(s) against HEAD; %d degradation(s); %d exported function(s) added and therefore compared against nothing", compared, len(findings), added)
	if len(findings) > 0 {
		t.Errorf("%d degradation(s) in the working tree that HEAD does not carry:\n%s",
			len(findings), strings.Join(findings, "\n"))
	}
}

// removals reports exported functions and methods that oldFile declares and
// newFile does not.
//
// degradations cannot see this class at all: it compares types under shared
// keys, and a declaration that is gone has no key on the new side, so it is
// skipped by the same test that skips a function nobody touched. Unemitted and
// unchanged look identical to it.
//
// A dropped function cannot fail to build either — nothing references it once
// it is gone — so between that and the type comparison there was no instrument
// in the tree that could see public API leave. The 2026-08-18 regeneration
// removed eight exported accessors from three files under private/ and it was
// caught by hand-diffing function counts.
//
// This runs against HEAD, not the fixed baseline: deletions accumulate
// legitimately over a long history, but a regeneration that has not been
// committed yet should not be quietly deleting exported API.
//
// A REMOVAL IS NOT AUTOMATICALLY DAMAGE, and nothing here can tell the
// difference. Of the eight removals this found on 2026-08-18, six were
// regressions — accessors for properties the runtime reports as retained ObjC
// objects — and two were REPAIRS: AVSpeechUtterance.Action/SetAction bound a
// selector that does not exist on this OS, so deleting the phantom pair was
// correct. (Why the six went missing was not established; the split does not
// depend on knowing.)
//
// Only the ObjC runtime could separate them: class_copyPropertyList and
// property_getAttributes against the loaded framework. Neither the archive nor
// this comparison can, because both describe what was generated rather than
// what the class actually has. Treat this list as a population to diagnose, not
// a count of damage — reporting it as damage over-reports, which is the failure
// direction that gets a gate's real findings dismissed along with its false
// ones.
func removals(name string, oldFile, newFile *ast.File) []string {
	declared := func(file *ast.File) map[string]bool {
		out := map[string]bool{}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || !fn.Name.IsExported() {
				continue
			}
			key := fn.Name.Name
			if fn.Recv != nil && len(fn.Recv.List) == 1 {
				key = strings.TrimPrefix(render(fn.Recv.List[0].Type), "*") + "." + key
			}
			out[key] = true
		}
		return out
	}
	old, new := declared(oldFile), declared(newFile)
	var out []string
	for key := range old {
		if !new[key] {
			out = append(out, fmt.Sprintf("%s: %s: exported function removed", name, key))
		}
	}
	sort.Strings(out)
	return out
}

// degradations reports every degradation between two versions of one file.
func degradations(name string, oldFile, newFile *ast.File) []string {
	var out []string

	// Struct fields and function signatures degrade the same way and are
	// compared by the same rules. They are separate populations only because
	// they are read out of the AST differently; keeping the rules in one place
	// is what stops the two from drifting apart, which is how method returns
	// went unmeasured while fields were covered.
	for _, pair := range []struct{ old, new map[string]string }{
		{structFieldTypes(oldFile), structFieldTypes(newFile)},
		{funcSignatureTypes(oldFile), funcSignatureTypes(newFile)},
	} {
		// Positions are only comparable when the arity is unchanged. Adding a
		// result shifts every later one, so "(result 0): error -> bool" on a
		// function that went from one result to two is describing a rename of
		// position 0, not a degradation — ANERequest.Set gaining an (ok, error)
		// pair reported exactly that. Where arity moved, report the arity and
		// stop: everything downstream of it is a position artifact.
		shifted := map[string]bool{}
		for key, oldType := range pair.old {
			fn, isArity := strings.CutSuffix(key, "(arity)")
			if !isArity {
				continue
			}
			if newType, ok := pair.new[key]; ok && newType != oldType {
				shifted[fn] = true
			}
		}
		for key, oldType := range pair.old {
			newType, ok := pair.new[key]
			if !ok || newType == oldType {
				continue
			}
			if fn, _, found := strings.Cut(key, "("); found && shifted[fn] && !strings.HasSuffix(key, "(arity)") {
				continue
			}
			if why := degradedTo(oldType, newType); why != "" {
				out = append(out, fmt.Sprintf("%s: %s: %s -> %s (%s)", name, key, oldType, newType, why))
			}
		}
	}

	oldConsts, newConsts := constValues(oldFile), constValues(newFile)
	for key, oldValue := range oldConsts {
		if newValue, ok := newConsts[key]; ok && oldValue != "0" && newValue == "0" {
			out = append(out, fmt.Sprintf("%s: %s: %s -> 0 (constant collapsed to zero)", name, key, oldValue))
		}
	}
	return out
}

// degradedTo reports why newType is a degradation of oldType, or "" if it is
// not one. Only the direction that loses information is a finding: a type that
// gains an identity — unsafe.Pointer becoming xpc.Xpc_object_t — is the repair,
// not the damage.
func degradedTo(oldType, newType string) string {
	switch {
	case strings.HasSuffix(oldType, "results"):
		// The arity entry funcSignatureTypes records. Any change is a finding:
		// a generated binding mirrors a fixed C signature, so both a lost and a
		// gained parameter mean the emitted call no longer matches the symbol.
		return "signature arity changed"
	case isIntegerType(oldType) && newType == "unsafe.Pointer":
		return "integer became a pointer"
	case isNamedType(oldType) && !isNamedType(newType):
		return "named type lost its identity"
	case isNamedType(oldType) && isErasedType(newType):
		// Both sides name a type, so the rule above cannot see this: the new
		// name is one of the generator's fallback handles, which carries an
		// address as a plain word. os.OSLogCreate returning objc.ID instead of
		// kernel.Os_log_t is the same loss as returning unsafe.Pointer, spelled
		// as a named type.
		return "named type lost its identity"
	}
	return ""
}

// isErasedType reports whether goType is one of the handle spellings the
// generator falls back to when it cannot resolve a type. These are named types,
// so isNamedType accepts them; they carry no identity all the same.
func isErasedType(goType string) bool {
	switch goType {
	case "objc.ID", "objectivec.ID":
		return true
	}
	return false
}

// funcSignatureTypes maps each function's parameters and results to their
// rendered types, for every function and method declared in the file.
//
// Parameters and results are keyed by POSITION, not by name: the generator
// renames parameters freely and a rename is not a degradation. The receiver
// type is part of the key so two methods with one name on different types stay
// separate, and its own type is not compared — a method moving between types is
// a different change than a signature losing one.
func funcSignatureTypes(file *ast.File) map[string]string {
	out := map[string]string{}
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Type == nil {
			continue
		}
		key := fn.Name.Name
		if fn.Recv != nil && len(fn.Recv.List) == 1 {
			// Rendered without the pointer, so a receiver changing between T
			// and *T does not split the key and hide every signature under it.
			key = strings.TrimPrefix(render(fn.Recv.List[0].Type), "*") + "." + key
		}
		record := func(kind string, fields *ast.FieldList) {
			if fields == nil {
				return
			}
			i := 0
			for _, field := range fields.List {
				rendered := render(field.Type)
				// A field with n names declares n entries of one type; one with
				// no names declares exactly one.
				n := len(field.Names)
				if n == 0 {
					n = 1
				}
				for j := 0; j < n; j++ {
					out[fmt.Sprintf("%s(%s %d)", key, kind, i)] = rendered
					i++
				}
			}
		}
		record("param", fn.Type.Params)
		record("result", fn.Type.Results)
		// Arity is recorded as its own comparable value. Without it a parameter
		// that vanishes has no key on the new side and is skipped by the same
		// branch that skips an untouched one — unemitted and unchanged sharing a
		// code path, one level below whole functions.
		//
		// VTFrameSiloCallFunctionForEachSampleBuffer is why: the C symbol takes
		// four parameters, the generator emitted three, dropping the callback
		// the function exists to deliver. That builds, links, and calls the real
		// symbol with three arguments where it wants four.
		out[key+"(arity)"] = fmt.Sprintf("%d params, %d results", count(fn.Type.Params), count(fn.Type.Results))
	}
	return out
}

// count returns the number of entries a field list declares, which is not the
// number of ast.Fields in it: "a, b int" is one field and two parameters.
func count(fields *ast.FieldList) int {
	if fields == nil {
		return 0
	}
	n := 0
	for _, field := range fields.List {
		if len(field.Names) == 0 {
			n++
			continue
		}
		n += len(field.Names)
	}
	return n
}

// structFieldTypes maps "Type.Field" to the field's rendered type, for every
// struct type declared in the file. Embedded fields are keyed by their type.
func structFieldTypes(file *ast.File) map[string]string {
	out := map[string]string{}
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.TYPE {
			continue
		}
		for _, spec := range gen.Specs {
			ts, ok := spec.(*ast.TypeSpec)
			if !ok {
				continue
			}
			st, ok := ts.Type.(*ast.StructType)
			if !ok || st.Fields == nil {
				continue
			}
			for _, field := range st.Fields.List {
				rendered := render(field.Type)
				if len(field.Names) == 0 {
					out[ts.Name.Name+"."+rendered] = rendered
					continue
				}
				for _, id := range field.Names {
					out[ts.Name.Name+"."+id.Name] = rendered
				}
			}
		}
	}
	return out
}

// constValues maps each constant's name to its literal value. A constant whose
// value is an expression rather than a literal is left out: this gate is about
// values the generator writes down.
func constValues(file *ast.File) map[string]string {
	out := map[string]string{}
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.CONST {
			continue
		}
		for _, spec := range gen.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for i, id := range vs.Names {
				if i >= len(vs.Values) {
					continue
				}
				if lit, ok := vs.Values[i].(*ast.BasicLit); ok && lit.Kind == token.INT {
					out[id.Name] = lit.Value
				}
			}
		}
	}
	return out
}

func isIntegerType(goType string) bool {
	switch goType {
	case "int", "int8", "int16", "int32", "int64",
		"uint", "uint8", "uint16", "uint32", "uint64", "uintptr",
		"byte", "rune":
		return true
	}
	return false
}

// isNamedType reports whether goType names a declared type rather than a Go
// builtin, an array, a pointer, or a func. A qualified name counts: coremedia
// .CMTime is as much an identity as CMTime.
func isNamedType(goType string) bool {
	if goType == "" || isIntegerType(goType) {
		return false
	}
	switch goType {
	case "bool", "string", "float32", "float64", "complex64", "complex128", "any", "unsafe.Pointer":
		return false
	}
	if strings.ContainsAny(goType, "[]*(){} \t") {
		return false
	}
	return true
}

func render(node ast.Expr) string {
	var buf bytes.Buffer
	if err := printer.Fprint(&buf, token.NewFileSet(), node); err != nil {
		return ""
	}
	return buf.String()
}

func parseGo(name string, src []byte) (*ast.File, error) {
	return parser.ParseFile(token.NewFileSet(), name, src, parser.SkipObjectResolution)
}

func git(dir string, args ...string) ([]byte, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("git %s: %v: %s", strings.Join(args, " "), err, stderr.String())
	}
	return stdout.Bytes(), nil
}

// gitBlobs returns the contents of the named files at rev, read by one
// git cat-file process. A name that rev does not contain is absent from
// the map; any other failure is an error.
//
// Running git show once per file costs a process per generated file,
// several thousand per test, which on a loaded machine is most of an hour.
func gitBlobs(dir, rev string, names []string) (blobs map[string][]byte, err error) {
	cmd := exec.Command("git", "cat-file", "--batch")
	cmd.Dir = dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}

	// Feed the requests concurrently: git answers as it reads, and a
	// request list larger than the pipe would otherwise deadlock.
	writeErr := make(chan error, 1)
	go func() {
		w := bufio.NewWriter(stdin)
		var err error
		for _, name := range names {
			if _, err = fmt.Fprintf(w, "%s:%s\n", rev, name); err != nil {
				break
			}
		}
		if err == nil {
			err = w.Flush()
		}
		if cerr := stdin.Close(); err == nil {
			err = cerr
		}
		writeErr <- err
	}()

	// On any failure git may still be writing output nobody will read, or
	// waiting for input, so kill it before reaping it. Killing it also
	// closes the pipe the writer is blocked on. Its stderr is read only
	// after Wait, when os/exec has stopped writing to the buffer.
	written := false
	defer func() {
		if err != nil {
			cmd.Process.Kill()
			cmd.Wait()
			if !written {
				<-writeErr
			}
			if msg := strings.TrimSpace(stderr.String()); msg != "" {
				err = fmt.Errorf("%w: %s", err, msg)
			}
		}
	}()

	blobs = make(map[string][]byte, len(names))
	r := bufio.NewReader(stdout)
	for _, name := range names {
		header, err := r.ReadString('\n')
		if err != nil {
			return nil, fmt.Errorf("git cat-file %s:%s: %v", rev, name, err)
		}
		fields := strings.Fields(header)
		if len(fields) == 2 && fields[1] == "missing" {
			continue
		}
		if len(fields) != 3 || fields[1] != "blob" {
			return nil, fmt.Errorf("git cat-file %s:%s: not a blob: %q", rev, name, header)
		}
		size, err := strconv.Atoi(fields[2])
		if err != nil || size < 0 || size > maxBlobSize {
			return nil, fmt.Errorf("git cat-file %s:%s: bad size in %q", rev, name, header)
		}
		data := make([]byte, size+1) // contents plus the delimiting newline
		if _, err := io.ReadFull(r, data); err != nil {
			return nil, fmt.Errorf("git cat-file %s:%s: %v", rev, name, err)
		}
		if data[size] != '\n' {
			return nil, fmt.Errorf("git cat-file %s:%s: missing delimiter after %d bytes", rev, name, size)
		}
		blobs[name] = data[:size]
	}
	werr := <-writeErr
	written = true
	if werr != nil {
		return nil, fmt.Errorf("git cat-file: writing requests: %v", werr)
	}
	if err := cmd.Wait(); err != nil {
		return nil, fmt.Errorf("git cat-file: %v", err)
	}
	return blobs, nil
}

// maxBlobSize bounds a single file gitBlobs will read. The largest
// generated file is a few megabytes; a header claiming more is corrupt.
const maxBlobSize = 256 << 20

func TestRemovalsDetectsDroppedExports(t *testing.T) {
	tests := []struct {
		name string
		old  string
		new  string
		want []string
	}{
		{
			name: "exported accessor pair dropped",
			old:  "package p\n\nfunc (m MLEngine) Snapshot() T { return zero }\nfunc (m MLEngine) SetSnapshot(v T) {}\n",
			new:  "package p\n",
			// Sorted, so SetSnapshot precedes Snapshot.
			want: []string{"MLEngine.SetSnapshot: exported function removed", "MLEngine.Snapshot: exported function removed"},
		},
		{
			name: "unexported drop is not reported",
			old:  "package p\n\nfunc trySnapshot() {}\n",
			new:  "package p\n",
			want: nil,
		},
		{
			name: "a method moving between types is reported against the type it left",
			old:  "package p\n\nfunc (a A) Do() {}\n",
			new:  "package p\n\nfunc (b B) Do() {}\n",
			want: []string{"A.Do: exported function removed"},
		},
		{
			name: "a pointer receiver is the same key as a value receiver",
			old:  "package p\n\nfunc (a A) Do() {}\n",
			new:  "package p\n\nfunc (a *A) Do() {}\n",
			want: nil,
		},
		{
			name: "adding functions removes nothing",
			old:  "package p\n\nfunc Keep() {}\n",
			new:  "package p\n\nfunc Keep() {}\nfunc Added() {}\n",
			want: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			oldFile, err := parseGo("old.go", []byte(tt.old))
			if err != nil {
				t.Fatal(err)
			}
			newFile, err := parseGo("new.go", []byte(tt.new))
			if err != nil {
				t.Fatal(err)
			}
			got := removals("f.gen.go", oldFile, newFile)
			if len(got) != len(tt.want) {
				t.Fatalf("removals() = %v, want %v", got, tt.want)
			}
			for i, w := range tt.want {
				if !strings.Contains(got[i], w) {
					t.Fatalf("removals()[%d] = %q, want it to contain %q", i, got[i], w)
				}
			}
		})
	}
}

// The gate's three rules, stated on inputs that cannot drift. Each pair is one
// degradation the tree actually shipped.
func TestDegradationsDetectsEachClass(t *testing.T) {
	tests := []struct {
		name string
		old  string
		new  string
		want string
	}{
		{
			name: "integer field becomes a pointer",
			old:  "package p\n\ntype Timespec struct{ Tv_sec int }\n",
			new:  "package p\n\ntype Timespec struct{ Tv_sec unsafe.Pointer }\n",
			want: "integer became a pointer",
		},
		{
			name: "named field type collapses to its underlying",
			old:  "package p\n\ntype Backtrace struct{ Btc_flags Backtrace_flags_t }\n",
			new:  "package p\n\ntype Backtrace struct{ Btc_flags uint64 }\n",
			want: "named type lost its identity",
		},
		{
			name: "constant collapses to zero",
			old:  "package p\n\nconst AVMetricPlaybackModeAirPlayVideo AVMetricPlaybackMode = 1\n",
			new:  "package p\n\nconst AVMetricPlaybackModeAirPlayVideo AVMetricPlaybackMode = 0\n",
			want: "constant collapsed to zero",
		},
		{
			name: "function return loses a named type to a raw handle",
			old:  "package p\n\nfunc OSLogCreate(subsystem string, category string) kernel.Os_log_t { return zero }\n",
			new:  "package p\n\nfunc OSLogCreate(subsystem string, category string) objc.ID { return zero }\n",
			want: "named type lost its identity",
		},
		{
			name: "accessor return becomes unsafe.Pointer",
			old:  "package p\n\nfunc (a AUAudioUnit) OsWorkgroup() objectivec.IObject { return zero }\n",
			new:  "package p\n\nfunc (a AUAudioUnit) OsWorkgroup() unsafe.Pointer { return zero }\n",
			want: "named type lost its identity",
		},
		{
			name: "accessor return becomes a byte array",
			old:  "package p\n\nfunc (s *Cap) Rate_trend_suggestion() Ifnet_rate_trend { return zero }\n",
			new:  "package p\n\nfunc (s *Cap) Rate_trend_suggestion() [4]byte { return zero }\n",
			want: "named type lost its identity",
		},
		{
			name: "setter parameter becomes unsafe.Pointer",
			old:  "package p\n\nfunc (m MLEngine) SetSnapshot(value MLSnapshot) {}\n",
			new:  "package p\n\nfunc (m MLEngine) SetSnapshot(value unsafe.Pointer) {}\n",
			want: "named type lost its identity",
		},
		{
			name: "integer parameter becomes a pointer",
			old:  "package p\n\nfunc Set(v uint64) {}\n",
			new:  "package p\n\nfunc Set(v unsafe.Pointer) {}\n",
			want: "integer became a pointer",
		},
		{
			name: "a parameter silently disappearing",
			old:  "package p\n\nfunc Call(silo S, tr T, refcon uintptr, cb func()) int32 { return 0 }\n",
			new:  "package p\n\nfunc Call(silo S, tr T, refcon uintptr) int32 { return 0 }\n",
			want: "signature arity changed",
		},
		{
			name: "grouped parameters count individually",
			old:  "package p\n\nfunc Call(a, b int) {}\n",
			new:  "package p\n\nfunc Call(a int) {}\n",
			want: "signature arity changed",
		},
		{
			name: "gaining a result reports arity, not a position artifact",
			old:  "package p\n\nfunc (a A) Set(v T) error { return nil }\n",
			new:  "package p\n\nfunc (a A) Set(v T) (bool, error) { return false, nil }\n",
			want: "signature arity changed",
		},
		{
			name: "a signature that only gains identity is not a degradation",
			old:  "package p\n\nfunc Get() unsafe.Pointer { return nil }\n",
			new:  "package p\n\nfunc Get() xpc.Xpc_object_t { return zero }\n",
			want: "",
		},
		{
			name: "renaming a parameter is not a degradation",
			old:  "package p\n\nfunc Set(old Flags_t) {}\n",
			new:  "package p\n\nfunc Set(renamed Flags_t) {}\n",
			want: "",
		},
		{
			name: "unchanged file reports nothing",
			old:  "package p\n\ntype Timespec struct{ Tv_sec int }\n",
			new:  "package p\n\ntype Timespec struct{ Tv_sec int }\n",
			want: "",
		},
		{
			name: "widening within the integers is not a degradation here",
			old:  "package p\n\ntype S struct{ F int32 }\n",
			new:  "package p\n\ntype S struct{ F int64 }\n",
			want: "",
		},
		{
			name: "a field gaining a name is not a degradation",
			old:  "package p\n\ntype S struct{ F uint64 }\n",
			new:  "package p\n\ntype S struct{ F Flags_t }\n",
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			oldFile, err := parseGo("old.go", []byte(tt.old))
			if err != nil {
				t.Fatal(err)
			}
			newFile, err := parseGo("new.go", []byte(tt.new))
			if err != nil {
				t.Fatal(err)
			}
			got := degradations("f.gen.go", oldFile, newFile)
			if tt.want == "" {
				if len(got) != 0 {
					t.Fatalf("degradations() = %v, want none", got)
				}
				return
			}
			if len(got) != 1 || !strings.Contains(got[0], tt.want) {
				t.Fatalf("degradations() = %v, want one finding containing %q", got, tt.want)
			}
		})
	}
}
