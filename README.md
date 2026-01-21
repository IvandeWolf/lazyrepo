# LazyRepo - Monorepo TUI Manager

A terminal-based user interface (TUI) for managing TypeScript/JavaScript monorepos, inspired by the "Lazy" suite of tools (lazygit, lazydocker).

## Features

- 🔍 **Automatic Monorepo Detection**: Recognizes pnpm, npm, and yarn workspaces
- 📦 **Package Navigation**: Browse all packages in your monorepo
- 📜 **Script Management**: View and execute scripts from any package
- 🌐 **Global Scripts**: Quick access to root-level scripts
- 📚 **Dependency View**: See dependencies for selected packages
- 🖥️ **Real-time Output**: Stream stdout/stderr in the output panel
- ⌨️ **Keyboard-driven**: Full keyboard navigation

## Installation

```bash
go install github.com/lazyrepo/lazyrepo@latest
```

Or build from source:

```bash
git clone https://github.com/lazyrepo/lazyrepo
cd lazyrepo
go build -o lazyrepo ./cmd/lazyrepo
```

## Usage

Navigate to your monorepo root and run:

```bash
lazyrepo
```

## Keybindings

| Key                    | Action                |
| ---------------------- | --------------------- |
| `Tab` / `Shift+Tab`    | Switch between panels |
| `↑` / `↓` or `j` / `k` | Navigate up/down      |
| `Enter`                | Run selected script   |
| `i`                    | Install dependencies  |
| `r`                    | Refresh packages      |
| `q` / `Ctrl+C`         | Quit                  |
| `Ctrl+K`               | Kill running process  |
| `?`                    | Toggle help           |

## Project Structure

```
lazyrepo/
├── cmd/
│   └── lazyrepo/
│       └── main.go          # Entry point
├── internal/
│   ├── app/
│   │   └── app.go           # Application orchestration
│   ├── config/
│   │   └── config.go        # Configuration management
│   ├── monorepo/
│   │   ├── detector.go      # Monorepo detection logic
│   │   ├── package.go       # Package types and parsing
│   │   └── workspace.go     # Workspace management
│   ├── runner/
│   │   └── executor.go      # Script execution
│   └── ui/
│       ├── keybindings.go   # Keyboard shortcuts
│       ├── layout.go        # Panel layout definitions
│       ├── state.go         # UI state management
│       └── views.go         # View rendering
├── go.mod
├── go.sum
└── README.md
```

## Supported Package Managers

- **pnpm** (default): Detects `pnpm-workspace.yaml`
- **npm**: Detects `package.json` with `workspaces` field
- **yarn**: Detects `package.json` with `workspaces` field

## Architecture

LazyRepo follows a clean architecture with separation of concerns:

1. **UI Layer** (`internal/ui`): Handles all gocui-related rendering and input
2. **Business Layer** (`internal/monorepo`, `internal/runner`): Contains core logic
3. **Application Layer** (`internal/app`): Orchestrates between UI and business logic

The application uses a central `State` struct that maintains:

- Current focus panel
- Selected package index
- Selected script index
- Running processes
- Output buffer

## License

MIT
