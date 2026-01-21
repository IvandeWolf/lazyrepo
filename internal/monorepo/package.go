// Package monorepo provides types and utilities for working with monorepo packages.
package monorepo

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
)

// Package represents a package in the monorepo.
type Package struct {
	// Name is the package name from package.json.
	Name string `json:"name"`

	// Version is the package version.
	Version string `json:"version"`

	// Path is the relative path from the monorepo root.
	Path string `json:"-"`

	// AbsPath is the absolute path to the package.
	AbsPath string `json:"-"`

	// Scripts contains the scripts defined in package.json.
	Scripts map[string]string `json:"scripts"`

	// Dependencies contains production dependencies.
	Dependencies map[string]string `json:"dependencies"`

	// DevDependencies contains development dependencies.
	DevDependencies map[string]string `json:"devDependencies"`

	// PeerDependencies contains peer dependencies.
	PeerDependencies map[string]string `json:"peerDependencies"`

	// IsRoot indicates if this is the root package.
	IsRoot bool `json:"-"`
}

// PackageJSON represents the structure of a package.json file.
type PackageJSON struct {
	Name             string            `json:"name"`
	Version          string            `json:"version"`
	Scripts          map[string]string `json:"scripts"`
	Dependencies     map[string]string `json:"dependencies"`
	DevDependencies  map[string]string `json:"devDependencies"`
	PeerDependencies map[string]string `json:"peerDependencies"`
	Workspaces       interface{}       `json:"workspaces"` // Can be []string or {packages: []string}
}

// GetScriptNames returns a sorted list of script names.
func (p *Package) GetScriptNames() []string {
	names := make([]string, 0, len(p.Scripts))
	for name := range p.Scripts {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// GetAllDependencies returns all dependencies combined.
func (p *Package) GetAllDependencies() map[string]string {
	all := make(map[string]string)
	for k, v := range p.Dependencies {
		all[k] = v
	}
	for k, v := range p.DevDependencies {
		all[k] = v + " (dev)"
	}
	for k, v := range p.PeerDependencies {
		all[k] = v + " (peer)"
	}
	return all
}

// GetDependencyList returns a sorted list of dependency strings.
func (p *Package) GetDependencyList() []string {
	deps := p.GetAllDependencies()
	list := make([]string, 0, len(deps))
	for name, version := range deps {
		list = append(list, name+"@"+version)
	}
	sort.Strings(list)
	return list
}

// ParsePackageJSON parses a package.json file and returns a Package.
func ParsePackageJSON(path string) (*Package, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var pkg PackageJSON
	if err := json.Unmarshal(data, &pkg); err != nil {
		return nil, err
	}

	absPath, _ := filepath.Abs(filepath.Dir(path))
	relPath, _ := filepath.Rel(filepath.Dir(path), absPath)

	return &Package{
		Name:             pkg.Name,
		Version:          pkg.Version,
		Path:             relPath,
		AbsPath:          absPath,
		Scripts:          pkg.Scripts,
		Dependencies:     pkg.Dependencies,
		DevDependencies:  pkg.DevDependencies,
		PeerDependencies: pkg.PeerDependencies,
	}, nil
}

// GetWorkspacePatterns extracts workspace patterns from a PackageJSON.
func (pj *PackageJSON) GetWorkspacePatterns() []string {
	if pj.Workspaces == nil {
		return nil
	}

	// Handle array format: "workspaces": ["packages/*"]
	if arr, ok := pj.Workspaces.([]interface{}); ok {
		patterns := make([]string, 0, len(arr))
		for _, item := range arr {
			if s, ok := item.(string); ok {
				patterns = append(patterns, s)
			}
		}
		return patterns
	}

	// Handle object format: "workspaces": {"packages": ["packages/*"]}
	if obj, ok := pj.Workspaces.(map[string]interface{}); ok {
		if packages, ok := obj["packages"].([]interface{}); ok {
			patterns := make([]string, 0, len(packages))
			for _, item := range packages {
				if s, ok := item.(string); ok {
					patterns = append(patterns, s)
				}
			}
			return patterns
		}
	}

	return nil
}
