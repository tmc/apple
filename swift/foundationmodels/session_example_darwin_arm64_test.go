//go:build darwin && arm64

package foundationmodels_test

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	fm "github.com/tmc/apple/swift/foundationmodels"
	"github.com/tmc/swiftgo"
)

func Example() {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	answer := func(prompt string) (string, error) {
		s, err := fm.NewSession(fm.WithInstructions("Answer in one sentence."))
		if err != nil {
			return "", err
		}
		defer s.Close()
		return s.Respond(ctx, prompt, fm.WithBalanced(), fm.WithMaxTokens(48))
	}
	text, err := answer("What makes a rainbow?")
	if errors.Is(err, fm.ErrUnavailable) {
		log.Println("NOT_RUN:", err)
		return
	}
	if err != nil {
		panic(err)
	}
	log.Print(text)
	// Output:
}

func ExampleSession_Respond() {
	s, err := fm.NewSession()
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
	opts := []fm.RespondOption{fm.WithDeterministic(), fm.WithMaxTokens(16)}
	text, err := s.Respond(ctx, "Name one planet.", opts...)
	if err != nil {
		panic(err)
	}
	log.Print(text)
	// Output:
}

func ExampleNewSession() {
	model := fm.SystemLanguageModelDefault()
	defer model.Close()
	opts := []fm.SessionOption{fm.WithModel(model), fm.WithInstructions("Use short sentences.")}
	s, err := fm.NewSession(opts...)
	if errors.Is(err, fm.ErrUnavailable) {
		log.Println("NOT_RUN:", err)
		return
	}
	if err != nil {
		panic(err)
	}
	defer s.Close()
	// Output:
}

func ExampleSession_Close() {
	var s fm.Session
	fmt.Println(s.Close())
	// Output: <nil>
}

func ExampleWithTools() {
	// Each tool needs a live Swift value conforming to FoundationModels.Tool.
	// A missing value fails before the session starts.
	var tool fm.Tool
	s, err := fm.NewSession(fm.WithTools(tool))
	defer s.Close()
	fmt.Println(errors.Is(err, swiftgo.ErrClosed))
	// Output: true
}
