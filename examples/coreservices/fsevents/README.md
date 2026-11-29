# fsevents

Watch a directory with Apple's journal-backed FSEvents service using
[`x/fswatch`](../../../x/fswatch):

```sh
go run ./examples/coreservices/fsevents -path . -duration 30s
touch a-file
```

The watcher prints event IDs, typed event flags (`Created`, `Modified`,
`Removed`, `Renamed`, `IsFile`, `IsDir`), and paths, and exits cleanly on
timeout or Ctrl-C.
