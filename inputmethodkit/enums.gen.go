// Code generated from Apple documentation for InputMethodKit. DO NOT EDIT.

package inputmethodkit

import (
	"fmt"
)

type KIMKLocateCandidates uint32

const (
	// KIMKLocateCandidatesAboveHint: # Discussion
	KIMKLocateCandidatesAboveHint KIMKLocateCandidates = 1
	// KIMKLocateCandidatesBelowHint: # Discussion
	KIMKLocateCandidatesBelowHint KIMKLocateCandidates = 2
	// KIMKLocateCandidatesLeftHint: # Discussion
	KIMKLocateCandidatesLeftHint KIMKLocateCandidates = 3
	// KIMKLocateCandidatesRightHint: # Discussion
	KIMKLocateCandidatesRightHint KIMKLocateCandidates = 4
)

func (e KIMKLocateCandidates) String() string {
	switch e {
	case KIMKLocateCandidatesAboveHint:
		return "KIMKLocateCandidatesAboveHint"
	case KIMKLocateCandidatesBelowHint:
		return "KIMKLocateCandidatesBelowHint"
	case KIMKLocateCandidatesLeftHint:
		return "KIMKLocateCandidatesLeftHint"
	case KIMKLocateCandidatesRightHint:
		return "KIMKLocateCandidatesRightHint"
	default:
		return fmt.Sprintf("KIMKLocateCandidates(%d)", e)
	}
}

type KIMKMainConstants uint32

const (
	KIMKAnnotation KIMKMainConstants = 1
	KIMKMain       KIMKMainConstants = 0
	KIMKSubList    KIMKMainConstants = 2
)

func (e KIMKMainConstants) String() string {
	switch e {
	case KIMKAnnotation:
		return "KIMKAnnotation"
	case KIMKMain:
		return "KIMKMain"
	case KIMKSubList:
		return "KIMKSubList"
	default:
		return fmt.Sprintf("KIMKMainConstants(%d)", e)
	}
}

type KIMKSingleColumnScrollingCandidatePanelConstants uint32

const (
	// KIMKScrollingGridCandidatePanel: # Discussion
	KIMKScrollingGridCandidatePanel KIMKSingleColumnScrollingCandidatePanelConstants = 2
	// KIMKSingleColumnScrollingCandidatePanel: # Discussion
	KIMKSingleColumnScrollingCandidatePanel KIMKSingleColumnScrollingCandidatePanelConstants = 1
	// KIMKSingleRowSteppingCandidatePanel: # Discussion
	KIMKSingleRowSteppingCandidatePanel KIMKSingleColumnScrollingCandidatePanelConstants = 3
)

func (e KIMKSingleColumnScrollingCandidatePanelConstants) String() string {
	switch e {
	case KIMKScrollingGridCandidatePanel:
		return "KIMKScrollingGridCandidatePanel"
	case KIMKSingleColumnScrollingCandidatePanel:
		return "KIMKSingleColumnScrollingCandidatePanel"
	case KIMKSingleRowSteppingCandidatePanel:
		return "KIMKSingleRowSteppingCandidatePanel"
	default:
		return fmt.Sprintf("KIMKSingleColumnScrollingCandidatePanelConstants(%d)", e)
	}
}
