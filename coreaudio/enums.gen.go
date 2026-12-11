// Code generated from Apple documentation for CoreAudio. DO NOT EDIT.

package coreaudio

import (
	"fmt"
)

const (
	KAudioAggregateDeviceClassID        AudioClassID = 'a'<<24 | 'a'<<16 | 'g'<<8 | 'g' // 'aagg'
	KAudioBooleanControlClassID         AudioClassID = 't'<<24 | 'o'<<16 | 'g'<<8 | 'l' // 'togl'
	KAudioBootChimeVolumeControlClassID AudioClassID = 'p'<<24 | 'r'<<16 | 'a'<<8 | 'm' // 'pram'
	KAudioBoxClassID                    AudioClassID = 'a'<<24 | 'b'<<16 | 'o'<<8 | 'x' // 'abox'
	KAudioClipLightControlClassID       AudioClassID = 'c'<<24 | 'l'<<16 | 'i'<<8 | 'p' // 'clip'
	KAudioClockSourceControlClassID     AudioClassID = 'c'<<24 | 'l'<<16 | 'c'<<8 | 'k' // 'clck'
	KAudioControlClassID                AudioClassID = 'a'<<24 | 'c'<<16 | 't'<<8 | 'l' // 'actl'
	KAudioDataDestinationControlClassID AudioClassID = 'd'<<24 | 'e'<<16 | 's'<<8 | 't' // 'dest'
	KAudioDataSourceControlClassID      AudioClassID = 'd'<<24 | 's'<<16 | 'r'<<8 | 'c' // 'dsrc'
	KAudioDeviceClassID                 AudioClassID = 'a'<<24 | 'd'<<16 | 'e'<<8 | 'v' // 'adev'
	KAudioEndPointClassID               AudioClassID = 'e'<<24 | 'n'<<16 | 'd'<<8 | 'p' // 'endp'
	KAudioEndPointDeviceClassID         AudioClassID = 'e'<<24 | 'd'<<16 | 'e'<<8 | 'v' // 'edev'
	KAudioHighPassFilterControlClassID  AudioClassID = 'h'<<24 | 'i'<<16 | 'p'<<8 | 'f' // 'hipf'
	KAudioISubOwnerControlClassID       AudioClassID = 'a'<<24 | 't'<<16 | 'c'<<8 | 'h' // 'atch'
	KAudioJackControlClassID            AudioClassID = 'j'<<24 | 'a'<<16 | 'c'<<8 | 'k' // 'jack'
	KAudioLFEMuteControlClassID         AudioClassID = 's'<<24 | 'u'<<16 | 'b'<<8 | 'm' // 'subm'
	KAudioLFEVolumeControlClassID       AudioClassID = 's'<<24 | 'u'<<16 | 'b'<<8 | 'v' // 'subv'
	KAudioLevelControlClassID           AudioClassID = 'l'<<24 | 'e'<<16 | 'v'<<8 | 'l' // 'levl'
	KAudioLineLevelControlClassID       AudioClassID = 'n'<<24 | 'l'<<16 | 'v'<<8 | 'l' // 'nlvl'
	KAudioListenbackControlClassID      AudioClassID = 'l'<<24 | 's'<<16 | 'n'<<8 | 'b' // 'lsnb'
	KAudioMuteControlClassID            AudioClassID = 'm'<<24 | 'u'<<16 | 't'<<8 | 'e' // 'mute'
	KAudioObjectClassID                 AudioClassID = 'a'<<24 | 'o'<<16 | 'b'<<8 | 'j' // 'aobj'
	KAudioObjectClassIDWildcard         AudioClassID = '*'<<24 | '*'<<16 | '*'<<8 | '*' // '****'
	KAudioPhantomPowerControlClassID    AudioClassID = 'p'<<24 | 'h'<<16 | 'a'<<8 | 'n' // 'phan'
	KAudioPhaseInvertControlClassID     AudioClassID = 'p'<<24 | 'h'<<16 | 's'<<8 | 'i' // 'phsi'
	KAudioPlugInClassID                 AudioClassID = 'a'<<24 | 'p'<<16 | 'l'<<8 | 'g' // 'aplg'
	KAudioProcessClassID                AudioClassID = 'c'<<24 | 'l'<<16 | 'n'<<8 | 't' // 'clnt'
	KAudioSelectorControlClassID        AudioClassID = 's'<<24 | 'l'<<16 | 'c'<<8 | 't' // 'slct'
	KAudioSliderControlClassID          AudioClassID = 's'<<24 | 'l'<<16 | 'd'<<8 | 'r' // 'sldr'
	KAudioSoloControlClassID            AudioClassID = 's'<<24 | 'o'<<16 | 'l'<<8 | 'o' // 'solo'
	KAudioStereoPanControlClassID       AudioClassID = 's'<<24 | 'p'<<16 | 'a'<<8 | 'n' // 'span'
	KAudioStreamClassID                 AudioClassID = 'a'<<24 | 's'<<16 | 't'<<8 | 'r' // 'astr'
	KAudioSubDeviceClassID              AudioClassID = 'a'<<24 | 's'<<16 | 'u'<<8 | 'b' // 'asub'
	KAudioSubTapClassID                 AudioClassID = 's'<<24 | 't'<<16 | 'a'<<8 | 'p' // 'stap'
	KAudioSystemObjectClassID           AudioClassID = 'a'<<24 | 's'<<16 | 'y'<<8 | 's' // 'asys'
	KAudioTalkbackControlClassID        AudioClassID = 't'<<24 | 'a'<<16 | 'l'<<8 | 'b' // 'talb'
	KAudioTapClassID                    AudioClassID = 't'<<24 | 'c'<<16 | 'l'<<8 | 's' // 'tcls'
	KAudioTransportManagerClassID       AudioClassID = 't'<<24 | 'r'<<16 | 'p'<<8 | 'm' // 'trpm'
	KAudioVolumeControlClassID          AudioClassID = 'v'<<24 | 'l'<<16 | 'm'<<8 | 'e' // 'vlme'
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

const (
	KAudioDeviceUnknown            AudioObjectID = 0
	KAudioObjectPlugInObject       AudioObjectID = 1
	KAudioObjectUnknown            AudioObjectID = 0
	KAudioServerPlugInHostClientID AudioObjectID = 0
	KAudioStreamUnknown            AudioObjectID = 0
)

const (
	KAudioObjectPropertyElementWildcard AudioObjectPropertyElement = 0xffffffff
	KAudioPropertyWildcardChannel       AudioObjectPropertyElement = 4294967295
)

const (
	KAudioDevicePropertyScopeInput       AudioObjectPropertyScope = 'i'<<24 | 'n'<<16 | 'p'<<8 | 't' // 'inpt'
	KAudioDevicePropertyScopeOutput      AudioObjectPropertyScope = 'o'<<24 | 'u'<<16 | 't'<<8 | 'p' // 'outp'
	KAudioDevicePropertyScopePlayThrough AudioObjectPropertyScope = 'p'<<24 | 't'<<16 | 'r'<<8 | 'u' // 'ptru'
	KAudioObjectPropertyElementMain      AudioObjectPropertyScope = 0
	KAudioObjectPropertyScopeGlobal      AudioObjectPropertyScope = 'g'<<24 | 'l'<<16 | 'o'<<8 | 'b' // 'glob'
	KAudioObjectPropertyScopeInput       AudioObjectPropertyScope = 'i'<<24 | 'n'<<16 | 'p'<<8 | 't' // 'inpt'
	KAudioObjectPropertyScopeOutput      AudioObjectPropertyScope = 'o'<<24 | 'u'<<16 | 't'<<8 | 'p' // 'outp'
	KAudioObjectPropertyScopePlayThrough AudioObjectPropertyScope = 'p'<<24 | 't'<<16 | 'r'<<8 | 'u' // 'ptru'
	KAudioObjectPropertyScopeWildcard    AudioObjectPropertyScope = '*'<<24 | '*'<<16 | '*'<<8 | '*' // '****'
	// Deprecated: use KAudioObjectPropertyElementMain.
	KAudioObjectPropertyElementMaster AudioObjectPropertyScope = 0
)

const (
	KAudioAggregateDevicePropertyActiveSubDeviceList             AudioObjectPropertySelector = 'a'<<24 | 'g'<<16 | 'r'<<8 | 'p' // 'agrp'
	KAudioAggregateDevicePropertyClockDevice                     AudioObjectPropertySelector = 'a'<<24 | 'p'<<16 | 'c'<<8 | 'd' // 'apcd'
	KAudioAggregateDevicePropertyComposition                     AudioObjectPropertySelector = 'a'<<24 | 'c'<<16 | 'o'<<8 | 'm' // 'acom'
	KAudioAggregateDevicePropertyFullSubDeviceList               AudioObjectPropertySelector = 'g'<<24 | 'r'<<16 | 'u'<<8 | 'p' // 'grup'
	KAudioAggregateDevicePropertyMainSubDevice                   AudioObjectPropertySelector = 'a'<<24 | 'm'<<16 | 's'<<8 | 't' // 'amst'
	KAudioAggregateDevicePropertySubTapList                      AudioObjectPropertySelector = 'a'<<24 | 't'<<16 | 'a'<<8 | 'p' // 'atap'
	KAudioAggregateDevicePropertyTapList                         AudioObjectPropertySelector = 't'<<24 | 'a'<<16 | 'p'<<8 | '#' // 'tap#'
	KAudioBooleanControlPropertyValue                            AudioObjectPropertySelector = 'b'<<24 | 'c'<<16 | 'v'<<8 | 'l' // 'bcvl'
	KAudioBoxPropertyAcquired                                    AudioObjectPropertySelector = 'b'<<24 | 'x'<<16 | 'o'<<8 | 'n' // 'bxon'
	KAudioBoxPropertyAcquisitionFailed                           AudioObjectPropertySelector = 'b'<<24 | 'x'<<16 | 'o'<<8 | 'f' // 'bxof'
	KAudioBoxPropertyBoxUID                                      AudioObjectPropertySelector = 'b'<<24 | 'u'<<16 | 'i'<<8 | 'd' // 'buid'
	KAudioBoxPropertyClockDeviceList                             AudioObjectPropertySelector = 'b'<<24 | 'c'<<16 | 'l'<<8 | '#' // 'bcl#'
	KAudioBoxPropertyDeviceList                                  AudioObjectPropertySelector = 'b'<<24 | 'd'<<16 | 'v'<<8 | '#' // 'bdv#'
	KAudioBoxPropertyHasAudio                                    AudioObjectPropertySelector = 'b'<<24 | 'h'<<16 | 'a'<<8 | 'u' // 'bhau'
	KAudioBoxPropertyHasMIDI                                     AudioObjectPropertySelector = 'b'<<24 | 'h'<<16 | 'm'<<8 | 'i' // 'bhmi'
	KAudioBoxPropertyHasVideo                                    AudioObjectPropertySelector = 'b'<<24 | 'h'<<16 | 'v'<<8 | 'i' // 'bhvi'
	KAudioBoxPropertyIsProtected                                 AudioObjectPropertySelector = 'b'<<24 | 'p'<<16 | 'r'<<8 | 'o' // 'bpro'
	KAudioBoxPropertyTransportType                               AudioObjectPropertySelector = 't'<<24 | 'r'<<16 | 'a'<<8 | 'n' // 'tran'
	KAudioClockDeviceClassID                                     AudioObjectPropertySelector = 'a'<<24 | 'c'<<16 | 'l'<<8 | 'k' // 'aclk'
	KAudioClockDevicePropertyAvailableNominalSampleRates         AudioObjectPropertySelector = 'n'<<24 | 's'<<16 | 'r'<<8 | '#' // 'nsr#'
	KAudioClockDevicePropertyClockDomain                         AudioObjectPropertySelector = 'c'<<24 | 'l'<<16 | 'k'<<8 | 'd' // 'clkd'
	KAudioClockDevicePropertyControlList                         AudioObjectPropertySelector = 'c'<<24 | 't'<<16 | 'r'<<8 | 'l' // 'ctrl'
	KAudioClockDevicePropertyDeviceIsAlive                       AudioObjectPropertySelector = 'l'<<24 | 'i'<<16 | 'v'<<8 | 'n' // 'livn'
	KAudioClockDevicePropertyDeviceIsRunning                     AudioObjectPropertySelector = 'g'<<24 | 'o'<<16 | 'i'<<8 | 'n' // 'goin'
	KAudioClockDevicePropertyDeviceUID                           AudioObjectPropertySelector = 'c'<<24 | 'u'<<16 | 'i'<<8 | 'd' // 'cuid'
	KAudioClockDevicePropertyLatency                             AudioObjectPropertySelector = 'l'<<24 | 't'<<16 | 'n'<<8 | 'c' // 'ltnc'
	KAudioClockDevicePropertyNominalSampleRate                   AudioObjectPropertySelector = 'n'<<24 | 's'<<16 | 'r'<<8 | 't' // 'nsrt'
	KAudioClockDevicePropertyTransportType                       AudioObjectPropertySelector = 't'<<24 | 'r'<<16 | 'a'<<8 | 'n' // 'tran'
	KAudioClockSourceControlPropertyItemKind                     AudioObjectPropertySelector = 'c'<<24 | 'l'<<16 | 'k'<<8 | 'k' // 'clkk'
	KAudioControlPropertyElement                                 AudioObjectPropertySelector = 'c'<<24 | 'e'<<16 | 'l'<<8 | 'm' // 'celm'
	KAudioControlPropertyScope                                   AudioObjectPropertySelector = 'c'<<24 | 's'<<16 | 'c'<<8 | 'p' // 'cscp'
	KAudioControlPropertyVariant                                 AudioObjectPropertySelector = 'c'<<24 | 'v'<<16 | 'a'<<8 | 'r' // 'cvar'
	KAudioDeviceProcessorOverload                                AudioObjectPropertySelector = 'o'<<24 | 'v'<<16 | 'e'<<8 | 'r' // 'over'
	KAudioDevicePropertyActualSampleRate                         AudioObjectPropertySelector = 'a'<<24 | 's'<<16 | 'r'<<8 | 't' // 'asrt'
	KAudioDevicePropertyAvailableNominalSampleRates              AudioObjectPropertySelector = 'n'<<24 | 's'<<16 | 'r'<<8 | '#' // 'nsr#'
	KAudioDevicePropertyBufferFrameSize                          AudioObjectPropertySelector = 'f'<<24 | 's'<<16 | 'i'<<8 | 'z' // 'fsiz'
	KAudioDevicePropertyBufferFrameSizeRange                     AudioObjectPropertySelector = 'f'<<24 | 's'<<16 | 'z'<<8 | '#' // 'fsz#'
	KAudioDevicePropertyBufferSize                               AudioObjectPropertySelector = 'b'<<24 | 's'<<16 | 'i'<<8 | 'z' // 'bsiz'
	KAudioDevicePropertyBufferSizeRange                          AudioObjectPropertySelector = 'b'<<24 | 's'<<16 | 'z'<<8 | '#' // 'bsz#'
	KAudioDevicePropertyChannelCategoryName                      AudioObjectPropertySelector = 'c'<<24 | 'c'<<16 | 'n'<<8 | 'm' // 'ccnm'
	KAudioDevicePropertyChannelCategoryNameCFString              AudioObjectPropertySelector = 'l'<<24 | 'c'<<16 | 'c'<<8 | 'n' // 'lccn'
	KAudioDevicePropertyChannelName                              AudioObjectPropertySelector = 'c'<<24 | 'h'<<16 | 'n'<<8 | 'm' // 'chnm'
	KAudioDevicePropertyChannelNameCFString                      AudioObjectPropertySelector = 'l'<<24 | 'c'<<16 | 'h'<<8 | 'n' // 'lchn'
	KAudioDevicePropertyChannelNominalLineLevel                  AudioObjectPropertySelector = 'n'<<24 | 'l'<<16 | 'v'<<8 | 'l' // 'nlvl'
	KAudioDevicePropertyChannelNominalLineLevelNameForID         AudioObjectPropertySelector = 'c'<<24 | 'n'<<16 | 'l'<<8 | 'v' // 'cnlv'
	KAudioDevicePropertyChannelNominalLineLevelNameForIDCFString AudioObjectPropertySelector = 'l'<<24 | 'c'<<16 | 'n'<<8 | 'l' // 'lcnl'
	KAudioDevicePropertyChannelNominalLineLevels                 AudioObjectPropertySelector = 'n'<<24 | 'l'<<16 | 'v'<<8 | '#' // 'nlv#'
	KAudioDevicePropertyChannelNumberName                        AudioObjectPropertySelector = 'c'<<24 | 'n'<<16 | 'n'<<8 | 'm' // 'cnnm'
	KAudioDevicePropertyChannelNumberNameCFString                AudioObjectPropertySelector = 'l'<<24 | 'c'<<16 | 'n'<<8 | 'n' // 'lcnn'
	KAudioDevicePropertyClipLight                                AudioObjectPropertySelector = 'c'<<24 | 'l'<<16 | 'i'<<8 | 'p' // 'clip'
	KAudioDevicePropertyClockAlgorithm                           AudioObjectPropertySelector = 'c'<<24 | 'l'<<16 | 'o'<<8 | 'k' // 'clok'
	KAudioDevicePropertyClockDevice                              AudioObjectPropertySelector = 'a'<<24 | 'p'<<16 | 'c'<<8 | 'd' // 'apcd'
	KAudioDevicePropertyClockDomain                              AudioObjectPropertySelector = 'c'<<24 | 'l'<<16 | 'k'<<8 | 'd' // 'clkd'
	KAudioDevicePropertyClockIsStable                            AudioObjectPropertySelector = 'c'<<24 | 's'<<16 | 't'<<8 | 'b' // 'cstb'
	KAudioDevicePropertyClockSource                              AudioObjectPropertySelector = 'c'<<24 | 's'<<16 | 'r'<<8 | 'c' // 'csrc'
	KAudioDevicePropertyClockSourceKindForID                     AudioObjectPropertySelector = 'c'<<24 | 's'<<16 | 'c'<<8 | 'k' // 'csck'
	KAudioDevicePropertyClockSourceNameForID                     AudioObjectPropertySelector = 'c'<<24 | 's'<<16 | 'c'<<8 | 'n' // 'cscn'
	KAudioDevicePropertyClockSourceNameForIDCFString             AudioObjectPropertySelector = 'l'<<24 | 'c'<<16 | 's'<<8 | 'n' // 'lcsn'
	KAudioDevicePropertyClockSources                             AudioObjectPropertySelector = 'c'<<24 | 's'<<16 | 'c'<<8 | '#' // 'csc#'
	KAudioDevicePropertyConfigurationApplication                 AudioObjectPropertySelector = 'c'<<24 | 'a'<<16 | 'p'<<8 | 'p' // 'capp'
	KAudioDevicePropertyDataSource                               AudioObjectPropertySelector = 's'<<24 | 's'<<16 | 'r'<<8 | 'c' // 'ssrc'
	KAudioDevicePropertyDataSourceKindForID                      AudioObjectPropertySelector = 's'<<24 | 's'<<16 | 'c'<<8 | 'k' // 'ssck'
	KAudioDevicePropertyDataSourceNameForID                      AudioObjectPropertySelector = 's'<<24 | 's'<<16 | 'c'<<8 | 'n' // 'sscn'
	KAudioDevicePropertyDataSourceNameForIDCFString              AudioObjectPropertySelector = 'l'<<24 | 's'<<16 | 'c'<<8 | 'n' // 'lscn'
	KAudioDevicePropertyDataSources                              AudioObjectPropertySelector = 's'<<24 | 's'<<16 | 'c'<<8 | '#' // 'ssc#'
	KAudioDevicePropertyDeviceCanBeDefaultDevice                 AudioObjectPropertySelector = 'd'<<24 | 'f'<<16 | 'l'<<8 | 't' // 'dflt'
	KAudioDevicePropertyDeviceCanBeDefaultSystemDevice           AudioObjectPropertySelector = 's'<<24 | 'f'<<16 | 'l'<<8 | 't' // 'sflt'
	KAudioDevicePropertyDeviceHasChanged                         AudioObjectPropertySelector = 'd'<<24 | 'i'<<16 | 'f'<<8 | 'f' // 'diff'
	KAudioDevicePropertyDeviceIsAlive                            AudioObjectPropertySelector = 'l'<<24 | 'i'<<16 | 'v'<<8 | 'n' // 'livn'
	KAudioDevicePropertyDeviceIsRunning                          AudioObjectPropertySelector = 'g'<<24 | 'o'<<16 | 'i'<<8 | 'n' // 'goin'
	KAudioDevicePropertyDeviceIsRunningSomewhere                 AudioObjectPropertySelector = 'g'<<24 | 'o'<<16 | 'n'<<8 | 'e' // 'gone'
	KAudioDevicePropertyDeviceManufacturer                       AudioObjectPropertySelector = 'm'<<24 | 'a'<<16 | 'k'<<8 | 'r' // 'makr'
	KAudioDevicePropertyDeviceManufacturerCFString               AudioObjectPropertySelector = 'l'<<24 | 'm'<<16 | 'a'<<8 | 'k' // 'lmak'
	KAudioDevicePropertyDeviceName                               AudioObjectPropertySelector = 'n'<<24 | 'a'<<16 | 'm'<<8 | 'e' // 'name'
	KAudioDevicePropertyDeviceNameCFString                       AudioObjectPropertySelector = 'l'<<24 | 'n'<<16 | 'a'<<8 | 'm' // 'lnam'
	KAudioDevicePropertyDeviceUID                                AudioObjectPropertySelector = 'u'<<24 | 'i'<<16 | 'd'<<8 | ' ' // 'uid '
	KAudioDevicePropertyDriverShouldOwniSub                      AudioObjectPropertySelector = 'i'<<24 | 's'<<16 | 'u'<<8 | 'b' // 'isub'
	KAudioDevicePropertyHighPassFilterSetting                    AudioObjectPropertySelector = 'h'<<24 | 'i'<<16 | 'p'<<8 | 'f' // 'hipf'
	KAudioDevicePropertyHighPassFilterSettingNameForID           AudioObjectPropertySelector = 'c'<<24 | 'h'<<16 | 'i'<<8 | 'p' // 'chip'
	KAudioDevicePropertyHighPassFilterSettingNameForIDCFString   AudioObjectPropertySelector = 'h'<<24 | 'i'<<16 | 'p'<<8 | 'l' // 'hipl'
	KAudioDevicePropertyHighPassFilterSettings                   AudioObjectPropertySelector = 'h'<<24 | 'i'<<16 | 'p'<<8 | '#' // 'hip#'
	KAudioDevicePropertyHogMode                                  AudioObjectPropertySelector = 'o'<<24 | 'i'<<16 | 'n'<<8 | 'k' // 'oink'
	KAudioDevicePropertyIOCycleUsage                             AudioObjectPropertySelector = 'n'<<24 | 'c'<<16 | 'y'<<8 | 'c' // 'ncyc'
	KAudioDevicePropertyIOProcStreamUsage                        AudioObjectPropertySelector = 's'<<24 | 'u'<<16 | 's'<<8 | 'e' // 'suse'
	KAudioDevicePropertyIOStoppedAbnormally                      AudioObjectPropertySelector = 's'<<24 | 't'<<16 | 'p'<<8 | 'd' // 'stpd'
	// KAudioDevicePropertyIOThreadOSWorkgroup: The device’s workgroup object, which you use to coordinate your threads with the threads of the device.
	KAudioDevicePropertyIOThreadOSWorkgroup                               AudioObjectPropertySelector = 'o'<<24 | 's'<<16 | 'w'<<8 | 'g' // 'oswg'
	KAudioDevicePropertyIcon                                              AudioObjectPropertySelector = 'i'<<24 | 'c'<<16 | 'o'<<8 | 'n' // 'icon'
	KAudioDevicePropertyIsHidden                                          AudioObjectPropertySelector = 'h'<<24 | 'i'<<16 | 'd'<<8 | 'n' // 'hidn'
	KAudioDevicePropertyJackIsConnected                                   AudioObjectPropertySelector = 'j'<<24 | 'a'<<16 | 'c'<<8 | 'k' // 'jack'
	KAudioDevicePropertyLatency                                           AudioObjectPropertySelector = 'l'<<24 | 't'<<16 | 'n'<<8 | 'c' // 'ltnc'
	KAudioDevicePropertyListenback                                        AudioObjectPropertySelector = 'l'<<24 | 's'<<16 | 'n'<<8 | 'b' // 'lsnb'
	KAudioDevicePropertyModelUID                                          AudioObjectPropertySelector = 'm'<<24 | 'u'<<16 | 'i'<<8 | 'd' // 'muid'
	KAudioDevicePropertyMute                                              AudioObjectPropertySelector = 'm'<<24 | 'u'<<16 | 't'<<8 | 'e' // 'mute'
	KAudioDevicePropertyNominalSampleRate                                 AudioObjectPropertySelector = 'n'<<24 | 's'<<16 | 'r'<<8 | 't' // 'nsrt'
	KAudioDevicePropertyPhantomPower                                      AudioObjectPropertySelector = 'p'<<24 | 'h'<<16 | 'a'<<8 | 'n' // 'phan'
	KAudioDevicePropertyPhaseInvert                                       AudioObjectPropertySelector = 'p'<<24 | 'h'<<16 | 's'<<8 | 'i' // 'phsi'
	KAudioDevicePropertyPlayThru                                          AudioObjectPropertySelector = 't'<<24 | 'h'<<16 | 'r'<<8 | 'u' // 'thru'
	KAudioDevicePropertyPlayThruDestination                               AudioObjectPropertySelector = 'm'<<24 | 'd'<<16 | 'd'<<8 | 's' // 'mdds'
	KAudioDevicePropertyPlayThruDestinationNameForID                      AudioObjectPropertySelector = 'm'<<24 | 'd'<<16 | 'd'<<8 | 'n' // 'mddn'
	KAudioDevicePropertyPlayThruDestinationNameForIDCFString              AudioObjectPropertySelector = 'm'<<24 | 'd'<<16 | 'd'<<8 | 'c' // 'mddc'
	KAudioDevicePropertyPlayThruDestinations                              AudioObjectPropertySelector = 'm'<<24 | 'd'<<16 | 'd'<<8 | '#' // 'mdd#'
	KAudioDevicePropertyPlayThruSolo                                      AudioObjectPropertySelector = 't'<<24 | 'h'<<16 | 'r'<<8 | 's' // 'thrs'
	KAudioDevicePropertyPlayThruStereoPan                                 AudioObjectPropertySelector = 'm'<<24 | 's'<<16 | 'p'<<8 | 'n' // 'mspn'
	KAudioDevicePropertyPlayThruStereoPanChannels                         AudioObjectPropertySelector = 'm'<<24 | 's'<<16 | 'p'<<8 | '#' // 'msp#'
	KAudioDevicePropertyPlayThruVolumeDecibels                            AudioObjectPropertySelector = 'm'<<24 | 'v'<<16 | 'd'<<8 | 'b' // 'mvdb'
	KAudioDevicePropertyPlayThruVolumeDecibelsToScalar                    AudioObjectPropertySelector = 'm'<<24 | 'v'<<16 | '2'<<8 | 's' // 'mv2s'
	KAudioDevicePropertyPlayThruVolumeDecibelsToScalarTransferFunction    AudioObjectPropertySelector = 'm'<<24 | 'v'<<16 | 't'<<8 | 'f' // 'mvtf'
	KAudioDevicePropertyPlayThruVolumeRangeDecibels                       AudioObjectPropertySelector = 'm'<<24 | 'v'<<16 | 'd'<<8 | '#' // 'mvd#'
	KAudioDevicePropertyPlayThruVolumeScalar                              AudioObjectPropertySelector = 'm'<<24 | 'v'<<16 | 's'<<8 | 'c' // 'mvsc'
	KAudioDevicePropertyPlayThruVolumeScalarToDecibels                    AudioObjectPropertySelector = 'm'<<24 | 'v'<<16 | '2'<<8 | 'd' // 'mv2d'
	KAudioDevicePropertyPlugIn                                            AudioObjectPropertySelector = 'p'<<24 | 'l'<<16 | 'u'<<8 | 'g' // 'plug'
	KAudioDevicePropertyPreferredChannelLayout                            AudioObjectPropertySelector = 's'<<24 | 'r'<<16 | 'n'<<8 | 'd' // 'srnd'
	KAudioDevicePropertyPreferredChannelsForStereo                        AudioObjectPropertySelector = 'd'<<24 | 'c'<<16 | 'h'<<8 | '2' // 'dch2'
	KAudioDevicePropertyProcessMute                                       AudioObjectPropertySelector = 'a'<<24 | 'p'<<16 | 'p'<<8 | 'm' // 'appm'
	KAudioDevicePropertyRegisterBufferList                                AudioObjectPropertySelector = 'r'<<24 | 'b'<<16 | 'u'<<8 | 'f' // 'rbuf'
	KAudioDevicePropertyRelatedDevices                                    AudioObjectPropertySelector = 'a'<<24 | 'k'<<16 | 'i'<<8 | 'n' // 'akin'
	KAudioDevicePropertySafetyOffset                                      AudioObjectPropertySelector = 's'<<24 | 'a'<<16 | 'f'<<8 | 't' // 'saft'
	KAudioDevicePropertySolo                                              AudioObjectPropertySelector = 's'<<24 | 'o'<<16 | 'l'<<8 | 'o' // 'solo'
	KAudioDevicePropertyStereoPan                                         AudioObjectPropertySelector = 's'<<24 | 'p'<<16 | 'a'<<8 | 'n' // 'span'
	KAudioDevicePropertyStereoPanChannels                                 AudioObjectPropertySelector = 's'<<24 | 'p'<<16 | 'n'<<8 | '#' // 'spn#'
	KAudioDevicePropertyStreamConfiguration                               AudioObjectPropertySelector = 's'<<24 | 'l'<<16 | 'a'<<8 | 'y' // 'slay'
	KAudioDevicePropertyStreamFormat                                      AudioObjectPropertySelector = 's'<<24 | 'f'<<16 | 'm'<<8 | 't' // 'sfmt'
	KAudioDevicePropertyStreamFormatMatch                                 AudioObjectPropertySelector = 's'<<24 | 'f'<<16 | 'm'<<8 | 'm' // 'sfmm'
	KAudioDevicePropertyStreamFormatSupported                             AudioObjectPropertySelector = 's'<<24 | 'f'<<16 | 'm'<<8 | '?' // 'sfm?'
	KAudioDevicePropertyStreamFormats                                     AudioObjectPropertySelector = 's'<<24 | 'f'<<16 | 'm'<<8 | '#' // 'sfm#'
	KAudioDevicePropertyStreams                                           AudioObjectPropertySelector = 's'<<24 | 't'<<16 | 'm'<<8 | '#' // 'stm#'
	KAudioDevicePropertySubMute                                           AudioObjectPropertySelector = 's'<<24 | 'm'<<16 | 'u'<<8 | 't' // 'smut'
	KAudioDevicePropertySubVolumeDecibels                                 AudioObjectPropertySelector = 's'<<24 | 'v'<<16 | 'l'<<8 | 'd' // 'svld'
	KAudioDevicePropertySubVolumeDecibelsToScalar                         AudioObjectPropertySelector = 's'<<24 | 'd'<<16 | '2'<<8 | 'v' // 'sd2v'
	KAudioDevicePropertySubVolumeDecibelsToScalarTransferFunction         AudioObjectPropertySelector = 's'<<24 | 'v'<<16 | 't'<<8 | 'f' // 'svtf'
	KAudioDevicePropertySubVolumeRangeDecibels                            AudioObjectPropertySelector = 's'<<24 | 'v'<<16 | 'd'<<8 | '#' // 'svd#'
	KAudioDevicePropertySubVolumeScalar                                   AudioObjectPropertySelector = 's'<<24 | 'v'<<16 | 'l'<<8 | 'm' // 'svlm'
	KAudioDevicePropertySubVolumeScalarToDecibels                         AudioObjectPropertySelector = 's'<<24 | 'v'<<16 | '2'<<8 | 'd' // 'sv2d'
	KAudioDevicePropertySupportsMixing                                    AudioObjectPropertySelector = 'm'<<24 | 'i'<<16 | 'x'<<8 | '?' // 'mix?'
	KAudioDevicePropertyTalkback                                          AudioObjectPropertySelector = 't'<<24 | 'a'<<16 | 'l'<<8 | 'b' // 'talb'
	KAudioDevicePropertyTransportType                                     AudioObjectPropertySelector = 't'<<24 | 'r'<<16 | 'a'<<8 | 'n' // 'tran'
	KAudioDevicePropertyUsesVariableBufferFrameSizes                      AudioObjectPropertySelector = 'v'<<24 | 'f'<<16 | 's'<<8 | 'z' // 'vfsz'
	KAudioDevicePropertyVoiceActivityDetectionEnable                      AudioObjectPropertySelector = 'v'<<24 | 'A'<<16 | 'd'<<8 | '+' // 'vAd+'
	KAudioDevicePropertyVoiceActivityDetectionState                       AudioObjectPropertySelector = 'v'<<24 | 'A'<<16 | 'd'<<8 | 'S' // 'vAdS'
	KAudioDevicePropertyVolumeDecibels                                    AudioObjectPropertySelector = 'v'<<24 | 'o'<<16 | 'l'<<8 | 'd' // 'vold'
	KAudioDevicePropertyVolumeDecibelsToScalar                            AudioObjectPropertySelector = 'd'<<24 | 'b'<<16 | '2'<<8 | 'v' // 'db2v'
	KAudioDevicePropertyVolumeDecibelsToScalarTransferFunction            AudioObjectPropertySelector = 'v'<<24 | 'c'<<16 | 't'<<8 | 'f' // 'vctf'
	KAudioDevicePropertyVolumeRangeDecibels                               AudioObjectPropertySelector = 'v'<<24 | 'd'<<16 | 'b'<<8 | '#' // 'vdb#'
	KAudioDevicePropertyVolumeScalar                                      AudioObjectPropertySelector = 'v'<<24 | 'o'<<16 | 'l'<<8 | 'm' // 'volm'
	KAudioDevicePropertyVolumeScalarToDecibels                            AudioObjectPropertySelector = 'v'<<24 | '2'<<16 | 'd'<<8 | 'b' // 'v2db'
	KAudioDevicePropertyWantsControlsRestored                             AudioObjectPropertySelector = 'r'<<24 | 'e'<<16 | 's'<<8 | 'c' // 'resc'
	KAudioDevicePropertyWantsStreamFormatsRestored                        AudioObjectPropertySelector = 'r'<<24 | 'e'<<16 | 's'<<8 | 'f' // 'resf'
	KAudioDevicePropertyZeroTimeStampPeriod                               AudioObjectPropertySelector = 'r'<<24 | 'i'<<16 | 'n'<<8 | 'g' // 'ring'
	KAudioEndPointDevicePropertyComposition                               AudioObjectPropertySelector = 'a'<<24 | 'c'<<16 | 'o'<<8 | 'm' // 'acom'
	KAudioEndPointDevicePropertyEndPointList                              AudioObjectPropertySelector = 'a'<<24 | 'g'<<16 | 'r'<<8 | 'p' // 'agrp'
	KAudioEndPointDevicePropertyIsPrivate                                 AudioObjectPropertySelector = 'p'<<24 | 'r'<<16 | 'i'<<8 | 'v' // 'priv'
	KAudioHardwarePropertyBootChimeVolumeDecibels                         AudioObjectPropertySelector = 'b'<<24 | 'b'<<16 | 'v'<<8 | 'd' // 'bbvd'
	KAudioHardwarePropertyBootChimeVolumeDecibelsToScalar                 AudioObjectPropertySelector = 'b'<<24 | 'd'<<16 | '2'<<8 | 'v' // 'bd2v'
	KAudioHardwarePropertyBootChimeVolumeDecibelsToScalarTransferFunction AudioObjectPropertySelector = 'b'<<24 | 'v'<<16 | 't'<<8 | 'f' // 'bvtf'
	KAudioHardwarePropertyBootChimeVolumeRangeDecibels                    AudioObjectPropertySelector = 'b'<<24 | 'b'<<16 | 'd'<<8 | '#' // 'bbd#'
	KAudioHardwarePropertyBootChimeVolumeScalar                           AudioObjectPropertySelector = 'b'<<24 | 'b'<<16 | 'v'<<8 | 's' // 'bbvs'
	KAudioHardwarePropertyBootChimeVolumeScalarToDecibels                 AudioObjectPropertySelector = 'b'<<24 | 'v'<<16 | '2'<<8 | 'd' // 'bv2d'
	KAudioHardwarePropertyBoxList                                         AudioObjectPropertySelector = 'b'<<24 | 'o'<<16 | 'x'<<8 | '#' // 'box#'
	KAudioHardwarePropertyClockDeviceList                                 AudioObjectPropertySelector = 'c'<<24 | 'l'<<16 | 'k'<<8 | '#' // 'clk#'
	KAudioHardwarePropertyDefaultInputDevice                              AudioObjectPropertySelector = 'd'<<24 | 'I'<<16 | 'n'<<8 | ' ' // 'dIn '
	KAudioHardwarePropertyDefaultOutputDevice                             AudioObjectPropertySelector = 'd'<<24 | 'O'<<16 | 'u'<<8 | 't' // 'dOut'
	KAudioHardwarePropertyDefaultSystemOutputDevice                       AudioObjectPropertySelector = 's'<<24 | 'O'<<16 | 'u'<<8 | 't' // 'sOut'
	KAudioHardwarePropertyDeviceForUID                                    AudioObjectPropertySelector = 'd'<<24 | 'u'<<16 | 'i'<<8 | 'd' // 'duid'
	KAudioHardwarePropertyDevices                                         AudioObjectPropertySelector = 'd'<<24 | 'e'<<16 | 'v'<<8 | '#' // 'dev#'
	KAudioHardwarePropertyHogModeIsAllowed                                AudioObjectPropertySelector = 'h'<<24 | 'o'<<16 | 'g'<<8 | 'r' // 'hogr'
	KAudioHardwarePropertyIsInitingOrExiting                              AudioObjectPropertySelector = 'i'<<24 | 'n'<<16 | 'o'<<8 | 't' // 'inot'
	KAudioHardwarePropertyMixStereoToMono                                 AudioObjectPropertySelector = 's'<<24 | 't'<<16 | 'm'<<8 | 'o' // 'stmo'
	KAudioHardwarePropertyPlugInForBundleID                               AudioObjectPropertySelector = 'p'<<24 | 'i'<<16 | 'b'<<8 | 'i' // 'pibi'
	KAudioHardwarePropertyPlugInList                                      AudioObjectPropertySelector = 'p'<<24 | 'l'<<16 | 'g'<<8 | '#' // 'plg#'
	KAudioHardwarePropertyPowerHint                                       AudioObjectPropertySelector = 'p'<<24 | 'o'<<16 | 'w'<<8 | 'h' // 'powh'
	KAudioHardwarePropertyProcessInputMute                                AudioObjectPropertySelector = 'p'<<24 | 'm'<<16 | 'i'<<8 | 'n' // 'pmin'
	KAudioHardwarePropertyProcessIsAudible                                AudioObjectPropertySelector = 'p'<<24 | 'm'<<16 | 'u'<<8 | 't' // 'pmut'
	KAudioHardwarePropertyProcessIsMain                                   AudioObjectPropertySelector = 'm'<<24 | 'a'<<16 | 'i'<<8 | 'n' // 'main'
	KAudioHardwarePropertyProcessObjectList                               AudioObjectPropertySelector = 'p'<<24 | 'r'<<16 | 's'<<8 | '#' // 'prs#'
	KAudioHardwarePropertyRunLoop                                         AudioObjectPropertySelector = 'r'<<24 | 'n'<<16 | 'l'<<8 | 'p' // 'rnlp'
	KAudioHardwarePropertyServiceRestarted                                AudioObjectPropertySelector = 's'<<24 | 'r'<<16 | 's'<<8 | 't' // 'srst'
	KAudioHardwarePropertySleepingIsAllowed                               AudioObjectPropertySelector = 's'<<24 | 'l'<<16 | 'e'<<8 | 'p' // 'slep'
	KAudioHardwarePropertyTapList                                         AudioObjectPropertySelector = 't'<<24 | 'p'<<16 | 's'<<8 | '#' // 'tps#'
	KAudioHardwarePropertyTranslateBundleIDToPlugIn                       AudioObjectPropertySelector = 'b'<<24 | 'i'<<16 | 'd'<<8 | 'p' // 'bidp'
	KAudioHardwarePropertyTranslateBundleIDToTransportManager             AudioObjectPropertySelector = 't'<<24 | 'm'<<16 | 'b'<<8 | 'i' // 'tmbi'
	KAudioHardwarePropertyTranslatePIDToProcessObject                     AudioObjectPropertySelector = 'i'<<24 | 'd'<<16 | '2'<<8 | 'p' // 'id2p'
	KAudioHardwarePropertyTranslateUIDToBox                               AudioObjectPropertySelector = 'u'<<24 | 'i'<<16 | 'd'<<8 | 'b' // 'uidb'
	KAudioHardwarePropertyTranslateUIDToClockDevice                       AudioObjectPropertySelector = 'u'<<24 | 'i'<<16 | 'd'<<8 | 'c' // 'uidc'
	KAudioHardwarePropertyTranslateUIDToDevice                            AudioObjectPropertySelector = 'u'<<24 | 'i'<<16 | 'd'<<8 | 'd' // 'uidd'
	KAudioHardwarePropertyTranslateUIDToTap                               AudioObjectPropertySelector = 'u'<<24 | 'i'<<16 | 'd'<<8 | 't' // 'uidt'
	KAudioHardwarePropertyTransportManagerList                            AudioObjectPropertySelector = 't'<<24 | 'm'<<16 | 'g'<<8 | '#' // 'tmg#'
	KAudioHardwarePropertyUnloadingIsAllowed                              AudioObjectPropertySelector = 'u'<<24 | 'n'<<16 | 'l'<<8 | 'd' // 'unld'
	KAudioHardwarePropertyUserIDChanged                                   AudioObjectPropertySelector = 'e'<<24 | 'u'<<16 | 'i'<<8 | 'd' // 'euid'
	KAudioHardwarePropertyUserSessionIsActiveOrHeadless                   AudioObjectPropertySelector = 'u'<<24 | 's'<<16 | 'e'<<8 | 'r' // 'user'
	KAudioLevelControlPropertyConvertDecibelsToScalar                     AudioObjectPropertySelector = 'l'<<24 | 'c'<<16 | 'd'<<8 | 's' // 'lcds'
	KAudioLevelControlPropertyConvertScalarToDecibels                     AudioObjectPropertySelector = 'l'<<24 | 'c'<<16 | 's'<<8 | 'd' // 'lcsd'
	KAudioLevelControlPropertyDecibelRange                                AudioObjectPropertySelector = 'l'<<24 | 'c'<<16 | 'd'<<8 | 'r' // 'lcdr'
	KAudioLevelControlPropertyDecibelValue                                AudioObjectPropertySelector = 'l'<<24 | 'c'<<16 | 'd'<<8 | 'v' // 'lcdv'
	KAudioLevelControlPropertyDecibelsToScalarTransferFunction            AudioObjectPropertySelector = 'l'<<24 | 'c'<<16 | 't'<<8 | 'f' // 'lctf'
	KAudioLevelControlPropertyScalarValue                                 AudioObjectPropertySelector = 'l'<<24 | 'c'<<16 | 's'<<8 | 'v' // 'lcsv'
	KAudioObjectPropertyBaseClass                                         AudioObjectPropertySelector = 'b'<<24 | 'c'<<16 | 'l'<<8 | 's' // 'bcls'
	KAudioObjectPropertyClass                                             AudioObjectPropertySelector = 'c'<<24 | 'l'<<16 | 'a'<<8 | 's' // 'clas'
	KAudioObjectPropertyControlList                                       AudioObjectPropertySelector = 'c'<<24 | 't'<<16 | 'r'<<8 | 'l' // 'ctrl'
	KAudioObjectPropertyCreator                                           AudioObjectPropertySelector = 'o'<<24 | 'p'<<16 | 'l'<<8 | 'g' // 'oplg'
	KAudioObjectPropertyCustomPropertyInfoList                            AudioObjectPropertySelector = 'c'<<24 | 'u'<<16 | 's'<<8 | 't' // 'cust'
	KAudioObjectPropertyElementCategoryName                               AudioObjectPropertySelector = 'l'<<24 | 'c'<<16 | 'c'<<8 | 'n' // 'lccn'
	KAudioObjectPropertyElementName                                       AudioObjectPropertySelector = 'l'<<24 | 'c'<<16 | 'h'<<8 | 'n' // 'lchn'
	KAudioObjectPropertyElementNumberName                                 AudioObjectPropertySelector = 'l'<<24 | 'c'<<16 | 'n'<<8 | 'n' // 'lcnn'
	KAudioObjectPropertyFirmwareVersion                                   AudioObjectPropertySelector = 'f'<<24 | 'w'<<16 | 'v'<<8 | 'n' // 'fwvn'
	KAudioObjectPropertyIdentify                                          AudioObjectPropertySelector = 'i'<<24 | 'd'<<16 | 'e'<<8 | 'n' // 'iden'
	KAudioObjectPropertyListenerAdded                                     AudioObjectPropertySelector = 'l'<<24 | 'i'<<16 | 's'<<8 | 'a' // 'lisa'
	KAudioObjectPropertyListenerRemoved                                   AudioObjectPropertySelector = 'l'<<24 | 'i'<<16 | 's'<<8 | 'r' // 'lisr'
	KAudioObjectPropertyManufacturer                                      AudioObjectPropertySelector = 'l'<<24 | 'm'<<16 | 'a'<<8 | 'k' // 'lmak'
	KAudioObjectPropertyModelName                                         AudioObjectPropertySelector = 'l'<<24 | 'm'<<16 | 'o'<<8 | 'd' // 'lmod'
	KAudioObjectPropertyName                                              AudioObjectPropertySelector = 'l'<<24 | 'n'<<16 | 'a'<<8 | 'm' // 'lnam'
	KAudioObjectPropertyOwnedObjects                                      AudioObjectPropertySelector = 'o'<<24 | 'w'<<16 | 'n'<<8 | 'd' // 'ownd'
	KAudioObjectPropertyOwner                                             AudioObjectPropertySelector = 's'<<24 | 't'<<16 | 'd'<<8 | 'v' // 'stdv'
	KAudioObjectPropertySelectorWildcard                                  AudioObjectPropertySelector = '*'<<24 | '*'<<16 | '*'<<8 | '*' // '****'
	KAudioObjectPropertySerialNumber                                      AudioObjectPropertySelector = 's'<<24 | 'n'<<16 | 'u'<<8 | 'm' // 'snum'
	KAudioPlugInCreateAggregateDevice                                     AudioObjectPropertySelector = 'c'<<24 | 'a'<<16 | 'g'<<8 | 'g' // 'cagg'
	KAudioPlugInDestroyAggregateDevice                                    AudioObjectPropertySelector = 'd'<<24 | 'a'<<16 | 'g'<<8 | 'g' // 'dagg'
	KAudioPlugInPropertyBoxList                                           AudioObjectPropertySelector = 'b'<<24 | 'o'<<16 | 'x'<<8 | '#' // 'box#'
	KAudioPlugInPropertyBundleID                                          AudioObjectPropertySelector = 'p'<<24 | 'i'<<16 | 'i'<<8 | 'd' // 'piid'
	KAudioPlugInPropertyClockDeviceList                                   AudioObjectPropertySelector = 'c'<<24 | 'l'<<16 | 'k'<<8 | '#' // 'clk#'
	KAudioPlugInPropertyDeviceList                                        AudioObjectPropertySelector = 'd'<<24 | 'e'<<16 | 'v'<<8 | '#' // 'dev#'
	KAudioPlugInPropertyResourceBundle                                    AudioObjectPropertySelector = 'r'<<24 | 's'<<16 | 'r'<<8 | 'c' // 'rsrc'
	KAudioPlugInPropertyTranslateUIDToBox                                 AudioObjectPropertySelector = 'u'<<24 | 'i'<<16 | 'd'<<8 | 'b' // 'uidb'
	KAudioPlugInPropertyTranslateUIDToClockDevice                         AudioObjectPropertySelector = 'u'<<24 | 'i'<<16 | 'd'<<8 | 'c' // 'uidc'
	KAudioPlugInPropertyTranslateUIDToDevice                              AudioObjectPropertySelector = 'u'<<24 | 'i'<<16 | 'd'<<8 | 'd' // 'uidd'
	KAudioProcessPropertyBundleID                                         AudioObjectPropertySelector = 'p'<<24 | 'b'<<16 | 'i'<<8 | 'd' // 'pbid'
	KAudioProcessPropertyDevices                                          AudioObjectPropertySelector = 'p'<<24 | 'd'<<16 | 'v'<<8 | '#' // 'pdv#'
	KAudioProcessPropertyIsRunning                                        AudioObjectPropertySelector = 'p'<<24 | 'i'<<16 | 'r'<<8 | '?' // 'pir?'
	KAudioProcessPropertyIsRunningInput                                   AudioObjectPropertySelector = 'p'<<24 | 'i'<<16 | 'r'<<8 | 'i' // 'piri'
	KAudioProcessPropertyIsRunningOutput                                  AudioObjectPropertySelector = 'p'<<24 | 'i'<<16 | 'r'<<8 | 'o' // 'piro'
	KAudioProcessPropertyPID                                              AudioObjectPropertySelector = 'p'<<24 | 'p'<<16 | 'i'<<8 | 'd' // 'ppid'
	KAudioPropertyWildcardPropertyID                                      AudioObjectPropertySelector = '*'<<24 | '*'<<16 | '*'<<8 | '*' // '****'
	KAudioSelectorControlPropertyAvailableItems                           AudioObjectPropertySelector = 's'<<24 | 'c'<<16 | 'a'<<8 | 'i' // 'scai'
	KAudioSelectorControlPropertyCurrentItem                              AudioObjectPropertySelector = 's'<<24 | 'c'<<16 | 'c'<<8 | 'i' // 'scci'
	KAudioSelectorControlPropertyItemKind                                 AudioObjectPropertySelector = 'c'<<24 | 'l'<<16 | 'k'<<8 | 'k' // 'clkk'
	KAudioSelectorControlPropertyItemName                                 AudioObjectPropertySelector = 's'<<24 | 'c'<<16 | 'i'<<8 | 'n' // 'scin'
	KAudioSliderControlPropertyRange                                      AudioObjectPropertySelector = 's'<<24 | 'd'<<16 | 'r'<<8 | 'r' // 'sdrr'
	KAudioSliderControlPropertyValue                                      AudioObjectPropertySelector = 's'<<24 | 'd'<<16 | 'r'<<8 | 'v' // 'sdrv'
	KAudioStereoPanControlPropertyPanningChannels                         AudioObjectPropertySelector = 's'<<24 | 'p'<<16 | 'c'<<8 | 'c' // 'spcc'
	KAudioStereoPanControlPropertyValue                                   AudioObjectPropertySelector = 's'<<24 | 'p'<<16 | 'c'<<8 | 'v' // 'spcv'
	KAudioStreamPropertyAvailablePhysicalFormats                          AudioObjectPropertySelector = 'p'<<24 | 'f'<<16 | 't'<<8 | 'a' // 'pfta'
	KAudioStreamPropertyAvailableVirtualFormats                           AudioObjectPropertySelector = 's'<<24 | 'f'<<16 | 'm'<<8 | 'a' // 'sfma'
	KAudioStreamPropertyDirection                                         AudioObjectPropertySelector = 's'<<24 | 'd'<<16 | 'i'<<8 | 'r' // 'sdir'
	KAudioStreamPropertyIsActive                                          AudioObjectPropertySelector = 's'<<24 | 'a'<<16 | 'c'<<8 | 't' // 'sact'
	KAudioStreamPropertyLatency                                           AudioObjectPropertySelector = 'l'<<24 | 't'<<16 | 'n'<<8 | 'c' // 'ltnc'
	KAudioStreamPropertyOwningDevice                                      AudioObjectPropertySelector = 's'<<24 | 't'<<16 | 'd'<<8 | 'v' // 'stdv'
	KAudioStreamPropertyPhysicalFormat                                    AudioObjectPropertySelector = 'p'<<24 | 'f'<<16 | 't'<<8 | ' ' // 'pft '
	KAudioStreamPropertyPhysicalFormatMatch                               AudioObjectPropertySelector = 'p'<<24 | 'f'<<16 | 't'<<8 | 'm' // 'pftm'
	KAudioStreamPropertyPhysicalFormatSupported                           AudioObjectPropertySelector = 'p'<<24 | 'f'<<16 | 't'<<8 | '?' // 'pft?'
	KAudioStreamPropertyPhysicalFormats                                   AudioObjectPropertySelector = 'p'<<24 | 'f'<<16 | 't'<<8 | '#' // 'pft#'
	KAudioStreamPropertyStartingChannel                                   AudioObjectPropertySelector = 's'<<24 | 'c'<<16 | 'h'<<8 | 'n' // 'schn'
	KAudioStreamPropertyTerminalType                                      AudioObjectPropertySelector = 't'<<24 | 'e'<<16 | 'r'<<8 | 'm' // 'term'
	KAudioStreamPropertyVirtualFormat                                     AudioObjectPropertySelector = 's'<<24 | 'f'<<16 | 'm'<<8 | 't' // 'sfmt'
	KAudioSubDevicePropertyDriftCompensation                              AudioObjectPropertySelector = 'd'<<24 | 'r'<<16 | 'f'<<8 | 't' // 'drft'
	KAudioSubDevicePropertyDriftCompensationQuality                       AudioObjectPropertySelector = 'd'<<24 | 'r'<<16 | 'f'<<8 | 'q' // 'drfq'
	KAudioSubDevicePropertyExtraLatency                                   AudioObjectPropertySelector = 'x'<<24 | 'l'<<16 | 't'<<8 | 'c' // 'xltc'
	KAudioSubTapPropertyDriftCompensation                                 AudioObjectPropertySelector = 'd'<<24 | 'r'<<16 | 'f'<<8 | 't' // 'drft'
	KAudioSubTapPropertyDriftCompensationQuality                          AudioObjectPropertySelector = 'd'<<24 | 'r'<<16 | 'f'<<8 | 'q' // 'drfq'
	KAudioSubTapPropertyExtraLatency                                      AudioObjectPropertySelector = 'x'<<24 | 'l'<<16 | 't'<<8 | 'c' // 'xltc'
	KAudioTapPropertyDescription                                          AudioObjectPropertySelector = 't'<<24 | 'd'<<16 | 's'<<8 | 'c' // 'tdsc'
	KAudioTapPropertyFormat                                               AudioObjectPropertySelector = 't'<<24 | 'f'<<16 | 'm'<<8 | 't' // 'tfmt'
	KAudioTapPropertyUID                                                  AudioObjectPropertySelector = 't'<<24 | 'u'<<16 | 'i'<<8 | 'd' // 'tuid'
	KAudioTransportManagerCreateEndPointDevice                            AudioObjectPropertySelector = 'c'<<24 | 'd'<<16 | 'e'<<8 | 'v' // 'cdev'
	KAudioTransportManagerDestroyEndPointDevice                           AudioObjectPropertySelector = 'd'<<24 | 'd'<<16 | 'e'<<8 | 'v' // 'ddev'
	KAudioTransportManagerPropertyEndPointList                            AudioObjectPropertySelector = 'e'<<24 | 'n'<<16 | 'd'<<8 | '#' // 'end#'
	KAudioTransportManagerPropertyTranslateUIDToEndPoint                  AudioObjectPropertySelector = 'u'<<24 | 'i'<<16 | 'd'<<8 | 'e' // 'uide'
	KAudioTransportManagerPropertyTransportType                           AudioObjectPropertySelector = 't'<<24 | 'r'<<16 | 'a'<<8 | 'n' // 'tran'
	// Deprecated: use KAudioAggregateDevicePropertyMainSubDevice.
	KAudioAggregateDevicePropertyMasterSubDevice AudioObjectPropertySelector = 'a'<<24 | 'm'<<16 | 's'<<8 | 't' // 'amst'
	// Deprecated: use KAudioHardwarePropertyProcessIsMain.
	KAudioHardwarePropertyProcessIsMaster AudioObjectPropertySelector = 'm'<<24 | 'a'<<16 | 's'<<8 | 't' // 'mast'
)

const (
	KAudioServerPlugInCustomPropertyDataTypeCFPropertyList AudioServerPlugInCustomPropertyDataType = 'p'<<24 | 'l'<<16 | 's'<<8 | 't' // 'plst'
	KAudioServerPlugInCustomPropertyDataTypeCFString       AudioServerPlugInCustomPropertyDataType = 'c'<<24 | 'f'<<16 | 's'<<8 | 't' // 'cfst'
	KAudioServerPlugInCustomPropertyDataTypeNone           AudioServerPlugInCustomPropertyDataType = 0
)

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

type KAudio int32

const (
	KAudioDevicePermissionsError            KAudio = '!'<<24 | 'h'<<16 | 'o'<<8 | 'g' // '!hog'
	KAudioDeviceUnsupportedFormatError      KAudio = '!'<<24 | 'd'<<16 | 'a'<<8 | 't' // '!dat'
	KAudioHardwareBadDeviceError            KAudio = '!'<<24 | 'd'<<16 | 'e'<<8 | 'v' // '!dev'
	KAudioHardwareBadObjectError            KAudio = '!'<<24 | 'o'<<16 | 'b'<<8 | 'j' // '!obj'
	KAudioHardwareBadPropertySizeError      KAudio = '!'<<24 | 's'<<16 | 'i'<<8 | 'z' // '!siz'
	KAudioHardwareBadStreamError            KAudio = '!'<<24 | 's'<<16 | 't'<<8 | 'r' // '!str'
	KAudioHardwareIllegalOperationError     KAudio = 'n'<<24 | 'o'<<16 | 'p'<<8 | 'e' // 'nope'
	KAudioHardwareNoError                   KAudio = 0
	KAudioHardwareNotReadyError             KAudio = 'n'<<24 | 'r'<<16 | 'd'<<8 | 'y' // 'nrdy'
	KAudioHardwareNotRunningError           KAudio = 's'<<24 | 't'<<16 | 'o'<<8 | 'p' // 'stop'
	KAudioHardwareUnknownPropertyError      KAudio = 'w'<<24 | 'h'<<16 | 'o'<<8 | '?' // 'who?'
	KAudioHardwareUnspecifiedError          KAudio = 'w'<<24 | 'h'<<16 | 'a'<<8 | 't' // 'what'
	KAudioHardwareUnsupportedOperationError KAudio = 'u'<<24 | 'n'<<16 | 'o'<<8 | 'p' // 'unop'
)

func (e KAudio) String() string {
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
		return fmt.Sprintf("KAudio(%d)", e)
	}
}

// Error implements the error interface for [KAudio].
func (e KAudio) Error() string {
	return e.String()
}

// Err returns nil if e is [KAudioHardwareNoError], or e as a Go error otherwise.
func (e KAudio) Err() error {
	if e == KAudioHardwareNoError {
		return nil
	}
	return e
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

type KAudioPropertyWildcard uint8

const (
	KAudioPropertyWildcardSection KAudioPropertyWildcard = 0xff
)

func (e KAudioPropertyWildcard) String() string {
	switch e {
	case KAudioPropertyWildcardSection:
		return "KAudioPropertyWildcardSection"
	default:
		return fmt.Sprintf("KAudioPropertyWildcard(%d)", e)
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
