//go:build darwin

package axscript

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/tmc/apple/coregraphics"
	ax "github.com/tmc/apple/x/axuiautomation"
	"rsc.io/script"
)

// Config specifies the target and default wait timeout.
type Config struct {
	App     string        // Bundle ID, PID or application name.
	Timeout time.Duration // Zero means ten seconds.
}

// Engine runs scripts against a single application. Use NewEngine to create it.
// An Engine must not be used concurrently.
type Engine struct {
	*script.Engine
	cfg Config
	app *ax.Application
}

// NewEngine adds accessibility commands to a standard script engine.
// Application lookup is deferred so a script can check permissions first.
// Call Close after the last script has finished.
func NewEngine(cfg Config) (*Engine, error) {
	if strings.TrimSpace(cfg.App) == "" {
		return nil, errors.New("axscript: missing application")
	}
	if cfg.Timeout < 0 {
		return nil, errors.New("axscript: negative timeout")
	}
	if cfg.Timeout == 0 {
		cfg.Timeout = 10 * time.Second
	}
	e := &Engine{Engine: script.NewEngine(), cfg: cfg}
	e.Conds["trusted"] = script.Condition("accessibility permission granted", func(*script.State) (bool, error) {
		return ax.IsTrustedFresh(false), nil
	})
	e.Conds["screencapture"] = script.Condition("screen recording permission granted", func(*script.State) (bool, error) {
		return coregraphics.TryCGPreflightScreenCaptureAccess()
	})
	e.Conds["app-running"] = script.Condition("application is running and accessible", func(*script.State) (bool, error) {
		app, err := e.application()
		if errors.Is(err, ax.ErrNotRunning) {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		return app.IsRunning(), nil
	})
	e.commands()
	return e, nil
}

func (e *Engine) application() (*ax.Application, error) {
	if e.app == nil {
		a, err := ax.NewApplication(e.cfg.App)
		if err != nil {
			return nil, fmt.Errorf("open %q: %w", e.cfg.App, err)
		}
		e.app = a
	}
	return e.app, nil
}

// Close releases the application without quitting it.
func (e *Engine) Close() {
	if e.app != nil {
		e.app.Close()
		e.app = nil
	}
}
