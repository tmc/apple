//go:build darwin && arm64

package foundationmodels_test

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"testing"
	"time"

	fm "github.com/tmc/apple/swift/foundationmodels"
	"github.com/tmc/swiftgo"
)

type city struct {
	Name    string `json:"city_name"`
	Country string `json:"country_name"`
	Unused  string `json:"-"`
}

func TestSchemaFor(t *testing.T) {
	type region struct {
		City       city `json:"city"`
		Population int
		Capital    bool
		Latitude   float64
		Tags       []string
		County     *string `json:"county,omitempty"`
		Data       []int   `json:"data,omitzero"`
		ignored    string
	}
	s, err := fm.SchemaFor[region]()
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	description := s.DebugDescription()
	for _, field := range []string{"city_name", "country_name", "Population", "Capital", "Latitude", "Tags", "county", "data"} {
		if !strings.Contains(description, field) {
			t.Errorf("schema missing %s in %q", field, description)
		}
	}
	for _, field := range []string{"Unused", "ignored"} {
		if strings.Contains(description, field) {
			t.Errorf("schema contains %q", field)
		}
	}
}

func TestSessionRespondJSON(t *testing.T) {
	s := newSession(t)
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	got, err := s.RespondJSON[city](ctx, "Identify the city and country in the phrase Paris, France.", fm.WithDeterministic(), fm.WithMaxTokens(100))
	if err != nil {
		t.Fatal(err)
	}
	if got.Name == "" || got.Country == "" || got.Unused != "" {
		t.Fatalf("incomplete result: %+v", got)
	}
	t.Logf("guided response: %+v", got)
}

func TestSessionRespondSchema(t *testing.T) {
	s := newSession(t)
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	schema, err := fm.SchemaFor[city]()
	if err != nil {
		t.Fatal(err)
	}
	defer schema.Close()
	var content *fm.GeneratedContent
	err = duringSwiftCall(t, ctx, func() error {
		var err error
		content, err = s.RespondSchema(ctx, "Identify Berlin, Germany.", schema, fm.WithMaxTokens(100))
		return err
	}, func() {
		if err := schema.Close(); err != nil {
			t.Error(err)
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	defer content.Close()
	for _, invalid := range []*fm.GenerationSchema{nil, {}, schema} {
		if v, err := s.RespondSchema(ctx, "test", invalid); v != nil || !errors.Is(err, swiftgo.ErrClosed) {
			v.Close()
			t.Errorf("invalid schema: %v, %v", v, err)
		}
	}
	s.Close()
	if !content.IsComplete() || !strings.Contains(content.JSONString(), `"city_name"`) {
		t.Errorf("incomplete result %s", content.JSONString())
	}
	if _, err := s.RespondJSON[city](ctx, "test"); !errors.Is(err, swiftgo.ErrClosed) {
		t.Errorf("closed: %v", err)
	}
}

func ExampleSchemaFor() {
	type Address struct {
		City   string  `json:"city"`
		Region *string `json:"region,omitempty"`
	}
	schema, err := fm.SchemaFor[Address]()
	if err != nil {
		panic(err)
	}
	defer schema.Close()
	fmt.Println(strings.Contains(schema.DebugDescription(), "city"))
	// Output: true
}

func ExampleSession_RespondJSON() {
	type Forecast struct {
		Place   string `json:"place"`
		Degrees int    `json:"celsius"`
	}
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
	forecast, err := s.RespondJSON[Forecast](ctx, "Extract the forecast from 'Lisbon, 20 Celsius.'", fm.WithDeterministic())
	if err != nil {
		panic(err)
	}
	log.Print(forecast.Place, forecast.Degrees)
	// Output:
}

func ExampleSession_RespondSchema() {
	type Color struct{ Name string }
	schema, err := fm.SchemaFor[Color]()
	if err != nil {
		panic(err)
	}
	defer schema.Close()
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
	content, err := s.RespondSchema(ctx, "Name one primary color.", schema, fm.WithTemperature(0.2))
	if err != nil {
		panic(err)
	}
	defer content.Close()
	log.Print(content.JSONString())
	// Output:
}
