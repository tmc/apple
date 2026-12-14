//go:build darwin && arm64

package foundationmodels

import (
	"errors"
	"unicode/utf8"

	"github.com/tmc/swiftgo"
)

type sessionOptions struct {
	model        *SystemLanguageModel
	instructions *string
	tools        []Tool
}

// A SessionOption configures [NewSession].
type SessionOption func(*sessionOptions) error

// WithInstructions sets the instructions that precede the first prompt.
func WithInstructions(text string) SessionOption {
	return func(o *sessionOptions) error {
		if !utf8.ValidString(text) {
			return errors.New("foundationmodels: invalid UTF-8 in instructions")
		}
		o.instructions = &text
		return nil
	}
}

// WithModel selects a system model. The session takes its own reference.
// If the model came from [Open], keep its library open until after [Session.Close].
func WithModel(model *SystemLanguageModel) SessionOption {
	return func(o *sessionOptions) error {
		if model == nil || model.val.Closed() {
			return swiftgo.ErrClosed
		}
		o.model = model
		return nil
	}
}

// WithTools adds native Swift values conforming to FoundationModels.Tool.
// The session copies the values during [NewSession]. Implementing the Go
// [Tool] interface alone does not supply a Swift protocol conformance.
func WithTools(tools ...Tool) SessionOption {
	list := append([]Tool(nil), tools...)
	return func(o *sessionOptions) error {
		for _, tool := range list {
			if tool == nil || tool.SwiftValue().Closed() {
				return swiftgo.ErrClosed
			}
		}
		o.tools = append(o.tools, list...)
		return nil
	}
}

type respondOptions struct {
	greedy      bool
	temperature *float64
	limit       *int
}

// A RespondOption controls generation for one prompt. Later sampling
// options replace earlier ones without changing the token limit.
type RespondOption func(*respondOptions) error

// WithMaxTokens limits the number of tokens in the response.
func WithMaxTokens(n int) RespondOption {
	return func(o *respondOptions) error {
		if n <= 0 {
			return errors.New("foundationmodels: token limit must be positive")
		}
		o.limit = &n
		return nil
	}
}

// WithTemperature uses the specified sampling temperature, from 0 through 1.
func WithTemperature(t float64) RespondOption {
	return func(o *respondOptions) error {
		if !(0 <= t && t <= 1) {
			return errors.New("foundationmodels: temperature must be between 0 and 1")
		}
		o.greedy = false
		o.temperature = &t
		return nil
	}
}

// WithDeterministic selects greedy decoding.
func WithDeterministic() RespondOption {
	return func(o *respondOptions) error {
		o.greedy, o.temperature = true, nil
		return nil
	}
}

// WithBalanced restores the model's default sampling and temperature.
func WithBalanced() RespondOption {
	return func(o *respondOptions) error {
		o.greedy, o.temperature = false, nil
		return nil
	}
}

// WithCreative uses a temperature of 1.
func WithCreative() RespondOption { return WithTemperature(1) }

func generationOptions(l *Library, opts []RespondOption) (*GenerationOptions, error) {
	var o respondOptions
	for _, apply := range opts {
		if apply == nil {
			return nil, errors.New("foundationmodels: nil response option")
		}
		if err := apply(&o); err != nil {
			return nil, err
		}
	}
	var mode *GenerationOptionsSamplingMode
	if o.greedy {
		v, err := l.lib.CallIndirectValue(planGenerationOptionsSamplingModeTypeGreedy, "$s16FoundationModels17GenerationOptionsV12SamplingModeVMa")
		if err != nil {
			return nil, err
		}
		mode = &GenerationOptionsSamplingMode{lib: l, val: v}
		defer mode.Close()
	}
	return l.GenerationOptions().swiftgenCallNewSamplingTemperatureMaximumResponseTokens(mode, o.temperature, o.limit)
}
