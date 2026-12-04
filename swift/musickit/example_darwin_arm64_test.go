//go:build darwin && arm64

package musickit_test

import (
	"fmt"
	"testing"

	"github.com/tmc/apple/swift/musickit"
)

func ExampleNewMusicItemID() {
	id := musickit.NewMusicItemID("12345")
	if id == nil {
		fmt.Println(musickit.Default().Err())
		return
	}
	defer id.Close()
	fmt.Println(id.Description())
	// Output: 12345
}

func TestMusicItemIDDescription(t *testing.T) {
	lib, err := musickit.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer lib.Close()
	id := lib.MusicItemID().NewRawValue("12345")
	if id == nil {
		t.Fatalf("create music item ID: %v", lib.Err())
	}
	defer id.Close()
	if got := id.Description(); got != "12345" {
		t.Fatalf("description = %q, want 12345", got)
	}
	if err := lib.Err(); err != nil {
		t.Fatal(err)
	}
}
