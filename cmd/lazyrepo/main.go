// LazyRepo - A TUI for managing TypeScript/JavaScript monorepos.
//
// LazyRepo provides an interactive terminal interface for navigating packages,
// viewing scripts, and executing commands in a monorepo environment.
package main

import (
	"fmt"
	"os"

	"github.com/lazyrepo/lazyrepo/internal/app"
)

// Version information (set via ldflags during build)
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

func main() {
	// Check for version flag
	if len(os.Args) > 1 && (os.Args[1] == "-v" || os.Args[1] == "--version") {
		fmt.Printf("LazyRepo %s (%s) built on %s\n", version, commit, date)
		os.Exit(0)
	}

	// Check for help flag
	if len(os.Args) > 1 && (os.Args[1] == "-h" || os.Args[1] == "--help") {
		printHelp()
		os.Exit(0)
	}

	// Determine root directory
	rootDir := "."
	if len(os.Args) > 1 {
		rootDir = os.Args[1]
	}

	// Check if directory exists
	if _, err := os.Stat(rootDir); os.IsNotExist(err) {
		fmt.Fprintf(os.Stderr, "Error: directory '%s' does not exist\n", rootDir)
		os.Exit(1)
	}

	// Create and run the application
	application, err := app.New(rootDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error initializing LazyRepo: %v\n", err)
		os.Exit(1)
	}

	if err := application.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running LazyRepo: %v\n", err)
		os.Exit(1)
	}
}

func printHelp() {
	help := `LazyRepo - Interactive Monorepo Manager

USAGE:
    lazyrepo [OPTIONS] [DIRECTORY]

ARGUMENTS:
    DIRECTORY    Path to the monorepo root (default: current directory)

OPTIONS:
    -h, --help       Show this help message
    -v, --version    Show version information

KEYBINDINGS:
    Tab / Shift+Tab    Switch between panels
    ↑/↓ or j/k         Navigate up/down
    1-5                Jump to panel 1-5
    Enter              Run selected script
    i                  Install dependencies
    r                  Refresh packages
    c                  Clear output
    Ctrl+K             Kill running process
    ?                  Toggle help
    q / Ctrl+C         Quit

SUPPORTED PACKAGE MANAGERS:
    - pnpm (detects pnpm-workspace.yaml)
    - npm (detects workspaces in package.json)
    - yarn (detects workspaces in package.json + yarn.lock)

EXAMPLES:
    lazyrepo                    # Run in current directory
    lazyrepo ./my-monorepo      # Run in specific directory

For more information, visit: https://github.com/lazyrepo/lazyrepo
`
	fmt.Print(help)
}
