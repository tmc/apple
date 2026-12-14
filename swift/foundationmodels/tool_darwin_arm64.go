//go:build darwin && arm64

package foundationmodels

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"unicode/utf8"

	"github.com/tmc/swiftgo"
)

// A GoTool is a function the model can call. Name must be unique in the
// session. Description tells the model when to call the tool. Parameters
// returns a fresh schema, usually built with [SchemaFor]. [NewSession] takes
// ownership of the schema and closes it after copying it.
//
// Execute receives a copy of the JSON arguments and returns UTF-8 text.
// It must be safe for concurrent calls. Its context inherits the request's
// values and deadline and is canceled if the request or Swift task stops.
// A response that fails because Execute returned an error preserves that
// error for [errors.Is] and [errors.As].
type GoTool interface {
	Name() string
	Description() string
	Parameters() (*GenerationSchema, error)
	Execute(ctx context.Context, arguments json.RawMessage) (string, error)
}

// WithGoTools registers Go implementations of FoundationModels.Tool.
// [Session.Close] revokes the registrations and cancels in-flight calls.
// Use [WithTools] for tools already implemented in Swift.
func WithGoTools(tools ...GoTool) SessionOption {
	list := append([]GoTool(nil), tools...)
	return func(o *sessionOptions) error {
		for _, tool := range list {
			v := reflect.ValueOf(tool)
			if tool == nil || v.Kind() == reflect.Pointer && v.IsNil() {
				return errors.New("foundationmodels: nil Go tool")
			}
			name := tool.Name()
			if !utf8.ValidString(name) || strings.TrimSpace(name) == "" {
				return errors.New("foundationmodels: tool name must be nonempty UTF-8")
			}
			o.goTools = append(o.goTools, sessionTool{tool: tool, name: name})
		}
		return nil
	}
}

// Check all names together, regardless of the order of WithTools and
// WithGoTools. A native value need not implement a Go Name method.
func (o *sessionOptions) checkToolNames() error {
	if len(o.goTools)+len(o.tools) < 2 {
		return nil
	}
	seen := make(map[string]bool)
	for _, t := range o.goTools {
		if seen[t.name] {
			return fmt.Errorf("foundationmodels: duplicate tool name %q", t.name)
		}
		seen[t.name] = true
	}
	for i, t := range o.tools {
		name, err := nativeToolName(t.SwiftValue())
		if err != nil {
			return fmt.Errorf("foundationmodels: native tool %d: %w", i, err)
		}
		if seen[name] {
			return fmt.Errorf("foundationmodels: duplicate tool name %q", name)
		}
		seen[name] = true
	}
	return nil
}

type sessionTool struct {
	tool GoTool
	name string
	id   uint64
}

var nextToolID atomic.Uint64

func (t *sessionTool) value() (*swiftgo.Value, error) {
	typ, err := goToolType()
	if err != nil {
		return nil, err
	}
	schema, err := t.tool.Parameters()
	defer schema.Close()
	if err != nil {
		return nil, err
	}
	if schema.SwiftValue().Closed() {
		return nil, swiftgo.ErrClosed
	}
	t.id = nextToolID.Add(1)
	return typ.value(t.id, t.name, t.tool.Description(), schema)
}

// Only active requests are reachable from Swift. A lookup retains its own
// copy through Execute, so Close need not wait for a callback to return.
var activeTools sync.Map // uint64 -> toolCall

type toolCall struct {
	sessionTool
	r *request
}

func (s *Session) revokeTools() {
	for _, t := range s.tools {
		activeTools.Delete(t.id)
	}
}

func (c toolCall) execute(task context.Context, args json.RawMessage) (text string, err error) {
	ctx, cancel := context.WithCancel(c.r.ctx)
	defer cancel()
	stop := context.AfterFunc(task, cancel)
	defer stop()
	if err := task.Err(); err != nil {
		return "", err
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	defer func() {
		if v := recover(); v != nil {
			err = fmt.Errorf("panic: %v", v)
		}
	}()
	text, err = c.tool.Execute(ctx, args)
	if err != nil {
		return "", err
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	// AfterFunc may not have run yet.
	if err := task.Err(); err != nil {
		return "", err
	}
	return text, nil
}

// Swift receives an NSError. Keep the Go cause on this request only.
func (c toolCall) fail(err error) error {
	err = fmt.Errorf("foundationmodels: tool %q: %w", c.name, err)
	r := c.r
	r.session.mu.Lock()
	r.toolErr = errors.Join(r.toolErr, err)
	r.session.mu.Unlock()
	return err
}
