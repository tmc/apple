//go:build darwin

// Package fswatch wraps macOS FSEvents without cgo, adding event coalescing,
// debouncing, typed event flags, and gitignore-style path filtering.
//
// It is intended for workspace triggers such as live RAG re-indexing,
// coding-agent file watchers, and Metal shader hot-reload.
//
// [Watch] starts an FSEvents stream on a dedicated Grand Central Dispatch
// serial queue and delivers coalesced batches of [Event] values on
// [Watcher.Events]. Call [Watcher.Close] or cancel the context passed to
// [Watch] to stop the stream and release underlying system resources.
//
// Basic usage:
//
//	w, err := fswatch.Watch(ctx, []string{"."}, fswatch.Options{
//		Latency:      50 * time.Millisecond,
//		Debounce:     100 * time.Millisecond,
//		FileEvents:   true,
//		IgnoreDotGit: true,
//		Ignore:       []string{"build/", "*.tmp"},
//	})
//	if err != nil {
//		log.Fatal(err)
//	}
//	defer w.Close()
//
//	for batch := range w.Events() {
//		for _, ev := range batch {
//			fmt.Printf("%s %s\n", ev.Flags, ev.Path)
//		}
//	}
package fswatch
