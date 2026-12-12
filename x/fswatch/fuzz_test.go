//go:build darwin

package fswatch

import (
	"path"
	"slices"
	"strings"
	"testing"
	"time"
)

func FuzzCoalesceEvents(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0, 1, 8, 1, 1, 2, 4, 2, 0, 3, 5, 3})
	f.Fuzz(func(t *testing.T, data []byte) {
		paths := []string{"/a", "/b", "/src/a", "/日本語"}
		var events []Event
		var order []string
		for len(data) >= 4 && len(events) < 64 {
			name := paths[int(data[0])%len(paths)]
			if !slices.Contains(order, name) {
				order = append(order, name)
			}
			events = append(events, Event{
				Path: name, Flags: 1 << (data[1] % 7),
				EventID: uint64(data[2]), Time: time.Unix(int64(data[3]), 0),
			})
			data = data[4:]
		}

		var want []Event
		for _, name := range order {
			ev := Event{Path: name}
			var sec int64
			for _, e := range events {
				if e.Path == name {
					ev.Flags |= e.Flags
					ev.EventID = max(ev.EventID, e.EventID)
					sec = max(sec, e.Time.Unix())
				}
			}
			ev.Time = time.Unix(sec, 0)
			want = append(want, ev)
		}
		if got := coalesceEvents(events); !slices.Equal(got, want) {
			t.Fatalf("coalesceEvents(%v) = %v, want %v", events, got, want)
		}
	})
}

func FuzzIgnoreRules(f *testing.F) {
	f.Add(byte(1), []byte{0, 2}, false)
	f.Add(byte(0), []byte{1, 3}, true)
	f.Add(byte(0), []byte{3}, false)
	f.Fuzz(func(t *testing.T, selector byte, data []byte, reverse bool) {
		globs := []string{"*.tmp", "**.tmp", "b**d", "src", "?", "[ab]*", "**", "build/"}
		names := []string{"src", "build", "a.tmp", "keep.tmp", "x", "日"}
		glob := globs[int(selector)%len(globs)]
		rules := []string{glob, "!**/keep.tmp"}
		if reverse {
			slices.Reverse(rules)
		}

		var parts []string
		var matched bool
		for _, b := range data[:min(len(data), 8)] {
			name := names[int(b)%len(names)]
			parts = append(parts, name)
			ok, err := path.Match(strings.TrimSuffix(glob, "/"), name)
			if err != nil {
				t.Fatal(err)
			}
			matched = matched || ok
		}
		rel := strings.Join(parts, "/")
		want := matched && (reverse || path.Base(rel) != "keep.tmp")
		m := newIgnoreMatcher([]string{"/tree"}, rules, false)
		if got := m.shouldIgnore("/tree/" + rel); got != want {
			t.Fatalf("rules %q, path %q: ignored = %v, want %v", rules, rel, got, want)
		}
	})
}
