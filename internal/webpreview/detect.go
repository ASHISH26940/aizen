package webpreview

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

type FrameworkInfo struct {
	Name      string
	OutputDir string
}

type PackageManager string

const (
	BunPM  PackageManager = "bun"
	PnpmPM PackageManager = "pnpm"
	YarnPM PackageManager = "yarn"
	NpmPM  PackageManager = "npm"
)

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func DetectFramework(cwd string) (*FrameworkInfo, error) {
	// Vite
	if fileExists(filepath.Join(cwd, "vite.config.ts")) ||
		fileExists(filepath.Join(cwd, "vite.config.js")) ||
		fileExists(filepath.Join(cwd, "vite.config.mjs")) {
		return &FrameworkInfo{Name: "Vite", OutputDir: "dist"}, nil
	}

	// Next.js
	if fileExists(filepath.Join(cwd, "next.config.js")) ||
		fileExists(filepath.Join(cwd, "next.config.ts")) ||
		fileExists(filepath.Join(cwd, "next.config.mjs")) {
		return &FrameworkInfo{Name: "Next.js", OutputDir: "out"}, nil
	}

	// Astro
	if fileExists(filepath.Join(cwd, "astro.config.mjs")) ||
		fileExists(filepath.Join(cwd, "astro.config.ts")) {
		return &FrameworkInfo{Name: "Astro", OutputDir: "dist"}, nil
	}

	// CRA & Custom Build Scripts
	pkgPath := filepath.Join(cwd, "package.json")
	if fileExists(pkgPath) {
		data, err := os.ReadFile(pkgPath)
		if err == nil {
			var pkg map[string]interface{}
			if err := json.Unmarshal(data, &pkg); err == nil {
				deps, _ := pkg["dependencies"].(map[string]interface{})
				devDeps, _ := pkg["devDependencies"].(map[string]interface{})

				if (deps != nil && deps["react-scripts"] != nil) || (devDeps != nil && devDeps["react-scripts"] != nil) {
					return &FrameworkInfo{Name: "Create React App", OutputDir: "build"}, nil
				}

				scripts, _ := pkg["scripts"].(map[string]interface{})
				if scripts != nil && scripts["build"] != nil {
					return &FrameworkInfo{Name: "unknown", OutputDir: "dist"}, nil
				}
			}
		}
	}

	// Pre-built static directories
	if fileExists(filepath.Join(cwd, "dist")) {
		return &FrameworkInfo{Name: "static", OutputDir: "dist"}, nil
	}
	if fileExists(filepath.Join(cwd, "build")) {
		return &FrameworkInfo{Name: "static", OutputDir: "build"}, nil
	}
	if fileExists(filepath.Join(cwd, "out")) {
		return &FrameworkInfo{Name: "static", OutputDir: "out"}, nil
	}

	return nil, errors.New("Could not detect framework. Use --dir to specify output directory.")
}

func DetectPackageManager(cwd string) PackageManager {
	if fileExists(filepath.Join(cwd, "bun.lockb")) || fileExists(filepath.Join(cwd, "bun.lock")) {
		return BunPM
	}
	if fileExists(filepath.Join(cwd, "pnpm-lock.yaml")) {
		return PnpmPM
	}
	if fileExists(filepath.Join(cwd, "yarn.lock")) {
		return YarnPM
	}
	return NpmPM
}
