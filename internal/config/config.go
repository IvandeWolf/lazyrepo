// Package config provides configuration management for LazyRepo.
package config

// PackageManager represents the type of package manager in use.
type PackageManager string

const (
	// PackageManagerPnpm represents pnpm package manager.
	PackageManagerPnpm PackageManager = "pnpm"
	// PackageManagerNpm represents npm package manager.
	PackageManagerNpm PackageManager = "npm"
	// PackageManagerYarn represents yarn package manager.
	PackageManagerYarn PackageManager = "yarn"
)

// Config holds the application configuration.
type Config struct {
	// RootDir is the root directory of the monorepo.
	RootDir string

	// PackageManager is the detected or configured package manager.
	PackageManager PackageManager

	// Colors configuration for the UI.
	Colors ColorConfig
}

// ColorConfig holds color settings for the UI.
type ColorConfig struct {
	HighlightFg string
	HighlightBg string
	ActiveBg    string
}

// DefaultConfig returns a new Config with default values.
func DefaultConfig() *Config {
	return &Config{
		PackageManager: PackageManagerPnpm,
		Colors: ColorConfig{
			HighlightFg: "black",
			HighlightBg: "cyan",
			ActiveBg:    "green",
		},
	}
}

// GetInstallCommand returns the install command for the configured package manager.
func (c *Config) GetInstallCommand() string {
	switch c.PackageManager {
	case PackageManagerPnpm:
		return "pnpm install"
	case PackageManagerNpm:
		return "npm install"
	case PackageManagerYarn:
		return "yarn install"
	default:
		return "pnpm install"
	}
}

// GetRunCommand returns the run command prefix for the configured package manager.
func (c *Config) GetRunCommand() string {
	switch c.PackageManager {
	case PackageManagerPnpm:
		return "pnpm run"
	case PackageManagerNpm:
		return "npm run"
	case PackageManagerYarn:
		return "yarn"
	default:
		return "pnpm run"
	}
}

// GetFilterFlag returns the filter flag for running scripts in specific packages.
func (c *Config) GetFilterFlag(packageName string) string {
	switch c.PackageManager {
	case PackageManagerPnpm:
		return "--filter=" + packageName
	case PackageManagerNpm:
		return "--workspace=" + packageName
	case PackageManagerYarn:
		return "workspace " + packageName
	default:
		return "--filter=" + packageName
	}
}
