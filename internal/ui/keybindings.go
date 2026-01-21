// Package ui provides keyboard binding management for the TUI.
package ui

import (
	"fmt"

	"github.com/jesseduffield/gocui"
	"github.com/lazyrepo/lazyrepo/internal/runner"
)

// KeyHandler handles all keyboard interactions.
type KeyHandler struct {
	// State is the shared application state.
	State *State

	// Executor runs scripts.
	Executor *runner.Executor

	// Gui is the gocui instance.
	Gui *gocui.Gui
}

// NewKeyHandler creates a new KeyHandler.
func NewKeyHandler(state *State, executor *runner.Executor, g *gocui.Gui) *KeyHandler {
	return &KeyHandler{
		State:    state,
		Executor: executor,
		Gui:      g,
	}
}

// SetupKeybindings configures all keybindings for the application.
func (kh *KeyHandler) SetupKeybindings() error {
	g := kh.Gui

	// Global keybindings (empty string = all views)
	// ─────────────────────────────────────────────

	// Quit
	if err := g.SetKeybinding("", gocui.KeyCtrlC, gocui.ModNone, kh.quit); err != nil {
		return err
	}
	if err := g.SetKeybinding("", 'q', gocui.ModNone, kh.quit); err != nil {
		return err
	}

	// Tab navigation
	if err := g.SetKeybinding("", gocui.KeyTab, gocui.ModNone, kh.nextPanel); err != nil {
		return err
	}
	// Shift+Tab is tricky in terminals - termbox/gocui doesn't have KeyBacktab
	// Use multiple alternatives: h/l for vim users, left/right arrows with Alt
	if err := g.SetKeybinding("", gocui.KeyArrowRight, gocui.ModAlt, kh.nextPanel); err != nil {
		return err
	}
	if err := g.SetKeybinding("", gocui.KeyArrowLeft, gocui.ModAlt, kh.prevPanel); err != nil {
		return err
	}
	// Also bind h/l for vim-style panel navigation
	if err := g.SetKeybinding("", 'h', gocui.ModNone, kh.prevPanel); err != nil {
		return err
	}
	if err := g.SetKeybinding("", 'l', gocui.ModNone, kh.nextPanel); err != nil {
		return err
	}

	// Number keys to jump to panels
	if err := g.SetKeybinding("", '0', gocui.ModNone, kh.focusReadme); err != nil {
		return err
	}
	if err := g.SetKeybinding("", '1', gocui.ModNone, kh.focusPackages); err != nil {
		return err
	}
	if err := g.SetKeybinding("", '2', gocui.ModNone, kh.focusScripts); err != nil {
		return err
	}
	if err := g.SetKeybinding("", '3', gocui.ModNone, kh.focusGlobal); err != nil {
		return err
	}
	if err := g.SetKeybinding("", '4', gocui.ModNone, kh.focusDeps); err != nil {
		return err
	}
	if err := g.SetKeybinding("", '5', gocui.ModNone, kh.focusOutput); err != nil {
		return err
	}

	// Help toggle
	if err := g.SetKeybinding("", '?', gocui.ModNone, kh.toggleHelp); err != nil {
		return err
	}
	if err := g.SetKeybinding("", gocui.KeyEsc, gocui.ModNone, kh.closeHelp); err != nil {
		return err
	}

	// Kill process
	if err := g.SetKeybinding("", gocui.KeyCtrlK, gocui.ModNone, kh.killProcess); err != nil {
		return err
	}

	// Quick script shortcuts (run on selected package)
	if err := g.SetKeybinding("", 'B', gocui.ModNone, kh.runBuild); err != nil {
		return err
	}
	if err := g.SetKeybinding("", 'C', gocui.ModNone, kh.runCompile); err != nil {
		return err
	}
	if err := g.SetKeybinding("", 'L', gocui.ModNone, kh.runLint); err != nil {
		return err
	}
	if err := g.SetKeybinding("", 'T', gocui.ModNone, kh.runTest); err != nil {
		return err
	}

	// Refresh
	if err := g.SetKeybinding("", 'r', gocui.ModNone, kh.refresh); err != nil {
		return err
	}

	// Clear output
	if err := g.SetKeybinding("", 'c', gocui.ModNone, kh.clearOutput); err != nil {
		return err
	}

	// Install
	if err := g.SetKeybinding("", 'i', gocui.ModNone, kh.install); err != nil {
		return err
	}

	// Packages view keybindings
	// ─────────────────────────────────────────────
	if err := g.SetKeybinding(string(ViewPackages), gocui.KeyArrowDown, gocui.ModNone, kh.packagesDown); err != nil {
		return err
	}
	if err := g.SetKeybinding(string(ViewPackages), gocui.KeyArrowUp, gocui.ModNone, kh.packagesUp); err != nil {
		return err
	}
	if err := g.SetKeybinding(string(ViewPackages), 'j', gocui.ModNone, kh.packagesDown); err != nil {
		return err
	}
	if err := g.SetKeybinding(string(ViewPackages), 'k', gocui.ModNone, kh.packagesUp); err != nil {
		return err
	}
	if err := g.SetKeybinding(string(ViewPackages), gocui.KeyEnter, gocui.ModNone, kh.selectPackage); err != nil {
		return err
	}

	// Scripts view keybindings
	// ─────────────────────────────────────────────
	if err := g.SetKeybinding(string(ViewScripts), gocui.KeyArrowDown, gocui.ModNone, kh.scriptsDown); err != nil {
		return err
	}
	if err := g.SetKeybinding(string(ViewScripts), gocui.KeyArrowUp, gocui.ModNone, kh.scriptsUp); err != nil {
		return err
	}
	if err := g.SetKeybinding(string(ViewScripts), 'j', gocui.ModNone, kh.scriptsDown); err != nil {
		return err
	}
	if err := g.SetKeybinding(string(ViewScripts), 'k', gocui.ModNone, kh.scriptsUp); err != nil {
		return err
	}
	if err := g.SetKeybinding(string(ViewScripts), gocui.KeyEnter, gocui.ModNone, kh.runScript); err != nil {
		return err
	}

	// Global scripts view keybindings
	// ─────────────────────────────────────────────
	if err := g.SetKeybinding(string(ViewGlobal), gocui.KeyArrowDown, gocui.ModNone, kh.globalDown); err != nil {
		return err
	}
	if err := g.SetKeybinding(string(ViewGlobal), gocui.KeyArrowUp, gocui.ModNone, kh.globalUp); err != nil {
		return err
	}
	if err := g.SetKeybinding(string(ViewGlobal), 'j', gocui.ModNone, kh.globalDown); err != nil {
		return err
	}
	if err := g.SetKeybinding(string(ViewGlobal), 'k', gocui.ModNone, kh.globalUp); err != nil {
		return err
	}
	if err := g.SetKeybinding(string(ViewGlobal), gocui.KeyEnter, gocui.ModNone, kh.runGlobalScript); err != nil {
		return err
	}

	// Dependencies view keybindings
	// ─────────────────────────────────────────────
	if err := g.SetKeybinding(string(ViewDeps), gocui.KeyArrowDown, gocui.ModNone, kh.depsDown); err != nil {
		return err
	}
	if err := g.SetKeybinding(string(ViewDeps), gocui.KeyArrowUp, gocui.ModNone, kh.depsUp); err != nil {
		return err
	}
	if err := g.SetKeybinding(string(ViewDeps), 'j', gocui.ModNone, kh.depsDown); err != nil {
		return err
	}
	if err := g.SetKeybinding(string(ViewDeps), 'k', gocui.ModNone, kh.depsUp); err != nil {
		return err
	}

	// Readme view keybindings (scrolling)
	// ─────────────────────────────────────────────
	if err := g.SetKeybinding(string(ViewReadme), gocui.KeyArrowDown, gocui.ModNone, kh.readmeDown); err != nil {
		return err
	}
	if err := g.SetKeybinding(string(ViewReadme), gocui.KeyArrowUp, gocui.ModNone, kh.readmeUp); err != nil {
		return err
	}
	if err := g.SetKeybinding(string(ViewReadme), 'j', gocui.ModNone, kh.readmeDown); err != nil {
		return err
	}
	if err := g.SetKeybinding(string(ViewReadme), 'k', gocui.ModNone, kh.readmeUp); err != nil {
		return err
	}
	if err := g.SetKeybinding(string(ViewReadme), gocui.KeyPgdn, gocui.ModNone, kh.readmePageDown); err != nil {
		return err
	}
	if err := g.SetKeybinding(string(ViewReadme), gocui.KeyPgup, gocui.ModNone, kh.readmePageUp); err != nil {
		return err
	}

	// Output view keybindings (scrolling)
	// ─────────────────────────────────────────────
	if err := g.SetKeybinding(string(ViewOutput), gocui.KeyArrowDown, gocui.ModNone, kh.outputDown); err != nil {
		return err
	}
	if err := g.SetKeybinding(string(ViewOutput), gocui.KeyArrowUp, gocui.ModNone, kh.outputUp); err != nil {
		return err
	}
	if err := g.SetKeybinding(string(ViewOutput), 'j', gocui.ModNone, kh.outputDown); err != nil {
		return err
	}
	if err := g.SetKeybinding(string(ViewOutput), 'k', gocui.ModNone, kh.outputUp); err != nil {
		return err
	}
	if err := g.SetKeybinding(string(ViewOutput), gocui.KeyPgdn, gocui.ModNone, kh.outputPageDown); err != nil {
		return err
	}
	if err := g.SetKeybinding(string(ViewOutput), gocui.KeyPgup, gocui.ModNone, kh.outputPageUp); err != nil {
		return err
	}
	if err := g.SetKeybinding(string(ViewOutput), gocui.KeyHome, gocui.ModNone, kh.outputTop); err != nil {
		return err
	}
	if err := g.SetKeybinding(string(ViewOutput), gocui.KeyEnd, gocui.ModNone, kh.outputBottom); err != nil {
		return err
	}

	// Help view keybindings
	// ─────────────────────────────────────────────
	if err := g.SetKeybinding(string(ViewHelp), gocui.KeyEsc, gocui.ModNone, kh.closeHelp); err != nil {
		return err
	}
	if err := g.SetKeybinding(string(ViewHelp), '?', gocui.ModNone, kh.closeHelp); err != nil {
		return err
	}
	if err := g.SetKeybinding(string(ViewHelp), gocui.KeyEnter, gocui.ModNone, kh.closeHelp); err != nil {
		return err
	}

	return nil
}

// ─────────────────────────────────────────────────────────────────────────────
// Handler Functions
// ─────────────────────────────────────────────────────────────────────────────

func (kh *KeyHandler) quit(g *gocui.Gui, v *gocui.View) error {
	// Kill any running process first
	kh.Executor.KillCurrentProcess()
	return gocui.ErrQuit
}

func (kh *KeyHandler) nextPanel(g *gocui.Gui, v *gocui.View) error {
	nextView := kh.State.NextFocus()
	_, err := g.SetCurrentView(string(nextView))
	return err
}

func (kh *KeyHandler) prevPanel(g *gocui.Gui, v *gocui.View) error {
	prevView := kh.State.PrevFocus()
	_, err := g.SetCurrentView(string(prevView))
	return err
}

func (kh *KeyHandler) focusReadme(g *gocui.Gui, v *gocui.View) error {
	kh.State.SetFocus(ViewReadme)
	_, err := g.SetCurrentView(string(ViewReadme))
	return err
}

func (kh *KeyHandler) focusPackages(g *gocui.Gui, v *gocui.View) error {
	kh.State.SetFocus(ViewPackages)
	_, err := g.SetCurrentView(string(ViewPackages))
	return err
}

func (kh *KeyHandler) focusScripts(g *gocui.Gui, v *gocui.View) error {
	kh.State.SetFocus(ViewScripts)
	_, err := g.SetCurrentView(string(ViewScripts))
	return err
}

func (kh *KeyHandler) focusGlobal(g *gocui.Gui, v *gocui.View) error {
	kh.State.SetFocus(ViewGlobal)
	_, err := g.SetCurrentView(string(ViewGlobal))
	return err
}

func (kh *KeyHandler) focusDeps(g *gocui.Gui, v *gocui.View) error {
	kh.State.SetFocus(ViewDeps)
	_, err := g.SetCurrentView(string(ViewDeps))
	return err
}

func (kh *KeyHandler) focusOutput(g *gocui.Gui, v *gocui.View) error {
	kh.State.SetFocus(ViewOutput)
	_, err := g.SetCurrentView(string(ViewOutput))
	return err
}

func (kh *KeyHandler) toggleHelp(g *gocui.Gui, v *gocui.View) error {
	kh.State.ToggleHelp()
	return nil
}

func (kh *KeyHandler) closeHelp(g *gocui.Gui, v *gocui.View) error {
	if kh.State.IsHelpVisible() {
		kh.State.ToggleHelp()
	}
	return nil
}

func (kh *KeyHandler) killProcess(g *gocui.Gui, v *gocui.View) error {
	kh.Executor.KillCurrentProcess()
	kh.State.SetStatus("Process killed")
	kh.State.SetProcessRunning(false)
	return nil
}

func (kh *KeyHandler) refresh(g *gocui.Gui, v *gocui.View) error {
	ws := kh.State.GetWorkspace()
	if ws != nil {
		ws.Refresh()
		kh.State.SetStatus("Packages refreshed")
	}
	return nil
}

func (kh *KeyHandler) clearOutput(g *gocui.Gui, v *gocui.View) error {
	outputView, err := g.View(string(ViewOutput))
	if err == nil {
		outputView.Clear()
		outputView.SetOrigin(0, 0)
	}
	kh.State.ClearCurrentOutput()
	kh.State.SetStatus("Output cleared")
	return nil
}

func (kh *KeyHandler) install(g *gocui.Gui, v *gocui.View) error {
	pkg := kh.State.GetSelectedPackage()
	if pkg == nil {
		kh.State.SetStatus("No package selected")
		return nil
	}

	kh.State.SetStatus("Installing dependencies...")
	kh.State.SetProcessRunning(true)

	err := kh.Executor.RunInstall(pkg.AbsPath, pkg.Name)
	if err != nil {
		kh.State.SetStatus("Install failed: " + err.Error())
		kh.State.SetProcessRunning(false)
	}

	return nil
}

// Packages navigation
func (kh *KeyHandler) packagesDown(g *gocui.Gui, v *gocui.View) error {
	kh.State.SelectNextPackage()
	return nil
}

func (kh *KeyHandler) packagesUp(g *gocui.Gui, v *gocui.View) error {
	kh.State.SelectPrevPackage()
	return nil
}

func (kh *KeyHandler) selectPackage(g *gocui.Gui, v *gocui.View) error {
	// Move to scripts view when selecting a package
	kh.State.SetFocus(ViewScripts)
	_, err := g.SetCurrentView(string(ViewScripts))
	return err
}

// Quick script shortcuts
func (kh *KeyHandler) runQuickScript(scriptName string) error {
	pkg := kh.State.GetSelectedPackage()
	if pkg == nil {
		kh.State.SetStatus("No package selected")
		return nil
	}

	_, exists := pkg.Scripts[scriptName]
	if !exists {
		kh.State.SetStatus(fmt.Sprintf("No %s script in %s", scriptName, pkg.Name))
		return nil
	}

	kh.State.SetStatus(fmt.Sprintf("Running %s in %s...", scriptName, pkg.Name))
	kh.State.SetProcessRunning(true)

	err := kh.Executor.RunScript(scriptName, pkg.AbsPath, pkg.Name)
	if err != nil {
		kh.State.SetStatus(fmt.Sprintf("%s failed: %s", scriptName, err.Error()))
		kh.State.SetProcessRunning(false)
	}

	return nil
}

func (kh *KeyHandler) runBuild(g *gocui.Gui, v *gocui.View) error {
	return kh.runQuickScript("build")
}

func (kh *KeyHandler) runCompile(g *gocui.Gui, v *gocui.View) error {
	return kh.runQuickScript("compile")
}

func (kh *KeyHandler) runLint(g *gocui.Gui, v *gocui.View) error {
	return kh.runQuickScript("lint")
}

func (kh *KeyHandler) runTest(g *gocui.Gui, v *gocui.View) error {
	return kh.runQuickScript("test")
}

// Scripts navigation
func (kh *KeyHandler) scriptsDown(g *gocui.Gui, v *gocui.View) error {
	kh.State.SelectNextScript()
	return nil
}

func (kh *KeyHandler) scriptsUp(g *gocui.Gui, v *gocui.View) error {
	kh.State.SelectPrevScript()
	return nil
}

func (kh *KeyHandler) runScript(g *gocui.Gui, v *gocui.View) error {
	pkg := kh.State.GetSelectedPackage()
	script := kh.State.GetSelectedScript()

	if pkg == nil || script == "" {
		kh.State.SetStatus("No script selected")
		return nil
	}

	kh.State.SetStatus("Running " + script + "...")
	kh.State.SetProcessRunning(true)

	err := kh.Executor.RunScript(script, pkg.AbsPath, pkg.Name)
	if err != nil {
		kh.State.SetStatus("Script failed: " + err.Error())
		kh.State.SetProcessRunning(false)
	}

	return nil
}

// Global scripts navigation
func (kh *KeyHandler) globalDown(g *gocui.Gui, v *gocui.View) error {
	kh.State.SelectNextGlobal()
	return nil
}

func (kh *KeyHandler) globalUp(g *gocui.Gui, v *gocui.View) error {
	kh.State.SelectPrevGlobal()
	return nil
}

func (kh *KeyHandler) runGlobalScript(g *gocui.Gui, v *gocui.View) error {
	ws := kh.State.GetWorkspace()
	script := kh.State.GetSelectedGlobalScript()

	if ws == nil || ws.RootPackage == nil || script == "" {
		kh.State.SetStatus("No global script selected")
		return nil
	}

	kh.State.SetStatus("Running global " + script + "...")
	kh.State.SetProcessRunning(true)

	err := kh.Executor.RunScript(script, ws.RootPath, ws.RootPackage.Name)
	if err != nil {
		kh.State.SetStatus("Script failed: " + err.Error())
		kh.State.SetProcessRunning(false)
	}

	return nil
}

// Dependencies navigation
func (kh *KeyHandler) depsDown(g *gocui.Gui, v *gocui.View) error {
	kh.State.SelectNextDep()
	return nil
}

func (kh *KeyHandler) depsUp(g *gocui.Gui, v *gocui.View) error {
	kh.State.SelectPrevDep()
	return nil
}

// Readme scrolling
func (kh *KeyHandler) readmeDown(g *gocui.Gui, v *gocui.View) error {
	if v == nil {
		return nil
	}
	ox, oy := v.Origin()
	v.SetOrigin(ox, oy+1)
	return nil
}

func (kh *KeyHandler) readmeUp(g *gocui.Gui, v *gocui.View) error {
	if v == nil {
		return nil
	}
	ox, oy := v.Origin()
	if oy > 0 {
		v.SetOrigin(ox, oy-1)
	}
	return nil
}

func (kh *KeyHandler) readmePageDown(g *gocui.Gui, v *gocui.View) error {
	if v == nil {
		return nil
	}
	ox, oy := v.Origin()
	_, h := v.Size()
	v.SetOrigin(ox, oy+h)
	return nil
}

func (kh *KeyHandler) readmePageUp(g *gocui.Gui, v *gocui.View) error {
	if v == nil {
		return nil
	}
	ox, oy := v.Origin()
	_, h := v.Size()
	newY := oy - h
	if newY < 0 {
		newY = 0
	}
	v.SetOrigin(ox, newY)
	return nil
}

// Output scrolling
func (kh *KeyHandler) outputDown(g *gocui.Gui, v *gocui.View) error {
	if v == nil {
		return nil
	}
	ox, oy := v.Origin()
	v.SetOrigin(ox, oy+1)
	return nil
}

func (kh *KeyHandler) outputUp(g *gocui.Gui, v *gocui.View) error {
	if v == nil {
		return nil
	}
	ox, oy := v.Origin()
	if oy > 0 {
		v.SetOrigin(ox, oy-1)
	}
	return nil
}

func (kh *KeyHandler) outputPageDown(g *gocui.Gui, v *gocui.View) error {
	if v == nil {
		return nil
	}
	ox, oy := v.Origin()
	_, h := v.Size()
	v.SetOrigin(ox, oy+h)
	return nil
}

func (kh *KeyHandler) outputPageUp(g *gocui.Gui, v *gocui.View) error {
	if v == nil {
		return nil
	}
	ox, oy := v.Origin()
	_, h := v.Size()
	newY := oy - h
	if newY < 0 {
		newY = 0
	}
	v.SetOrigin(ox, newY)
	return nil
}

func (kh *KeyHandler) outputTop(g *gocui.Gui, v *gocui.View) error {
	if v == nil {
		return nil
	}
	v.SetOrigin(0, 0)
	return nil
}

func (kh *KeyHandler) outputBottom(g *gocui.Gui, v *gocui.View) error {
	if v == nil {
		return nil
	}
	// Get buffer line count and scroll to bottom
	// Use ViewLinesHeight() which returns the total number of view lines
	lineCount := v.ViewLinesHeight()
	_, h := v.Size()
	newY := lineCount - h
	if newY < 0 {
		newY = 0
	}
	v.SetOrigin(0, newY)
	return nil
}
