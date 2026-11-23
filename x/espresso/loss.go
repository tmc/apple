//go:build darwin

package espresso

import (
	"runtime"
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	pe "github.com/tmc/apple/private/espresso"
)

// LossType identifies the loss function.
type LossType int

const (
	LossCrossEntropy LossType = iota
	LossL2
)

// LossDef wraps an Espresso loss definition for training.
type LossDef struct {
	raw    pe.ETLossDefinition
	config pe.ETLossConfig

	mu     sync.Mutex
	closed bool
}

// LossConfig specifies loss function parameters.
type LossConfig struct {
	Type           LossType
	InputName      string // network output to compare
	TargetName     string // ground truth label name
	LossOutputName string // name for the loss output tensor
}

// NewLoss creates a loss definition from the given config.
func NewLoss(cfg LossConfig) *LossDef {
	cls := pe.GetETLossDefinitionClass()
	cfgCls := pe.GetETLossConfigClass()
	nsInput := objectivec.Object{ID: objc.String(cfg.InputName)}
	nsTarget := objectivec.Object{ID: objc.String(cfg.TargetName)}
	nsOutput := objectivec.Object{ID: objc.String(cfg.LossOutputName)}

	var (
		raw   objectivec.IObject
		lcObj objectivec.IObject
	)
	switch cfg.Type {
	case LossCrossEntropy:
		raw = cls.CrossEntropyLossWithInputNameTargetInputNameLossOutputName(nsInput, nsTarget, nsOutput)
		lcObj = cfgCls.SoftmaxCrossEntropyLoss()
	case LossL2:
		raw = cls.L2LossWithInputNameTargetInputNameLossOutputName(nsInput, nsTarget, nsOutput)
		lcObj = cfgCls.L2Loss()
	default:
		raw = cls.CrossEntropyLossWithInputNameTargetInputNameLossOutputName(nsInput, nsTarget, nsOutput)
		lcObj = cfgCls.SoftmaxCrossEntropyLoss()
	}

	// Retain autoreleased class factory results so they outlive the current
	// autorelease pool and can be balanced in Close.
	var rawID objc.ID
	if raw != nil && raw.GetID() != 0 {
		rawID = objc.Send[objc.ID](raw.GetID(), objc.Sel("retain"))
	}
	var lc pe.ETLossConfig
	if lcObj != nil && lcObj.GetID() != 0 {
		lcID := objc.Send[objc.ID](lcObj.GetID(), objc.Sel("retain"))
		lc = pe.ETLossConfigFromID(lcID)
		if cfg.InputName != "" {
			lc.SetOutput_name(cfg.InputName)
		}
		if cfg.TargetName != "" {
			lc.SetLabel_name(cfg.TargetName)
		}
		if cfg.LossOutputName != "" {
			lc.SetLoss_name(cfg.LossOutputName)
		}
	}
	l := &LossDef{
		raw:    pe.ETLossDefinitionFromID(rawID),
		config: lc,
	}
	runtime.SetFinalizer(l, (*LossDef).Close)
	return l
}

// CrossEntropyLoss creates a cross-entropy loss function.
func CrossEntropyLoss(inputName, targetName, lossOutputName string) *LossDef {
	return NewLoss(LossConfig{
		Type:           LossCrossEntropy,
		InputName:      inputName,
		TargetName:     targetName,
		LossOutputName: lossOutputName,
	})
}

// L2Loss creates an L2 (mean squared error) loss function.
func L2Loss(inputName, targetName, lossOutputName string) *LossDef {
	return NewLoss(LossConfig{
		Type:           LossL2,
		InputName:      inputName,
		TargetName:     targetName,
		LossOutputName: lossOutputName,
	})
}

// InputName returns the network output tensor name.
func (l *LossDef) InputName() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed || l.raw.GetID() == 0 {
		return ""
	}
	return l.raw.InputName()
}

// TargetName returns the ground truth tensor name.
func (l *LossDef) TargetName() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed || l.raw.GetID() == 0 {
		return ""
	}
	return l.raw.TargetInputName()
}

// LossOutputName returns the loss output tensor name.
func (l *LossDef) LossOutputName() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed || l.raw.GetID() == 0 {
		return ""
	}
	return l.raw.LossOutputName()
}

// Close releases the retained Objective-C loss definition and config objects.
func (l *LossDef) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed {
		return nil
	}
	l.closed = true
	if l.raw.GetID() != 0 {
		objc.Send[struct{}](l.raw.GetID(), objc.Sel("release"))
		l.raw = pe.ETLossDefinition{}
	}
	if l.config.GetID() != 0 {
		objc.Send[struct{}](l.config.GetID(), objc.Sel("release"))
		l.config = pe.ETLossConfig{}
	}
	runtime.SetFinalizer(l, nil)
	return nil
}
