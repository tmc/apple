//go:build darwin && arm64

package foundationmodels

import swiftfoundation "github.com/tmc/apple/swift/foundation"

// NewLanguageModelSessionInstructions creates a session with the system model, no tools, and optional string instructions.
func NewLanguageModelSessionInstructions(instructions *string) *LanguageModelSession {
	model := SystemLanguageModelDefault()
	defer model.Close()
	return NewLanguageModelSessionModelToolsInstructions(model, nil, instructions)
}

// NewLanguageModelSessionTypedInstructions creates a session with the system model, no tools, and optional typed instructions.
func NewLanguageModelSessionTypedInstructions(instructions *Instructions) *LanguageModelSession {
	model := SystemLanguageModelDefault()
	defer model.Close()
	return NewLanguageModelSessionModelToolsInstructionsSystemLanguageModelExistentialArrayInstructions(model, nil, instructions)
}

// NewLanguageModelSessionTranscript creates a session with the system model and no tools.
func NewLanguageModelSessionTranscript(transcript *Transcript) *LanguageModelSession {
	model := SystemLanguageModelDefault()
	defer model.Close()
	return NewLanguageModelSessionModelToolsTranscript(model, nil, transcript)
}

// NewSystemLanguageModel uses the general use case and default guardrails.
func NewSystemLanguageModel() *SystemLanguageModel {
	useCase := SystemLanguageModelUseCaseGeneral()
	defer useCase.Close()
	return NewSystemLanguageModelUseCaseDefaultGuardrails(useCase)
}

// NewSystemLanguageModelUseCaseDefaultGuardrails selects the default guardrails.
func NewSystemLanguageModelUseCaseDefaultGuardrails(useCase *SystemLanguageModelUseCase) *SystemLanguageModel {
	guardrails := SystemLanguageModelGuardrailsDefault()
	defer guardrails.Close()
	return NewSystemLanguageModelUseCase(useCase, guardrails)
}

// NewSystemLanguageModelAdapterDefaultGuardrails selects the default guardrails.
func NewSystemLanguageModelAdapterDefaultGuardrails(adapter *SystemLanguageModelAdapter) *SystemLanguageModel {
	guardrails := SystemLanguageModelGuardrailsDefault()
	defer guardrails.Close()
	return NewSystemLanguageModelAdapter(adapter, guardrails)
}

// SupportsCurrentLocale reports whether the model supports Foundation's current locale.
func (v *SystemLanguageModel) SupportsCurrentLocale() bool {
	locale := swiftfoundation.LocaleCurrent()
	defer locale.Close()
	return locale != nil && v.SupportsLocale(locale)
}

func transcriptID() string {
	id := swiftfoundation.NewUUID()
	if id == nil {
		return ""
	}
	defer id.Close()
	return id.UUIDString()
}

// NewTranscriptTextSegment creates a text segment with a fresh Swift UUID.
func NewTranscriptTextSegment(content string) *TranscriptTextSegment {
	id := transcriptID()
	if id == "" {
		return nil
	}
	return NewTranscriptTextSegmentIDContent(id, content)
}

// NewTranscriptStructuredSegment creates a structured segment with a fresh Swift UUID.
func NewTranscriptStructuredSegment(source string, content *GeneratedContent) *TranscriptStructuredSegment {
	id := transcriptID()
	if id == "" {
		return nil
	}
	return NewTranscriptStructuredSegmentIDSourceContent(id, source, content)
}

// NewTranscriptInstructions creates a transcript entry with a fresh Swift UUID.
func NewTranscriptInstructions(segments []*TranscriptSegment, tools []*TranscriptToolDefinition) *TranscriptInstructions {
	id := transcriptID()
	if id == "" {
		return nil
	}
	return NewTranscriptInstructionsIDSegmentsToolDefinitions(id, segments, tools)
}

// NewTranscriptPrompt creates a prompt entry with a fresh Swift UUID and default generation options.
func NewTranscriptPrompt(segments []*TranscriptSegment) *TranscriptPrompt {
	id := transcriptID()
	if id == "" {
		return nil
	}
	options := NewGenerationOptions()
	defer options.Close()
	return NewTranscriptPromptIDSegmentsOptions(id, segments, options)
}

// NewTranscriptResponse creates a response entry with a fresh Swift UUID.
func NewTranscriptResponse(assetIDs []string, segments []*TranscriptSegment) *TranscriptResponse {
	id := transcriptID()
	if id == "" {
		return nil
	}
	return NewTranscriptResponseIDAssetIDsSegments(id, assetIDs, segments)
}

// LogFeedbackAttachmentWithoutIssues creates a feedback attachment with an empty issue array.
func (v *LanguageModelSession) LogFeedbackAttachmentWithoutIssues(sentiment *LanguageModelFeedbackSentiment, desiredOutput *TranscriptEntry) *swiftfoundation.Data {
	return v.LogFeedbackAttachment(sentiment, nil, desiredOutput)
}

// StreamResponseToPromptDefaultOptions streams a response using default generation options.
func (v *LanguageModelSession) StreamResponseToPromptDefaultOptions(prompt *Prompt) *LanguageModelSessionResponseStreamString {
	if v == nil || v.lib == nil {
		return nil
	}
	options := v.lib.GenerationOptions().New()
	defer options.Close()
	return v.StreamResponseToOptions(prompt, options)
}

// StreamResponseToStringDefaultOptions streams a response using default generation options.
func (v *LanguageModelSession) StreamResponseToStringDefaultOptions(prompt string) *LanguageModelSessionResponseStreamString {
	if v == nil || v.lib == nil {
		return nil
	}
	options := v.lib.GenerationOptions().New()
	defer options.Close()
	return v.StreamResponseToOptionsStringGenerationOptions(prompt, options)
}

// StreamResponseToPromptSchemaDefaultOptions streams a structured response using default generation options.
func (v *LanguageModelSession) StreamResponseToPromptSchemaDefaultOptions(prompt *Prompt, schema *GenerationSchema, includeSchemaInPrompt bool) *LanguageModelSessionResponseStreamGeneratedContent {
	if v == nil || v.lib == nil {
		return nil
	}
	options := v.lib.GenerationOptions().New()
	defer options.Close()
	return v.StreamResponseToSchemaIncludeSchemaInPromptOptions(prompt, schema, includeSchemaInPrompt, options)
}

// StreamResponseToStringSchemaDefaultOptions streams a structured response using default generation options.
func (v *LanguageModelSession) StreamResponseToStringSchemaDefaultOptions(prompt string, schema *GenerationSchema, includeSchemaInPrompt bool) *LanguageModelSessionResponseStreamGeneratedContent {
	if v == nil || v.lib == nil {
		return nil
	}
	options := v.lib.GenerationOptions().New()
	defer options.Close()
	return v.StreamResponseToSchemaIncludeSchemaInPromptOptionsStringGenerationSchemaBoolGenerationOptions(prompt, schema, includeSchemaInPrompt, options)
}

// StreamResponseToPromptSchema includes the schema in the prompt and uses default generation options.
func (v *LanguageModelSession) StreamResponseToPromptSchema(prompt *Prompt, schema *GenerationSchema) *LanguageModelSessionResponseStreamGeneratedContent {
	return v.StreamResponseToPromptSchemaDefaultOptions(prompt, schema, true)
}

// StreamResponseToStringSchema includes the schema in the prompt and uses default generation options.
func (v *LanguageModelSession) StreamResponseToStringSchema(prompt string, schema *GenerationSchema) *LanguageModelSessionResponseStreamGeneratedContent {
	return v.StreamResponseToStringSchemaDefaultOptions(prompt, schema, true)
}
