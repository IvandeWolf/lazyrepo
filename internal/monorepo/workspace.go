// Package monorepo provides workspace detection and management.
package monorepo

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"

	"github.com/lazyrepo/lazyrepo/internal/config"
	"gopkg.in/yaml.v3"
)

// Workspace represents a monorepo workspace.
type Workspace struct {
	// RootPath is the absolute path to the monorepo root.
	RootPath string

	// RootPackage is the root package.json.
	RootPackage *Package

	// Packages contains all discovered packages.
	Packages []*Package

	// PackageManager is the detected package manager.
	PackageManager config.PackageManager
}

// PnpmWorkspace represents the structure of pnpm-workspace.yaml.
type PnpmWorkspace struct {
	Packages []string `yaml:"packages"`
}

// NewWorkspace creates a new Workspace from the given root path.
func NewWorkspace(rootPath string) (*Workspace, error) {
	absPath, err := filepath.Abs(rootPath)
	if err != nil {
		return nil, err
	}

	ws := &Workspace{
		RootPath: absPath,
		Packages: make([]*Package, 0),
	}

	// Detect package manager and load packages
	if err := ws.detect(); err != nil {
		return nil, err
	}

	return ws, nil
}

// detect determines the package manager and loads all packages.
func (ws *Workspace) detect() error {
	// Try to detect package manager by checking for specific files
	if ws.detectPnpm() {
		ws.PackageManager = config.PackageManagerPnpm
	} else if ws.detectYarnOrNpm() {
		// Default to npm for workspaces defined in package.json
		// Could be enhanced to check for yarn.lock vs package-lock.json
		if _, err := os.Stat(filepath.Join(ws.RootPath, "yarn.lock")); err == nil {
			ws.PackageManager = config.PackageManagerYarn
		} else {
			ws.PackageManager = config.PackageManagerNpm
		}
	} else {
		// No workspace config found, treat as single package
		ws.PackageManager = config.PackageManagerPnpm
		return ws.loadSinglePackage()
	}

	return nil
}

// detectPnpm checks for pnpm-workspace.yaml and loads packages.
func (ws *Workspace) detectPnpm() bool {
	workspaceFile := filepath.Join(ws.RootPath, "pnpm-workspace.yaml")
	data, err := os.ReadFile(workspaceFile)
	if err != nil {
		return false
	}

	var pnpmWs PnpmWorkspace
	if err := yaml.Unmarshal(data, &pnpmWs); err != nil {
		return false
	}

	// Load root package first
	if err := ws.loadRootPackage(); err != nil {
		return false
	}

	// Load packages from patterns
	for _, pattern := range pnpmWs.Packages {
		if err := ws.loadPackagesFromPattern(pattern); err != nil {
			continue
		}
	}

	return true
}

// detectYarnOrNpm checks for workspaces in package.json.
func (ws *Workspace) detectYarnOrNpm() bool {
	pkgFile := filepath.Join(ws.RootPath, "package.json")
	data, err := os.ReadFile(pkgFile)
	if err != nil {
		return false
	}

	var pkg PackageJSON
	if err := json.Unmarshal(data, &pkg); err != nil {
		return false
	}

	patterns := pkg.GetWorkspacePatterns()
	if patterns == nil {
		return false
	}

	// Load root package
	if err := ws.loadRootPackage(); err != nil {
		return false
	}

	// Load packages from patterns
	for _, pattern := range patterns {
		if err := ws.loadPackagesFromPattern(pattern); err != nil {
			continue
		}
	}

	return true
}

// loadRootPackage loads the root package.json.
func (ws *Workspace) loadRootPackage() error {
	pkgPath := filepath.Join(ws.RootPath, "package.json")
	pkg, err := ParsePackageJSON(pkgPath)
	if err != nil {
		return err
	}

	pkg.IsRoot = true
	pkg.Path = "."
	pkg.AbsPath = ws.RootPath
	ws.RootPackage = pkg
	return nil
}

// loadSinglePackage loads just the root package when no workspace is detected.
func (ws *Workspace) loadSinglePackage() error {
	if err := ws.loadRootPackage(); err != nil {
		return err
	}
	ws.Packages = append(ws.Packages, ws.RootPackage)
	return nil
}

// loadPackagesFromPattern loads packages matching the given glob pattern.
func (ws *Workspace) loadPackagesFromPattern(pattern string) error {
	// Handle glob patterns like "packages/*" or "apps/**"
	fullPattern := filepath.Join(ws.RootPath, pattern)

	// Convert to proper glob
	matches, err := filepath.Glob(fullPattern)
	if err != nil {
		return err
	}

	for _, match := range matches {
		pkgPath := filepath.Join(match, "package.json")
		if _, err := os.Stat(pkgPath); err != nil {
			continue
		}

		pkg, err := ParsePackageJSON(pkgPath)
		if err != nil {
			continue
		}

		// Set relative path
		relPath, _ := filepath.Rel(ws.RootPath, match)
		pkg.Path = relPath
		pkg.AbsPath = match

		ws.Packages = append(ws.Packages, pkg)
	}

	// Sort packages by name
	sort.Slice(ws.Packages, func(i, j int) bool {
		return ws.Packages[i].Name < ws.Packages[j].Name
	})

	return nil
}

// GetPackageByName returns a package by its name.
func (ws *Workspace) GetPackageByName(name string) *Package {
	for _, pkg := range ws.Packages {
		if pkg.Name == name {
			return pkg
		}
	}
	return nil
}

// GetPackageNames returns a sorted list of all package names.
func (ws *Workspace) GetPackageNames() []string {
	names := make([]string, 0, len(ws.Packages))
	for _, pkg := range ws.Packages {
		names = append(names, pkg.Name)
	}
	sort.Strings(names)
	return names
}

// Refresh reloads all packages from disk.
func (ws *Workspace) Refresh() error {
	ws.Packages = make([]*Package, 0)
	ws.RootPackage = nil
	return ws.detect()
}
