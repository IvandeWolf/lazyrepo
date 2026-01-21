// Package runner provides script execution functionality.
package runner

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"sync"
	"time"

	"github.com/lazyrepo/lazyrepo/internal/config"
)

// ScriptOutputWriter is a function that writes output to a specific script's buffer.
type ScriptOutputWriter func(packageName, scriptName, text string)

// ScriptStateUpdater is a function that updates a script's running state.
type ScriptStateUpdater func(packageName, scriptName string, running bool)

// ScriptResultUpdater is a function that updates a script's final result.
type ScriptResultUpdater func(packageName, scriptName string, exitCode int, killed bool)

// Process represents a running script process.
type Process struct {
	// Cmd is the underlying exec.Cmd.
	Cmd *exec.Cmd

	// Cancel cancels the context for this process.
	Cancel context.CancelFunc

	// ScriptName is the name of the script being executed.
	ScriptName string

	// PackageName is the package the script belongs to.
	PackageName string

	// StartTime is when the process was started.
	StartTime time.Time

	// Running indicates if the process is still running.
	Running bool

	// mu protects Running field.
	mu sync.RWMutex
}

// IsRunning returns whether the process is still running.
func (p *Process) IsRunning() bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.Running
}

// setRunning sets the running state.
func (p *Process) setRunning(running bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.Running = running
}

// Executor handles running scripts in the monorepo.
type Executor struct {
	// Config holds the application configuration.
	Config *config.Config

	// OutputWriter writes output to a specific script's buffer.
	OutputWriter ScriptOutputWriter

	// StateUpdater updates script running state.
	StateUpdater ScriptStateUpdater

	// ResultUpdater updates script final result (exit code).
	ResultUpdater ScriptResultUpdater

	// Processes tracks all running processes by key (package:script).
	Processes map[string]*Process

	// mu protects Processes map.
	mu sync.RWMutex
}

// NewExecutor creates a new Executor.
func NewExecutor(cfg *config.Config, writer ScriptOutputWriter, stateUpdater ScriptStateUpdater, resultUpdater ScriptResultUpdater) *Executor {
	return &Executor{
		Config:        cfg,
		OutputWriter:  writer,
		StateUpdater:  stateUpdater,
		ResultUpdater: resultUpdater,
		Processes:     make(map[string]*Process),
	}
}

// makeKey creates a unique key for package:script.
func (e *Executor) makeKey(packageName, scriptName string) string {
	return packageName + ":" + scriptName
}

// GetProcess returns a process by key.
func (e *Executor) GetProcess(packageName, scriptName string) *Process {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.Processes[e.makeKey(packageName, scriptName)]
}

// setProcess stores a process.
func (e *Executor) setProcess(packageName, scriptName string, p *Process) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if p == nil {
		delete(e.Processes, e.makeKey(packageName, scriptName))
	} else {
		e.Processes[e.makeKey(packageName, scriptName)] = p
	}
}

// HasRunningProcess returns true if any process is running.
func (e *Executor) HasRunningProcess() bool {
	e.mu.RLock()
	defer e.mu.RUnlock()
	for _, p := range e.Processes {
		if p.IsRunning() {
			return true
		}
	}
	return false
}

// IsScriptRunning returns true if a specific script is running.
func (e *Executor) IsScriptRunning(packageName, scriptName string) bool {
	proc := e.GetProcess(packageName, scriptName)
	return proc != nil && proc.IsRunning()
}

// RunScript executes a script in the given package directory.
// This runs in a goroutine and streams output to the UI.
// Multiple scripts can run concurrently - each has its own output buffer.
func (e *Executor) RunScript(scriptName, packagePath, packageName string) error {
	// Kill any existing process for THIS script (not all scripts)
	e.KillScript(packageName, scriptName)

	// Create a cancellable context
	ctx, cancel := context.WithCancel(context.Background())

	// Build the command
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.CommandContext(ctx, "cmd", "/c", e.Config.GetRunCommand(), scriptName)
	} else {
		cmd = exec.CommandContext(ctx, "sh", "-c", fmt.Sprintf("%s %s", e.Config.GetRunCommand(), scriptName))
	}

	cmd.Dir = packagePath
	cmd.Env = os.Environ()

	// Create pipes for stdout and stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		cancel()
		return fmt.Errorf("failed to create stdout pipe: %w", err)
	}

	stderr, err := cmd.StderrPipe()
	if err != nil {
		cancel()
		return fmt.Errorf("failed to create stderr pipe: %w", err)
	}

	// Create the process tracker
	proc := &Process{
		Cmd:         cmd,
		Cancel:      cancel,
		ScriptName:  scriptName,
		PackageName: packageName,
		StartTime:   time.Now(),
		Running:     true,
	}
	e.setProcess(packageName, scriptName, proc)

	// Update state to indicate script is running
	if e.StateUpdater != nil {
		e.StateUpdater(packageName, scriptName, true)
	}

	// Start the command
	if err := cmd.Start(); err != nil {
		proc.setRunning(false)
		if e.StateUpdater != nil {
			e.StateUpdater(packageName, scriptName, false)
		}
		cancel()
		return fmt.Errorf("failed to start command: %w", err)
	}

	// Write header to this script's output
	e.writeScriptOutput(packageName, scriptName, fmt.Sprintf("\n>> Running '%s' in %s...\n", scriptName, packageName))
	e.writeScriptOutput(packageName, scriptName, fmt.Sprintf("   Directory: %s\n", packagePath))
	e.writeScriptOutput(packageName, scriptName, "=============================================================\n")

	// Stream stdout and stderr in separate goroutines
	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		e.streamScriptOutput(packageName, scriptName, stdout)
	}()

	go func() {
		defer wg.Done()
		e.streamScriptOutput(packageName, scriptName, stderr)
	}()

	// Wait for command completion in a goroutine
	go func() {
		wg.Wait() // Wait for streams to finish
		err := cmd.Wait()

		proc.setRunning(false)
		if e.StateUpdater != nil {
			e.StateUpdater(packageName, scriptName, false)
		}
		duration := time.Since(proc.StartTime)

		// Determine exit code and whether it was killed
		exitCode := 0
		killed := false
		if err != nil {
			if ctx.Err() == context.Canceled {
				killed = true
				e.writeScriptOutput(packageName, scriptName, fmt.Sprintf("\n[!] Process killed after %s\n", duration.Round(time.Millisecond)))
			} else {
				// Try to get exit code from error
				if exitErr, ok := err.(*exec.ExitError); ok {
					exitCode = exitErr.ExitCode()
				} else {
					exitCode = 1 // Default to 1 for unknown errors
				}
				e.writeScriptOutput(packageName, scriptName, fmt.Sprintf("\n[X] Process failed after %s: %v\n", duration.Round(time.Millisecond), err))
			}
		} else {
			e.writeScriptOutput(packageName, scriptName, fmt.Sprintf("\n[OK] Completed in %s\n", duration.Round(time.Millisecond)))
		}
		e.writeScriptOutput(packageName, scriptName, "=============================================================\n")
		
		// Report final result
		if e.ResultUpdater != nil {
			e.ResultUpdater(packageName, scriptName, exitCode, killed)
		}
		
		// Clean up process from map
		e.setProcess(packageName, scriptName, nil)
	}()

	return nil
}

// RunInstall runs the install command in the given directory.
func (e *Executor) RunInstall(packagePath, packageName string) error {
	// Use "install" as the script name for install operations
	scriptName := "__install__"

	// Kill any existing install process
	e.KillScript(packageName, scriptName)

	ctx, cancel := context.WithCancel(context.Background())

	// Build the install command
	var cmd *exec.Cmd
	installCmd := e.Config.GetInstallCommand()
	if runtime.GOOS == "windows" {
		cmd = exec.CommandContext(ctx, "cmd", "/c", installCmd)
	} else {
		cmd = exec.CommandContext(ctx, "sh", "-c", installCmd)
	}

	cmd.Dir = packagePath
	cmd.Env = os.Environ()

	// Create pipes
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		cancel()
		return err
	}

	stderr, err := cmd.StderrPipe()
	if err != nil {
		cancel()
		return err
	}

	// Track the process
	proc := &Process{
		Cmd:         cmd,
		Cancel:      cancel,
		ScriptName:  scriptName,
		PackageName: packageName,
		StartTime:   time.Now(),
		Running:     true,
	}
	e.setProcess(packageName, scriptName, proc)

	if e.StateUpdater != nil {
		e.StateUpdater(packageName, scriptName, true)
	}

	// Start the command
	if err := cmd.Start(); err != nil {
		proc.setRunning(false)
		if e.StateUpdater != nil {
			e.StateUpdater(packageName, scriptName, false)
		}
		cancel()
		return err
	}

	// Write header to this script's output
	e.writeScriptOutput(packageName, scriptName, fmt.Sprintf("\n>> Installing dependencies in %s...\n", packageName))
	e.writeScriptOutput(packageName, scriptName, fmt.Sprintf("   Command: %s\n", installCmd))
	e.writeScriptOutput(packageName, scriptName, "=============================================================\n")

	// Stream output
	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		e.streamScriptOutput(packageName, scriptName, stdout)
	}()

	go func() {
		defer wg.Done()
		e.streamScriptOutput(packageName, scriptName, stderr)
	}()

	// Wait for completion
	go func() {
		wg.Wait()
		err := cmd.Wait()

		proc.setRunning(false)
		if e.StateUpdater != nil {
			e.StateUpdater(packageName, scriptName, false)
		}
		duration := time.Since(proc.StartTime)

		// Determine exit code and whether it was killed
		exitCode := 0
		killed := false
		if err != nil {
			if ctx.Err() == context.Canceled {
				killed = true
				e.writeScriptOutput(packageName, scriptName, fmt.Sprintf("\n[!] Install cancelled after %s\n", duration.Round(time.Millisecond)))
			} else {
				// Try to get exit code from error
				if exitErr, ok := err.(*exec.ExitError); ok {
					exitCode = exitErr.ExitCode()
				} else {
					exitCode = 1 // Default to 1 for unknown errors
				}
				e.writeScriptOutput(packageName, scriptName, fmt.Sprintf("\n[X] Install failed after %s: %v\n", duration.Round(time.Millisecond), err))
			}
		} else {
			e.writeScriptOutput(packageName, scriptName, fmt.Sprintf("\n[OK] Install completed in %s\n", duration.Round(time.Millisecond)))
		}
		e.writeScriptOutput(packageName, scriptName, "=============================================================\n")

		// Report final result
		if e.ResultUpdater != nil {
			e.ResultUpdater(packageName, scriptName, exitCode, killed)
		}

		// Clean up
		e.setProcess(packageName, scriptName, nil)
	}()

	return nil
}

// KillScript kills a specific script process.
func (e *Executor) KillScript(packageName, scriptName string) {
	proc := e.GetProcess(packageName, scriptName)
	if proc == nil || !proc.IsRunning() {
		return
	}

	// Cancel the context to signal termination
	proc.Cancel()

	// Give it a moment to clean up
	time.Sleep(100 * time.Millisecond)

	// Force kill if still running
	if proc.Cmd.Process != nil {
		proc.Cmd.Process.Kill()
	}

	proc.setRunning(false)
	if e.StateUpdater != nil {
		e.StateUpdater(packageName, scriptName, false)
	}
}

// KillCurrentProcess kills all running processes (for quit).
func (e *Executor) KillCurrentProcess() {
	e.mu.Lock()
	processes := make([]*Process, 0, len(e.Processes))
	for _, p := range e.Processes {
		processes = append(processes, p)
	}
	e.mu.Unlock()

	for _, proc := range processes {
		if proc != nil && proc.IsRunning() {
			proc.Cancel()
			time.Sleep(50 * time.Millisecond)
			if proc.Cmd.Process != nil {
				proc.Cmd.Process.Kill()
			}
			proc.setRunning(false)
		}
	}
}

// streamScriptOutput reads from a reader and writes to a specific script's output.
func (e *Executor) streamScriptOutput(packageName, scriptName string, r io.Reader) {
	scanner := bufio.NewScanner(r)
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, 1024*1024)

	for scanner.Scan() {
		e.writeScriptOutput(packageName, scriptName, scanner.Text()+"\n")
	}
}

// writeScriptOutput safely writes to a script's output buffer.
func (e *Executor) writeScriptOutput(packageName, scriptName, text string) {
	if e.OutputWriter != nil {
		e.OutputWriter(packageName, scriptName, text)
	}
}

// ClearScriptOutput clears output for a specific script.
func (e *Executor) ClearScriptOutput(packageName, scriptName string) {
	e.writeScriptOutput(packageName, scriptName, "\x00CLEAR\x00")
}
