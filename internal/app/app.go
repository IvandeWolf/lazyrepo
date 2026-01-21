// Package app provides the main application orchestration.
package app

import (
	"fmt"
	"time"

	"github.com/jesseduffield/gocui"
	"github.com/lazyrepo/lazyrepo/internal/config"
	"github.com/lazyrepo/lazyrepo/internal/monorepo"
	"github.com/lazyrepo/lazyrepo/internal/runner"
	"github.com/lazyrepo/lazyrepo/internal/ui"
)

// App represents the main application.
type App struct {
	// Config holds the application configuration.
	Config *config.Config

	// Workspace is the loaded monorepo workspace.
	Workspace *monorepo.Workspace

	// State holds the UI state.
	State *ui.State

	// Layout manages the UI layout.
	Layout *ui.Layout

	// Executor runs scripts.
	Executor *runner.Executor

	// KeyHandler handles keyboard input.
	KeyHandler *ui.KeyHandler

	// Gui is the gocui instance.
	Gui *gocui.Gui
}

// New creates a new App instance.
func New(rootDir string) (*App, error) {
	// Create configuration
	cfg := config.DefaultConfig()
	cfg.RootDir = rootDir

	// Create UI state
	state := ui.NewState()

	// Load workspace
	ws, err := monorepo.NewWorkspace(rootDir)
	if err != nil {
		return nil, fmt.Errorf("failed to load workspace: %w", err)
	}
	state.SetWorkspace(ws)

	// Update config with detected package manager
	cfg.PackageManager = ws.PackageManager

	// Create layout
	layout := ui.NewLayout(state)

	app := &App{
		Config:    cfg,
		Workspace: ws,
		State:     state,
		Layout:    layout,
	}

	return app, nil
}

// Run starts the application.
func (a *App) Run() error {
	// Initialize gocui with NewGuiOpts for 24-bit color support
	g, err := gocui.NewGui(gocui.NewGuiOpts{
		OutputMode:      gocui.OutputTrue,
		SupportOverlaps: false,
	})
	if err != nil {
		return fmt.Errorf("failed to create GUI: %w", err)
	}
	defer g.Close()

	a.Gui = g

	// Create the output writer that updates the UI from goroutines
	// Now it writes to per-script output buffers
	outputWriter := func(packageName, scriptName, text string) {
		// Update the state's output buffer for this script
		a.State.AppendOutput(packageName, scriptName, text)
		
		// Trigger UI redraw
		g.Update(func(g *gocui.Gui) error {
			return nil
		})
	}

	// Create state updater for tracking running scripts
	stateUpdater := func(packageName, scriptName string, running bool) {
		a.State.SetScriptRunning(packageName, scriptName, running)
		// Trigger UI redraw
		g.Update(func(g *gocui.Gui) error {
			return nil
		})
	}

	// Create result updater for tracking script exit codes
	resultUpdater := func(packageName, scriptName string, exitCode int, killed bool) {
		a.State.SetScriptResult(packageName, scriptName, exitCode, killed)
		// Trigger UI redraw
		g.Update(func(g *gocui.Gui) error {
			return nil
		})
	}

	// Create executor with output writer, state updater, and result updater
	a.Executor = runner.NewExecutor(a.Config, outputWriter, stateUpdater, resultUpdater)

	// Create key handler
	a.KeyHandler = ui.NewKeyHandler(a.State, a.Executor, g)

	// Configure gocui
	g.Cursor = false
	g.Mouse = false
	g.Highlight = true
	g.SelFgColor = ui.ThemeColor
	g.SelFrameColor = ui.ThemeColor // Highlight entire frame of focused view
	g.ShowListFooter = true         // Show v.Footer on list views

	// Set the layout manager
	g.SetManagerFunc(a.Layout.Draw)

	// Setup keybindings
	if err := a.KeyHandler.SetupKeybindings(); err != nil {
		return fmt.Errorf("failed to setup keybindings: %w", err)
	}

	// Set initial focus - ignore ErrUnknownView since view will be created on first layout
	g.Update(func(g *gocui.Gui) error {
		_, err := g.SetCurrentView(string(ui.ViewPackages))
		// Ignore unknown view error - the view will exist after the first layout pass
		if err != nil && err.Error() == "unknown view" {
			return nil
		}
		return err
	})

	// Start spinner animation goroutine
	stopSpinner := make(chan struct{})
	go func() {
		ticker := time.NewTicker(80 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				// Only update spinner when any process is running
				if a.State.HasAnyRunningScript() {
					a.State.AdvanceSpinner()
					// Trigger UI redraw
					g.Update(func(g *gocui.Gui) error {
						return nil
					})
				}
			case <-stopSpinner:
				return
			}
		}
	}()

	// Run the main loop
	err = g.MainLoop()

	// Stop spinner
	close(stopSpinner)

	if err != nil && err != gocui.ErrQuit {
		return fmt.Errorf("main loop error: %w", err)
	}

	return nil
}

// GetWorkspaceInfo returns information about the workspace for display.
func (a *App) GetWorkspaceInfo() string {
	if a.Workspace == nil {
		return "No workspace loaded"
	}

	info := fmt.Sprintf("Root: %s\n", a.Workspace.RootPath)
	info += fmt.Sprintf("Package Manager: %s\n", a.Workspace.PackageManager)
	info += fmt.Sprintf("Packages: %d\n", len(a.Workspace.Packages))

	return info
}
