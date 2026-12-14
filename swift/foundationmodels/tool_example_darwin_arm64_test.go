//go:build darwin && arm64

package foundationmodels_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	fm "github.com/tmc/apple/swift/foundationmodels"
)

type palette map[string]string

type roomQuery struct {
	Room string `json:"room"`
}

func (palette) Name() string { return "lookupPalette" }

func (palette) Description() string {
	return "Look up a room's paint color identifier by room name."
}

func (palette) Parameters() (*fm.GenerationSchema, error) {
	return fm.SchemaFor[roomQuery]()
}

func (p palette) Execute(ctx context.Context, args json.RawMessage) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	var q roomQuery
	if err := json.Unmarshal(args, &q); err != nil {
		return "", err
	}
	room := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(q.Room)), " room")
	code, ok := p[room]
	if !ok {
		return "", fmt.Errorf("unknown room %q", room)
	}
	return code, nil
}

func ExampleGoTool() {
	// Test the Go function independently of the model.
	var tool fm.GoTool = palette{"orchid": "RIVER-514"}
	code, err := tool.Execute(context.Background(), json.RawMessage(`{"room":"orchid"}`))
	fmt.Println(code, err)
	// Output: RIVER-514 <nil>
}

func ExampleWithGoTools() {
	colors := palette{"orchid": "RIVER-514"}
	s, err := fm.NewSession(fm.WithGoTools(colors),
		fm.WithInstructions("Use lookupPalette and return the exact paint color identifier."))
	if errors.Is(err, fm.ErrUnavailable) {
		log.Println("NOT_RUN:", err)
		return
	}
	if err != nil {
		panic(err)
	}
	defer s.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	answer, err := s.Respond(ctx, "What is the paint color identifier for the orchid room?", fm.WithDeterministic())
	if err != nil {
		panic(err)
	}
	log.Print(answer)
	// Output:
}
