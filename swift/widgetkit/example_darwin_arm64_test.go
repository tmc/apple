//go:build darwin && arm64

package widgetkit_test

import (
	"fmt"
	"testing"

	"github.com/tmc/apple/swift/widgetkit"
)

func ExampleNewTimelineEntryRelevanceScoreDuration() {
	entry := widgetkit.NewTimelineEntryRelevanceScoreDuration(2, 60)
	if entry == nil {
		fmt.Println(widgetkit.Default().Err())
		return
	}
	defer entry.Close()
	fmt.Println(entry.Score(), entry.Duration())
	// Output: 2 60
}

func TestTimelineEntryRelevanceRoundTrip(t *testing.T) {
	lib, err := widgetkit.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer lib.Close()
	entry := lib.TimelineEntryRelevance().NewScoreDuration(2, 60)
	if entry == nil {
		t.Fatalf("create timeline relevance: %v", lib.Err())
	}
	defer entry.Close()
	entry.SetDuration(30)
	if score, duration := entry.Score(), entry.Duration(); score != 2 || duration != 30 {
		t.Fatalf("score, duration = %v, %v, want 2, 30", score, duration)
	}
	if err := lib.Err(); err != nil {
		t.Fatal(err)
	}
}
