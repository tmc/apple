//go:build darwin

package axscript

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	ax "github.com/tmc/apple/x/axuiautomation"
	"rsc.io/script"
)

func (e *Engine) commands() {
	add := func(name, summary, usage string, minArgs, maxArgs int, run func(*script.State, *ax.Application, []string) error) {
		e.Cmds[name] = script.Command(script.CmdUsage{Summary: summary, Args: usage}, func(s *script.State, args ...string) (script.WaitFunc, error) {
			if len(args) < minArgs || maxArgs >= 0 && len(args) > maxArgs {
				return nil, script.ErrUsage
			}
			if err := s.Context().Err(); err != nil {
				return nil, err
			}
			app, err := e.application()
			if err != nil {
				return nil, err
			}
			return nil, run(s, app, args)
		})
	}
	add("app-activate", "bring the application to the foreground", "", 0, 0, func(_ *script.State, a *ax.Application, _ []string) error {
		return a.Activate()
	})
	add("menu-click", "click a menu item by path", "item...", 1, -1, func(_ *script.State, a *ax.Application, args []string) error {
		return a.ClickMenuItem(args)
	})
	add("type", "type into the focused element", "text...", 1, -1, func(_ *script.State, a *ax.Application, args []string) error {
		// Keyboard events go to the frontmost application.
		if !a.Root().BoolAttribute("AXFrontmost") {
			return fmt.Errorf("application %q is not frontmost", e.cfg.App)
		}
		return ax.TypeText(strings.Join(args, " "))
	})
	add("select", "select a popup value", "title value", 2, 2, func(_ *script.State, a *ax.Application, args []string) error {
		el := a.Descendants().ByRole("AXPopUpButton").ByTitle(args[0]).First()
		if el == nil {
			return fmt.Errorf("popup %q not found", args[0])
		}
		defer el.Release()
		return el.SelectValue(args[1])
	})
	add("screenshot", "capture the main window as PNG", "file", 1, 1, func(s *script.State, a *ax.Application, args []string) error {
		win := a.MainWindow()
		if win == nil {
			return fmt.Errorf("no main window")
		}
		defer win.Release()
		data, err := win.Screenshot()
		if err != nil {
			return err
		}
		return os.WriteFile(s.Path(args[0]), data, 0600)
	})
	add("window-wait", "wait for a window title containing text", "text [timeout]", 1, 2, func(s *script.State, a *ax.Application, args []string) error {
		return e.wait(s.Context(), args[1:], func() bool {
			win := a.WindowByTitleContains(args[0])
			if win == nil {
				return false
			}
			win.Release()
			return true
		})
	})
	const selectorArgs = "[role=R] [title=T] [id=I]"
	for name, summary := range map[string]string{
		"click":      "click the first matching element",
		"exists":     "assert an element exists",
		"value-wait": "wait for a matching element value to contain text",
	} {
		usage := selectorArgs
		if name == "value-wait" {
			usage += " [--] text [timeout]"
		}
		add(name, summary, usage, 1, -1, func(s *script.State, a *ax.Application, args []string) error {
			sel, rest, err := parseSelector(args)
			if err != nil {
				return err
			}
			if name == "value-wait" {
				if len(rest) < 1 {
					return script.ErrUsage
				}
				return e.wait(s.Context(), rest[1:], func() bool {
					el := sel.first(a)
					if el == nil {
						return false
					}
					defer el.Release()
					return strings.Contains(el.Value(), rest[0])
				})
			}
			if len(rest) != 0 {
				return script.ErrUsage
			}
			el := sel.first(a)
			if el == nil {
				return fmt.Errorf("element not found: %s", strings.Join(args, " "))
			}
			defer el.Release()
			if name == "click" {
				return el.Click()
			}
			return nil
		})
	}
}

func (e *Engine) wait(ctx context.Context, args []string, ready func() bool) error {
	timeout := e.cfg.Timeout
	switch len(args) {
	case 0:
	case 1:
		d, err := time.ParseDuration(args[0])
		if err != nil || d <= 0 {
			return fmt.Errorf("invalid timeout %q", args[0])
		}
		timeout = d
	default:
		return script.ErrUsage
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		if ready() {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

type selector struct{ role, title, id string }

func parseSelector(args []string) (selector, []string, error) {
	var sel selector
	for len(args) > 0 {
		key, value, ok := strings.Cut(args[0], "=")
		if !ok {
			break
		}
		var dest *string
		switch key {
		case "role":
			dest = &sel.role
		case "title":
			dest = &sel.title
		case "id":
			dest = &sel.id
		default:
			return sel, nil, fmt.Errorf("unknown selector %q", key)
		}
		if *dest != "" || value == "" {
			return sel, nil, fmt.Errorf("invalid selector %q", args[0])
		}
		*dest = value
		args = args[1:]
	}
	if sel == (selector{}) {
		return sel, nil, script.ErrUsage
	}
	if len(args) > 0 && args[0] == "--" {
		args = args[1:]
	}
	return sel, args, nil
}

func (sel selector) first(a *ax.Application) *ax.Element {
	q := a.Descendants()
	if sel.role != "" {
		q = q.ByRole(sel.role)
	}
	if sel.title != "" {
		q = q.ByTitle(sel.title)
	}
	if sel.id != "" {
		q = q.ByIdentifier(sel.id)
	}
	return q.First()
}
