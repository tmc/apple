// Code generated from Apple documentation for CoreAudio. DO NOT EDIT.

package coreaudio

import (
	"fmt"
)

// See: https://developer.apple.com/documentation/CoreAudio/AudioDeviceClockAlgorithmSelector
type AudioDeviceClockAlgorithmSelector uint32

const (
	KAudioDeviceClockAlgorithm12PtMovingWindowAverage AudioDeviceClockAlgorithmSelector = 'm'<<24 | 'a'<<16 | 'v'<<8 | 'g' // 'mavg'
	KAudioDeviceClockAlgorithmRaw                     AudioDeviceClockAlgorithmSelector = 'r'<<24 | 'a'<<16 | 'w'<<8 | 'w' // 'raww'
	KAudioDeviceClockAlgorithmSimpleIIR               AudioDeviceClockAlgorithmSelector = 'i'<<24 | 'i'<<16 | 'r'<<8 | 'f' // 'iirf'
)

func (e AudioDeviceClockAlgorithmSelector) String() string {
	switch e {
	case KAudioDeviceClockAlgorithm12PtMovingWindowAverage:
		return "KAudioDeviceClockAlgorithm12PtMovingWindowAverage"
	case KAudioDeviceClockAlgorithmRaw:
		return "KAudioDeviceClockAlgorithmRaw"
	case KAudioDeviceClockAlgorithmSimpleIIR:
		return "KAudioDeviceClockAlgorithmSimpleIIR"
	default:
		return fmt.Sprintf("AudioDeviceClockAlgorithmSelector(%d)", e)
	}
}

// See: https://developer.apple.com/documentation/CoreAudio/AudioHardwarePowerHint
type AudioHardwarePowerHint uint32

const (
	KAudioHardwarePowerHintFavorSavingPower AudioHardwarePowerHint = 1
	KAudioHardwarePowerHintNone             AudioHardwarePowerHint = 0
)

func (e AudioHardwarePowerHint) String() string {
	switch e {
	case KAudioHardwarePowerHintFavorSavingPower:
		return "KAudioHardwarePowerHintFavorSavingPower"
	case KAudioHardwarePowerHintNone:
		return "KAudioHardwarePowerHintNone"
	default:
		return fmt.Sprintf("AudioHardwarePowerHint(%d)", e)
	}
}

// See: https://developer.apple.com/documentation/CoreAudio/AudioLevelControlTransferFunction
type AudioLevelControlTransferFunction uint32

const (
	KAudioLevelControlTranferFunction10Over1 AudioLevelControlTransferFunction = 13
	KAudioLevelControlTranferFunction11Over1 AudioLevelControlTransferFunction = 14
	KAudioLevelControlTranferFunction12Over1 AudioLevelControlTransferFunction = 15
	KAudioLevelControlTranferFunction1Over2  AudioLevelControlTransferFunction = 2
	KAudioLevelControlTranferFunction1Over3  AudioLevelControlTransferFunction = 1
	KAudioLevelControlTranferFunction2Over1  AudioLevelControlTransferFunction = 5
	KAudioLevelControlTranferFunction3Over1  AudioLevelControlTransferFunction = 6
	KAudioLevelControlTranferFunction3Over2  AudioLevelControlTransferFunction = 4
	KAudioLevelControlTranferFunction3Over4  AudioLevelControlTransferFunction = 3
	KAudioLevelControlTranferFunction4Over1  AudioLevelControlTransferFunction = 7
	KAudioLevelControlTranferFunction5Over1  AudioLevelControlTransferFunction = 8
	KAudioLevelControlTranferFunction6Over1  AudioLevelControlTransferFunction = 9
	KAudioLevelControlTranferFunction7Over1  AudioLevelControlTransferFunction = 10
	KAudioLevelControlTranferFunction8Over1  AudioLevelControlTransferFunction = 11
	KAudioLevelControlTranferFunction9Over1  AudioLevelControlTransferFunction = 12
	KAudioLevelControlTranferFunctionLinear  AudioLevelControlTransferFunction = 0
)

func (e AudioLevelControlTransferFunction) String() string {
	switch e {
	case KAudioLevelControlTranferFunction10Over1:
		return "KAudioLevelControlTranferFunction10Over1"
	case KAudioLevelControlTranferFunction11Over1:
		return "KAudioLevelControlTranferFunction11Over1"
	case KAudioLevelControlTranferFunction12Over1:
		return "KAudioLevelControlTranferFunction12Over1"
	case KAudioLevelControlTranferFunction1Over2:
		return "KAudioLevelControlTranferFunction1Over2"
	case KAudioLevelControlTranferFunction1Over3:
		return "KAudioLevelControlTranferFunction1Over3"
	case KAudioLevelControlTranferFunction2Over1:
		return "KAudioLevelControlTranferFunction2Over1"
	case KAudioLevelControlTranferFunction3Over1:
		return "KAudioLevelControlTranferFunction3Over1"
	case KAudioLevelControlTranferFunction3Over2:
		return "KAudioLevelControlTranferFunction3Over2"
	case KAudioLevelControlTranferFunction3Over4:
		return "KAudioLevelControlTranferFunction3Over4"
	case KAudioLevelControlTranferFunction4Over1:
		return "KAudioLevelControlTranferFunction4Over1"
	case KAudioLevelControlTranferFunction5Over1:
		return "KAudioLevelControlTranferFunction5Over1"
	case KAudioLevelControlTranferFunction6Over1:
		return "KAudioLevelControlTranferFunction6Over1"
	case KAudioLevelControlTranferFunction7Over1:
		return "KAudioLevelControlTranferFunction7Over1"
	case KAudioLevelControlTranferFunction8Over1:
		return "KAudioLevelControlTranferFunction8Over1"
	case KAudioLevelControlTranferFunction9Over1:
		return "KAudioLevelControlTranferFunction9Over1"
	case KAudioLevelControlTranferFunctionLinear:
		return "KAudioLevelControlTranferFunctionLinear"
	default:
		return fmt.Sprintf("AudioLevelControlTransferFunction(%d)", e)
	}
}

// See: https://developer.apple.com/documentation/CoreAudio/AudioServerPlugInIOOperation
type AudioServerPlugInIOOperation uint32

const (
	KAudioServerPlugInIOOperationConvertInput  AudioServerPlugInIOOperation = 'c'<<24 | 'i'<<16 | 'n'<<8 | 'p' // 'cinp'
	KAudioServerPlugInIOOperationConvertMix    AudioServerPlugInIOOperation = 'c'<<24 | 'm'<<16 | 'i'<<8 | 'x' // 'cmix'
	KAudioServerPlugInIOOperationCycle         AudioServerPlugInIOOperation = 'c'<<24 | 'y'<<16 | 'c'<<8 | 'l' // 'cycl'
	KAudioServerPlugInIOOperationMixOutput     AudioServerPlugInIOOperation = 'm'<<24 | 'i'<<16 | 'x'<<8 | 'o' // 'mixo'
	KAudioServerPlugInIOOperationProcessInput  AudioServerPlugInIOOperation = 'p'<<24 | 'i'<<16 | 'n'<<8 | 'p' // 'pinp'
	KAudioServerPlugInIOOperationProcessMix    AudioServerPlugInIOOperation = 'p'<<24 | 'm'<<16 | 'i'<<8 | 'x' // 'pmix'
	KAudioServerPlugInIOOperationProcessOutput AudioServerPlugInIOOperation = 'p'<<24 | 'o'<<16 | 'u'<<8 | 't' // 'pout'
	KAudioServerPlugInIOOperationReadInput     AudioServerPlugInIOOperation = 'r'<<24 | 'e'<<16 | 'a'<<8 | 'd' // 'read'
	KAudioServerPlugInIOOperationThread        AudioServerPlugInIOOperation = 't'<<24 | 'h'<<16 | 'r'<<8 | 'd' // 'thrd'
	KAudioServerPlugInIOOperationWriteMix      AudioServerPlugInIOOperation = 'r'<<24 | 'i'<<16 | 't'<<8 | 'e' // 'rite'
)

func (e AudioServerPlugInIOOperation) String() string {
	switch e {
	case KAudioServerPlugInIOOperationConvertInput:
		return "KAudioServerPlugInIOOperationConvertInput"
	case KAudioServerPlugInIOOperationConvertMix:
		return "KAudioServerPlugInIOOperationConvertMix"
	case KAudioServerPlugInIOOperationCycle:
		return "KAudioServerPlugInIOOperationCycle"
	case KAudioServerPlugInIOOperationMixOutput:
		return "KAudioServerPlugInIOOperationMixOutput"
	case KAudioServerPlugInIOOperationProcessInput:
		return "KAudioServerPlugInIOOperationProcessInput"
	case KAudioServerPlugInIOOperationProcessMix:
		return "KAudioServerPlugInIOOperationProcessMix"
	case KAudioServerPlugInIOOperationProcessOutput:
		return "KAudioServerPlugInIOOperationProcessOutput"
	case KAudioServerPlugInIOOperationReadInput:
		return "KAudioServerPlugInIOOperationReadInput"
	case KAudioServerPlugInIOOperationThread:
		return "KAudioServerPlugInIOOperationThread"
	case KAudioServerPlugInIOOperationWriteMix:
		return "KAudioServerPlugInIOOperationWriteMix"
	default:
		return fmt.Sprintf("AudioServerPlugInIOOperation(%d)", e)
	}
}

// See: https://developer.apple.com/documentation/CoreAudio/CATapMuteBehavior
type CATapMuteBehavior int

const (
	CATapMuted           CATapMuteBehavior = 1
	CATapMutedWhenTapped CATapMuteBehavior = 2
	CATapUnmuted         CATapMuteBehavior = 0
)

func (e CATapMuteBehavior) String() string {
	switch e {
	case CATapMuted:
		return "CATapMuted"
	case CATapMutedWhenTapped:
		return "CATapMutedWhenTapped"
	case CATapUnmuted:
		return "CATapUnmuted"
	default:
		return fmt.Sprintf("CATapMuteBehavior(%d)", e)
	}
}

type KAudioAggregateDeviceClass uint32

const (
	KAudioAggregateDeviceClassID KAudioAggregateDeviceClass = 'a'<<24 | 'a'<<16 | 'g'<<8 | 'g' // 'aagg'
)

func (e KAudioAggregateDeviceClass) String() string {
	switch e {
	case KAudioAggregateDeviceClassID:
		return "KAudioAggregateDeviceClassID"
	default:
		return fmt.Sprintf("KAudioAggregateDeviceClass(%d)", e)
	}
}

type KAudioAggregateDeviceProperty uint32

const (
	KAudioAggregateDevicePropertyActiveSubDeviceList KAudioAggregateDeviceProperty = 'a'<<24 | 'g'<<16 | 'r'<<8 | 'p' // 'agrp'
	KAudioAggregateDevicePropertyClockDevice         KAudioAggregateDeviceProperty = 'a'<<24 | 'p'<<16 | 'c'<<8 | 'd' // 'apcd'
	KAudioAggregateDevicePropertyComposition         KAudioAggregateDeviceProperty = 'a'<<24 | 'c'<<16 | 'o'<<8 | 'm' // 'acom'
	KAudioAggregateDevicePropertyFullSubDeviceList   KAudioAggregateDeviceProperty = 'g'<<24 | 'r'<<16 | 'u'<<8 | 'p' // 'grup'
	KAudioAggregateDevicePropertyMainSubDevice       KAudioAggregateDeviceProperty = 'a'<<24 | 'm'<<16 | 's'<<8 | 't' // 'amst'
	KAudioAggregateDevicePropertySubTapList          KAudioAggregateDeviceProperty = 'a'<<24 | 't'<<16 | 'a'<<8 | 'p' // 'atap'
	KAudioAggregateDevicePropertyTapList             KAudioAggregateDeviceProperty = 't'<<24 | 'a'<<16 | 'p'<<8 | '#' // 'tap#'
)

func (e KAudioAggregateDeviceProperty) String() string {
	switch e {
	case KAudioAggregateDevicePropertyActiveSubDeviceList:
		return "KAudioAggregateDevicePropertyActiveSubDeviceList"
	case KAudioAggregateDevicePropertyClockDevice:
		return "KAudioAggregateDevicePropertyClockDevice"
	case KAudioAggregateDevicePropertyComposition:
		return "KAudioAggregateDevicePropertyComposition"
	case KAudioAggregateDevicePropertyFullSubDeviceList:
		return "KAudioAggregateDevicePropertyFullSubDeviceList"
	case KAudioAggregateDevicePropertyMainSubDevice:
		return "KAudioAggregateDevicePropertyMainSubDevice"
	case KAudioAggregateDevicePropertySubTapList:
		return "KAudioAggregateDevicePropertySubTapList"
	case KAudioAggregateDevicePropertyTapList:
		return "KAudioAggregateDevicePropertyTapList"
	default:
		return fmt.Sprintf("KAudioAggregateDeviceProperty(%d)", e)
	}
}

type KAudioAggregateDevicePropertyMasterSub uint32

const (
	// Deprecated: use kAudioAggregateDevicePropertyMainSubDevice.
	KAudioAggregateDevicePropertyMasterSubDevice KAudioAggregateDevicePropertyMasterSub = 'a'<<24 | 'm'<<16 | 's'<<8 | 't' // 'amst'
)

func (e KAudioAggregateDevicePropertyMasterSub) String() string {
	switch e {
	case KAudioAggregateDevicePropertyMasterSubDevice:
		return "KAudioAggregateDevicePropertyMasterSubDevice"
	default:
		return fmt.Sprintf("KAudioAggregateDevicePropertyMasterSub(%d)", e)
	}
}

type KAudioAggregateDriftCompensation uint32

const (
	KAudioAggregateDriftCompensationHighQuality   KAudioAggregateDriftCompensation = 0x60
	KAudioAggregateDriftCompensationLowQuality    KAudioAggregateDriftCompensation = 0x20
	KAudioAggregateDriftCompensationMaxQuality    KAudioAggregateDriftCompensation = 0x7f
	KAudioAggregateDriftCompensationMediumQuality KAudioAggregateDriftCompensation = 0x40
	KAudioAggregateDriftCompensationMinQuality    KAudioAggregateDriftCompensation = 0
)

func (e KAudioAggregateDriftCompensation) String() string {
	switch e {
	case KAudioAggregateDriftCompensationHighQuality:
		return "KAudioAggregateDriftCompensationHighQuality"
	case KAudioAggregateDriftCompensationLowQuality:
		return "KAudioAggregateDriftCompensationLowQuality"
	case KAudioAggregateDriftCompensationMaxQuality:
		return "KAudioAggregateDriftCompensationMaxQuality"
	case KAudioAggregateDriftCompensationMediumQuality:
		return "KAudioAggregateDriftCompensationMediumQuality"
	case KAudioAggregateDriftCompensationMinQuality:
		return "KAudioAggregateDriftCompensationMinQuality"
	default:
		return fmt.Sprintf("KAudioAggregateDriftCompensation(%d)", e)
	}
}

type KAudioBooleanControlClassIDConstants uint32

const (
	KAudioBooleanControlClassID      KAudioBooleanControlClassIDConstants = 't'<<24 | 'o'<<16 | 'g'<<8 | 'l' // 'togl'
	KAudioClipLightControlClassID    KAudioBooleanControlClassIDConstants = 'c'<<24 | 'l'<<16 | 'i'<<8 | 'p' // 'clip'
	KAudioJackControlClassID         KAudioBooleanControlClassIDConstants = 'j'<<24 | 'a'<<16 | 'c'<<8 | 'k' // 'jack'
	KAudioLFEMuteControlClassID      KAudioBooleanControlClassIDConstants = 's'<<24 | 'u'<<16 | 'b'<<8 | 'm' // 'subm'
	KAudioListenbackControlClassID   KAudioBooleanControlClassIDConstants = 'l'<<24 | 's'<<16 | 'n'<<8 | 'b' // 'lsnb'
	KAudioMuteControlClassID         KAudioBooleanControlClassIDConstants = 'm'<<24 | 'u'<<16 | 't'<<8 | 'e' // 'mute'
	KAudioPhantomPowerControlClassID KAudioBooleanControlClassIDConstants = 'p'<<24 | 'h'<<16 | 'a'<<8 | 'n' // 'phan'
	KAudioPhaseInvertControlClassID  KAudioBooleanControlClassIDConstants = 'p'<<24 | 'h'<<16 | 's'<<8 | 'i' // 'phsi'
	KAudioSoloControlClassID         KAudioBooleanControlClassIDConstants = 's'<<24 | 'o'<<16 | 'l'<<8 | 'o' // 'solo'
	KAudioTalkbackControlClassID     KAudioBooleanControlClassIDConstants = 't'<<24 | 'a'<<16 | 'l'<<8 | 'b' // 'talb'
)

func (e KAudioBooleanControlClassIDConstants) String() string {
	switch e {
	case KAudioBooleanControlClassID:
		return "KAudioBooleanControlClassID"
	case KAudioClipLightControlClassID:
		return "KAudioClipLightControlClassID"
	case KAudioJackControlClassID:
		return "KAudioJackControlClassID"
	case KAudioLFEMuteControlClassID:
		return "KAudioLFEMuteControlClassID"
	case KAudioListenbackControlClassID:
		return "KAudioListenbackControlClassID"
	case KAudioMuteControlClassID:
		return "KAudioMuteControlClassID"
	case KAudioPhantomPowerControlClassID:
		return "KAudioPhantomPowerControlClassID"
	case KAudioPhaseInvertControlClassID:
		return "KAudioPhaseInvertControlClassID"
	case KAudioSoloControlClassID:
		return "KAudioSoloControlClassID"
	case KAudioTalkbackControlClassID:
		return "KAudioTalkbackControlClassID"
	default:
		return fmt.Sprintf("KAudioBooleanControlClassIDConstants(%d)", e)
	}
}

type KAudioBooleanControlProperty uint32

const (
	KAudioBooleanControlPropertyValue KAudioBooleanControlProperty = 'b'<<24 | 'c'<<16 | 'v'<<8 | 'l' // 'bcvl'
)

func (e KAudioBooleanControlProperty) String() string {
	switch e {
	case KAudioBooleanControlPropertyValue:
		return "KAudioBooleanControlPropertyValue"
	default:
		return fmt.Sprintf("KAudioBooleanControlProperty(%d)", e)
	}
}

type KAudioBootChimeVolumeControlClass uint32

const (
	KAudioBootChimeVolumeControlClassID KAudioBootChimeVolumeControlClass = 'p'<<24 | 'r'<<16 | 'a'<<8 | 'm' // 'pram'
)

func (e KAudioBootChimeVolumeControlClass) String() string {
	switch e {
	case KAudioBootChimeVolumeControlClassID:
		return "KAudioBootChimeVolumeControlClassID"
	default:
		return fmt.Sprintf("KAudioBootChimeVolumeControlClass(%d)", e)
	}
}

type KAudioBoxClass uint32

const (
	KAudioBoxClassID KAudioBoxClass = 'a'<<24 | 'b'<<16 | 'o'<<8 | 'x' // 'abox'
)

func (e KAudioBoxClass) String() string {
	switch e {
	case KAudioBoxClassID:
		return "KAudioBoxClassID"
	default:
		return fmt.Sprintf("KAudioBoxClass(%d)", e)
	}
}

type KAudioBoxProperty uint32

const (
	KAudioBoxPropertyAcquired          KAudioBoxProperty = 'b'<<24 | 'x'<<16 | 'o'<<8 | 'n' // 'bxon'
	KAudioBoxPropertyAcquisitionFailed KAudioBoxProperty = 'b'<<24 | 'x'<<16 | 'o'<<8 | 'f' // 'bxof'
	KAudioBoxPropertyBoxUID            KAudioBoxProperty = 'b'<<24 | 'u'<<16 | 'i'<<8 | 'd' // 'buid'
	KAudioBoxPropertyClockDeviceList   KAudioBoxProperty = 'b'<<24 | 'c'<<16 | 'l'<<8 | '#' // 'bcl#'
	KAudioBoxPropertyDeviceList        KAudioBoxProperty = 'b'<<24 | 'd'<<16 | 'v'<<8 | '#' // 'bdv#'
	KAudioBoxPropertyHasAudio          KAudioBoxProperty = 'b'<<24 | 'h'<<16 | 'a'<<8 | 'u' // 'bhau'
	KAudioBoxPropertyHasMIDI           KAudioBoxProperty = 'b'<<24 | 'h'<<16 | 'm'<<8 | 'i' // 'bhmi'
	KAudioBoxPropertyHasVideo          KAudioBoxProperty = 'b'<<24 | 'h'<<16 | 'v'<<8 | 'i' // 'bhvi'
	KAudioBoxPropertyIsProtected       KAudioBoxProperty = 'b'<<24 | 'p'<<16 | 'r'<<8 | 'o' // 'bpro'
	KAudioBoxPropertyTransportType     KAudioBoxProperty = 't'<<24 | 'r'<<16 | 'a'<<8 | 'n' // 'tran'
)

func (e KAudioBoxProperty) String() string {
	switch e {
	case KAudioBoxPropertyAcquired:
		return "KAudioBoxPropertyAcquired"
	case KAudioBoxPropertyAcquisitionFailed:
		return "KAudioBoxPropertyAcquisitionFailed"
	case KAudioBoxPropertyBoxUID:
		return "KAudioBoxPropertyBoxUID"
	case KAudioBoxPropertyClockDeviceList:
		return "KAudioBoxPropertyClockDeviceList"
	case KAudioBoxPropertyDeviceList:
		return "KAudioBoxPropertyDeviceList"
	case KAudioBoxPropertyHasAudio:
		return "KAudioBoxPropertyHasAudio"
	case KAudioBoxPropertyHasMIDI:
		return "KAudioBoxPropertyHasMIDI"
	case KAudioBoxPropertyHasVideo:
		return "KAudioBoxPropertyHasVideo"
	case KAudioBoxPropertyIsProtected:
		return "KAudioBoxPropertyIsProtected"
	case KAudioBoxPropertyTransportType:
		return "KAudioBoxPropertyTransportType"
	default:
		return fmt.Sprintf("KAudioBoxProperty(%d)", e)
	}
}

type KAudioClockDeviceClass uint32

const (
	KAudioClockDeviceClassID KAudioClockDeviceClass = 'a'<<24 | 'c'<<16 | 'l'<<8 | 'k' // 'aclk'
)

func (e KAudioClockDeviceClass) String() string {
	switch e {
	case KAudioClockDeviceClassID:
		return "KAudioClockDeviceClassID"
	default:
		return fmt.Sprintf("KAudioClockDeviceClass(%d)", e)
	}
}

type KAudioClockDeviceProperty uint32

const (
	KAudioClockDevicePropertyAvailableNominalSampleRates KAudioClockDeviceProperty = 'n'<<24 | 's'<<16 | 'r'<<8 | '#' // 'nsr#'
	KAudioClockDevicePropertyClockDomain                 KAudioClockDeviceProperty = 'c'<<24 | 'l'<<16 | 'k'<<8 | 'd' // 'clkd'
	KAudioClockDevicePropertyControlList                 KAudioClockDeviceProperty = 'c'<<24 | 't'<<16 | 'r'<<8 | 'l' // 'ctrl'
	KAudioClockDevicePropertyDeviceIsAlive               KAudioClockDeviceProperty = 'l'<<24 | 'i'<<16 | 'v'<<8 | 'n' // 'livn'
	KAudioClockDevicePropertyDeviceIsRunning             KAudioClockDeviceProperty = 'g'<<24 | 'o'<<16 | 'i'<<8 | 'n' // 'goin'
	KAudioClockDevicePropertyDeviceUID                   KAudioClockDeviceProperty = 'c'<<24 | 'u'<<16 | 'i'<<8 | 'd' // 'cuid'
	KAudioClockDevicePropertyLatency                     KAudioClockDeviceProperty = 'l'<<24 | 't'<<16 | 'n'<<8 | 'c' // 'ltnc'
	KAudioClockDevicePropertyNominalSampleRate           KAudioClockDeviceProperty = 'n'<<24 | 's'<<16 | 'r'<<8 | 't' // 'nsrt'
	KAudioClockDevicePropertyTransportType               KAudioClockDeviceProperty = 't'<<24 | 'r'<<16 | 'a'<<8 | 'n' // 'tran'
)

func (e KAudioClockDeviceProperty) String() string {
	switch e {
	case KAudioClockDevicePropertyAvailableNominalSampleRates:
		return "KAudioClockDevicePropertyAvailableNominalSampleRates"
	case KAudioClockDevicePropertyClockDomain:
		return "KAudioClockDevicePropertyClockDomain"
	case KAudioClockDevicePropertyControlList:
		return "KAudioClockDevicePropertyControlList"
	case KAudioClockDevicePropertyDeviceIsAlive:
		return "KAudioClockDevicePropertyDeviceIsAlive"
	case KAudioClockDevicePropertyDeviceIsRunning:
		return "KAudioClockDevicePropertyDeviceIsRunning"
	case KAudioClockDevicePropertyDeviceUID:
		return "KAudioClockDevicePropertyDeviceUID"
	case KAudioClockDevicePropertyLatency:
		return "KAudioClockDevicePropertyLatency"
	case KAudioClockDevicePropertyNominalSampleRate:
		return "KAudioClockDevicePropertyNominalSampleRate"
	case KAudioClockDevicePropertyTransportType:
		return "KAudioClockDevicePropertyTransportType"
	default:
		return fmt.Sprintf("KAudioClockDeviceProperty(%d)", e)
	}
}

type KAudioClockSourceControlPropertyItem uint32

const (
	KAudioClockSourceControlPropertyItemKind KAudioClockSourceControlPropertyItem = 'c'<<24 | 'l'<<16 | 'k'<<8 | 'k' // 'clkk'
)

func (e KAudioClockSourceControlPropertyItem) String() string {
	switch e {
	case KAudioClockSourceControlPropertyItemKind:
		return "KAudioClockSourceControlPropertyItemKind"
	default:
		return fmt.Sprintf("KAudioClockSourceControlPropertyItem(%d)", e)
	}
}

type KAudioClockSourceItemKind uint32

const (
	KAudioClockSourceItemKindInternal KAudioClockSourceItemKind = 'i'<<24 | 'n'<<16 | 't'<<8 | ' ' // 'int '
)

func (e KAudioClockSourceItemKind) String() string {
	switch e {
	case KAudioClockSourceItemKindInternal:
		return "KAudioClockSourceItemKindInternal"
	default:
		return fmt.Sprintf("KAudioClockSourceItemKind(%d)", e)
	}
}

type KAudioControlClass uint32

const (
	KAudioControlClassID KAudioControlClass = 'a'<<24 | 'c'<<16 | 't'<<8 | 'l' // 'actl'
)

func (e KAudioControlClass) String() string {
	switch e {
	case KAudioControlClassID:
		return "KAudioControlClassID"
	default:
		return fmt.Sprintf("KAudioControlClass(%d)", e)
	}
}

type KAudioControlPropertyScopeConstants uint32

const (
	KAudioControlPropertyElement KAudioControlPropertyScopeConstants = 'c'<<24 | 'e'<<16 | 'l'<<8 | 'm' // 'celm'
	KAudioControlPropertyScope   KAudioControlPropertyScopeConstants = 'c'<<24 | 's'<<16 | 'c'<<8 | 'p' // 'cscp'
)

func (e KAudioControlPropertyScopeConstants) String() string {
	switch e {
	case KAudioControlPropertyElement:
		return "KAudioControlPropertyElement"
	case KAudioControlPropertyScope:
		return "KAudioControlPropertyScope"
	default:
		return fmt.Sprintf("KAudioControlPropertyScopeConstants(%d)", e)
	}
}

type KAudioControlPropertyVariantConstants uint32

const (
	KAudioControlPropertyVariant KAudioControlPropertyVariantConstants = 'c'<<24 | 'v'<<16 | 'a'<<8 | 'r' // 'cvar'
)

func (e KAudioControlPropertyVariantConstants) String() string {
	switch e {
	case KAudioControlPropertyVariant:
		return "KAudioControlPropertyVariant"
	default:
		return fmt.Sprintf("KAudioControlPropertyVariantConstants(%d)", e)
	}
}

type KAudioDeviceClass uint32

const (
	KAudioDeviceClassID KAudioDeviceClass = 'a'<<24 | 'd'<<16 | 'e'<<8 | 'v' // 'adev'
)

func (e KAudioDeviceClass) String() string {
	switch e {
	case KAudioDeviceClassID:
		return "KAudioDeviceClassID"
	default:
		return fmt.Sprintf("KAudioDeviceClass(%d)", e)
	}
}

type KAudioDevicePropertyConfigurationApplicationConstants uint32

const (
	KAudioDevicePropertyAvailableNominalSampleRates    KAudioDevicePropertyConfigurationApplicationConstants = 'n'<<24 | 's'<<16 | 'r'<<8 | '#' // 'nsr#'
	KAudioDevicePropertyClockDomain                    KAudioDevicePropertyConfigurationApplicationConstants = 'c'<<24 | 'l'<<16 | 'k'<<8 | 'd' // 'clkd'
	KAudioDevicePropertyConfigurationApplication       KAudioDevicePropertyConfigurationApplicationConstants = 'c'<<24 | 'a'<<16 | 'p'<<8 | 'p' // 'capp'
	KAudioDevicePropertyDeviceCanBeDefaultDevice       KAudioDevicePropertyConfigurationApplicationConstants = 'd'<<24 | 'f'<<16 | 'l'<<8 | 't' // 'dflt'
	KAudioDevicePropertyDeviceCanBeDefaultSystemDevice KAudioDevicePropertyConfigurationApplicationConstants = 's'<<24 | 'f'<<16 | 'l'<<8 | 't' // 'sflt'
	KAudioDevicePropertyDeviceIsAlive                  KAudioDevicePropertyConfigurationApplicationConstants = 'l'<<24 | 'i'<<16 | 'v'<<8 | 'n' // 'livn'
	KAudioDevicePropertyDeviceIsRunning                KAudioDevicePropertyConfigurationApplicationConstants = 'g'<<24 | 'o'<<16 | 'i'<<8 | 'n' // 'goin'
	KAudioDevicePropertyDeviceUID                      KAudioDevicePropertyConfigurationApplicationConstants = 'u'<<24 | 'i'<<16 | 'd'<<8 | ' ' // 'uid '
	KAudioDevicePropertyIcon                           KAudioDevicePropertyConfigurationApplicationConstants = 'i'<<24 | 'c'<<16 | 'o'<<8 | 'n' // 'icon'
	KAudioDevicePropertyIsHidden                       KAudioDevicePropertyConfigurationApplicationConstants = 'h'<<24 | 'i'<<16 | 'd'<<8 | 'n' // 'hidn'
	KAudioDevicePropertyLatency                        KAudioDevicePropertyConfigurationApplicationConstants = 'l'<<24 | 't'<<16 | 'n'<<8 | 'c' // 'ltnc'
	KAudioDevicePropertyModelUID                       KAudioDevicePropertyConfigurationApplicationConstants = 'm'<<24 | 'u'<<16 | 'i'<<8 | 'd' // 'muid'
	KAudioDevicePropertyNominalSampleRate              KAudioDevicePropertyConfigurationApplicationConstants = 'n'<<24 | 's'<<16 | 'r'<<8 | 't' // 'nsrt'
	KAudioDevicePropertyPreferredChannelLayout         KAudioDevicePropertyConfigurationApplicationConstants = 's'<<24 | 'r'<<16 | 'n'<<8 | 'd' // 'srnd'
	KAudioDevicePropertyPreferredChannelsForStereo     KAudioDevicePropertyConfigurationApplicationConstants = 'd'<<24 | 'c'<<16 | 'h'<<8 | '2' // 'dch2'
	KAudioDevicePropertyRelatedDevices                 KAudioDevicePropertyConfigurationApplicationConstants = 'a'<<24 | 'k'<<16 | 'i'<<8 | 'n' // 'akin'
	KAudioDevicePropertySafetyOffset                   KAudioDevicePropertyConfigurationApplicationConstants = 's'<<24 | 'a'<<16 | 'f'<<8 | 't' // 'saft'
	KAudioDevicePropertyStreams                        KAudioDevicePropertyConfigurationApplicationConstants = 's'<<24 | 't'<<16 | 'm'<<8 | '#' // 'stm#'
	KAudioDevicePropertyTransportType                  KAudioDevicePropertyConfigurationApplicationConstants = 't'<<24 | 'r'<<16 | 'a'<<8 | 'n' // 'tran'
	KAudioObjectPropertyControlList                    KAudioDevicePropertyConfigurationApplicationConstants = 'c'<<24 | 't'<<16 | 'r'<<8 | 'l' // 'ctrl'
)

func (e KAudioDevicePropertyConfigurationApplicationConstants) String() string {
	switch e {
	case KAudioDevicePropertyAvailableNominalSampleRates:
		return "KAudioDevicePropertyAvailableNominalSampleRates"
	case KAudioDevicePropertyClockDomain:
		return "KAudioDevicePropertyClockDomain"
	case KAudioDevicePropertyConfigurationApplication:
		return "KAudioDevicePropertyConfigurationApplication"
	case KAudioDevicePropertyDeviceCanBeDefaultDevice:
		return "KAudioDevicePropertyDeviceCanBeDefaultDevice"
	case KAudioDevicePropertyDeviceCanBeDefaultSystemDevice:
		return "KAudioDevicePropertyDeviceCanBeDefaultSystemDevice"
	case KAudioDevicePropertyDeviceIsAlive:
		return "KAudioDevicePropertyDeviceIsAlive"
	case KAudioDevicePropertyDeviceIsRunning:
		return "KAudioDevicePropertyDeviceIsRunning"
	case KAudioDevicePropertyDeviceUID:
		return "KAudioDevicePropertyDeviceUID"
	case KAudioDevicePropertyIcon:
		return "KAudioDevicePropertyIcon"
	case KAudioDevicePropertyIsHidden:
		return "KAudioDevicePropertyIsHidden"
	case KAudioDevicePropertyLatency:
		return "KAudioDevicePropertyLatency"
	case KAudioDevicePropertyModelUID:
		return "KAudioDevicePropertyModelUID"
	case KAudioDevicePropertyNominalSampleRate:
		return "KAudioDevicePropertyNominalSampleRate"
	case KAudioDevicePropertyPreferredChannelLayout:
		return "KAudioDevicePropertyPreferredChannelLayout"
	case KAudioDevicePropertyPreferredChannelsForStereo:
		return "KAudioDevicePropertyPreferredChannelsForStereo"
	case KAudioDevicePropertyRelatedDevices:
		return "KAudioDevicePropertyRelatedDevices"
	case KAudioDevicePropertySafetyOffset:
		return "KAudioDevicePropertySafetyOffset"
	case KAudioDevicePropertyStreams:
		return "KAudioDevicePropertyStreams"
	case KAudioDevicePropertyTransportType:
		return "KAudioDevicePropertyTransportType"
	case KAudioObjectPropertyControlList:
		return "KAudioObjectPropertyControlList"
	default:
		return fmt.Sprintf("KAudioDevicePropertyConfigurationApplicationConstants(%d)", e)
	}
}

type KAudioDevicePropertyDeviceNameConstants uint32

const (
	KAudioDevicePropertyBufferSize                       KAudioDevicePropertyDeviceNameConstants = 'b'<<24 | 's'<<16 | 'i'<<8 | 'z' // 'bsiz'
	KAudioDevicePropertyBufferSizeRange                  KAudioDevicePropertyDeviceNameConstants = 'b'<<24 | 's'<<16 | 'z'<<8 | '#' // 'bsz#'
	KAudioDevicePropertyChannelCategoryName              KAudioDevicePropertyDeviceNameConstants = 'c'<<24 | 'c'<<16 | 'n'<<8 | 'm' // 'ccnm'
	KAudioDevicePropertyChannelCategoryNameCFString      KAudioDevicePropertyDeviceNameConstants = 'l'<<24 | 'c'<<16 | 'c'<<8 | 'n' // 'lccn'
	KAudioDevicePropertyChannelName                      KAudioDevicePropertyDeviceNameConstants = 'c'<<24 | 'h'<<16 | 'n'<<8 | 'm' // 'chnm'
	KAudioDevicePropertyChannelNameCFString              KAudioDevicePropertyDeviceNameConstants = 'l'<<24 | 'c'<<16 | 'h'<<8 | 'n' // 'lchn'
	KAudioDevicePropertyChannelNominalLineLevelNameForID KAudioDevicePropertyDeviceNameConstants = 'c'<<24 | 'n'<<16 | 'l'<<8 | 'v' // 'cnlv'
	KAudioDevicePropertyChannelNumberName                KAudioDevicePropertyDeviceNameConstants = 'c'<<24 | 'n'<<16 | 'n'<<8 | 'm' // 'cnnm'
	KAudioDevicePropertyChannelNumberNameCFString        KAudioDevicePropertyDeviceNameConstants = 'l'<<24 | 'c'<<16 | 'n'<<8 | 'n' // 'lcnn'
	KAudioDevicePropertyClockSourceNameForID             KAudioDevicePropertyDeviceNameConstants = 'c'<<24 | 's'<<16 | 'c'<<8 | 'n' // 'cscn'
	KAudioDevicePropertyDataSourceNameForID              KAudioDevicePropertyDeviceNameConstants = 's'<<24 | 's'<<16 | 'c'<<8 | 'n' // 'sscn'
	KAudioDevicePropertyDeviceManufacturer               KAudioDevicePropertyDeviceNameConstants = 'm'<<24 | 'a'<<16 | 'k'<<8 | 'r' // 'makr'
	KAudioDevicePropertyDeviceManufacturerCFString       KAudioDevicePropertyDeviceNameConstants = 'l'<<24 | 'm'<<16 | 'a'<<8 | 'k' // 'lmak'
	KAudioDevicePropertyDeviceName                       KAudioDevicePropertyDeviceNameConstants = 'n'<<24 | 'a'<<16 | 'm'<<8 | 'e' // 'name'
	KAudioDevicePropertyDeviceNameCFString               KAudioDevicePropertyDeviceNameConstants = 'l'<<24 | 'n'<<16 | 'a'<<8 | 'm' // 'lnam'
	KAudioDevicePropertyHighPassFilterSettingNameForID   KAudioDevicePropertyDeviceNameConstants = 'c'<<24 | 'h'<<16 | 'i'<<8 | 'p' // 'chip'
	KAudioDevicePropertyPlayThruDestinationNameForID     KAudioDevicePropertyDeviceNameConstants = 'm'<<24 | 'd'<<16 | 'd'<<8 | 'n' // 'mddn'
	KAudioDevicePropertyRegisterBufferList               KAudioDevicePropertyDeviceNameConstants = 'r'<<24 | 'b'<<16 | 'u'<<8 | 'f' // 'rbuf'
	KAudioDevicePropertyStreamFormat                     KAudioDevicePropertyDeviceNameConstants = 's'<<24 | 'f'<<16 | 'm'<<8 | 't' // 'sfmt'
	KAudioDevicePropertyStreamFormatMatch                KAudioDevicePropertyDeviceNameConstants = 's'<<24 | 'f'<<16 | 'm'<<8 | 'm' // 'sfmm'
	KAudioDevicePropertyStreamFormatSupported            KAudioDevicePropertyDeviceNameConstants = 's'<<24 | 'f'<<16 | 'm'<<8 | '?' // 'sfm?'
	KAudioDevicePropertyStreamFormats                    KAudioDevicePropertyDeviceNameConstants = 's'<<24 | 'f'<<16 | 'm'<<8 | '#' // 'sfm#'
	KAudioDevicePropertySupportsMixing                   KAudioDevicePropertyDeviceNameConstants = 'm'<<24 | 'i'<<16 | 'x'<<8 | '?' // 'mix?'
)

func (e KAudioDevicePropertyDeviceNameConstants) String() string {
	switch e {
	case KAudioDevicePropertyBufferSize:
		return "KAudioDevicePropertyBufferSize"
	case KAudioDevicePropertyBufferSizeRange:
		return "KAudioDevicePropertyBufferSizeRange"
	case KAudioDevicePropertyChannelCategoryName:
		return "KAudioDevicePropertyChannelCategoryName"
	case KAudioDevicePropertyChannelCategoryNameCFString:
		return "KAudioDevicePropertyChannelCategoryNameCFString"
	case KAudioDevicePropertyChannelName:
		return "KAudioDevicePropertyChannelName"
	case KAudioDevicePropertyChannelNameCFString:
		return "KAudioDevicePropertyChannelNameCFString"
	case KAudioDevicePropertyChannelNominalLineLevelNameForID:
		return "KAudioDevicePropertyChannelNominalLineLevelNameForID"
	case KAudioDevicePropertyChannelNumberName:
		return "KAudioDevicePropertyChannelNumberName"
	case KAudioDevicePropertyChannelNumberNameCFString:
		return "KAudioDevicePropertyChannelNumberNameCFString"
	case KAudioDevicePropertyClockSourceNameForID:
		return "KAudioDevicePropertyClockSourceNameForID"
	case KAudioDevicePropertyDataSourceNameForID:
		return "KAudioDevicePropertyDataSourceNameForID"
	case KAudioDevicePropertyDeviceManufacturer:
		return "KAudioDevicePropertyDeviceManufacturer"
	case KAudioDevicePropertyDeviceManufacturerCFString:
		return "KAudioDevicePropertyDeviceManufacturerCFString"
	case KAudioDevicePropertyDeviceName:
		return "KAudioDevicePropertyDeviceName"
	case KAudioDevicePropertyDeviceNameCFString:
		return "KAudioDevicePropertyDeviceNameCFString"
	case KAudioDevicePropertyHighPassFilterSettingNameForID:
		return "KAudioDevicePropertyHighPassFilterSettingNameForID"
	case KAudioDevicePropertyPlayThruDestinationNameForID:
		return "KAudioDevicePropertyPlayThruDestinationNameForID"
	case KAudioDevicePropertyRegisterBufferList:
		return "KAudioDevicePropertyRegisterBufferList"
	case KAudioDevicePropertyStreamFormat:
		return "KAudioDevicePropertyStreamFormat"
	case KAudioDevicePropertyStreamFormatMatch:
		return "KAudioDevicePropertyStreamFormatMatch"
	case KAudioDevicePropertyStreamFormatSupported:
		return "KAudioDevicePropertyStreamFormatSupported"
	case KAudioDevicePropertyStreamFormats:
		return "KAudioDevicePropertyStreamFormats"
	case KAudioDevicePropertySupportsMixing:
		return "KAudioDevicePropertySupportsMixing"
	default:
		return fmt.Sprintf("KAudioDevicePropertyDeviceNameConstants(%d)", e)
	}
}

type KAudioDevicePropertyJackIsConnectedConstants uint32

const (
	KAudioDevicePropertyChannelNominalLineLevel                  KAudioDevicePropertyJackIsConnectedConstants = 'n'<<24 | 'l'<<16 | 'v'<<8 | 'l' // 'nlvl'
	KAudioDevicePropertyChannelNominalLineLevelNameForIDCFString KAudioDevicePropertyJackIsConnectedConstants = 'l'<<24 | 'c'<<16 | 'n'<<8 | 'l' // 'lcnl'
	KAudioDevicePropertyChannelNominalLineLevels                 KAudioDevicePropertyJackIsConnectedConstants = 'n'<<24 | 'l'<<16 | 'v'<<8 | '#' // 'nlv#'
	KAudioDevicePropertyClipLight                                KAudioDevicePropertyJackIsConnectedConstants = 'c'<<24 | 'l'<<16 | 'i'<<8 | 'p' // 'clip'
	KAudioDevicePropertyClockSource                              KAudioDevicePropertyJackIsConnectedConstants = 'c'<<24 | 's'<<16 | 'r'<<8 | 'c' // 'csrc'
	KAudioDevicePropertyClockSourceKindForID                     KAudioDevicePropertyJackIsConnectedConstants = 'c'<<24 | 's'<<16 | 'c'<<8 | 'k' // 'csck'
	KAudioDevicePropertyClockSourceNameForIDCFString             KAudioDevicePropertyJackIsConnectedConstants = 'l'<<24 | 'c'<<16 | 's'<<8 | 'n' // 'lcsn'
	KAudioDevicePropertyClockSources                             KAudioDevicePropertyJackIsConnectedConstants = 'c'<<24 | 's'<<16 | 'c'<<8 | '#' // 'csc#'
	KAudioDevicePropertyDataSource                               KAudioDevicePropertyJackIsConnectedConstants = 's'<<24 | 's'<<16 | 'r'<<8 | 'c' // 'ssrc'
	KAudioDevicePropertyDataSourceKindForID                      KAudioDevicePropertyJackIsConnectedConstants = 's'<<24 | 's'<<16 | 'c'<<8 | 'k' // 'ssck'
	KAudioDevicePropertyDataSourceNameForIDCFString              KAudioDevicePropertyJackIsConnectedConstants = 'l'<<24 | 's'<<16 | 'c'<<8 | 'n' // 'lscn'
	KAudioDevicePropertyDataSources                              KAudioDevicePropertyJackIsConnectedConstants = 's'<<24 | 's'<<16 | 'c'<<8 | '#' // 'ssc#'
	KAudioDevicePropertyHighPassFilterSetting                    KAudioDevicePropertyJackIsConnectedConstants = 'h'<<24 | 'i'<<16 | 'p'<<8 | 'f' // 'hipf'
	KAudioDevicePropertyHighPassFilterSettingNameForIDCFString   KAudioDevicePropertyJackIsConnectedConstants = 'h'<<24 | 'i'<<16 | 'p'<<8 | 'l' // 'hipl'
	KAudioDevicePropertyHighPassFilterSettings                   KAudioDevicePropertyJackIsConnectedConstants = 'h'<<24 | 'i'<<16 | 'p'<<8 | '#' // 'hip#'
	KAudioDevicePropertyJackIsConnected                          KAudioDevicePropertyJackIsConnectedConstants = 'j'<<24 | 'a'<<16 | 'c'<<8 | 'k' // 'jack'
	KAudioDevicePropertyListenback                               KAudioDevicePropertyJackIsConnectedConstants = 'l'<<24 | 's'<<16 | 'n'<<8 | 'b' // 'lsnb'
	KAudioDevicePropertyMute                                     KAudioDevicePropertyJackIsConnectedConstants = 'm'<<24 | 'u'<<16 | 't'<<8 | 'e' // 'mute'
	KAudioDevicePropertyPhantomPower                             KAudioDevicePropertyJackIsConnectedConstants = 'p'<<24 | 'h'<<16 | 'a'<<8 | 'n' // 'phan'
	KAudioDevicePropertyPhaseInvert                              KAudioDevicePropertyJackIsConnectedConstants = 'p'<<24 | 'h'<<16 | 's'<<8 | 'i' // 'phsi'
	KAudioDevicePropertyPlayThru                                 KAudioDevicePropertyJackIsConnectedConstants = 't'<<24 | 'h'<<16 | 'r'<<8 | 'u' // 'thru'
	KAudioDevicePropertyPlayThruDestination                      KAudioDevicePropertyJackIsConnectedConstants = 'm'<<24 | 'd'<<16 | 'd'<<8 | 's' // 'mdds'
	KAudioDevicePropertyPlayThruDestinationNameForIDCFString     KAudioDevicePropertyJackIsConnectedConstants = 'm'<<24 | 'd'<<16 | 'd'<<8 | 'c' // 'mddc'
	KAudioDevicePropertyPlayThruDestinations                     KAudioDevicePropertyJackIsConnectedConstants = 'm'<<24 | 'd'<<16 | 'd'<<8 | '#' // 'mdd#'
	KAudioDevicePropertyPlayThruSolo                             KAudioDevicePropertyJackIsConnectedConstants = 't'<<24 | 'h'<<16 | 'r'<<8 | 's' // 'thrs'
	KAudioDevicePropertyPlayThruStereoPan                        KAudioDevicePropertyJackIsConnectedConstants = 'm'<<24 | 's'<<16 | 'p'<<8 | 'n' // 'mspn'
	KAudioDevicePropertyPlayThruStereoPanChannels                KAudioDevicePropertyJackIsConnectedConstants = 'm'<<24 | 's'<<16 | 'p'<<8 | '#' // 'msp#'
	KAudioDevicePropertyPlayThruVolumeDecibels                   KAudioDevicePropertyJackIsConnectedConstants = 'm'<<24 | 'v'<<16 | 'd'<<8 | 'b' // 'mvdb'
	KAudioDevicePropertyPlayThruVolumeDecibelsToScalar           KAudioDevicePropertyJackIsConnectedConstants = 'm'<<24 | 'v'<<16 | '2'<<8 | 's' // 'mv2s'
	KAudioDevicePropertyPlayThruVolumeRangeDecibels              KAudioDevicePropertyJackIsConnectedConstants = 'm'<<24 | 'v'<<16 | 'd'<<8 | '#' // 'mvd#'
	KAudioDevicePropertyPlayThruVolumeScalar                     KAudioDevicePropertyJackIsConnectedConstants = 'm'<<24 | 'v'<<16 | 's'<<8 | 'c' // 'mvsc'
	KAudioDevicePropertyPlayThruVolumeScalarToDecibels           KAudioDevicePropertyJackIsConnectedConstants = 'm'<<24 | 'v'<<16 | '2'<<8 | 'd' // 'mv2d'
	KAudioDevicePropertySolo                                     KAudioDevicePropertyJackIsConnectedConstants = 's'<<24 | 'o'<<16 | 'l'<<8 | 'o' // 'solo'
	KAudioDevicePropertyStereoPan                                KAudioDevicePropertyJackIsConnectedConstants = 's'<<24 | 'p'<<16 | 'a'<<8 | 'n' // 'span'
	KAudioDevicePropertyStereoPanChannels                        KAudioDevicePropertyJackIsConnectedConstants = 's'<<24 | 'p'<<16 | 'n'<<8 | '#' // 'spn#'
	KAudioDevicePropertySubMute                                  KAudioDevicePropertyJackIsConnectedConstants = 's'<<24 | 'm'<<16 | 'u'<<8 | 't' // 'smut'
	KAudioDevicePropertySubVolumeDecibels                        KAudioDevicePropertyJackIsConnectedConstants = 's'<<24 | 'v'<<16 | 'l'<<8 | 'd' // 'svld'
	KAudioDevicePropertySubVolumeDecibelsToScalar                KAudioDevicePropertyJackIsConnectedConstants = 's'<<24 | 'd'<<16 | '2'<<8 | 'v' // 'sd2v'
	KAudioDevicePropertySubVolumeRangeDecibels                   KAudioDevicePropertyJackIsConnectedConstants = 's'<<24 | 'v'<<16 | 'd'<<8 | '#' // 'svd#'
	KAudioDevicePropertySubVolumeScalar                          KAudioDevicePropertyJackIsConnectedConstants = 's'<<24 | 'v'<<16 | 'l'<<8 | 'm' // 'svlm'
	KAudioDevicePropertySubVolumeScalarToDecibels                KAudioDevicePropertyJackIsConnectedConstants = 's'<<24 | 'v'<<16 | '2'<<8 | 'd' // 'sv2d'
	KAudioDevicePropertyTalkback                                 KAudioDevicePropertyJackIsConnectedConstants = 't'<<24 | 'a'<<16 | 'l'<<8 | 'b' // 'talb'
	KAudioDevicePropertyVoiceActivityDetectionEnable             KAudioDevicePropertyJackIsConnectedConstants = 'v'<<24 | 'A'<<16 | 'd'<<8 | '+' // 'vAd+'
	KAudioDevicePropertyVoiceActivityDetectionState              KAudioDevicePropertyJackIsConnectedConstants = 'v'<<24 | 'A'<<16 | 'd'<<8 | 'S' // 'vAdS'
	KAudioDevicePropertyVolumeDecibels                           KAudioDevicePropertyJackIsConnectedConstants = 'v'<<24 | 'o'<<16 | 'l'<<8 | 'd' // 'vold'
	KAudioDevicePropertyVolumeDecibelsToScalar                   KAudioDevicePropertyJackIsConnectedConstants = 'd'<<24 | 'b'<<16 | '2'<<8 | 'v' // 'db2v'
	KAudioDevicePropertyVolumeRangeDecibels                      KAudioDevicePropertyJackIsConnectedConstants = 'v'<<24 | 'd'<<16 | 'b'<<8 | '#' // 'vdb#'
	KAudioDevicePropertyVolumeScalar                             KAudioDevicePropertyJackIsConnectedConstants = 'v'<<24 | 'o'<<16 | 'l'<<8 | 'm' // 'volm'
	KAudioDevicePropertyVolumeScalarToDecibels                   KAudioDevicePropertyJackIsConnectedConstants = 'v'<<24 | '2'<<16 | 'd'<<8 | 'b' // 'v2db'
	KAudioDevicePropertyWantsControlsRestored                    KAudioDevicePropertyJackIsConnectedConstants = 'r'<<24 | 'e'<<16 | 's'<<8 | 'c' // 'resc'
	KAudioDevicePropertyWantsStreamFormatsRestored               KAudioDevicePropertyJackIsConnectedConstants = 'r'<<24 | 'e'<<16 | 's'<<8 | 'f' // 'resf'
)

func (e KAudioDevicePropertyJackIsConnectedConstants) String() string {
	switch e {
	case KAudioDevicePropertyChannelNominalLineLevel:
		return "KAudioDevicePropertyChannelNominalLineLevel"
	case KAudioDevicePropertyChannelNominalLineLevelNameForIDCFString:
		return "KAudioDevicePropertyChannelNominalLineLevelNameForIDCFString"
	case KAudioDevicePropertyChannelNominalLineLevels:
		return "KAudioDevicePropertyChannelNominalLineLevels"
	case KAudioDevicePropertyClipLight:
		return "KAudioDevicePropertyClipLight"
	case KAudioDevicePropertyClockSource:
		return "KAudioDevicePropertyClockSource"
	case KAudioDevicePropertyClockSourceKindForID:
		return "KAudioDevicePropertyClockSourceKindForID"
	case KAudioDevicePropertyClockSourceNameForIDCFString:
		return "KAudioDevicePropertyClockSourceNameForIDCFString"
	case KAudioDevicePropertyClockSources:
		return "KAudioDevicePropertyClockSources"
	case KAudioDevicePropertyDataSource:
		return "KAudioDevicePropertyDataSource"
	case KAudioDevicePropertyDataSourceKindForID:
		return "KAudioDevicePropertyDataSourceKindForID"
	case KAudioDevicePropertyDataSourceNameForIDCFString:
		return "KAudioDevicePropertyDataSourceNameForIDCFString"
	case KAudioDevicePropertyDataSources:
		return "KAudioDevicePropertyDataSources"
	case KAudioDevicePropertyHighPassFilterSetting:
		return "KAudioDevicePropertyHighPassFilterSetting"
	case KAudioDevicePropertyHighPassFilterSettingNameForIDCFString:
		return "KAudioDevicePropertyHighPassFilterSettingNameForIDCFString"
	case KAudioDevicePropertyHighPassFilterSettings:
		return "KAudioDevicePropertyHighPassFilterSettings"
	case KAudioDevicePropertyJackIsConnected:
		return "KAudioDevicePropertyJackIsConnected"
	case KAudioDevicePropertyListenback:
		return "KAudioDevicePropertyListenback"
	case KAudioDevicePropertyMute:
		return "KAudioDevicePropertyMute"
	case KAudioDevicePropertyPhantomPower:
		return "KAudioDevicePropertyPhantomPower"
	case KAudioDevicePropertyPhaseInvert:
		return "KAudioDevicePropertyPhaseInvert"
	case KAudioDevicePropertyPlayThru:
		return "KAudioDevicePropertyPlayThru"
	case KAudioDevicePropertyPlayThruDestination:
		return "KAudioDevicePropertyPlayThruDestination"
	case KAudioDevicePropertyPlayThruDestinationNameForIDCFString:
		return "KAudioDevicePropertyPlayThruDestinationNameForIDCFString"
	case KAudioDevicePropertyPlayThruDestinations:
		return "KAudioDevicePropertyPlayThruDestinations"
	case KAudioDevicePropertyPlayThruSolo:
		return "KAudioDevicePropertyPlayThruSolo"
	case KAudioDevicePropertyPlayThruStereoPan:
		return "KAudioDevicePropertyPlayThruStereoPan"
	case KAudioDevicePropertyPlayThruStereoPanChannels:
		return "KAudioDevicePropertyPlayThruStereoPanChannels"
	case KAudioDevicePropertyPlayThruVolumeDecibels:
		return "KAudioDevicePropertyPlayThruVolumeDecibels"
	case KAudioDevicePropertyPlayThruVolumeDecibelsToScalar:
		return "KAudioDevicePropertyPlayThruVolumeDecibelsToScalar"
	case KAudioDevicePropertyPlayThruVolumeRangeDecibels:
		return "KAudioDevicePropertyPlayThruVolumeRangeDecibels"
	case KAudioDevicePropertyPlayThruVolumeScalar:
		return "KAudioDevicePropertyPlayThruVolumeScalar"
	case KAudioDevicePropertyPlayThruVolumeScalarToDecibels:
		return "KAudioDevicePropertyPlayThruVolumeScalarToDecibels"
	case KAudioDevicePropertySolo:
		return "KAudioDevicePropertySolo"
	case KAudioDevicePropertyStereoPan:
		return "KAudioDevicePropertyStereoPan"
	case KAudioDevicePropertyStereoPanChannels:
		return "KAudioDevicePropertyStereoPanChannels"
	case KAudioDevicePropertySubMute:
		return "KAudioDevicePropertySubMute"
	case KAudioDevicePropertySubVolumeDecibels:
		return "KAudioDevicePropertySubVolumeDecibels"
	case KAudioDevicePropertySubVolumeDecibelsToScalar:
		return "KAudioDevicePropertySubVolumeDecibelsToScalar"
	case KAudioDevicePropertySubVolumeRangeDecibels:
		return "KAudioDevicePropertySubVolumeRangeDecibels"
	case KAudioDevicePropertySubVolumeScalar:
		return "KAudioDevicePropertySubVolumeScalar"
	case KAudioDevicePropertySubVolumeScalarToDecibels:
		return "KAudioDevicePropertySubVolumeScalarToDecibels"
	case KAudioDevicePropertyTalkback:
		return "KAudioDevicePropertyTalkback"
	case KAudioDevicePropertyVoiceActivityDetectionEnable:
		return "KAudioDevicePropertyVoiceActivityDetectionEnable"
	case KAudioDevicePropertyVoiceActivityDetectionState:
		return "KAudioDevicePropertyVoiceActivityDetectionState"
	case KAudioDevicePropertyVolumeDecibels:
		return "KAudioDevicePropertyVolumeDecibels"
	case KAudioDevicePropertyVolumeDecibelsToScalar:
		return "KAudioDevicePropertyVolumeDecibelsToScalar"
	case KAudioDevicePropertyVolumeRangeDecibels:
		return "KAudioDevicePropertyVolumeRangeDecibels"
	case KAudioDevicePropertyVolumeScalar:
		return "KAudioDevicePropertyVolumeScalar"
	case KAudioDevicePropertyVolumeScalarToDecibels:
		return "KAudioDevicePropertyVolumeScalarToDecibels"
	case KAudioDevicePropertyWantsControlsRestored:
		return "KAudioDevicePropertyWantsControlsRestored"
	case KAudioDevicePropertyWantsStreamFormatsRestored:
		return "KAudioDevicePropertyWantsStreamFormatsRestored"
	default:
		return fmt.Sprintf("KAudioDevicePropertyJackIsConnectedConstants(%d)", e)
	}
}

type KAudioDevicePropertyPlugInConstants uint32

const (
	KAudioDeviceProcessorOverload                KAudioDevicePropertyPlugInConstants = 'o'<<24 | 'v'<<16 | 'e'<<8 | 'r' // 'over'
	KAudioDevicePropertyActualSampleRate         KAudioDevicePropertyPlugInConstants = 'a'<<24 | 's'<<16 | 'r'<<8 | 't' // 'asrt'
	KAudioDevicePropertyBufferFrameSize          KAudioDevicePropertyPlugInConstants = 'f'<<24 | 's'<<16 | 'i'<<8 | 'z' // 'fsiz'
	KAudioDevicePropertyBufferFrameSizeRange     KAudioDevicePropertyPlugInConstants = 'f'<<24 | 's'<<16 | 'z'<<8 | '#' // 'fsz#'
	KAudioDevicePropertyClockDevice              KAudioDevicePropertyPlugInConstants = 'a'<<24 | 'p'<<16 | 'c'<<8 | 'd' // 'apcd'
	KAudioDevicePropertyDeviceHasChanged         KAudioDevicePropertyPlugInConstants = 'd'<<24 | 'i'<<16 | 'f'<<8 | 'f' // 'diff'
	KAudioDevicePropertyDeviceIsRunningSomewhere KAudioDevicePropertyPlugInConstants = 'g'<<24 | 'o'<<16 | 'n'<<8 | 'e' // 'gone'
	KAudioDevicePropertyHogMode                  KAudioDevicePropertyPlugInConstants = 'o'<<24 | 'i'<<16 | 'n'<<8 | 'k' // 'oink'
	KAudioDevicePropertyIOCycleUsage             KAudioDevicePropertyPlugInConstants = 'n'<<24 | 'c'<<16 | 'y'<<8 | 'c' // 'ncyc'
	KAudioDevicePropertyIOProcStreamUsage        KAudioDevicePropertyPlugInConstants = 's'<<24 | 'u'<<16 | 's'<<8 | 'e' // 'suse'
	KAudioDevicePropertyIOStoppedAbnormally      KAudioDevicePropertyPlugInConstants = 's'<<24 | 't'<<16 | 'p'<<8 | 'd' // 'stpd'
	// KAudioDevicePropertyIOThreadOSWorkgroup: The device’s workgroup object, which you use to coordinate your threads with the threads of the device.
	KAudioDevicePropertyIOThreadOSWorkgroup          KAudioDevicePropertyPlugInConstants = 'o'<<24 | 's'<<16 | 'w'<<8 | 'g' // 'oswg'
	KAudioDevicePropertyPlugIn                       KAudioDevicePropertyPlugInConstants = 'p'<<24 | 'l'<<16 | 'u'<<8 | 'g' // 'plug'
	KAudioDevicePropertyProcessMute                  KAudioDevicePropertyPlugInConstants = 'a'<<24 | 'p'<<16 | 'p'<<8 | 'm' // 'appm'
	KAudioDevicePropertyStreamConfiguration          KAudioDevicePropertyPlugInConstants = 's'<<24 | 'l'<<16 | 'a'<<8 | 'y' // 'slay'
	KAudioDevicePropertySuggestedReferenceDevice     KAudioDevicePropertyPlugInConstants = 'e'<<24 | 'o'<<16 | 'r'<<8 | 'd' // 'eord'
	KAudioDevicePropertyUsesVariableBufferFrameSizes KAudioDevicePropertyPlugInConstants = 'v'<<24 | 'f'<<16 | 's'<<8 | 'z' // 'vfsz'
)

func (e KAudioDevicePropertyPlugInConstants) String() string {
	switch e {
	case KAudioDeviceProcessorOverload:
		return "KAudioDeviceProcessorOverload"
	case KAudioDevicePropertyActualSampleRate:
		return "KAudioDevicePropertyActualSampleRate"
	case KAudioDevicePropertyBufferFrameSize:
		return "KAudioDevicePropertyBufferFrameSize"
	case KAudioDevicePropertyBufferFrameSizeRange:
		return "KAudioDevicePropertyBufferFrameSizeRange"
	case KAudioDevicePropertyClockDevice:
		return "KAudioDevicePropertyClockDevice"
	case KAudioDevicePropertyDeviceHasChanged:
		return "KAudioDevicePropertyDeviceHasChanged"
	case KAudioDevicePropertyDeviceIsRunningSomewhere:
		return "KAudioDevicePropertyDeviceIsRunningSomewhere"
	case KAudioDevicePropertyHogMode:
		return "KAudioDevicePropertyHogMode"
	case KAudioDevicePropertyIOCycleUsage:
		return "KAudioDevicePropertyIOCycleUsage"
	case KAudioDevicePropertyIOProcStreamUsage:
		return "KAudioDevicePropertyIOProcStreamUsage"
	case KAudioDevicePropertyIOStoppedAbnormally:
		return "KAudioDevicePropertyIOStoppedAbnormally"
	case KAudioDevicePropertyIOThreadOSWorkgroup:
		return "KAudioDevicePropertyIOThreadOSWorkgroup"
	case KAudioDevicePropertyPlugIn:
		return "KAudioDevicePropertyPlugIn"
	case KAudioDevicePropertyProcessMute:
		return "KAudioDevicePropertyProcessMute"
	case KAudioDevicePropertyStreamConfiguration:
		return "KAudioDevicePropertyStreamConfiguration"
	case KAudioDevicePropertySuggestedReferenceDevice:
		return "KAudioDevicePropertySuggestedReferenceDevice"
	case KAudioDevicePropertyUsesVariableBufferFrameSizes:
		return "KAudioDevicePropertyUsesVariableBufferFrameSizes"
	default:
		return fmt.Sprintf("KAudioDevicePropertyPlugInConstants(%d)", e)
	}
}

type KAudioDevicePropertyScope uint32

const (
	KAudioDevicePropertyScopeInput       KAudioDevicePropertyScope = 'i'<<24 | 'n'<<16 | 'p'<<8 | 't' // 'inpt'
	KAudioDevicePropertyScopeOutput      KAudioDevicePropertyScope = 'o'<<24 | 'u'<<16 | 't'<<8 | 'p' // 'outp'
	KAudioDevicePropertyScopePlayThrough KAudioDevicePropertyScope = 'p'<<24 | 't'<<16 | 'r'<<8 | 'u' // 'ptru'
)

func (e KAudioDevicePropertyScope) String() string {
	switch e {
	case KAudioDevicePropertyScopeInput:
		return "KAudioDevicePropertyScopeInput"
	case KAudioDevicePropertyScopeOutput:
		return "KAudioDevicePropertyScopeOutput"
	case KAudioDevicePropertyScopePlayThrough:
		return "KAudioDevicePropertyScopePlayThrough"
	default:
		return fmt.Sprintf("KAudioDevicePropertyScope(%d)", e)
	}
}

type KAudioDevicePropertyVolumeDecibelsToScalarTransferFunctionConstants uint32

const (
	KAudioDevicePropertyDriverShouldOwniSub                            KAudioDevicePropertyVolumeDecibelsToScalarTransferFunctionConstants = 'i'<<24 | 's'<<16 | 'u'<<8 | 'b' // 'isub'
	KAudioDevicePropertyPlayThruVolumeDecibelsToScalarTransferFunction KAudioDevicePropertyVolumeDecibelsToScalarTransferFunctionConstants = 'm'<<24 | 'v'<<16 | 't'<<8 | 'f' // 'mvtf'
	KAudioDevicePropertySubVolumeDecibelsToScalarTransferFunction      KAudioDevicePropertyVolumeDecibelsToScalarTransferFunctionConstants = 's'<<24 | 'v'<<16 | 't'<<8 | 'f' // 'svtf'
	KAudioDevicePropertyVolumeDecibelsToScalarTransferFunction         KAudioDevicePropertyVolumeDecibelsToScalarTransferFunctionConstants = 'v'<<24 | 'c'<<16 | 't'<<8 | 'f' // 'vctf'
)

func (e KAudioDevicePropertyVolumeDecibelsToScalarTransferFunctionConstants) String() string {
	switch e {
	case KAudioDevicePropertyDriverShouldOwniSub:
		return "KAudioDevicePropertyDriverShouldOwniSub"
	case KAudioDevicePropertyPlayThruVolumeDecibelsToScalarTransferFunction:
		return "KAudioDevicePropertyPlayThruVolumeDecibelsToScalarTransferFunction"
	case KAudioDevicePropertySubVolumeDecibelsToScalarTransferFunction:
		return "KAudioDevicePropertySubVolumeDecibelsToScalarTransferFunction"
	case KAudioDevicePropertyVolumeDecibelsToScalarTransferFunction:
		return "KAudioDevicePropertyVolumeDecibelsToScalarTransferFunction"
	default:
		return fmt.Sprintf("KAudioDevicePropertyVolumeDecibelsToScalarTransferFunctionConstants(%d)", e)
	}
}

type KAudioDevicePropertyZeroTimeStampPeriodConstants uint32

const (
	KAudioDevicePropertyClockAlgorithm      KAudioDevicePropertyZeroTimeStampPeriodConstants = 'c'<<24 | 'l'<<16 | 'o'<<8 | 'k' // 'clok'
	KAudioDevicePropertyClockIsStable       KAudioDevicePropertyZeroTimeStampPeriodConstants = 'c'<<24 | 's'<<16 | 't'<<8 | 'b' // 'cstb'
	KAudioDevicePropertyZeroTimeStampPeriod KAudioDevicePropertyZeroTimeStampPeriodConstants = 'r'<<24 | 'i'<<16 | 'n'<<8 | 'g' // 'ring'
)

func (e KAudioDevicePropertyZeroTimeStampPeriodConstants) String() string {
	switch e {
	case KAudioDevicePropertyClockAlgorithm:
		return "KAudioDevicePropertyClockAlgorithm"
	case KAudioDevicePropertyClockIsStable:
		return "KAudioDevicePropertyClockIsStable"
	case KAudioDevicePropertyZeroTimeStampPeriod:
		return "KAudioDevicePropertyZeroTimeStampPeriod"
	default:
		return fmt.Sprintf("KAudioDevicePropertyZeroTimeStampPeriodConstants(%d)", e)
	}
}

type KAudioDeviceStartTime uint32

const (
	KAudioDeviceStartTimeDontConsultDeviceFlag KAudioDeviceStartTime = 2
	KAudioDeviceStartTimeDontConsultHALFlag    KAudioDeviceStartTime = 4
	KAudioDeviceStartTimeIsInputFlag           KAudioDeviceStartTime = 1
)

func (e KAudioDeviceStartTime) String() string {
	switch e {
	case KAudioDeviceStartTimeDontConsultDeviceFlag:
		return "KAudioDeviceStartTimeDontConsultDeviceFlag"
	case KAudioDeviceStartTimeDontConsultHALFlag:
		return "KAudioDeviceStartTimeDontConsultHALFlag"
	case KAudioDeviceStartTimeIsInputFlag:
		return "KAudioDeviceStartTimeIsInputFlag"
	default:
		return fmt.Sprintf("KAudioDeviceStartTime(%d)", e)
	}
}

type KAudioDeviceTransportType uint32

const (
	KAudioDeviceTransportTypeAVB                       KAudioDeviceTransportType = 'e'<<24 | 'a'<<16 | 'v'<<8 | 'b' // 'eavb'
	KAudioDeviceTransportTypeAggregate                 KAudioDeviceTransportType = 'g'<<24 | 'r'<<16 | 'u'<<8 | 'p' // 'grup'
	KAudioDeviceTransportTypeAirPlay                   KAudioDeviceTransportType = 'a'<<24 | 'i'<<16 | 'r'<<8 | 'p' // 'airp'
	KAudioDeviceTransportTypeBluetooth                 KAudioDeviceTransportType = 'b'<<24 | 'l'<<16 | 'u'<<8 | 'e' // 'blue'
	KAudioDeviceTransportTypeBluetoothLE               KAudioDeviceTransportType = 'b'<<24 | 'l'<<16 | 'e'<<8 | 'a' // 'blea'
	KAudioDeviceTransportTypeBuiltIn                   KAudioDeviceTransportType = 'b'<<24 | 'l'<<16 | 't'<<8 | 'n' // 'bltn'
	KAudioDeviceTransportTypeContinuityCaptureWired    KAudioDeviceTransportType = 'c'<<24 | 'c'<<16 | 'w'<<8 | 'd' // 'ccwd'
	KAudioDeviceTransportTypeContinuityCaptureWireless KAudioDeviceTransportType = 'c'<<24 | 'c'<<16 | 'w'<<8 | 'l' // 'ccwl'
	KAudioDeviceTransportTypeDisplayPort               KAudioDeviceTransportType = 'd'<<24 | 'p'<<16 | 'r'<<8 | 't' // 'dprt'
	KAudioDeviceTransportTypeFireWire                  KAudioDeviceTransportType = '1'<<24 | '3'<<16 | '9'<<8 | '4' // '1394'
	KAudioDeviceTransportTypeHDMI                      KAudioDeviceTransportType = 'h'<<24 | 'd'<<16 | 'm'<<8 | 'i' // 'hdmi'
	KAudioDeviceTransportTypePCI                       KAudioDeviceTransportType = 'p'<<24 | 'c'<<16 | 'i'<<8 | ' ' // 'pci '
	KAudioDeviceTransportTypeThunderbolt               KAudioDeviceTransportType = 't'<<24 | 'h'<<16 | 'u'<<8 | 'n' // 'thun'
	KAudioDeviceTransportTypeUSB                       KAudioDeviceTransportType = 'u'<<24 | 's'<<16 | 'b'<<8 | ' ' // 'usb '
	KAudioDeviceTransportTypeUnknown                   KAudioDeviceTransportType = 0
	KAudioDeviceTransportTypeVirtual                   KAudioDeviceTransportType = 'v'<<24 | 'i'<<16 | 'r'<<8 | 't' // 'virt'
	// Deprecated.
	KAudioDeviceTransportTypeContinuityCapture KAudioDeviceTransportType = 'c'<<24 | 'c'<<16 | 'a'<<8 | 'p' // 'ccap'
)

func (e KAudioDeviceTransportType) String() string {
	switch e {
	case KAudioDeviceTransportTypeAVB:
		return "KAudioDeviceTransportTypeAVB"
	case KAudioDeviceTransportTypeAggregate:
		return "KAudioDeviceTransportTypeAggregate"
	case KAudioDeviceTransportTypeAirPlay:
		return "KAudioDeviceTransportTypeAirPlay"
	case KAudioDeviceTransportTypeBluetooth:
		return "KAudioDeviceTransportTypeBluetooth"
	case KAudioDeviceTransportTypeBluetoothLE:
		return "KAudioDeviceTransportTypeBluetoothLE"
	case KAudioDeviceTransportTypeBuiltIn:
		return "KAudioDeviceTransportTypeBuiltIn"
	case KAudioDeviceTransportTypeContinuityCaptureWired:
		return "KAudioDeviceTransportTypeContinuityCaptureWired"
	case KAudioDeviceTransportTypeContinuityCaptureWireless:
		return "KAudioDeviceTransportTypeContinuityCaptureWireless"
	case KAudioDeviceTransportTypeDisplayPort:
		return "KAudioDeviceTransportTypeDisplayPort"
	case KAudioDeviceTransportTypeFireWire:
		return "KAudioDeviceTransportTypeFireWire"
	case KAudioDeviceTransportTypeHDMI:
		return "KAudioDeviceTransportTypeHDMI"
	case KAudioDeviceTransportTypePCI:
		return "KAudioDeviceTransportTypePCI"
	case KAudioDeviceTransportTypeThunderbolt:
		return "KAudioDeviceTransportTypeThunderbolt"
	case KAudioDeviceTransportTypeUSB:
		return "KAudioDeviceTransportTypeUSB"
	case KAudioDeviceTransportTypeUnknown:
		return "KAudioDeviceTransportTypeUnknown"
	case KAudioDeviceTransportTypeVirtual:
		return "KAudioDeviceTransportTypeVirtual"
	case KAudioDeviceTransportTypeContinuityCapture:
		return "KAudioDeviceTransportTypeContinuityCapture"
	default:
		return fmt.Sprintf("KAudioDeviceTransportType(%d)", e)
	}
}

type KAudioDeviceTransportTypeAuto uint32

const (
	KAudioDeviceTransportTypeAutoAggregate KAudioDeviceTransportTypeAuto = 'f'<<24 | 'g'<<16 | 'r'<<8 | 'p' // 'fgrp'
)

func (e KAudioDeviceTransportTypeAuto) String() string {
	switch e {
	case KAudioDeviceTransportTypeAutoAggregate:
		return "KAudioDeviceTransportTypeAutoAggregate"
	default:
		return fmt.Sprintf("KAudioDeviceTransportTypeAuto(%d)", e)
	}
}

type KAudioDeviceUnknownConstants uint32

const (
	KAudioDeviceUnknown KAudioDeviceUnknownConstants = 0
)

func (e KAudioDeviceUnknownConstants) String() string {
	switch e {
	case KAudioDeviceUnknown:
		return "KAudioDeviceUnknown"
	default:
		return fmt.Sprintf("KAudioDeviceUnknownConstants(%d)", e)
	}
}

type KAudioEndPointClass uint32

const (
	KAudioEndPointClassID KAudioEndPointClass = 'e'<<24 | 'n'<<16 | 'd'<<8 | 'p' // 'endp'
)

func (e KAudioEndPointClass) String() string {
	switch e {
	case KAudioEndPointClassID:
		return "KAudioEndPointClassID"
	default:
		return fmt.Sprintf("KAudioEndPointClass(%d)", e)
	}
}

type KAudioEndPointDeviceClass uint32

const (
	KAudioEndPointDeviceClassID KAudioEndPointDeviceClass = 'e'<<24 | 'd'<<16 | 'e'<<8 | 'v' // 'edev'
)

func (e KAudioEndPointDeviceClass) String() string {
	switch e {
	case KAudioEndPointDeviceClassID:
		return "KAudioEndPointDeviceClassID"
	default:
		return fmt.Sprintf("KAudioEndPointDeviceClass(%d)", e)
	}
}

type KAudioEndPointDeviceProperty uint32

const (
	KAudioEndPointDevicePropertyComposition  KAudioEndPointDeviceProperty = 'a'<<24 | 'c'<<16 | 'o'<<8 | 'm' // 'acom'
	KAudioEndPointDevicePropertyEndPointList KAudioEndPointDeviceProperty = 'a'<<24 | 'g'<<16 | 'r'<<8 | 'p' // 'agrp'
	KAudioEndPointDevicePropertyIsPrivate    KAudioEndPointDeviceProperty = 'p'<<24 | 'r'<<16 | 'i'<<8 | 'v' // 'priv'
)

func (e KAudioEndPointDeviceProperty) String() string {
	switch e {
	case KAudioEndPointDevicePropertyComposition:
		return "KAudioEndPointDevicePropertyComposition"
	case KAudioEndPointDevicePropertyEndPointList:
		return "KAudioEndPointDevicePropertyEndPointList"
	case KAudioEndPointDevicePropertyIsPrivate:
		return "KAudioEndPointDevicePropertyIsPrivate"
	default:
		return fmt.Sprintf("KAudioEndPointDeviceProperty(%d)", e)
	}
}

type KAudioHardwareNoErrorConstants int32

const (
	KAudioDevicePermissionsError            KAudioHardwareNoErrorConstants = '!'<<24 | 'h'<<16 | 'o'<<8 | 'g' // '!hog'
	KAudioDeviceUnsupportedFormatError      KAudioHardwareNoErrorConstants = '!'<<24 | 'd'<<16 | 'a'<<8 | 't' // '!dat'
	KAudioHardwareBadDeviceError            KAudioHardwareNoErrorConstants = '!'<<24 | 'd'<<16 | 'e'<<8 | 'v' // '!dev'
	KAudioHardwareBadObjectError            KAudioHardwareNoErrorConstants = '!'<<24 | 'o'<<16 | 'b'<<8 | 'j' // '!obj'
	KAudioHardwareBadPropertySizeError      KAudioHardwareNoErrorConstants = '!'<<24 | 's'<<16 | 'i'<<8 | 'z' // '!siz'
	KAudioHardwareBadStreamError            KAudioHardwareNoErrorConstants = '!'<<24 | 's'<<16 | 't'<<8 | 'r' // '!str'
	KAudioHardwareIllegalOperationError     KAudioHardwareNoErrorConstants = 'n'<<24 | 'o'<<16 | 'p'<<8 | 'e' // 'nope'
	KAudioHardwareNoError                   KAudioHardwareNoErrorConstants = 0
	KAudioHardwareNotReadyError             KAudioHardwareNoErrorConstants = 'n'<<24 | 'r'<<16 | 'd'<<8 | 'y' // 'nrdy'
	KAudioHardwareNotRunningError           KAudioHardwareNoErrorConstants = 's'<<24 | 't'<<16 | 'o'<<8 | 'p' // 'stop'
	KAudioHardwareUnknownPropertyError      KAudioHardwareNoErrorConstants = 'w'<<24 | 'h'<<16 | 'o'<<8 | '?' // 'who?'
	KAudioHardwareUnspecifiedError          KAudioHardwareNoErrorConstants = 'w'<<24 | 'h'<<16 | 'a'<<8 | 't' // 'what'
	KAudioHardwareUnsupportedOperationError KAudioHardwareNoErrorConstants = 'u'<<24 | 'n'<<16 | 'o'<<8 | 'p' // 'unop'
)

func (e KAudioHardwareNoErrorConstants) String() string {
	switch e {
	case KAudioDevicePermissionsError:
		return "KAudioDevicePermissionsError"
	case KAudioDeviceUnsupportedFormatError:
		return "KAudioDeviceUnsupportedFormatError"
	case KAudioHardwareBadDeviceError:
		return "KAudioHardwareBadDeviceError"
	case KAudioHardwareBadObjectError:
		return "KAudioHardwareBadObjectError"
	case KAudioHardwareBadPropertySizeError:
		return "KAudioHardwareBadPropertySizeError"
	case KAudioHardwareBadStreamError:
		return "KAudioHardwareBadStreamError"
	case KAudioHardwareIllegalOperationError:
		return "KAudioHardwareIllegalOperationError"
	case KAudioHardwareNoError:
		return "KAudioHardwareNoError"
	case KAudioHardwareNotReadyError:
		return "KAudioHardwareNotReadyError"
	case KAudioHardwareNotRunningError:
		return "KAudioHardwareNotRunningError"
	case KAudioHardwareUnknownPropertyError:
		return "KAudioHardwareUnknownPropertyError"
	case KAudioHardwareUnspecifiedError:
		return "KAudioHardwareUnspecifiedError"
	case KAudioHardwareUnsupportedOperationError:
		return "KAudioHardwareUnsupportedOperationError"
	default:
		return fmt.Sprintf("KAudioHardwareNoErrorConstants(%d)", e)
	}
}

type KAudioHardwarePropertyBootChimeVolume uint32

const (
	KAudioHardwarePropertyBootChimeVolumeDecibels                         KAudioHardwarePropertyBootChimeVolume = 'b'<<24 | 'b'<<16 | 'v'<<8 | 'd' // 'bbvd'
	KAudioHardwarePropertyBootChimeVolumeDecibelsToScalar                 KAudioHardwarePropertyBootChimeVolume = 'b'<<24 | 'd'<<16 | '2'<<8 | 'v' // 'bd2v'
	KAudioHardwarePropertyBootChimeVolumeDecibelsToScalarTransferFunction KAudioHardwarePropertyBootChimeVolume = 'b'<<24 | 'v'<<16 | 't'<<8 | 'f' // 'bvtf'
	KAudioHardwarePropertyBootChimeVolumeRangeDecibels                    KAudioHardwarePropertyBootChimeVolume = 'b'<<24 | 'b'<<16 | 'd'<<8 | '#' // 'bbd#'
	KAudioHardwarePropertyBootChimeVolumeScalar                           KAudioHardwarePropertyBootChimeVolume = 'b'<<24 | 'b'<<16 | 'v'<<8 | 's' // 'bbvs'
	KAudioHardwarePropertyBootChimeVolumeScalarToDecibels                 KAudioHardwarePropertyBootChimeVolume = 'b'<<24 | 'v'<<16 | '2'<<8 | 'd' // 'bv2d'
)

func (e KAudioHardwarePropertyBootChimeVolume) String() string {
	switch e {
	case KAudioHardwarePropertyBootChimeVolumeDecibels:
		return "KAudioHardwarePropertyBootChimeVolumeDecibels"
	case KAudioHardwarePropertyBootChimeVolumeDecibelsToScalar:
		return "KAudioHardwarePropertyBootChimeVolumeDecibelsToScalar"
	case KAudioHardwarePropertyBootChimeVolumeDecibelsToScalarTransferFunction:
		return "KAudioHardwarePropertyBootChimeVolumeDecibelsToScalarTransferFunction"
	case KAudioHardwarePropertyBootChimeVolumeRangeDecibels:
		return "KAudioHardwarePropertyBootChimeVolumeRangeDecibels"
	case KAudioHardwarePropertyBootChimeVolumeScalar:
		return "KAudioHardwarePropertyBootChimeVolumeScalar"
	case KAudioHardwarePropertyBootChimeVolumeScalarToDecibels:
		return "KAudioHardwarePropertyBootChimeVolumeScalarToDecibels"
	default:
		return fmt.Sprintf("KAudioHardwarePropertyBootChimeVolume(%d)", e)
	}
}

type KAudioHardwarePropertyDevicesConstants uint32

const (
	KAudioHardwarePropertyBoxList                             KAudioHardwarePropertyDevicesConstants = 'b'<<24 | 'o'<<16 | 'x'<<8 | '#' // 'box#'
	KAudioHardwarePropertyClockDeviceList                     KAudioHardwarePropertyDevicesConstants = 'c'<<24 | 'l'<<16 | 'k'<<8 | '#' // 'clk#'
	KAudioHardwarePropertyDefaultInputDevice                  KAudioHardwarePropertyDevicesConstants = 'd'<<24 | 'I'<<16 | 'n'<<8 | ' ' // 'dIn '
	KAudioHardwarePropertyDefaultOutputDevice                 KAudioHardwarePropertyDevicesConstants = 'd'<<24 | 'O'<<16 | 'u'<<8 | 't' // 'dOut'
	KAudioHardwarePropertyDefaultSystemOutputDevice           KAudioHardwarePropertyDevicesConstants = 's'<<24 | 'O'<<16 | 'u'<<8 | 't' // 'sOut'
	KAudioHardwarePropertyDevices                             KAudioHardwarePropertyDevicesConstants = 'd'<<24 | 'e'<<16 | 'v'<<8 | '#' // 'dev#'
	KAudioHardwarePropertyHogModeIsAllowed                    KAudioHardwarePropertyDevicesConstants = 'h'<<24 | 'o'<<16 | 'g'<<8 | 'r' // 'hogr'
	KAudioHardwarePropertyIsInitingOrExiting                  KAudioHardwarePropertyDevicesConstants = 'i'<<24 | 'n'<<16 | 'o'<<8 | 't' // 'inot'
	KAudioHardwarePropertyMixStereoToMono                     KAudioHardwarePropertyDevicesConstants = 's'<<24 | 't'<<16 | 'm'<<8 | 'o' // 'stmo'
	KAudioHardwarePropertyPlugInList                          KAudioHardwarePropertyDevicesConstants = 'p'<<24 | 'l'<<16 | 'g'<<8 | '#' // 'plg#'
	KAudioHardwarePropertyPowerHint                           KAudioHardwarePropertyDevicesConstants = 'p'<<24 | 'o'<<16 | 'w'<<8 | 'h' // 'powh'
	KAudioHardwarePropertyProcessInputMute                    KAudioHardwarePropertyDevicesConstants = 'p'<<24 | 'm'<<16 | 'i'<<8 | 'n' // 'pmin'
	KAudioHardwarePropertyProcessIsAudible                    KAudioHardwarePropertyDevicesConstants = 'p'<<24 | 'm'<<16 | 'u'<<8 | 't' // 'pmut'
	KAudioHardwarePropertyProcessIsMain                       KAudioHardwarePropertyDevicesConstants = 'm'<<24 | 'a'<<16 | 'i'<<8 | 'n' // 'main'
	KAudioHardwarePropertyProcessObjectList                   KAudioHardwarePropertyDevicesConstants = 'p'<<24 | 'r'<<16 | 's'<<8 | '#' // 'prs#'
	KAudioHardwarePropertyServiceRestarted                    KAudioHardwarePropertyDevicesConstants = 's'<<24 | 'r'<<16 | 's'<<8 | 't' // 'srst'
	KAudioHardwarePropertySleepingIsAllowed                   KAudioHardwarePropertyDevicesConstants = 's'<<24 | 'l'<<16 | 'e'<<8 | 'p' // 'slep'
	KAudioHardwarePropertyTapList                             KAudioHardwarePropertyDevicesConstants = 't'<<24 | 'p'<<16 | 's'<<8 | '#' // 'tps#'
	KAudioHardwarePropertyTranslateBundleIDToPlugIn           KAudioHardwarePropertyDevicesConstants = 'b'<<24 | 'i'<<16 | 'd'<<8 | 'p' // 'bidp'
	KAudioHardwarePropertyTranslateBundleIDToTransportManager KAudioHardwarePropertyDevicesConstants = 't'<<24 | 'm'<<16 | 'b'<<8 | 'i' // 'tmbi'
	KAudioHardwarePropertyTranslatePIDToProcessObject         KAudioHardwarePropertyDevicesConstants = 'i'<<24 | 'd'<<16 | '2'<<8 | 'p' // 'id2p'
	KAudioHardwarePropertyTranslateUIDToBox                   KAudioHardwarePropertyDevicesConstants = 'u'<<24 | 'i'<<16 | 'd'<<8 | 'b' // 'uidb'
	KAudioHardwarePropertyTranslateUIDToClockDevice           KAudioHardwarePropertyDevicesConstants = 'u'<<24 | 'i'<<16 | 'd'<<8 | 'c' // 'uidc'
	KAudioHardwarePropertyTranslateUIDToDevice                KAudioHardwarePropertyDevicesConstants = 'u'<<24 | 'i'<<16 | 'd'<<8 | 'd' // 'uidd'
	KAudioHardwarePropertyTranslateUIDToTap                   KAudioHardwarePropertyDevicesConstants = 'u'<<24 | 'i'<<16 | 'd'<<8 | 't' // 'uidt'
	KAudioHardwarePropertyTransportManagerList                KAudioHardwarePropertyDevicesConstants = 't'<<24 | 'm'<<16 | 'g'<<8 | '#' // 'tmg#'
	KAudioHardwarePropertyUnloadingIsAllowed                  KAudioHardwarePropertyDevicesConstants = 'u'<<24 | 'n'<<16 | 'l'<<8 | 'd' // 'unld'
	KAudioHardwarePropertyUserIDChanged                       KAudioHardwarePropertyDevicesConstants = 'e'<<24 | 'u'<<16 | 'i'<<8 | 'd' // 'euid'
	KAudioHardwarePropertyUserSessionIsActiveOrHeadless       KAudioHardwarePropertyDevicesConstants = 'u'<<24 | 's'<<16 | 'e'<<8 | 'r' // 'user'
)

func (e KAudioHardwarePropertyDevicesConstants) String() string {
	switch e {
	case KAudioHardwarePropertyBoxList:
		return "KAudioHardwarePropertyBoxList"
	case KAudioHardwarePropertyClockDeviceList:
		return "KAudioHardwarePropertyClockDeviceList"
	case KAudioHardwarePropertyDefaultInputDevice:
		return "KAudioHardwarePropertyDefaultInputDevice"
	case KAudioHardwarePropertyDefaultOutputDevice:
		return "KAudioHardwarePropertyDefaultOutputDevice"
	case KAudioHardwarePropertyDefaultSystemOutputDevice:
		return "KAudioHardwarePropertyDefaultSystemOutputDevice"
	case KAudioHardwarePropertyDevices:
		return "KAudioHardwarePropertyDevices"
	case KAudioHardwarePropertyHogModeIsAllowed:
		return "KAudioHardwarePropertyHogModeIsAllowed"
	case KAudioHardwarePropertyIsInitingOrExiting:
		return "KAudioHardwarePropertyIsInitingOrExiting"
	case KAudioHardwarePropertyMixStereoToMono:
		return "KAudioHardwarePropertyMixStereoToMono"
	case KAudioHardwarePropertyPlugInList:
		return "KAudioHardwarePropertyPlugInList"
	case KAudioHardwarePropertyPowerHint:
		return "KAudioHardwarePropertyPowerHint"
	case KAudioHardwarePropertyProcessInputMute:
		return "KAudioHardwarePropertyProcessInputMute"
	case KAudioHardwarePropertyProcessIsAudible:
		return "KAudioHardwarePropertyProcessIsAudible"
	case KAudioHardwarePropertyProcessIsMain:
		return "KAudioHardwarePropertyProcessIsMain"
	case KAudioHardwarePropertyProcessObjectList:
		return "KAudioHardwarePropertyProcessObjectList"
	case KAudioHardwarePropertyServiceRestarted:
		return "KAudioHardwarePropertyServiceRestarted"
	case KAudioHardwarePropertySleepingIsAllowed:
		return "KAudioHardwarePropertySleepingIsAllowed"
	case KAudioHardwarePropertyTapList:
		return "KAudioHardwarePropertyTapList"
	case KAudioHardwarePropertyTranslateBundleIDToPlugIn:
		return "KAudioHardwarePropertyTranslateBundleIDToPlugIn"
	case KAudioHardwarePropertyTranslateBundleIDToTransportManager:
		return "KAudioHardwarePropertyTranslateBundleIDToTransportManager"
	case KAudioHardwarePropertyTranslatePIDToProcessObject:
		return "KAudioHardwarePropertyTranslatePIDToProcessObject"
	case KAudioHardwarePropertyTranslateUIDToBox:
		return "KAudioHardwarePropertyTranslateUIDToBox"
	case KAudioHardwarePropertyTranslateUIDToClockDevice:
		return "KAudioHardwarePropertyTranslateUIDToClockDevice"
	case KAudioHardwarePropertyTranslateUIDToDevice:
		return "KAudioHardwarePropertyTranslateUIDToDevice"
	case KAudioHardwarePropertyTranslateUIDToTap:
		return "KAudioHardwarePropertyTranslateUIDToTap"
	case KAudioHardwarePropertyTransportManagerList:
		return "KAudioHardwarePropertyTransportManagerList"
	case KAudioHardwarePropertyUnloadingIsAllowed:
		return "KAudioHardwarePropertyUnloadingIsAllowed"
	case KAudioHardwarePropertyUserIDChanged:
		return "KAudioHardwarePropertyUserIDChanged"
	case KAudioHardwarePropertyUserSessionIsActiveOrHeadless:
		return "KAudioHardwarePropertyUserSessionIsActiveOrHeadless"
	default:
		return fmt.Sprintf("KAudioHardwarePropertyDevicesConstants(%d)", e)
	}
}

type KAudioHardwarePropertyRunLoopConstants uint32

const (
	KAudioHardwarePropertyDeviceForUID      KAudioHardwarePropertyRunLoopConstants = 'd'<<24 | 'u'<<16 | 'i'<<8 | 'd' // 'duid'
	KAudioHardwarePropertyPlugInForBundleID KAudioHardwarePropertyRunLoopConstants = 'p'<<24 | 'i'<<16 | 'b'<<8 | 'i' // 'pibi'
	KAudioHardwarePropertyRunLoop           KAudioHardwarePropertyRunLoopConstants = 'r'<<24 | 'n'<<16 | 'l'<<8 | 'p' // 'rnlp'
	// Deprecated: use kAudioHardwarePropertyProcessIsMain.
	KAudioHardwarePropertyProcessIsMaster KAudioHardwarePropertyRunLoopConstants = 'm'<<24 | 'a'<<16 | 's'<<8 | 't' // 'mast'
)

func (e KAudioHardwarePropertyRunLoopConstants) String() string {
	switch e {
	case KAudioHardwarePropertyDeviceForUID:
		return "KAudioHardwarePropertyDeviceForUID"
	case KAudioHardwarePropertyPlugInForBundleID:
		return "KAudioHardwarePropertyPlugInForBundleID"
	case KAudioHardwarePropertyRunLoop:
		return "KAudioHardwarePropertyRunLoop"
	case KAudioHardwarePropertyProcessIsMaster:
		return "KAudioHardwarePropertyProcessIsMaster"
	default:
		return fmt.Sprintf("KAudioHardwarePropertyRunLoopConstants(%d)", e)
	}
}

type KAudioISubOwnerControlClass uint32

const (
	KAudioISubOwnerControlClassID KAudioISubOwnerControlClass = 'a'<<24 | 't'<<16 | 'c'<<8 | 'h' // 'atch'
)

func (e KAudioISubOwnerControlClass) String() string {
	switch e {
	case KAudioISubOwnerControlClassID:
		return "KAudioISubOwnerControlClassID"
	default:
		return fmt.Sprintf("KAudioISubOwnerControlClass(%d)", e)
	}
}

type KAudioLevelControlClassIDConstants uint32

const (
	KAudioLFEVolumeControlClassID KAudioLevelControlClassIDConstants = 's'<<24 | 'u'<<16 | 'b'<<8 | 'v' // 'subv'
	KAudioLevelControlClassID     KAudioLevelControlClassIDConstants = 'l'<<24 | 'e'<<16 | 'v'<<8 | 'l' // 'levl'
	KAudioVolumeControlClassID    KAudioLevelControlClassIDConstants = 'v'<<24 | 'l'<<16 | 'm'<<8 | 'e' // 'vlme'
)

func (e KAudioLevelControlClassIDConstants) String() string {
	switch e {
	case KAudioLFEVolumeControlClassID:
		return "KAudioLFEVolumeControlClassID"
	case KAudioLevelControlClassID:
		return "KAudioLevelControlClassID"
	case KAudioVolumeControlClassID:
		return "KAudioVolumeControlClassID"
	default:
		return fmt.Sprintf("KAudioLevelControlClassIDConstants(%d)", e)
	}
}

type KAudioLevelControlProperty uint32

const (
	KAudioLevelControlPropertyConvertDecibelsToScalar KAudioLevelControlProperty = 'l'<<24 | 'c'<<16 | 'd'<<8 | 's' // 'lcds'
	KAudioLevelControlPropertyConvertScalarToDecibels KAudioLevelControlProperty = 'l'<<24 | 'c'<<16 | 's'<<8 | 'd' // 'lcsd'
	KAudioLevelControlPropertyDecibelRange            KAudioLevelControlProperty = 'l'<<24 | 'c'<<16 | 'd'<<8 | 'r' // 'lcdr'
	KAudioLevelControlPropertyDecibelValue            KAudioLevelControlProperty = 'l'<<24 | 'c'<<16 | 'd'<<8 | 'v' // 'lcdv'
	KAudioLevelControlPropertyScalarValue             KAudioLevelControlProperty = 'l'<<24 | 'c'<<16 | 's'<<8 | 'v' // 'lcsv'
)

func (e KAudioLevelControlProperty) String() string {
	switch e {
	case KAudioLevelControlPropertyConvertDecibelsToScalar:
		return "KAudioLevelControlPropertyConvertDecibelsToScalar"
	case KAudioLevelControlPropertyConvertScalarToDecibels:
		return "KAudioLevelControlPropertyConvertScalarToDecibels"
	case KAudioLevelControlPropertyDecibelRange:
		return "KAudioLevelControlPropertyDecibelRange"
	case KAudioLevelControlPropertyDecibelValue:
		return "KAudioLevelControlPropertyDecibelValue"
	case KAudioLevelControlPropertyScalarValue:
		return "KAudioLevelControlPropertyScalarValue"
	default:
		return fmt.Sprintf("KAudioLevelControlProperty(%d)", e)
	}
}

type KAudioLevelControlPropertyDecibelsToScalarTransfer uint32

const (
	KAudioLevelControlPropertyDecibelsToScalarTransferFunction KAudioLevelControlPropertyDecibelsToScalarTransfer = 'l'<<24 | 'c'<<16 | 't'<<8 | 'f' // 'lctf'
)

func (e KAudioLevelControlPropertyDecibelsToScalarTransfer) String() string {
	switch e {
	case KAudioLevelControlPropertyDecibelsToScalarTransferFunction:
		return "KAudioLevelControlPropertyDecibelsToScalarTransferFunction"
	default:
		return fmt.Sprintf("KAudioLevelControlPropertyDecibelsToScalarTransfer(%d)", e)
	}
}

type KAudioObject uint32

const (
	KAudioObjectUnknown KAudioObject = 0
)

func (e KAudioObject) String() string {
	switch e {
	case KAudioObjectUnknown:
		return "KAudioObjectUnknown"
	default:
		return fmt.Sprintf("KAudioObject(%d)", e)
	}
}

type KAudioObjectClass uint32

const (
	KAudioObjectClassID KAudioObjectClass = 'a'<<24 | 'o'<<16 | 'b'<<8 | 'j' // 'aobj'
)

func (e KAudioObjectClass) String() string {
	switch e {
	case KAudioObjectClassID:
		return "KAudioObjectClassID"
	default:
		return fmt.Sprintf("KAudioObjectClass(%d)", e)
	}
}

type KAudioObjectClassIDConstants uint32

const (
	KAudioObjectClassIDWildcard KAudioObjectClassIDConstants = '*'<<24 | '*'<<16 | '*'<<8 | '*' // '****'
)

func (e KAudioObjectClassIDConstants) String() string {
	switch e {
	case KAudioObjectClassIDWildcard:
		return "KAudioObjectClassIDWildcard"
	default:
		return fmt.Sprintf("KAudioObjectClassIDConstants(%d)", e)
	}
}

type KAudioObjectPlugIn uint32

const (
	KAudioObjectPlugInObject KAudioObjectPlugIn = 1
)

func (e KAudioObjectPlugIn) String() string {
	switch e {
	case KAudioObjectPlugInObject:
		return "KAudioObjectPlugInObject"
	default:
		return fmt.Sprintf("KAudioObjectPlugIn(%d)", e)
	}
}

type KAudioObjectPropertyBaseClassConstants uint32

const (
	KAudioObjectPropertyBaseClass           KAudioObjectPropertyBaseClassConstants = 'b'<<24 | 'c'<<16 | 'l'<<8 | 's' // 'bcls'
	KAudioObjectPropertyClass               KAudioObjectPropertyBaseClassConstants = 'c'<<24 | 'l'<<16 | 'a'<<8 | 's' // 'clas'
	KAudioObjectPropertyElementCategoryName KAudioObjectPropertyBaseClassConstants = 'l'<<24 | 'c'<<16 | 'c'<<8 | 'n' // 'lccn'
	KAudioObjectPropertyElementName         KAudioObjectPropertyBaseClassConstants = 'l'<<24 | 'c'<<16 | 'h'<<8 | 'n' // 'lchn'
	KAudioObjectPropertyElementNumberName   KAudioObjectPropertyBaseClassConstants = 'l'<<24 | 'c'<<16 | 'n'<<8 | 'n' // 'lcnn'
	KAudioObjectPropertyFirmwareVersion     KAudioObjectPropertyBaseClassConstants = 'f'<<24 | 'w'<<16 | 'v'<<8 | 'n' // 'fwvn'
	KAudioObjectPropertyIdentify            KAudioObjectPropertyBaseClassConstants = 'i'<<24 | 'd'<<16 | 'e'<<8 | 'n' // 'iden'
	KAudioObjectPropertyManufacturer        KAudioObjectPropertyBaseClassConstants = 'l'<<24 | 'm'<<16 | 'a'<<8 | 'k' // 'lmak'
	KAudioObjectPropertyModelName           KAudioObjectPropertyBaseClassConstants = 'l'<<24 | 'm'<<16 | 'o'<<8 | 'd' // 'lmod'
	KAudioObjectPropertyName                KAudioObjectPropertyBaseClassConstants = 'l'<<24 | 'n'<<16 | 'a'<<8 | 'm' // 'lnam'
	KAudioObjectPropertyOwnedObjects        KAudioObjectPropertyBaseClassConstants = 'o'<<24 | 'w'<<16 | 'n'<<8 | 'd' // 'ownd'
	KAudioObjectPropertyOwner               KAudioObjectPropertyBaseClassConstants = 's'<<24 | 't'<<16 | 'd'<<8 | 'v' // 'stdv'
	KAudioObjectPropertySerialNumber        KAudioObjectPropertyBaseClassConstants = 's'<<24 | 'n'<<16 | 'u'<<8 | 'm' // 'snum'
)

func (e KAudioObjectPropertyBaseClassConstants) String() string {
	switch e {
	case KAudioObjectPropertyBaseClass:
		return "KAudioObjectPropertyBaseClass"
	case KAudioObjectPropertyClass:
		return "KAudioObjectPropertyClass"
	case KAudioObjectPropertyElementCategoryName:
		return "KAudioObjectPropertyElementCategoryName"
	case KAudioObjectPropertyElementName:
		return "KAudioObjectPropertyElementName"
	case KAudioObjectPropertyElementNumberName:
		return "KAudioObjectPropertyElementNumberName"
	case KAudioObjectPropertyFirmwareVersion:
		return "KAudioObjectPropertyFirmwareVersion"
	case KAudioObjectPropertyIdentify:
		return "KAudioObjectPropertyIdentify"
	case KAudioObjectPropertyManufacturer:
		return "KAudioObjectPropertyManufacturer"
	case KAudioObjectPropertyModelName:
		return "KAudioObjectPropertyModelName"
	case KAudioObjectPropertyName:
		return "KAudioObjectPropertyName"
	case KAudioObjectPropertyOwnedObjects:
		return "KAudioObjectPropertyOwnedObjects"
	case KAudioObjectPropertyOwner:
		return "KAudioObjectPropertyOwner"
	case KAudioObjectPropertySerialNumber:
		return "KAudioObjectPropertySerialNumber"
	default:
		return fmt.Sprintf("KAudioObjectPropertyBaseClassConstants(%d)", e)
	}
}

type KAudioObjectPropertyCreatorConstants uint32

const (
	KAudioObjectPropertyCreator         KAudioObjectPropertyCreatorConstants = 'o'<<24 | 'p'<<16 | 'l'<<8 | 'g' // 'oplg'
	KAudioObjectPropertyListenerAdded   KAudioObjectPropertyCreatorConstants = 'l'<<24 | 'i'<<16 | 's'<<8 | 'a' // 'lisa'
	KAudioObjectPropertyListenerRemoved KAudioObjectPropertyCreatorConstants = 'l'<<24 | 'i'<<16 | 's'<<8 | 'r' // 'lisr'
)

func (e KAudioObjectPropertyCreatorConstants) String() string {
	switch e {
	case KAudioObjectPropertyCreator:
		return "KAudioObjectPropertyCreator"
	case KAudioObjectPropertyListenerAdded:
		return "KAudioObjectPropertyListenerAdded"
	case KAudioObjectPropertyListenerRemoved:
		return "KAudioObjectPropertyListenerRemoved"
	default:
		return fmt.Sprintf("KAudioObjectPropertyCreatorConstants(%d)", e)
	}
}

type KAudioObjectPropertyCustomPropertyInfo uint32

const (
	KAudioObjectPropertyCustomPropertyInfoList KAudioObjectPropertyCustomPropertyInfo = 'c'<<24 | 'u'<<16 | 's'<<8 | 't' // 'cust'
)

func (e KAudioObjectPropertyCustomPropertyInfo) String() string {
	switch e {
	case KAudioObjectPropertyCustomPropertyInfoList:
		return "KAudioObjectPropertyCustomPropertyInfoList"
	default:
		return fmt.Sprintf("KAudioObjectPropertyCustomPropertyInfo(%d)", e)
	}
}

type KAudioObjectPropertyElement uint32

const (
	KAudioObjectPropertyElementWildcard KAudioObjectPropertyElement = 0xffffffff
)

func (e KAudioObjectPropertyElement) String() string {
	switch e {
	case KAudioObjectPropertyElementWildcard:
		return "KAudioObjectPropertyElementWildcard"
	default:
		return fmt.Sprintf("KAudioObjectPropertyElement(%d)", e)
	}
}

type KAudioObjectPropertyScope uint32

const (
	KAudioObjectPropertyScopeWildcard KAudioObjectPropertyScope = '*'<<24 | '*'<<16 | '*'<<8 | '*' // '****'
)

func (e KAudioObjectPropertyScope) String() string {
	switch e {
	case KAudioObjectPropertyScopeWildcard:
		return "KAudioObjectPropertyScopeWildcard"
	default:
		return fmt.Sprintf("KAudioObjectPropertyScope(%d)", e)
	}
}

type KAudioObjectPropertyScopeGlobalConstants uint32

const (
	KAudioObjectPropertyElementMain      KAudioObjectPropertyScopeGlobalConstants = 0
	KAudioObjectPropertyScopeGlobal      KAudioObjectPropertyScopeGlobalConstants = 'g'<<24 | 'l'<<16 | 'o'<<8 | 'b' // 'glob'
	KAudioObjectPropertyScopeInput       KAudioObjectPropertyScopeGlobalConstants = 'i'<<24 | 'n'<<16 | 'p'<<8 | 't' // 'inpt'
	KAudioObjectPropertyScopeOutput      KAudioObjectPropertyScopeGlobalConstants = 'o'<<24 | 'u'<<16 | 't'<<8 | 'p' // 'outp'
	KAudioObjectPropertyScopePlayThrough KAudioObjectPropertyScopeGlobalConstants = 'p'<<24 | 't'<<16 | 'r'<<8 | 'u' // 'ptru'
	// Deprecated: use KAudioObjectPropertyElementMain.
	KAudioObjectPropertyElementMaster KAudioObjectPropertyScopeGlobalConstants = 0
)

func (e KAudioObjectPropertyScopeGlobalConstants) String() string {
	switch e {
	case KAudioObjectPropertyElementMain:
		return "KAudioObjectPropertyElementMain"
	case KAudioObjectPropertyScopeGlobal:
		return "KAudioObjectPropertyScopeGlobal"
	case KAudioObjectPropertyScopeInput:
		return "KAudioObjectPropertyScopeInput"
	case KAudioObjectPropertyScopeOutput:
		return "KAudioObjectPropertyScopeOutput"
	case KAudioObjectPropertyScopePlayThrough:
		return "KAudioObjectPropertyScopePlayThrough"
	default:
		return fmt.Sprintf("KAudioObjectPropertyScopeGlobalConstants(%d)", e)
	}
}

type KAudioObjectPropertySelector uint32

const (
	KAudioObjectPropertySelectorWildcard KAudioObjectPropertySelector = '*'<<24 | '*'<<16 | '*'<<8 | '*' // '****'
)

func (e KAudioObjectPropertySelector) String() string {
	switch e {
	case KAudioObjectPropertySelectorWildcard:
		return "KAudioObjectPropertySelectorWildcard"
	default:
		return fmt.Sprintf("KAudioObjectPropertySelector(%d)", e)
	}
}

type KAudioObjectSystem int32

const (
	KAudioObjectSystemObject KAudioObjectSystem = 1
)

func (e KAudioObjectSystem) String() string {
	switch e {
	case KAudioObjectSystemObject:
		return "KAudioObjectSystemObject"
	default:
		return fmt.Sprintf("KAudioObjectSystem(%d)", e)
	}
}

type KAudioPlugIn uint32

const (
	KAudioPlugInCreateAggregateDevice  KAudioPlugIn = 'c'<<24 | 'a'<<16 | 'g'<<8 | 'g' // 'cagg'
	KAudioPlugInDestroyAggregateDevice KAudioPlugIn = 'd'<<24 | 'a'<<16 | 'g'<<8 | 'g' // 'dagg'
)

func (e KAudioPlugIn) String() string {
	switch e {
	case KAudioPlugInCreateAggregateDevice:
		return "KAudioPlugInCreateAggregateDevice"
	case KAudioPlugInDestroyAggregateDevice:
		return "KAudioPlugInDestroyAggregateDevice"
	default:
		return fmt.Sprintf("KAudioPlugIn(%d)", e)
	}
}

type KAudioPlugInClass uint32

const (
	KAudioPlugInClassID KAudioPlugInClass = 'a'<<24 | 'p'<<16 | 'l'<<8 | 'g' // 'aplg'
)

func (e KAudioPlugInClass) String() string {
	switch e {
	case KAudioPlugInClassID:
		return "KAudioPlugInClassID"
	default:
		return fmt.Sprintf("KAudioPlugInClass(%d)", e)
	}
}

type KAudioPlugInProperty uint32

const (
	KAudioPlugInPropertyBoxList                   KAudioPlugInProperty = 'b'<<24 | 'o'<<16 | 'x'<<8 | '#' // 'box#'
	KAudioPlugInPropertyBundleID                  KAudioPlugInProperty = 'p'<<24 | 'i'<<16 | 'i'<<8 | 'd' // 'piid'
	KAudioPlugInPropertyClockDeviceList           KAudioPlugInProperty = 'c'<<24 | 'l'<<16 | 'k'<<8 | '#' // 'clk#'
	KAudioPlugInPropertyDeviceList                KAudioPlugInProperty = 'd'<<24 | 'e'<<16 | 'v'<<8 | '#' // 'dev#'
	KAudioPlugInPropertyTranslateUIDToBox         KAudioPlugInProperty = 'u'<<24 | 'i'<<16 | 'd'<<8 | 'b' // 'uidb'
	KAudioPlugInPropertyTranslateUIDToClockDevice KAudioPlugInProperty = 'u'<<24 | 'i'<<16 | 'd'<<8 | 'c' // 'uidc'
	KAudioPlugInPropertyTranslateUIDToDevice      KAudioPlugInProperty = 'u'<<24 | 'i'<<16 | 'd'<<8 | 'd' // 'uidd'
)

func (e KAudioPlugInProperty) String() string {
	switch e {
	case KAudioPlugInPropertyBoxList:
		return "KAudioPlugInPropertyBoxList"
	case KAudioPlugInPropertyBundleID:
		return "KAudioPlugInPropertyBundleID"
	case KAudioPlugInPropertyClockDeviceList:
		return "KAudioPlugInPropertyClockDeviceList"
	case KAudioPlugInPropertyDeviceList:
		return "KAudioPlugInPropertyDeviceList"
	case KAudioPlugInPropertyTranslateUIDToBox:
		return "KAudioPlugInPropertyTranslateUIDToBox"
	case KAudioPlugInPropertyTranslateUIDToClockDevice:
		return "KAudioPlugInPropertyTranslateUIDToClockDevice"
	case KAudioPlugInPropertyTranslateUIDToDevice:
		return "KAudioPlugInPropertyTranslateUIDToDevice"
	default:
		return fmt.Sprintf("KAudioPlugInProperty(%d)", e)
	}
}

type KAudioPlugInPropertyResource uint32

const (
	KAudioPlugInPropertyResourceBundle KAudioPlugInPropertyResource = 'r'<<24 | 's'<<16 | 'r'<<8 | 'c' // 'rsrc'
)

func (e KAudioPlugInPropertyResource) String() string {
	switch e {
	case KAudioPlugInPropertyResourceBundle:
		return "KAudioPlugInPropertyResourceBundle"
	default:
		return fmt.Sprintf("KAudioPlugInPropertyResource(%d)", e)
	}
}

type KAudioProcessClass uint32

const (
	KAudioProcessClassID KAudioProcessClass = 'c'<<24 | 'l'<<16 | 'n'<<8 | 't' // 'clnt'
)

func (e KAudioProcessClass) String() string {
	switch e {
	case KAudioProcessClassID:
		return "KAudioProcessClassID"
	default:
		return fmt.Sprintf("KAudioProcessClass(%d)", e)
	}
}

type KAudioProcessProperty uint32

const (
	KAudioProcessPropertyBundleID        KAudioProcessProperty = 'p'<<24 | 'b'<<16 | 'i'<<8 | 'd' // 'pbid'
	KAudioProcessPropertyDevices         KAudioProcessProperty = 'p'<<24 | 'd'<<16 | 'v'<<8 | '#' // 'pdv#'
	KAudioProcessPropertyIsRunning       KAudioProcessProperty = 'p'<<24 | 'i'<<16 | 'r'<<8 | '?' // 'pir?'
	KAudioProcessPropertyIsRunningInput  KAudioProcessProperty = 'p'<<24 | 'i'<<16 | 'r'<<8 | 'i' // 'piri'
	KAudioProcessPropertyIsRunningOutput KAudioProcessProperty = 'p'<<24 | 'i'<<16 | 'r'<<8 | 'o' // 'piro'
	KAudioProcessPropertyPID             KAudioProcessProperty = 'p'<<24 | 'p'<<16 | 'i'<<8 | 'd' // 'ppid'
)

func (e KAudioProcessProperty) String() string {
	switch e {
	case KAudioProcessPropertyBundleID:
		return "KAudioProcessPropertyBundleID"
	case KAudioProcessPropertyDevices:
		return "KAudioProcessPropertyDevices"
	case KAudioProcessPropertyIsRunning:
		return "KAudioProcessPropertyIsRunning"
	case KAudioProcessPropertyIsRunningInput:
		return "KAudioProcessPropertyIsRunningInput"
	case KAudioProcessPropertyIsRunningOutput:
		return "KAudioProcessPropertyIsRunningOutput"
	case KAudioProcessPropertyPID:
		return "KAudioProcessPropertyPID"
	default:
		return fmt.Sprintf("KAudioProcessProperty(%d)", e)
	}
}

type KAudioPropertyWildcardChannelConstants uint32

const (
	KAudioPropertyWildcardChannel KAudioPropertyWildcardChannelConstants = 4294967295
)

func (e KAudioPropertyWildcardChannelConstants) String() string {
	switch e {
	case KAudioPropertyWildcardChannel:
		return "KAudioPropertyWildcardChannel"
	default:
		return fmt.Sprintf("KAudioPropertyWildcardChannelConstants(%d)", e)
	}
}

type KAudioPropertyWildcardProperty uint32

const (
	KAudioPropertyWildcardPropertyID KAudioPropertyWildcardProperty = '*'<<24 | '*'<<16 | '*'<<8 | '*' // '****'
)

func (e KAudioPropertyWildcardProperty) String() string {
	switch e {
	case KAudioPropertyWildcardPropertyID:
		return "KAudioPropertyWildcardPropertyID"
	default:
		return fmt.Sprintf("KAudioPropertyWildcardProperty(%d)", e)
	}
}

type KAudioPropertyWildcardSectionConstants uint8

const (
	KAudioPropertyWildcardSection KAudioPropertyWildcardSectionConstants = 0xff
)

func (e KAudioPropertyWildcardSectionConstants) String() string {
	switch e {
	case KAudioPropertyWildcardSection:
		return "KAudioPropertyWildcardSection"
	default:
		return fmt.Sprintf("KAudioPropertyWildcardSectionConstants(%d)", e)
	}
}

type KAudioSelectorControlClassIDConstants uint32

const (
	KAudioClockSourceControlClassID     KAudioSelectorControlClassIDConstants = 'c'<<24 | 'l'<<16 | 'c'<<8 | 'k' // 'clck'
	KAudioDataDestinationControlClassID KAudioSelectorControlClassIDConstants = 'd'<<24 | 'e'<<16 | 's'<<8 | 't' // 'dest'
	KAudioDataSourceControlClassID      KAudioSelectorControlClassIDConstants = 'd'<<24 | 's'<<16 | 'r'<<8 | 'c' // 'dsrc'
	KAudioHighPassFilterControlClassID  KAudioSelectorControlClassIDConstants = 'h'<<24 | 'i'<<16 | 'p'<<8 | 'f' // 'hipf'
	KAudioLineLevelControlClassID       KAudioSelectorControlClassIDConstants = 'n'<<24 | 'l'<<16 | 'v'<<8 | 'l' // 'nlvl'
	KAudioSelectorControlClassID        KAudioSelectorControlClassIDConstants = 's'<<24 | 'l'<<16 | 'c'<<8 | 't' // 'slct'
)

func (e KAudioSelectorControlClassIDConstants) String() string {
	switch e {
	case KAudioClockSourceControlClassID:
		return "KAudioClockSourceControlClassID"
	case KAudioDataDestinationControlClassID:
		return "KAudioDataDestinationControlClassID"
	case KAudioDataSourceControlClassID:
		return "KAudioDataSourceControlClassID"
	case KAudioHighPassFilterControlClassID:
		return "KAudioHighPassFilterControlClassID"
	case KAudioLineLevelControlClassID:
		return "KAudioLineLevelControlClassID"
	case KAudioSelectorControlClassID:
		return "KAudioSelectorControlClassID"
	default:
		return fmt.Sprintf("KAudioSelectorControlClassIDConstants(%d)", e)
	}
}

type KAudioSelectorControlItemKind uint32

const (
	KAudioSelectorControlItemKindSpacer KAudioSelectorControlItemKind = 's'<<24 | 'p'<<16 | 'c'<<8 | 'r' // 'spcr'
)

func (e KAudioSelectorControlItemKind) String() string {
	switch e {
	case KAudioSelectorControlItemKindSpacer:
		return "KAudioSelectorControlItemKindSpacer"
	default:
		return fmt.Sprintf("KAudioSelectorControlItemKind(%d)", e)
	}
}

type KAudioSelectorControlProperty uint32

const (
	KAudioSelectorControlPropertyAvailableItems KAudioSelectorControlProperty = 's'<<24 | 'c'<<16 | 'a'<<8 | 'i' // 'scai'
	KAudioSelectorControlPropertyCurrentItem    KAudioSelectorControlProperty = 's'<<24 | 'c'<<16 | 'c'<<8 | 'i' // 'scci'
	KAudioSelectorControlPropertyItemKind       KAudioSelectorControlProperty = 'c'<<24 | 'l'<<16 | 'k'<<8 | 'k' // 'clkk'
	KAudioSelectorControlPropertyItemName       KAudioSelectorControlProperty = 's'<<24 | 'c'<<16 | 'i'<<8 | 'n' // 'scin'
)

func (e KAudioSelectorControlProperty) String() string {
	switch e {
	case KAudioSelectorControlPropertyAvailableItems:
		return "KAudioSelectorControlPropertyAvailableItems"
	case KAudioSelectorControlPropertyCurrentItem:
		return "KAudioSelectorControlPropertyCurrentItem"
	case KAudioSelectorControlPropertyItemKind:
		return "KAudioSelectorControlPropertyItemKind"
	case KAudioSelectorControlPropertyItemName:
		return "KAudioSelectorControlPropertyItemName"
	default:
		return fmt.Sprintf("KAudioSelectorControlProperty(%d)", e)
	}
}

type KAudioServerPlugInCustomPropertyDataType uint32

const (
	KAudioServerPlugInCustomPropertyDataTypeCFPropertyList KAudioServerPlugInCustomPropertyDataType = 'p'<<24 | 'l'<<16 | 's'<<8 | 't' // 'plst'
	KAudioServerPlugInCustomPropertyDataTypeCFString       KAudioServerPlugInCustomPropertyDataType = 'c'<<24 | 'f'<<16 | 's'<<8 | 't' // 'cfst'
	KAudioServerPlugInCustomPropertyDataTypeNone           KAudioServerPlugInCustomPropertyDataType = 0
)

func (e KAudioServerPlugInCustomPropertyDataType) String() string {
	switch e {
	case KAudioServerPlugInCustomPropertyDataTypeCFPropertyList:
		return "KAudioServerPlugInCustomPropertyDataTypeCFPropertyList"
	case KAudioServerPlugInCustomPropertyDataTypeCFString:
		return "KAudioServerPlugInCustomPropertyDataTypeCFString"
	case KAudioServerPlugInCustomPropertyDataTypeNone:
		return "KAudioServerPlugInCustomPropertyDataTypeNone"
	default:
		return fmt.Sprintf("KAudioServerPlugInCustomPropertyDataType(%d)", e)
	}
}

type KAudioServerPlugInHostClient uint32

const (
	KAudioServerPlugInHostClientID KAudioServerPlugInHostClient = 0
)

func (e KAudioServerPlugInHostClient) String() string {
	switch e {
	case KAudioServerPlugInHostClientID:
		return "KAudioServerPlugInHostClientID"
	default:
		return fmt.Sprintf("KAudioServerPlugInHostClient(%d)", e)
	}
}

type KAudioSliderControlClass uint32

const (
	KAudioSliderControlClassID KAudioSliderControlClass = 's'<<24 | 'l'<<16 | 'd'<<8 | 'r' // 'sldr'
)

func (e KAudioSliderControlClass) String() string {
	switch e {
	case KAudioSliderControlClassID:
		return "KAudioSliderControlClassID"
	default:
		return fmt.Sprintf("KAudioSliderControlClass(%d)", e)
	}
}

type KAudioSliderControlProperty uint32

const (
	KAudioSliderControlPropertyRange KAudioSliderControlProperty = 's'<<24 | 'd'<<16 | 'r'<<8 | 'r' // 'sdrr'
	KAudioSliderControlPropertyValue KAudioSliderControlProperty = 's'<<24 | 'd'<<16 | 'r'<<8 | 'v' // 'sdrv'
)

func (e KAudioSliderControlProperty) String() string {
	switch e {
	case KAudioSliderControlPropertyRange:
		return "KAudioSliderControlPropertyRange"
	case KAudioSliderControlPropertyValue:
		return "KAudioSliderControlPropertyValue"
	default:
		return fmt.Sprintf("KAudioSliderControlProperty(%d)", e)
	}
}

type KAudioStereoPanControlClass uint32

const (
	KAudioStereoPanControlClassID KAudioStereoPanControlClass = 's'<<24 | 'p'<<16 | 'a'<<8 | 'n' // 'span'
)

func (e KAudioStereoPanControlClass) String() string {
	switch e {
	case KAudioStereoPanControlClassID:
		return "KAudioStereoPanControlClassID"
	default:
		return fmt.Sprintf("KAudioStereoPanControlClass(%d)", e)
	}
}

type KAudioStereoPanControlProperty uint32

const (
	KAudioStereoPanControlPropertyPanningChannels KAudioStereoPanControlProperty = 's'<<24 | 'p'<<16 | 'c'<<8 | 'c' // 'spcc'
	KAudioStereoPanControlPropertyValue           KAudioStereoPanControlProperty = 's'<<24 | 'p'<<16 | 'c'<<8 | 'v' // 'spcv'
)

func (e KAudioStereoPanControlProperty) String() string {
	switch e {
	case KAudioStereoPanControlPropertyPanningChannels:
		return "KAudioStereoPanControlPropertyPanningChannels"
	case KAudioStereoPanControlPropertyValue:
		return "KAudioStereoPanControlPropertyValue"
	default:
		return fmt.Sprintf("KAudioStereoPanControlProperty(%d)", e)
	}
}

type KAudioStream uint32

const (
	KAudioStreamUnknown KAudioStream = 0
)

func (e KAudioStream) String() string {
	switch e {
	case KAudioStreamUnknown:
		return "KAudioStreamUnknown"
	default:
		return fmt.Sprintf("KAudioStream(%d)", e)
	}
}

type KAudioStreamClass uint32

const (
	KAudioStreamClassID KAudioStreamClass = 'a'<<24 | 's'<<16 | 't'<<8 | 'r' // 'astr'
)

func (e KAudioStreamClass) String() string {
	switch e {
	case KAudioStreamClassID:
		return "KAudioStreamClassID"
	default:
		return fmt.Sprintf("KAudioStreamClass(%d)", e)
	}
}

type KAudioStreamPropertyIsActiveConstants uint32

const (
	KAudioStreamPropertyAvailablePhysicalFormats KAudioStreamPropertyIsActiveConstants = 'p'<<24 | 'f'<<16 | 't'<<8 | 'a' // 'pfta'
	KAudioStreamPropertyAvailableVirtualFormats  KAudioStreamPropertyIsActiveConstants = 's'<<24 | 'f'<<16 | 'm'<<8 | 'a' // 'sfma'
	KAudioStreamPropertyDirection                KAudioStreamPropertyIsActiveConstants = 's'<<24 | 'd'<<16 | 'i'<<8 | 'r' // 'sdir'
	KAudioStreamPropertyIsActive                 KAudioStreamPropertyIsActiveConstants = 's'<<24 | 'a'<<16 | 'c'<<8 | 't' // 'sact'
	KAudioStreamPropertyLatency                  KAudioStreamPropertyIsActiveConstants = 'l'<<24 | 't'<<16 | 'n'<<8 | 'c' // 'ltnc'
	KAudioStreamPropertyPhysicalFormat           KAudioStreamPropertyIsActiveConstants = 'p'<<24 | 'f'<<16 | 't'<<8 | ' ' // 'pft '
	KAudioStreamPropertyStartingChannel          KAudioStreamPropertyIsActiveConstants = 's'<<24 | 'c'<<16 | 'h'<<8 | 'n' // 'schn'
	KAudioStreamPropertyTerminalType             KAudioStreamPropertyIsActiveConstants = 't'<<24 | 'e'<<16 | 'r'<<8 | 'm' // 'term'
	KAudioStreamPropertyVirtualFormat            KAudioStreamPropertyIsActiveConstants = 's'<<24 | 'f'<<16 | 'm'<<8 | 't' // 'sfmt'
)

func (e KAudioStreamPropertyIsActiveConstants) String() string {
	switch e {
	case KAudioStreamPropertyAvailablePhysicalFormats:
		return "KAudioStreamPropertyAvailablePhysicalFormats"
	case KAudioStreamPropertyAvailableVirtualFormats:
		return "KAudioStreamPropertyAvailableVirtualFormats"
	case KAudioStreamPropertyDirection:
		return "KAudioStreamPropertyDirection"
	case KAudioStreamPropertyIsActive:
		return "KAudioStreamPropertyIsActive"
	case KAudioStreamPropertyLatency:
		return "KAudioStreamPropertyLatency"
	case KAudioStreamPropertyPhysicalFormat:
		return "KAudioStreamPropertyPhysicalFormat"
	case KAudioStreamPropertyStartingChannel:
		return "KAudioStreamPropertyStartingChannel"
	case KAudioStreamPropertyTerminalType:
		return "KAudioStreamPropertyTerminalType"
	case KAudioStreamPropertyVirtualFormat:
		return "KAudioStreamPropertyVirtualFormat"
	default:
		return fmt.Sprintf("KAudioStreamPropertyIsActiveConstants(%d)", e)
	}
}

type KAudioStreamPropertyOwningDeviceConstants uint32

const (
	KAudioStreamPropertyOwningDevice            KAudioStreamPropertyOwningDeviceConstants = 's'<<24 | 't'<<16 | 'd'<<8 | 'v' // 'stdv'
	KAudioStreamPropertyPhysicalFormatMatch     KAudioStreamPropertyOwningDeviceConstants = 'p'<<24 | 'f'<<16 | 't'<<8 | 'm' // 'pftm'
	KAudioStreamPropertyPhysicalFormatSupported KAudioStreamPropertyOwningDeviceConstants = 'p'<<24 | 'f'<<16 | 't'<<8 | '?' // 'pft?'
	KAudioStreamPropertyPhysicalFormats         KAudioStreamPropertyOwningDeviceConstants = 'p'<<24 | 'f'<<16 | 't'<<8 | '#' // 'pft#'
)

func (e KAudioStreamPropertyOwningDeviceConstants) String() string {
	switch e {
	case KAudioStreamPropertyOwningDevice:
		return "KAudioStreamPropertyOwningDevice"
	case KAudioStreamPropertyPhysicalFormatMatch:
		return "KAudioStreamPropertyPhysicalFormatMatch"
	case KAudioStreamPropertyPhysicalFormatSupported:
		return "KAudioStreamPropertyPhysicalFormatSupported"
	case KAudioStreamPropertyPhysicalFormats:
		return "KAudioStreamPropertyPhysicalFormats"
	default:
		return fmt.Sprintf("KAudioStreamPropertyOwningDeviceConstants(%d)", e)
	}
}

type KAudioStreamTerminalType uint32

const (
	KAudioStreamTerminalTypeDigitalAudioInterface KAudioStreamTerminalType = 's'<<24 | 'p'<<16 | 'd'<<8 | 'f' // 'spdf'
	KAudioStreamTerminalTypeDisplayPort           KAudioStreamTerminalType = 'd'<<24 | 'p'<<16 | 'r'<<8 | 't' // 'dprt'
	KAudioStreamTerminalTypeHDMI                  KAudioStreamTerminalType = 'h'<<24 | 'd'<<16 | 'm'<<8 | 'i' // 'hdmi'
	KAudioStreamTerminalTypeHeadphones            KAudioStreamTerminalType = 'h'<<24 | 'd'<<16 | 'p'<<8 | 'h' // 'hdph'
	KAudioStreamTerminalTypeHeadsetMicrophone     KAudioStreamTerminalType = 'h'<<24 | 'm'<<16 | 'i'<<8 | 'c' // 'hmic'
	KAudioStreamTerminalTypeLFESpeaker            KAudioStreamTerminalType = 'l'<<24 | 'f'<<16 | 'e'<<8 | 's' // 'lfes'
	KAudioStreamTerminalTypeLine                  KAudioStreamTerminalType = 'l'<<24 | 'i'<<16 | 'n'<<8 | 'e' // 'line'
	KAudioStreamTerminalTypeMicrophone            KAudioStreamTerminalType = 'm'<<24 | 'i'<<16 | 'c'<<8 | 'r' // 'micr'
	KAudioStreamTerminalTypeReceiverMicrophone    KAudioStreamTerminalType = 'r'<<24 | 'm'<<16 | 'i'<<8 | 'c' // 'rmic'
	KAudioStreamTerminalTypeReceiverSpeaker       KAudioStreamTerminalType = 'r'<<24 | 's'<<16 | 'p'<<8 | 'k' // 'rspk'
	KAudioStreamTerminalTypeSpeaker               KAudioStreamTerminalType = 's'<<24 | 'p'<<16 | 'k'<<8 | 'r' // 'spkr'
	KAudioStreamTerminalTypeTTY                   KAudioStreamTerminalType = 't'<<24 | 't'<<16 | 'y'<<8 | '_' // 'tty_'
	KAudioStreamTerminalTypeUnknown               KAudioStreamTerminalType = 0
)

func (e KAudioStreamTerminalType) String() string {
	switch e {
	case KAudioStreamTerminalTypeDigitalAudioInterface:
		return "KAudioStreamTerminalTypeDigitalAudioInterface"
	case KAudioStreamTerminalTypeDisplayPort:
		return "KAudioStreamTerminalTypeDisplayPort"
	case KAudioStreamTerminalTypeHDMI:
		return "KAudioStreamTerminalTypeHDMI"
	case KAudioStreamTerminalTypeHeadphones:
		return "KAudioStreamTerminalTypeHeadphones"
	case KAudioStreamTerminalTypeHeadsetMicrophone:
		return "KAudioStreamTerminalTypeHeadsetMicrophone"
	case KAudioStreamTerminalTypeLFESpeaker:
		return "KAudioStreamTerminalTypeLFESpeaker"
	case KAudioStreamTerminalTypeLine:
		return "KAudioStreamTerminalTypeLine"
	case KAudioStreamTerminalTypeMicrophone:
		return "KAudioStreamTerminalTypeMicrophone"
	case KAudioStreamTerminalTypeReceiverMicrophone:
		return "KAudioStreamTerminalTypeReceiverMicrophone"
	case KAudioStreamTerminalTypeReceiverSpeaker:
		return "KAudioStreamTerminalTypeReceiverSpeaker"
	case KAudioStreamTerminalTypeSpeaker:
		return "KAudioStreamTerminalTypeSpeaker"
	case KAudioStreamTerminalTypeTTY:
		return "KAudioStreamTerminalTypeTTY"
	case KAudioStreamTerminalTypeUnknown:
		return "KAudioStreamTerminalTypeUnknown"
	default:
		return fmt.Sprintf("KAudioStreamTerminalType(%d)", e)
	}
}

type KAudioSubDeviceClass uint32

const (
	KAudioSubDeviceClassID KAudioSubDeviceClass = 'a'<<24 | 's'<<16 | 'u'<<8 | 'b' // 'asub'
)

func (e KAudioSubDeviceClass) String() string {
	switch e {
	case KAudioSubDeviceClassID:
		return "KAudioSubDeviceClassID"
	default:
		return fmt.Sprintf("KAudioSubDeviceClass(%d)", e)
	}
}

type KAudioSubDeviceDriftCompensation uint32

const (
	// Deprecated: use kAudioAggregateDriftCompensationHighQuality.
	KAudioSubDeviceDriftCompensationHighQuality KAudioSubDeviceDriftCompensation = 0x60
	// Deprecated: use kAudioAggregateDriftCompensationLowQuality.
	KAudioSubDeviceDriftCompensationLowQuality KAudioSubDeviceDriftCompensation = 0x20
	// Deprecated: use kAudioAggregateDriftCompensationMaxQuality.
	KAudioSubDeviceDriftCompensationMaxQuality KAudioSubDeviceDriftCompensation = 0x7f
	// Deprecated: use kAudioAggregateDriftCompensationMediumQuality.
	KAudioSubDeviceDriftCompensationMediumQuality KAudioSubDeviceDriftCompensation = 0x40
	// Deprecated: use kAudioAggregateDriftCompensationMinQuality.
	KAudioSubDeviceDriftCompensationMinQuality KAudioSubDeviceDriftCompensation = 0
)

func (e KAudioSubDeviceDriftCompensation) String() string {
	switch e {
	case KAudioSubDeviceDriftCompensationHighQuality:
		return "KAudioSubDeviceDriftCompensationHighQuality"
	case KAudioSubDeviceDriftCompensationLowQuality:
		return "KAudioSubDeviceDriftCompensationLowQuality"
	case KAudioSubDeviceDriftCompensationMaxQuality:
		return "KAudioSubDeviceDriftCompensationMaxQuality"
	case KAudioSubDeviceDriftCompensationMediumQuality:
		return "KAudioSubDeviceDriftCompensationMediumQuality"
	case KAudioSubDeviceDriftCompensationMinQuality:
		return "KAudioSubDeviceDriftCompensationMinQuality"
	default:
		return fmt.Sprintf("KAudioSubDeviceDriftCompensation(%d)", e)
	}
}

type KAudioSubDeviceProperty uint32

const (
	KAudioSubDevicePropertyDriftCompensation        KAudioSubDeviceProperty = 'd'<<24 | 'r'<<16 | 'f'<<8 | 't' // 'drft'
	KAudioSubDevicePropertyDriftCompensationQuality KAudioSubDeviceProperty = 'd'<<24 | 'r'<<16 | 'f'<<8 | 'q' // 'drfq'
	KAudioSubDevicePropertyExtraLatency             KAudioSubDeviceProperty = 'x'<<24 | 'l'<<16 | 't'<<8 | 'c' // 'xltc'
)

func (e KAudioSubDeviceProperty) String() string {
	switch e {
	case KAudioSubDevicePropertyDriftCompensation:
		return "KAudioSubDevicePropertyDriftCompensation"
	case KAudioSubDevicePropertyDriftCompensationQuality:
		return "KAudioSubDevicePropertyDriftCompensationQuality"
	case KAudioSubDevicePropertyExtraLatency:
		return "KAudioSubDevicePropertyExtraLatency"
	default:
		return fmt.Sprintf("KAudioSubDeviceProperty(%d)", e)
	}
}

type KAudioSubTapClass uint32

const (
	KAudioSubTapClassID KAudioSubTapClass = 's'<<24 | 't'<<16 | 'a'<<8 | 'p' // 'stap'
)

func (e KAudioSubTapClass) String() string {
	switch e {
	case KAudioSubTapClassID:
		return "KAudioSubTapClassID"
	default:
		return fmt.Sprintf("KAudioSubTapClass(%d)", e)
	}
}

type KAudioSubTapProperty uint32

const (
	KAudioSubTapPropertyDriftCompensation        KAudioSubTapProperty = 'd'<<24 | 'r'<<16 | 'f'<<8 | 't' // 'drft'
	KAudioSubTapPropertyDriftCompensationQuality KAudioSubTapProperty = 'd'<<24 | 'r'<<16 | 'f'<<8 | 'q' // 'drfq'
	KAudioSubTapPropertyExtraLatency             KAudioSubTapProperty = 'x'<<24 | 'l'<<16 | 't'<<8 | 'c' // 'xltc'
)

func (e KAudioSubTapProperty) String() string {
	switch e {
	case KAudioSubTapPropertyDriftCompensation:
		return "KAudioSubTapPropertyDriftCompensation"
	case KAudioSubTapPropertyDriftCompensationQuality:
		return "KAudioSubTapPropertyDriftCompensationQuality"
	case KAudioSubTapPropertyExtraLatency:
		return "KAudioSubTapPropertyExtraLatency"
	default:
		return fmt.Sprintf("KAudioSubTapProperty(%d)", e)
	}
}

type KAudioSystemObjectClass uint32

const (
	KAudioSystemObjectClassID KAudioSystemObjectClass = 'a'<<24 | 's'<<16 | 'y'<<8 | 's' // 'asys'
)

func (e KAudioSystemObjectClass) String() string {
	switch e {
	case KAudioSystemObjectClassID:
		return "KAudioSystemObjectClassID"
	default:
		return fmt.Sprintf("KAudioSystemObjectClass(%d)", e)
	}
}

type KAudioTapClass uint32

const (
	KAudioTapClassID KAudioTapClass = 't'<<24 | 'c'<<16 | 'l'<<8 | 's' // 'tcls'
)

func (e KAudioTapClass) String() string {
	switch e {
	case KAudioTapClassID:
		return "KAudioTapClassID"
	default:
		return fmt.Sprintf("KAudioTapClass(%d)", e)
	}
}

type KAudioTapProperty uint32

const (
	KAudioTapPropertyDescription KAudioTapProperty = 't'<<24 | 'd'<<16 | 's'<<8 | 'c' // 'tdsc'
	KAudioTapPropertyFormat      KAudioTapProperty = 't'<<24 | 'f'<<16 | 'm'<<8 | 't' // 'tfmt'
	KAudioTapPropertyUID         KAudioTapProperty = 't'<<24 | 'u'<<16 | 'i'<<8 | 'd' // 'tuid'
)

func (e KAudioTapProperty) String() string {
	switch e {
	case KAudioTapPropertyDescription:
		return "KAudioTapPropertyDescription"
	case KAudioTapPropertyFormat:
		return "KAudioTapPropertyFormat"
	case KAudioTapPropertyUID:
		return "KAudioTapPropertyUID"
	default:
		return fmt.Sprintf("KAudioTapProperty(%d)", e)
	}
}

type KAudioTransportManager uint32

const (
	KAudioTransportManagerCreateEndPointDevice  KAudioTransportManager = 'c'<<24 | 'd'<<16 | 'e'<<8 | 'v' // 'cdev'
	KAudioTransportManagerDestroyEndPointDevice KAudioTransportManager = 'd'<<24 | 'd'<<16 | 'e'<<8 | 'v' // 'ddev'
)

func (e KAudioTransportManager) String() string {
	switch e {
	case KAudioTransportManagerCreateEndPointDevice:
		return "KAudioTransportManagerCreateEndPointDevice"
	case KAudioTransportManagerDestroyEndPointDevice:
		return "KAudioTransportManagerDestroyEndPointDevice"
	default:
		return fmt.Sprintf("KAudioTransportManager(%d)", e)
	}
}

type KAudioTransportManagerClass uint32

const (
	KAudioTransportManagerClassID KAudioTransportManagerClass = 't'<<24 | 'r'<<16 | 'p'<<8 | 'm' // 'trpm'
)

func (e KAudioTransportManagerClass) String() string {
	switch e {
	case KAudioTransportManagerClassID:
		return "KAudioTransportManagerClassID"
	default:
		return fmt.Sprintf("KAudioTransportManagerClass(%d)", e)
	}
}

type KAudioTransportManagerProperty uint32

const (
	KAudioTransportManagerPropertyEndPointList           KAudioTransportManagerProperty = 'e'<<24 | 'n'<<16 | 'd'<<8 | '#' // 'end#'
	KAudioTransportManagerPropertyTranslateUIDToEndPoint KAudioTransportManagerProperty = 'u'<<24 | 'i'<<16 | 'd'<<8 | 'e' // 'uide'
	KAudioTransportManagerPropertyTransportType          KAudioTransportManagerProperty = 't'<<24 | 'r'<<16 | 'a'<<8 | 'n' // 'tran'
)

func (e KAudioTransportManagerProperty) String() string {
	switch e {
	case KAudioTransportManagerPropertyEndPointList:
		return "KAudioTransportManagerPropertyEndPointList"
	case KAudioTransportManagerPropertyTranslateUIDToEndPoint:
		return "KAudioTransportManagerPropertyTranslateUIDToEndPoint"
	case KAudioTransportManagerPropertyTransportType:
		return "KAudioTransportManagerPropertyTransportType"
	default:
		return fmt.Sprintf("KAudioTransportManagerProperty(%d)", e)
	}
}
