package webpreview

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	NextConfigFiles  = []string{"next.config.ts", "next.config.mjs", "next.config.js"}
	ForceStaticFiles = []string{"sitemap", "robots", "manifest", "opengraph-image", "twitter-image", "icon"}
	TsExtensions     = []string{".ts", ".tsx", ".js", ".jsx"}
)

type FileBackup struct {
	Path     string
	Original string
}

type PrepareResult struct {
	Backups         []FileBackup
	ConfigInjected  bool
	MetadataPatched []string
}

func containsString(slice []string, val string) bool {
	for _, item := range slice {
		if item == val {
			return true
		}
	}
	return false
}

func PrepareNextStaticExport(cwd string) (*PrepareResult, error) {
	backups := []FileBackup{}
	configInjected := false

	// 1. Inject static export config
	for _, name := range NextConfigFiles {
		configPath := filepath.Join(cwd, name)
		if !fileExists(configPath) {
			continue
		}

		originalBytes, err := os.ReadFile(configPath)
		if err != nil {
			return nil, err
		}
		original := string(originalBytes)
		modified := original

		outputRegex := regexp.MustCompile(`output\s*:\s*["']export["']`)
		if !outputRegex.MatchString(modified) {
			anyOutputRegex := regexp.MustCompile(`output\s*:\s*["'][^"']*["']`)
			if anyOutputRegex.MatchString(modified) {
				modified = anyOutputRegex.ReplaceAllString(modified, `output: "export"`)
			} else {
				exportRegex := regexp.MustCompile(`((?:export\s+default|module\.exports\s*=|=)\s*\{)`)
				modified = exportRegex.ReplaceAllString(modified, `$1`+"\n  output: \"export\",")
			}
		}

		unoptimizedRegex := regexp.MustCompile(`unoptimized\s*:\s*true`)
		if !unoptimizedRegex.MatchString(modified) {
			imagesRegex := regexp.MustCompile(`(images\s*:\s*\{)`)
			if imagesRegex.MatchString(modified) {
				modified = imagesRegex.ReplaceAllString(modified, `$1 unoptimized: true,`)
			} else {
				exportRegex := regexp.MustCompile(`((?:export\s+default|module\.exports\s*=|=)\s*\{)`)
				modified = exportRegex.ReplaceAllString(modified, `$1`+"\n  images: { unoptimized: true },")
			}
		}

		if modified != original {
			backups = append(backups, FileBackup{Path: configPath, Original: original})
			if err := os.WriteFile(configPath, []byte(modified), 0644); err != nil {
				return nil, err
			}
			configInjected = true
		}
		break
	}

	// 2. Patch metadata files in /app
	metadataPatched := []string{}
	appDir := filepath.Join(cwd, "app")

	if fileExists(appDir) {
		err := filepath.WalkDir(appDir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil // ignore errors
			}
			if d.IsDir() {
				return nil
			}

			name := filepath.Base(path)
			ext := filepath.Ext(name)
			nameWithoutExt := strings.TrimSuffix(name, ext)

			if !containsString(TsExtensions, ext) {
				return nil
			}
			if !containsString(ForceStaticFiles, nameWithoutExt) {
				return nil
			}

			originalBytes, err := os.ReadFile(path)
			if err != nil {
				return nil
			}
			original := string(originalBytes)

			if regexp.MustCompile(`export\s+const\s+dynamic\b`).MatchString(original) {
				return nil
			}

			modified := "export const dynamic = \"force-static\";\n" + original
			backups = append(backups, FileBackup{Path: path, Original: original})
			
			if err := os.WriteFile(path, []byte(modified), 0644); err != nil {
				return nil
			}
			metadataPatched = append(metadataPatched, name)

			return nil
		})
		if err != nil {
			return nil, err
		}
	}

	return &PrepareResult{
		Backups:         backups,
		ConfigInjected:  configInjected,
		MetadataPatched: metadataPatched,
	}, nil
}

func RestoreAll(backups []FileBackup) error {
	for _, backup := range backups {
		if err := os.WriteFile(backup.Path, []byte(backup.Original), 0644); err != nil {
			return err
		}
	}
	return nil
}
