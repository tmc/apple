//go:build darwin

// Command ax-space-inspector inspects an application's Accessibility windows
// alongside their macOS WindowServer (SkyLight) Space membership.
//
// Usage:
//
//	ax-space-inspector [-app com.apple.finder] [-json]
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"runtime"

	"github.com/tmc/apple/x/axuiautomation"
	"github.com/tmc/apple/x/skylight"
)

func init() { runtime.LockOSThread() }

type windowReport struct {
	WindowID uint32           `json:"window_id"`
	Title    string           `json:"title"`
	Role     string           `json:"role"`
	Frame    string           `json:"frame"`
	Spaces   []skylight.Space `json:"spaces,omitempty"`
	OffSpace bool             `json:"off_space"`
	OwnerPID int              `json:"owner_pid,omitempty"`
}

type report struct {
	ActiveSpace skylight.Space `json:"active_space"`
	App         string         `json:"app"`
	PID         int32          `json:"pid"`
	Trusted     bool           `json:"ax_trusted"`
	Windows     []windowReport `json:"windows"`
}

func main() {
	appQuery := flag.String("app", "com.apple.finder", "target bundle ID, app name, or PID")
	asJSON := flag.Bool("json", false, "emit JSON output")
	flag.Parse()

	activeSpace, err := skylight.ActiveSpace()
	if err != nil {
		fmt.Fprintf(os.Stderr, "ax-space-inspector: ActiveSpace: %v\n", err)
		os.Exit(1)
	}

	trusted := axuiautomation.IsProcessTrusted()
	rep := report{
		ActiveSpace: activeSpace,
		App:         *appQuery,
		Trusted:     trusted,
	}

	if !trusted {
		if *asJSON {
			emitJSON(rep)
		} else {
			fmt.Printf("Active Space: %d\n", activeSpace)
			fmt.Fprintln(os.Stderr, "ax-space-inspector: Accessibility permission not granted (System Settings -> Privacy & Security -> Accessibility)")
		}
		return
	}

	app, err := axuiautomation.NewApplication(*appQuery)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ax-space-inspector: connect %q: %v\n", *appQuery, err)
		os.Exit(1)
	}
	defer app.Close()
	rep.PID = app.PID()

	for _, win := range app.WindowList() {
		f := win.Frame()
		wid := win.WindowID()
		wr := windowReport{
			WindowID: wid,
			Title:    win.Title(),
			Role:     win.Role(),
			Frame:    fmt.Sprintf("%.0f,%.0f %.0fx%.0f", f.Origin.X, f.Origin.Y, f.Size.Width, f.Size.Height),
		}
		if wid != 0 {
			w := skylight.Window(wid)
			if spaces, err := skylight.SpacesForWindow(w); err == nil {
				wr.Spaces = spaces
			}
			if off, err := skylight.IsWindowOffSpace(w); err == nil {
				wr.OffSpace = off
			}
			if pid, err := skylight.WindowOwnerPID(w); err == nil {
				wr.OwnerPID = pid
			}
		}
		win.Release()
		rep.Windows = append(rep.Windows, wr)
	}

	if *asJSON {
		emitJSON(rep)
		return
	}
	fmt.Printf("Active Space: %d | App: %s (pid %d) | Windows: %d\n", rep.ActiveSpace, rep.App, rep.PID, len(rep.Windows))
	for _, w := range rep.Windows {
		fmt.Printf("  wid=%-6d offSpace=%-5v spaces=%-10v frame=%-20s title=%q\n",
			w.WindowID, w.OffSpace, w.Spaces, w.Frame, w.Title)
	}
}

func emitJSON(v any) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}
