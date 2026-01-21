// Package ui provides the terminal user interface components.
package ui

import (
	"sync"

	"github.com/lazyrepo/lazyrepo/internal/monorepo"
)

// ViewName represents the name of a view/panel.
type ViewName string

const (
	// ViewPackages is the packages list panel.
	ViewPackages ViewName = "packages"
	// ViewScripts is the scripts list panel.
	ViewScripts ViewName = "scripts"
	// ViewGlobal is the global scripts panel.
	ViewGlobal ViewName = "global"
	// ViewDeps is the dependencies panel.
	ViewDeps ViewName = "deps"
	// ViewReadme is the readme/status panel.
	ViewReadme ViewName = "readme"
	// ViewOutput is the output panel.
	ViewOutput ViewName = "output"
	// ViewHelp is the help overlay.
	ViewHelp ViewName = "help"
	// ViewStatus is the status bar.
	ViewStatus ViewName = "status"
)

// FocusOrder defines the order for Tab navigation.
var FocusOrder = []ViewName{
	ViewReadme,
	ViewPackages,
	ViewScripts,
	ViewGlobal,
	ViewDeps,
	ViewOutput,
}

// ScriptKey uniquely identifies a script (package + script name).
type ScriptKey struct {
	PackageName string
	ScriptName  string
}

// ScriptStatus represents the execution status of a script.
type ScriptStatus int

const (
	// ScriptStatusNone means the script hasn't been run yet.
	ScriptStatusNone ScriptStatus = iota
	// ScriptStatusRunning means the script is currently running.
	ScriptStatusRunning
	// ScriptStatusSuccess means the script completed with exit code 0.
	ScriptStatusSuccess
	// ScriptStatusFailed means the script completed with non-zero exit code.
	ScriptStatusFailed
	// ScriptStatusKilled means the script was manually killed.
	ScriptStatusKilled
)

// ScriptOutput holds output and status for a script.
type ScriptOutput struct {
	Lines    []string
	Running  bool
	Status   ScriptStatus
	ExitCode int
}

// State holds the current state of the UI.
type State struct {
	// mu protects all state fields.
	mu sync.RWMutex

	// Workspace is the loaded monorepo workspace.
	Workspace *monorepo.Workspace

	// CurrentFocus is the currently focused view.
	CurrentFocus ViewName

	// SelectedPackageIndex is the index of the selected package.
	SelectedPackageIndex int

	// SelectedScriptIndex is the index of the selected script in the current package.
	SelectedScriptIndex int

	// SelectedGlobalIndex is the index of the selected global script.
	SelectedGlobalIndex int

	// SelectedDepIndex is the index of the selected dependency.
	SelectedDepIndex int

	// ShowHelp indicates if the help overlay is visible.
	ShowHelp bool

	// ScriptOutputs stores output per script (key: "package:script")
	ScriptOutputs map[string]*ScriptOutput

	// RunningScripts tracks which scripts are currently running
	RunningScripts map[string]bool

	// MaxOutputLines is the maximum number of output lines to keep per script.
	MaxOutputLines int

	// StatusMessage is the current status bar message.
	StatusMessage string

	// SpinnerIndex tracks the current spinner frame.
	SpinnerIndex int

	// SpinnerFrames are the animation frames for the spinner.
	SpinnerFrames []string
}

// NewState creates a new State with default values.
func NewState() *State {
	return &State{
		CurrentFocus:         ViewPackages,
		SelectedPackageIndex: 0,
		SelectedScriptIndex:  0,
		SelectedGlobalIndex:  0,
		SelectedDepIndex:     0,
		ShowHelp:             false,
		ScriptOutputs:        make(map[string]*ScriptOutput),
		RunningScripts:       make(map[string]bool),
		MaxOutputLines:       1000,
		StatusMessage:        "Press ? for help",
		SpinnerIndex:         0,
		SpinnerFrames:        []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"},
	}
}

// SetWorkspace sets the workspace.
func (s *State) SetWorkspace(ws *monorepo.Workspace) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Workspace = ws
}

// GetWorkspace returns the workspace.
func (s *State) GetWorkspace() *monorepo.Workspace {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.Workspace
}

// SetFocus sets the current focus.
func (s *State) SetFocus(view ViewName) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.CurrentFocus = view
}

// GetFocus returns the current focus.
func (s *State) GetFocus() ViewName {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.CurrentFocus
}

// NextFocus moves focus to the next view in the order.
func (s *State) NextFocus() ViewName {
	s.mu.Lock()
	defer s.mu.Unlock()

	currentIdx := -1
	for i, v := range FocusOrder {
		if v == s.CurrentFocus {
			currentIdx = i
			break
		}
	}

	nextIdx := (currentIdx + 1) % len(FocusOrder)
	s.CurrentFocus = FocusOrder[nextIdx]
	return s.CurrentFocus
}

// PrevFocus moves focus to the previous view in the order.
func (s *State) PrevFocus() ViewName {
	s.mu.Lock()
	defer s.mu.Unlock()

	currentIdx := -1
	for i, v := range FocusOrder {
		if v == s.CurrentFocus {
			currentIdx = i
			break
		}
	}

	prevIdx := currentIdx - 1
	if prevIdx < 0 {
		prevIdx = len(FocusOrder) - 1
	}
	s.CurrentFocus = FocusOrder[prevIdx]
	return s.CurrentFocus
}

// GetSelectedPackage returns the currently selected package.
func (s *State) GetSelectedPackage() *monorepo.Package {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.Workspace == nil || len(s.Workspace.Packages) == 0 {
		return nil
	}
	if s.SelectedPackageIndex >= len(s.Workspace.Packages) {
		return s.Workspace.Packages[0]
	}
	return s.Workspace.Packages[s.SelectedPackageIndex]
}

// SelectNextPackage moves to the next package.
func (s *State) SelectNextPackage() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.Workspace == nil || len(s.Workspace.Packages) == 0 {
		return
	}
	if s.SelectedPackageIndex < len(s.Workspace.Packages)-1 {
		s.SelectedPackageIndex++
	}
	// Reset script selection when package changes
	s.SelectedScriptIndex = 0
	s.SelectedDepIndex = 0
}

// SelectPrevPackage moves to the previous package.
func (s *State) SelectPrevPackage() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.SelectedPackageIndex > 0 {
		s.SelectedPackageIndex--
	}
	// Reset script selection when package changes
	s.SelectedScriptIndex = 0
	s.SelectedDepIndex = 0
}

// SelectNextScript moves to the next script.
func (s *State) SelectNextScript() {
	s.mu.Lock()
	defer s.mu.Unlock()

	pkg := s.getSelectedPackageUnsafe()
	if pkg == nil {
		return
	}
	scripts := pkg.GetScriptNames()
	if s.SelectedScriptIndex < len(scripts)-1 {
		s.SelectedScriptIndex++
	}
}

// SelectPrevScript moves to the previous script.
func (s *State) SelectPrevScript() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.SelectedScriptIndex > 0 {
		s.SelectedScriptIndex--
	}
}

// GetSelectedScript returns the currently selected script name.
func (s *State) GetSelectedScript() string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	pkg := s.getSelectedPackageUnsafe()
	if pkg == nil {
		return ""
	}
	scripts := pkg.GetScriptNames()
	if len(scripts) == 0 || s.SelectedScriptIndex >= len(scripts) {
		return ""
	}
	return scripts[s.SelectedScriptIndex]
}

// SelectNextGlobal moves to the next global script.
func (s *State) SelectNextGlobal() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.Workspace == nil || s.Workspace.RootPackage == nil {
		return
	}
	scripts := s.Workspace.RootPackage.GetScriptNames()
	if s.SelectedGlobalIndex < len(scripts)-1 {
		s.SelectedGlobalIndex++
	}
}

// SelectPrevGlobal moves to the previous global script.
func (s *State) SelectPrevGlobal() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.SelectedGlobalIndex > 0 {
		s.SelectedGlobalIndex--
	}
}

// GetSelectedGlobalScript returns the currently selected global script name.
func (s *State) GetSelectedGlobalScript() string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.Workspace == nil || s.Workspace.RootPackage == nil {
		return ""
	}
	scripts := s.Workspace.RootPackage.GetScriptNames()
	if len(scripts) == 0 || s.SelectedGlobalIndex >= len(scripts) {
		return ""
	}
	return scripts[s.SelectedGlobalIndex]
}

// SelectNextDep moves to the next dependency.
func (s *State) SelectNextDep() {
	s.mu.Lock()
	defer s.mu.Unlock()

	pkg := s.getSelectedPackageUnsafe()
	if pkg == nil {
		return
	}
	deps := pkg.GetDependencyList()
	if s.SelectedDepIndex < len(deps)-1 {
		s.SelectedDepIndex++
	}
}

// SelectPrevDep moves to the previous dependency.
func (s *State) SelectPrevDep() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.SelectedDepIndex > 0 {
		s.SelectedDepIndex--
	}
}

// AppendOutput adds a line to a script's output buffer.
func (s *State) AppendOutput(packageName, scriptName, line string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	key := s.makeScriptKey(packageName, scriptName)
	output, exists := s.ScriptOutputs[key]
	if !exists {
		output = &ScriptOutput{Lines: make([]string, 0)}
		s.ScriptOutputs[key] = output
	}

	// Handle clear marker
	if line == "\x00CLEAR\x00" {
		output.Lines = make([]string, 0)
		return
	}

	output.Lines = append(output.Lines, line)

	// Trim if too long
	if len(output.Lines) > s.MaxOutputLines {
		output.Lines = output.Lines[len(output.Lines)-s.MaxOutputLines:]
	}
}

// GetScriptOutput returns the output for a specific script.
func (s *State) GetScriptOutput(packageName, scriptName string) []string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	key := s.makeScriptKey(packageName, scriptName)
	if output, exists := s.ScriptOutputs[key]; exists {
		return output.Lines
	}
	return nil
}

// ClearScriptOutput clears the output buffer for a specific script.
func (s *State) ClearScriptOutput(packageName, scriptName string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	key := s.makeScriptKey(packageName, scriptName)
	if output, exists := s.ScriptOutputs[key]; exists {
		output.Lines = make([]string, 0)
	}
}

// ClearCurrentOutput clears the output for the currently selected script.
func (s *State) ClearCurrentOutput() {
	s.mu.Lock()
	defer s.mu.Unlock()

	pkg := s.getSelectedPackageUnsafe()
	if pkg == nil {
		return
	}

	scripts := pkg.GetScriptNames()
	if len(scripts) == 0 || s.SelectedScriptIndex >= len(scripts) {
		return
	}

	scriptName := scripts[s.SelectedScriptIndex]
	key := s.makeScriptKey(pkg.Name, scriptName)
	if output, exists := s.ScriptOutputs[key]; exists {
		output.Lines = make([]string, 0)
	}
}

// ClearAllOutputs clears all output buffers.
func (s *State) ClearAllOutputs() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.ScriptOutputs = make(map[string]*ScriptOutput)
}

// SetScriptRunning sets the running state for a script.
func (s *State) SetScriptRunning(packageName, scriptName string, running bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	key := s.makeScriptKey(packageName, scriptName)
	if running {
		s.RunningScripts[key] = true
		// Also update ScriptOutput status
		output, exists := s.ScriptOutputs[key]
		if !exists {
			output = &ScriptOutput{Lines: make([]string, 0)}
			s.ScriptOutputs[key] = output
		}
		output.Running = true
		output.Status = ScriptStatusRunning
	} else {
		delete(s.RunningScripts, key)
		// Update running flag in output (status is set separately via SetScriptResult)
		if output, exists := s.ScriptOutputs[key]; exists {
			output.Running = false
		}
	}
}

// SetScriptResult sets the final result status for a script.
func (s *State) SetScriptResult(packageName, scriptName string, exitCode int, killed bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	key := s.makeScriptKey(packageName, scriptName)
	output, exists := s.ScriptOutputs[key]
	if !exists {
		output = &ScriptOutput{Lines: make([]string, 0)}
		s.ScriptOutputs[key] = output
	}
	output.ExitCode = exitCode
	output.Running = false
	
	if killed {
		output.Status = ScriptStatusKilled
	} else if exitCode == 0 {
		output.Status = ScriptStatusSuccess
	} else {
		output.Status = ScriptStatusFailed
	}
}

// GetScriptStatus returns the status for a specific script.
func (s *State) GetScriptStatus(packageName, scriptName string) ScriptStatus {
	s.mu.RLock()
	defer s.mu.RUnlock()

	key := s.makeScriptKey(packageName, scriptName)
	if output, exists := s.ScriptOutputs[key]; exists {
		return output.Status
	}
	return ScriptStatusNone
}

// IsScriptRunning returns whether a specific script is running.
func (s *State) IsScriptRunning(packageName, scriptName string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	key := s.makeScriptKey(packageName, scriptName)
	return s.RunningScripts[key]
}

// HasAnyRunningScript returns true if any script is running.
func (s *State) HasAnyRunningScript() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.RunningScripts) > 0
}

// GetRunningScriptCount returns the number of running scripts.
func (s *State) GetRunningScriptCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.RunningScripts)
}

// makeScriptKey creates a unique key for a package:script combination.
func (s *State) makeScriptKey(packageName, scriptName string) string {
	return packageName + ":" + scriptName
}

// GetCurrentScriptKey returns the key for the currently selected script.
func (s *State) GetCurrentScriptKey() (packageName, scriptName string) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	pkg := s.getSelectedPackageUnsafe()
	if pkg == nil {
		return "", ""
	}

	scripts := pkg.GetScriptNames()
	if len(scripts) == 0 || s.SelectedScriptIndex >= len(scripts) {
		return pkg.Name, ""
	}

	return pkg.Name, scripts[s.SelectedScriptIndex]
}

// SetStatus sets the status message.
func (s *State) SetStatus(msg string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.StatusMessage = msg
}

// GetStatus returns the status message.
func (s *State) GetStatus() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.StatusMessage
}

// ToggleHelp toggles the help overlay.
func (s *State) ToggleHelp() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ShowHelp = !s.ShowHelp
}

// IsHelpVisible returns if help is visible.
func (s *State) IsHelpVisible() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.ShowHelp
}

// IsProcessRunning returns if any process is running (for compatibility).
func (s *State) IsProcessRunning() bool {
	return s.HasAnyRunningScript()
}

// SetProcessRunning is deprecated - use SetScriptRunning instead.
func (s *State) SetProcessRunning(running bool) {
	// No-op for compatibility - individual script states are now tracked
}

// getSelectedPackageUnsafe returns selected package without locking.
// MUST be called with lock held.
func (s *State) getSelectedPackageUnsafe() *monorepo.Package {
	if s.Workspace == nil || len(s.Workspace.Packages) == 0 {
		return nil
	}
	if s.SelectedPackageIndex >= len(s.Workspace.Packages) {
		return s.Workspace.Packages[0]
	}
	return s.Workspace.Packages[s.SelectedPackageIndex]
}

// GetPackageIndex returns the selected package index.
func (s *State) GetPackageIndex() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.SelectedPackageIndex
}

// GetScriptIndex returns the selected script index.
func (s *State) GetScriptIndex() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.SelectedScriptIndex
}

// GetGlobalIndex returns the selected global script index.
func (s *State) GetGlobalIndex() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.SelectedGlobalIndex
}

// GetDepIndex returns the selected dependency index.
func (s *State) GetDepIndex() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.SelectedDepIndex
}

// GetSpinner returns the current spinner character.
func (s *State) GetSpinner() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if len(s.SpinnerFrames) == 0 {
		return "|"
	}
	return s.SpinnerFrames[s.SpinnerIndex%len(s.SpinnerFrames)]
}

// AdvanceSpinner advances the spinner to the next frame.
func (s *State) AdvanceSpinner() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.SpinnerIndex++
}

// ResetSpinner resets the spinner to the first frame.
func (s *State) ResetSpinner() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.SpinnerIndex = 0
}
