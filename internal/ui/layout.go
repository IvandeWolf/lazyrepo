// Package ui provides the layout management for the TUI.
package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/jesseduffield/gocui"
)

// isErrUnknownView checks if an error is the ErrUnknownView error.
// This is needed because jesseduffield/gocui wraps errors with go-errors
// which doesn't implement Unwrap() in v1.0.2, so standard errors.Is() doesn't work.
func isErrUnknownView(err error) bool {
	if err == nil {
		return false
	}
	return err == gocui.ErrUnknownView || err.Error() == "unknown view"
}

// RoundedCorners defines the runes for rounded corner borders.
// Format: []rune{'─', '│', '╭', '╮', '╰', '╯'}
var RoundedCorners = []rune{'─', '│', '╭', '╮', '╰', '╯'}

// ThemeColor is the accent color used throughout the UI (bright orange).
const ThemeColor = gocui.Attribute(208 + 1) // 256-color: 208 is bright orange

// ViewFooter is the footer bar view name.
const ViewFooter ViewName = "footer"

// Layout manages the visual layout of all panels.
type Layout struct {
	// State is the shared application state.
	State *State
}

// NewLayout creates a new Layout.
func NewLayout(state *State) *Layout {
	return &Layout{State: state}
}

// Draw is the main layout function called by gocui on each iteration.
// It sets up all views with their positions and content.
func (l *Layout) Draw(g *gocui.Gui) error {
	maxX, maxY := g.Size()

	// gocui SetView(x0, y0, x1, y1) creates a view where:
	// - (x0, y0) is top-left corner (inclusive, includes frame)
	// - (x1, y1) is bottom-right corner (inclusive, includes frame)
	// - For frameless views, gocui still applies Size() = (x1-x0-1, y1-y0-1)
	// - So for a frameless view to work, we need to expand coordinates by 1:
	//   Use (x0-1, y0-1, x1+1, y1+1) for frameless views to get proper Size()
	//
	// Layout from bottom to top:
	// - Row maxY-1: Footer bar (frameless, 1 line with key hints)
	// - Rows 0 to maxY-2: Content panels (framed)
	contentBottomY := maxY - 1 // Last row for framed content (bottom border, shares row with footer)
	footerBarRow := maxY - 1   // Screen row for footer bar content

	// Calculate layout dimensions
	// Left side: 30% width for panels (Status, Packages, Scripts, Global, Deps)
	// Right side: 70% width for Output only
	leftWidth := maxX * 30 / 100
	if leftWidth < 30 {
		leftWidth = 30 // Minimum width for left panels
	}
	rightStart := leftWidth // Output starts at this X

	// Left side layout:
	// - Status (panel 0): small, shows README summary
	// - Packages (panel 1): shorter
	// - Scripts (panel 2): taller (longest list)
	// - Global (panel 3): minimized unless focused
	// - Deps (panel 4): minimized unless focused

	// Check which panels are focused/expanded
	globalExpanded := l.State.GetFocus() == ViewGlobal
	depsExpanded := l.State.GetFocus() == ViewDeps

	// Heights for left panels (these are view heights including frames)
	minHeight := 3 // Minimum for collapsed panels (2 frame lines + 1 content line)
	statusHeight := minHeight // Status panel always stays small (shows only path)

	// Calculate remaining height for other left panels
	// contentBottomY is the last Y that content panels can use
	leftContentHeight := contentBottomY - statusHeight

	var packagesHeight, scriptsHeight, globalHeight, depsHeight int

	if globalExpanded {
		// Global expanded
		globalHeight = leftContentHeight * 35 / 100
		depsHeight = minHeight
		remainingHeight := leftContentHeight - globalHeight - depsHeight
		packagesHeight = remainingHeight * 30 / 100 // Packages shorter
		scriptsHeight = remainingHeight - packagesHeight // Scripts gets the rest
	} else if depsExpanded {
		// Deps expanded
		depsHeight = leftContentHeight * 35 / 100
		globalHeight = minHeight
		remainingHeight := leftContentHeight - depsHeight - globalHeight
		packagesHeight = remainingHeight * 30 / 100
		scriptsHeight = remainingHeight - packagesHeight
	} else {
		// Normal state: global and deps minimized
		globalHeight = minHeight
		depsHeight = minHeight
		remainingHeight := leftContentHeight - globalHeight - depsHeight
		packagesHeight = remainingHeight * 30 / 100 // Packages ~30%
		scriptsHeight = remainingHeight - packagesHeight // Scripts ~70%
	}

	// Calculate Y positions (cumulative)
	// Each panel's y1 should NOT overlap with next panel's y0
	// We subtract 1 from y1 to leave room for the bottom border
	statusY0 := 0
	statusY1 := statusHeight - 1
	packagesY0 := statusY1 + 1 // Start after status's bottom border
	packagesY1 := packagesY0 + packagesHeight - 1
	scriptsY0 := packagesY1 + 1
	scriptsY1 := scriptsY0 + scriptsHeight - 1
	globalY0 := scriptsY1 + 1
	globalY1 := globalY0 + globalHeight - 1
	depsY0 := globalY1 + 1
	depsY1 := contentBottomY - 1 // Deps extends to just before status bar

	// Draw left side panels
	if err := l.drawReadmeView(g, 0, statusY0, leftWidth-1, statusY1); err != nil {
		return err
	}

	if err := l.drawPackagesView(g, 0, packagesY0, leftWidth-1, packagesY1); err != nil {
		return err
	}

	if err := l.drawScriptsView(g, 0, scriptsY0, leftWidth-1, scriptsY1); err != nil {
		return err
	}

	if err := l.drawGlobalView(g, 0, globalY0, leftWidth-1, globalY1, globalExpanded); err != nil {
		return err
	}

	if err := l.drawDepsView(g, 0, depsY0, leftWidth-1, depsY1, depsExpanded); err != nil {
		return err
	}

	// Right side: Output panel takes full height (from top to content bottom)
	if err := l.drawOutputView(g, rightStart, 0, maxX-1, contentBottomY-1); err != nil {
		return err
	}

	// Delete status bar view if it exists (we removed it)
	g.DeleteView(string(ViewStatus))

	// Footer bar (no frame, at very bottom) - single line at footerBarRow
	// For frameless views, expand coordinates: (x0-1, y-1, x1+1, y+1) where y is the target row
	if err := l.drawFooterBar(g, -1, footerBarRow-1, maxX, footerBarRow+1); err != nil {
		return err
	}

	// Draw help overlay if visible
	if l.State.IsHelpVisible() {
		if err := l.drawHelpView(g, maxX, maxY); err != nil {
			return err
		}
	} else {
		// Delete help view if it exists and help is not visible
		g.DeleteView(string(ViewHelp))
	}

	// Set initial focus if no view is currently focused
	if g.CurrentView() == nil {
		focusView := l.State.GetFocus()
		if focusView == "" {
			focusView = ViewPackages
			l.State.SetFocus(ViewPackages)
		}
		_, _ = g.SetCurrentView(string(focusView))
		// Ignore errors - if focus can't be set, keybindings won't work but we shouldn't crash
	}

	return nil
}

// getPanelNumber returns the panel number for keyboard shortcuts.
func (l *Layout) getPanelNumber(view ViewName) string {
	switch view {
	case ViewReadme:
		return "0"
	case ViewPackages:
		return "1"
	case ViewScripts:
		return "2"
	case ViewGlobal:
		return "3"
	case ViewDeps:
		return "4"
	case ViewOutput:
		return "5"
	default:
		return ""
	}
}

// getTitleWithIndicator returns the title with panel number - always shows brackets.
func (l *Layout) getTitleWithIndicator(view ViewName, title string) string {
	num := l.getPanelNumber(view)
	return fmt.Sprintf(" [%s] %s ", num, title)
}

// ANSI color codes for status icons
const (
	colorReset  = "\033[0m"
	colorGreen  = "\033[32m"
	colorRed    = "\033[31m"
	colorYellow = "\033[33m"
)

// getScriptStatusIcon returns the appropriate status icon for a script.
// - Spinner if running
// - ✓ (green) if completed successfully (exit code 0)
// - ✗ (red) if failed (non-zero exit code)
// - Empty space if never run
func (l *Layout) getScriptStatusIcon(packageName, scriptName, spinner string) string {
	status := l.State.GetScriptStatus(packageName, scriptName)
	switch status {
	case ScriptStatusRunning:
		return spinner
	case ScriptStatusSuccess:
		return colorGreen + "✓" + colorReset
	case ScriptStatusFailed:
		return colorRed + "✗" + colorReset
	case ScriptStatusKilled:
		return colorYellow + "⊘" + colorReset
	default:
		return " "
	}
}

// drawPackagesView draws the packages panel.
func (l *Layout) drawPackagesView(g *gocui.Gui, x0, y0, x1, y1 int) error {
	v, err := g.SetView(string(ViewPackages), x0, y0, x1, y1, 0)
	if err != nil && !isErrUnknownView(err) {
		return err
	}

	// Configure view
	v.Title = l.getTitleWithIndicator(ViewPackages, "Packages")
	v.SelBgColor = ThemeColor
	v.SelFgColor = gocui.ColorBlack
	v.FrameRunes = RoundedCorners
	v.FgColor = gocui.ColorDefault // Content text is always default color

	// Only enable highlight and color the frame when focused
	isFocused := l.State.GetFocus() == ViewPackages
	v.Highlight = isFocused
	if isFocused {
		v.FrameColor = ThemeColor
		v.TitleColor = ThemeColor
	} else {
		v.FrameColor = gocui.ColorDefault
		v.TitleColor = gocui.ColorDefault
	}

	// Render content
	v.Clear()
	ws := l.State.GetWorkspace()
	if ws != nil {
		selectedIdx := l.State.GetPackageIndex()
		total := len(ws.Packages)
		
		// Set footer for item counter (appears at bottom-right of frame)
		if total > 0 {
			v.Footer = fmt.Sprintf(" %d of %d ", selectedIdx+1, total)
		} else {
			v.Footer = ""
		}
		
		for i, pkg := range ws.Packages {
			// Show > marker for selected package (visible even when panel not focused)
			marker := "  "
			if i == selectedIdx {
				marker = "> "
			}
			fmt.Fprintf(v, "%s%s\n", marker, pkg.Name)

			// Set cursor to selected item for gocui's highlight
			if i == selectedIdx {
				v.SetCursor(0, i)
			}
		}

		// Handle scrolling properly
		// Use InnerHeight to get actual content area (excluding frame)
		viewHeight := v.InnerHeight()
		itemCount := len(ws.Packages)
		if viewHeight > 0 && itemCount > 0 {
			// Calculate the origin (scroll offset) needed to show the selected item
			originY := v.OriginY()
			
			// If selected item is at or below visible area, scroll down
			if selectedIdx >= originY+viewHeight {
				originY = selectedIdx - viewHeight + 1
			}
			// If selected item is above visible area, scroll up
			if selectedIdx < originY {
				originY = selectedIdx
			}
			
			v.SetOriginY(originY)
			// Set cursor relative to origin
			v.SetCursor(0, selectedIdx-originY)
		}
	} else {
		v.Footer = ""
	}

	return nil
}

// drawScriptsView draws the scripts panel for the selected package.
func (l *Layout) drawScriptsView(g *gocui.Gui, x0, y0, x1, y1 int) error {
	v, err := g.SetView(string(ViewScripts), x0, y0, x1, y1, 0)
	if err != nil && !isErrUnknownView(err) {
		return err
	}

	pkg := l.State.GetSelectedPackage()
	
	// Show running count in title if any scripts are running
	runningCount := l.State.GetRunningScriptCount()
	title := "Scripts"
	if pkg != nil {
		if runningCount > 0 {
			title = fmt.Sprintf("Scripts [%s] (%d running)", pkg.Name, runningCount)
		} else {
			title = fmt.Sprintf("Scripts [%s]", pkg.Name)
		}
	}
	v.Title = l.getTitleWithIndicator(ViewScripts, title)
	v.SelBgColor = ThemeColor
	v.SelFgColor = gocui.ColorBlack
	v.FrameRunes = RoundedCorners
	v.FgColor = gocui.ColorDefault

	isFocused := l.State.GetFocus() == ViewScripts
	v.Highlight = isFocused
	if isFocused {
		v.FrameColor = ThemeColor
		v.TitleColor = ThemeColor
	} else {
		v.FrameColor = gocui.ColorDefault
		v.TitleColor = gocui.ColorDefault
	}

	v.Clear()
	if pkg != nil {
		scripts := pkg.GetScriptNames()
		selectedIdx := l.State.GetScriptIndex()
		spinner := l.State.GetSpinner()
		
		// Set footer for item counter (appears at bottom-right of frame)
		total := len(scripts)
		if total > 0 {
			v.Footer = fmt.Sprintf(" %d of %d ", selectedIdx+1, total)
		} else {
			v.Footer = ""
		}
		
		for i, script := range scripts {
			// Get status icon based on script state
			statusIcon := l.getScriptStatusIcon(pkg.Name, script, spinner)
			fmt.Fprintf(v, "%s %s\n", statusIcon, script)
			
			// Set cursor to selected item for gocui's highlight
			if i == selectedIdx {
				v.SetCursor(0, i)
			}
		}

		// Handle scrolling properly
		viewHeight := v.InnerHeight()
		itemCount := len(scripts)
		if viewHeight > 0 && itemCount > 0 {
			originY := v.OriginY()
			
			// If selected item is at or below visible area, scroll down
			if selectedIdx >= originY+viewHeight {
				originY = selectedIdx - viewHeight + 1
			}
			// If selected item is above visible area, scroll up
			if selectedIdx < originY {
				originY = selectedIdx
			}
			
			v.SetOriginY(originY)
			// Set cursor relative to origin
			v.SetCursor(0, selectedIdx-originY)
		}
	} else {
		v.Footer = ""
	}

	return nil
}

// drawGlobalView draws the global scripts panel.
func (l *Layout) drawGlobalView(g *gocui.Gui, x0, y0, x1, y1 int, expanded bool) error {
	v, err := g.SetView(string(ViewGlobal), x0, y0, x1, y1, 0)
	if err != nil && !isErrUnknownView(err) {
		return err
	}

	// Show script count in title
	ws := l.State.GetWorkspace()
	scriptCount := 0
	if ws != nil && ws.RootPackage != nil {
		scriptCount = len(ws.RootPackage.GetScriptNames())
	}

	title := fmt.Sprintf("Global (%d)", scriptCount)
	if !expanded {
		title = fmt.Sprintf("Global (%d) - press 3", scriptCount)
	}
	v.Title = l.getTitleWithIndicator(ViewGlobal, title)
	v.SelBgColor = ThemeColor
	v.SelFgColor = gocui.ColorBlack
	v.FrameRunes = RoundedCorners
	v.FgColor = gocui.ColorDefault

	isFocused := l.State.GetFocus() == ViewGlobal
	v.Highlight = isFocused
	if isFocused {
		v.FrameColor = ThemeColor
		v.TitleColor = ThemeColor
	} else {
		v.FrameColor = gocui.ColorDefault
		v.TitleColor = gocui.ColorDefault
	}

	// Set footer for item counter (appears at bottom-right of frame)
	if expanded && ws != nil && ws.RootPackage != nil {
		scripts := ws.RootPackage.GetScriptNames()
		selectedIdx := l.State.GetGlobalIndex()
		total := len(scripts)
		if total > 0 {
			v.Footer = fmt.Sprintf(" %d of %d ", selectedIdx+1, total)
		} else {
			v.Footer = ""
		}
	} else {
		v.Footer = ""
	}

	v.Clear()

	// Only show content if expanded
	if expanded && ws != nil && ws.RootPackage != nil {
		scripts := ws.RootPackage.GetScriptNames()
		selectedIdx := l.State.GetGlobalIndex()
		spinner := l.State.GetSpinner()
		pkgName := ws.RootPackage.Name
		if pkgName == "" {
			pkgName = "(root)"
		}
		
		for i, script := range scripts {
			// Get status icon based on script state
			statusIcon := l.getScriptStatusIcon(pkgName, script, spinner)
			fmt.Fprintf(v, "%s %s\n", statusIcon, script)
			
			// Set cursor to selected item for gocui's highlight
			if i == selectedIdx {
				v.SetCursor(0, i)
			}
		}

		// Handle scrolling properly
		viewHeight := v.InnerHeight()
		itemCount := len(scripts)
		if viewHeight > 0 && itemCount > 0 {
			originY := v.OriginY()
			
			if selectedIdx >= originY+viewHeight {
				originY = selectedIdx - viewHeight + 1
			}
			if selectedIdx < originY {
				originY = selectedIdx
			}
			
			v.SetOriginY(originY)
			// Set cursor relative to origin
			v.SetCursor(0, selectedIdx-originY)
		}
	} else if !expanded {
		fmt.Fprintln(v, "  (minimized)")
	}

	return nil
}

// drawDepsView draws the dependencies panel.
func (l *Layout) drawDepsView(g *gocui.Gui, x0, y0, x1, y1 int, expanded bool) error {
	v, err := g.SetView(string(ViewDeps), x0, y0, x1, y1, 0)
	if err != nil && !isErrUnknownView(err) {
		return err
	}

	pkg := l.State.GetSelectedPackage()

	// Show dep count in title
	depCount := 0
	if pkg != nil {
		depCount = len(pkg.GetDependencyList())
	}

	title := fmt.Sprintf("Deps (%d)", depCount)
	if !expanded && pkg != nil {
		title = fmt.Sprintf("Deps (%d) - press 4", depCount)
	}
	v.Title = l.getTitleWithIndicator(ViewDeps, title)
	v.SelBgColor = ThemeColor
	v.SelFgColor = gocui.ColorBlack
	v.FrameRunes = RoundedCorners
	v.FgColor = gocui.ColorDefault

	isFocused := l.State.GetFocus() == ViewDeps
	v.Highlight = isFocused
	if isFocused {
		v.FrameColor = ThemeColor
		v.TitleColor = ThemeColor
	} else {
		v.FrameColor = gocui.ColorDefault
		v.TitleColor = gocui.ColorDefault
	}

	// Set footer for item counter (appears at bottom-right of frame)
	if expanded && pkg != nil {
		deps := pkg.GetDependencyList()
		selectedIdx := l.State.GetDepIndex()
		total := len(deps)
		if total > 0 {
			v.Footer = fmt.Sprintf(" %d of %d ", selectedIdx+1, total)
		} else {
			v.Footer = ""
		}
	} else {
		v.Footer = ""
	}

	v.Clear()

	// Only show content if expanded
	if expanded && pkg != nil {
		deps := pkg.GetDependencyList()
		selectedIdx := l.State.GetDepIndex()
		maxLen := x1 - x0 - 4
		for i, dep := range deps {
			// Truncate if too long
			displayDep := dep
			if len(displayDep) > maxLen && maxLen > 3 {
				displayDep = displayDep[:maxLen-3] + "..."
			}
			fmt.Fprintf(v, "  %s\n", displayDep)
			
			// Set cursor to selected item for gocui's highlight
			if i == selectedIdx {
				v.SetCursor(0, i)
			}
		}

		// Handle scrolling properly
		viewHeight := v.InnerHeight()
		itemCount := len(deps)
		if viewHeight > 0 && itemCount > 0 {
			originY := v.OriginY()
			
			if selectedIdx >= originY+viewHeight {
				originY = selectedIdx - viewHeight + 1
			}
			if selectedIdx < originY {
				originY = selectedIdx
			}
			
			v.SetOriginY(originY)
			// Set cursor relative to origin
			v.SetCursor(0, selectedIdx-originY)
		}
	} else if !expanded && pkg != nil {
		// Show a hint when minimized
		fmt.Fprintln(v, "  (minimized)")
	}

	return nil
}

// drawReadmeView draws the status panel showing only the current workspace path.
func (l *Layout) drawReadmeView(g *gocui.Gui, x0, y0, x1, y1 int) error {
	v, err := g.SetView(string(ViewReadme), x0, y0, x1, y1, 0)
	if err != nil && !isErrUnknownView(err) {
		return err
	}

	v.Title = l.getTitleWithIndicator(ViewReadme, "Path")
	v.Wrap = false
	v.Autoscroll = false
	v.FrameRunes = RoundedCorners
	v.FgColor = gocui.ColorDefault

	isFocused := l.State.GetFocus() == ViewReadme
	if isFocused {
		v.FrameColor = ThemeColor
		v.TitleColor = ThemeColor
	} else {
		v.FrameColor = gocui.ColorDefault
		v.TitleColor = gocui.ColorDefault
	}

	v.Clear()

	// Show only the workspace path
	ws := l.State.GetWorkspace()
	if ws != nil {
		fmt.Fprintf(v, "  %s", ws.RootPath)
	} else {
		fmt.Fprint(v, "  Loading...")
	}

	return nil
}

// readReadme attempts to read a README file from the given directory.
func (l *Layout) readReadme(dir string) string {
	// Common README filenames
	readmeNames := []string{"README.md", "readme.md", "README.MD", "Readme.md", "README", "readme"}

	for _, name := range readmeNames {
		path := filepath.Join(dir, name)
		content, err := os.ReadFile(path)
		if err == nil {
			return string(content)
		}
	}

	return ""
}

// drawOutputView draws the output panel with contextual content.
// - Panel 0 (Readme): Show README content with monorepo name
// - Panel 1 (Packages): Show nothing
// - Panel 2 (Scripts): Show output for the currently selected script
// - Panel 3 (Global): Show nothing
// - Panel 4 (Deps): Show nothing
// - Panel 5 (Output): Show output for the currently selected script
func (l *Layout) drawOutputView(g *gocui.Gui, x0, y0, x1, y1 int) error {
	v, err := g.SetView(string(ViewOutput), x0, y0, x1, y1, 0)
	if err != nil && !isErrUnknownView(err) {
		return err
	}

	v.Wrap = true
	v.Autoscroll = false // We'll control scrolling
	v.FrameRunes = RoundedCorners
	v.FgColor = gocui.ColorDefault

	isFocused := l.State.GetFocus() == ViewOutput
	if isFocused {
		v.FrameColor = ThemeColor
		v.TitleColor = ThemeColor
	} else {
		v.FrameColor = gocui.ColorDefault
		v.TitleColor = gocui.ColorDefault
	}

	// Determine what to show based on current focus
	focus := l.State.GetFocus()
	ws := l.State.GetWorkspace()

	v.Clear()

	switch focus {
	case ViewReadme:
		// Show README content when Path panel is focused
		title := "README"
		if ws != nil {
			// Try to extract monorepo name from package.json or directory
			if ws.RootPackage != nil && ws.RootPackage.Name != "" {
				title = fmt.Sprintf("README - %s", ws.RootPackage.Name)
			} else {
				title = fmt.Sprintf("README - %s", filepath.Base(ws.RootPath))
			}
		}
		v.Title = l.getTitleWithIndicator(ViewOutput, title)
		v.Wrap = true
		
		if ws != nil {
			readmeContent := l.readReadme(ws.RootPath)
			if readmeContent != "" {
				fmt.Fprint(v, readmeContent)
			} else {
				fmt.Fprintln(v, "  No README.md found in workspace root.")
				fmt.Fprintln(v, "")
				fmt.Fprintf(v, "  Workspace: %s\n", ws.RootPath)
				fmt.Fprintf(v, "  Package Manager: %s\n", ws.PackageManager)
				fmt.Fprintf(v, "  Packages: %d\n", len(ws.Packages))
			}
		}

	case ViewPackages:
		// Show nothing (or package info in the future)
		v.Title = l.getTitleWithIndicator(ViewOutput, "Package Info")
		fmt.Fprintln(v, "  Select a package to see details")
		fmt.Fprintln(v, "  Press Tab or 2 to go to Scripts panel")

	case ViewScripts, ViewOutput:
		// Show output for currently selected script
		pkg := l.State.GetSelectedPackage()
		scriptName := l.State.GetSelectedScript()
		
		title := "Script Output"
		if pkg != nil && scriptName != "" {
			title = fmt.Sprintf("%s:%s", pkg.Name, scriptName)
		}
		v.Title = l.getTitleWithIndicator(ViewOutput, title)

		if pkg != nil && scriptName != "" {
			output := l.State.GetScriptOutput(pkg.Name, scriptName)
			if len(output) > 0 {
				for _, line := range output {
					fmt.Fprint(v, line)
				}
				// Auto-scroll to bottom
				v.Autoscroll = true
			} else {
				fmt.Fprintln(v, "  No output yet.")
				fmt.Fprintln(v, "  Press Enter to run this script.")
			}
		} else {
			fmt.Fprintln(v, "  No script selected.")
		}

	case ViewGlobal:
		// Show output for currently selected global script
		globalScript := l.State.GetSelectedGlobalScript()
		
		title := "Global Script Output"
		if ws != nil && globalScript != "" {
			pkgName := "(root)"
			if ws.RootPackage != nil && ws.RootPackage.Name != "" {
				pkgName = ws.RootPackage.Name
			}
			title = fmt.Sprintf("%s:%s", pkgName, globalScript)
		}
		v.Title = l.getTitleWithIndicator(ViewOutput, title)

		if ws != nil && globalScript != "" {
			pkgName := "(root)"
			if ws.RootPackage != nil {
				pkgName = ws.RootPackage.Name
			}
			output := l.State.GetScriptOutput(pkgName, globalScript)
			if len(output) > 0 {
				for _, line := range output {
					fmt.Fprint(v, line)
				}
				v.Autoscroll = true
			} else {
				fmt.Fprintln(v, "  No output yet.")
				fmt.Fprintln(v, "  Press Enter to run this script.")
			}
		} else {
			fmt.Fprintln(v, "  No global script selected.")
		}

	case ViewDeps:
		// Show nothing for deps
		v.Title = l.getTitleWithIndicator(ViewOutput, "Dependencies")
		fmt.Fprintln(v, "  Dependencies panel selected.")
		fmt.Fprintln(v, "  This shows the dependencies for the selected package.")

	default:
		v.Title = l.getTitleWithIndicator(ViewOutput, "Output")
	}

	return nil
}

// drawStatusBar draws the status bar.
func (l *Layout) drawStatusBar(g *gocui.Gui, x0, y0, x1, y1 int) error {
	v, err := g.SetView(string(ViewStatus), x0, y0, x1, y1, 0)
	if err != nil && !isErrUnknownView(err) {
		return err
	}

	v.Frame = false
	v.Visible = true
	v.BgColor = gocui.ColorBlue
	v.FgColor = gocui.ColorWhite

	v.Clear()

	// Build status line
	ws := l.State.GetWorkspace()
	pmText := ""
	pkgCount := 0
	if ws != nil {
		pmText = string(ws.PackageManager)
		pkgCount = len(ws.Packages)
	}

	statusMsg := l.State.GetStatus()

	// Running indicator with spinner
	runningText := ""
	if l.State.IsProcessRunning() {
		spinner := l.State.GetSpinner()
		runningText = fmt.Sprintf(" [%s Running] ", spinner)
	}

	status := fmt.Sprintf(" LazyRepo | %s | %d packages%s| %s",
		pmText, pkgCount, runningText, statusMsg)

	// Pad to fill width - use view's actual width
	width, _ := v.Size()
	if width > 0 {
		padding := width - len(status)
		if padding > 0 {
			status += strings.Repeat(" ", padding)
		}
	}

	fmt.Fprint(v, status)

	return nil
}

// drawFooterBar draws the footer bar with keybinding hints.
func (l *Layout) drawFooterBar(g *gocui.Gui, x0, y0, x1, y1 int) error {
	v, err := g.SetView(string(ViewFooter), x0, y0, x1, y1, 0)
	if err != nil && !isErrUnknownView(err) {
		return err
	}

	v.Frame = false
	v.Visible = true
	v.BgColor = gocui.ColorDefault
	v.FgColor = ThemeColor

	v.Clear()

	// Build hints based on context
	var hints []string

	hints = append(hints, "[?] Help")
	hints = append(hints, "[Tab/h/l] Panels")
	hints = append(hints, "[j/k] Nav")
	hints = append(hints, "[Enter] Run")

	// Show quick script shortcuts only if available for selected package
	pkg := l.State.GetSelectedPackage()
	if pkg != nil {
		scripts := pkg.GetScriptNames()
		scriptSet := make(map[string]bool)
		for _, s := range scripts {
			scriptSet[s] = true
		}
		
		var quickScripts []string
		if scriptSet["build"] {
			quickScripts = append(quickScripts, "[B]uild")
		}
		if scriptSet["compile"] {
			quickScripts = append(quickScripts, "[C]ompile")
		}
		if scriptSet["lint"] {
			quickScripts = append(quickScripts, "[L]int")
		}
		if scriptSet["test"] {
			quickScripts = append(quickScripts, "[T]est")
		}
		if len(quickScripts) > 0 {
			hints = append(hints, strings.Join(quickScripts, " "))
		}
	}

	hints = append(hints, "[i] Install")

	if l.State.IsProcessRunning() {
		hints = append(hints, "[^K] Kill")
	}

	hints = append(hints, "[q] Quit")

	leftText := " " + strings.Join(hints, " | ")
	rightText := "AFAS Software"

	// Calculate padding to right-align the author text
	width, _ := v.Size()
	footer := leftText
	if width > 0 {
		padding := width - len(leftText) - len(rightText) - 2
		if padding > 0 {
			footer = leftText + strings.Repeat(" ", padding) + rightText
		} else {
			// Not enough space, just show left text
			footer = leftText
		}
	}

	fmt.Fprint(v, footer)

	return nil
}

// drawHelpView draws the help overlay.
func (l *Layout) drawHelpView(g *gocui.Gui, maxX, maxY int) error {
	width := 56
	height := 22
	x0 := (maxX - width) / 2
	y0 := (maxY - height) / 2
	x1 := x0 + width
	y1 := y0 + height

	v, err := g.SetView(string(ViewHelp), x0, y0, x1, y1, 0)
	if err != nil && !isErrUnknownView(err) {
		return err
	}

	v.Title = " Help "
	v.Wrap = true
	v.FrameRunes = RoundedCorners

	// Bring help to top
	if _, err := g.SetViewOnTop(string(ViewHelp)); err != nil {
		return err
	}

	v.Clear()
	fmt.Fprintln(v, "")
	fmt.Fprintln(v, "  NAVIGATION")
	fmt.Fprintln(v, "  ----------------------------------------")
	fmt.Fprintln(v, "  Tab              Next panel")
	fmt.Fprintln(v, "  h / Alt+Left     Previous panel")
	fmt.Fprintln(v, "  l / Alt+Right    Next panel")
	fmt.Fprintln(v, "  j / Down         Navigate down")
	fmt.Fprintln(v, "  k / Up           Navigate up")
	fmt.Fprintln(v, "  0-5              Jump to panel 0-5")
	fmt.Fprintln(v, "")
	fmt.Fprintln(v, "  ACTIONS")
	fmt.Fprintln(v, "  ----------------------------------------")
	fmt.Fprintln(v, "  Enter            Run selected script")
	fmt.Fprintln(v, "  B                Run 'build' on package")
	fmt.Fprintln(v, "  C                Run 'compile' on package")
	fmt.Fprintln(v, "  L                Run 'lint' on package")
	fmt.Fprintln(v, "  T                Run 'test' on package")
	fmt.Fprintln(v, "  i                Install dependencies")
	fmt.Fprintln(v, "  r                Refresh packages")
	fmt.Fprintln(v, "  c                Clear output")
	fmt.Fprintln(v, "  Ctrl+K           Kill running process")
	fmt.Fprintln(v, "")
	fmt.Fprintln(v, "  GENERAL")
	fmt.Fprintln(v, "  ----------------------------------------")
	fmt.Fprintln(v, "  ?                Toggle this help")
	fmt.Fprintln(v, "  Esc              Close help / Cancel")
	fmt.Fprintln(v, "  q, Ctrl+C        Quit")

	return nil
}

// WriteToOutput writes text to the output view.
// This should be called via g.Update() for thread safety.
func WriteToOutput(g *gocui.Gui, text string) {
	v, err := g.View(string(ViewOutput))
	if err != nil {
		return
	}

	// Handle clear marker
	if text == "\x00CLEAR\x00" {
		v.Clear()
		return
	}

	fmt.Fprint(v, text)
}
