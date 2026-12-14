//go:build darwin && arm64

package foundationmodels

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"

	"github.com/tmc/swiftgo"
)

// RespondSchema guides generation with a native schema. The caller keeps
// ownership of schema and must Close the returned content. Both the session
// and schema must use the same library.
func (s *Session) RespondSchema(ctx context.Context, prompt string, schema *GenerationSchema, opts ...RespondOption) (*GeneratedContent, error) {
	r, err := s.begin(ctx, prompt, opts)
	if err != nil {
		return nil, err
	}
	defer r.end()
	return r.generate(prompt, schema)
}

func (r *request) generate(prompt string, schema *GenerationSchema) (*GeneratedContent, error) {
	if schema == nil || schema.val.Closed() {
		return nil, swiftgo.ErrClosed
	}
	if err := r.ctx.Err(); err != nil {
		return nil, err
	}
	v, err := r.native.RespondToSchemaIncludeSchemaInPromptOptionsStringGenerationSchemaBoolGenerationOptions(r.ctx, prompt, schema, true, r.options)
	if err != nil {
		return nil, r.result(err)
	}
	defer v.Close()
	if err := r.ctx.Err(); err != nil {
		return nil, err
	}
	typ, err := v.lib.GeneratedContent().SwiftType()
	if err != nil {
		return nil, err
	}
	content, err := readContent(v.lib, v.val, responseContent, typ)
	if err != nil {
		return nil, err
	}
	return &GeneratedContent{lib: v.lib, val: content}, nil
}

// RespondJSON guides generation with the [SchemaFor] schema for T, then
// decodes Swift's generated content. It returns the zero value on error.
func (s *Session) RespondJSON[T any](ctx context.Context, prompt string, opts ...RespondOption) (T, error) {
	var zero T
	r, err := s.begin(ctx, prompt, opts)
	if err != nil {
		return zero, err
	}
	defer r.end()
	schema, err := schemaFor(r.native.lib, reflect.TypeFor[T]())
	if err != nil {
		return zero, err
	}
	defer schema.Close()
	content, err := r.generate(prompt, schema)
	if err != nil {
		return zero, err
	}
	defer content.Close()
	var value T
	if err := decodeContent(content, &value); err != nil {
		return zero, err
	}
	return value, nil
}

func decodeContent(content *GeneratedContent, dst any) error {
	l := content.lib.lib
	complete, err := l.CallScalar(planGeneratedContentIsComplete, content.val, false)
	if err != nil {
		return err
	}
	if complete.R1&1 == 0 {
		return errors.New("foundationmodels: incomplete generated content")
	}
	result, err := l.CallScalar(planGeneratedContentJSONString, content.val, false)
	if err != nil {
		return err
	}
	text, err := swiftgo.DecodeStringResult(result.R1, result.R2, true)
	if err != nil {
		return err
	}
	if err := json.Unmarshal([]byte(text), dst); err != nil {
		return fmt.Errorf("foundationmodels: decode generated content: %w", err)
	}
	return nil
}
