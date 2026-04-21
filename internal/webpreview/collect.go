package webpreview

import (
	"encoding/base64"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type FileMap map[string]string

type CollectResult struct {
	Files     FileMap
	TotalSize int
}

func CollectFiles(dirPath string) (*CollectResult, error) {
	info, err := os.Stat(dirPath)
	if err != nil || !info.IsDir() {
		return nil, fmt.Errorf("Output directory %q not found. Did the build succeed?", dirPath)
	}

	files := make(FileMap)
	totalSize := 0

	err = filepath.WalkDir(dirPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		encoded := base64.StdEncoding.EncodeToString(data)
		
		relPath, err := filepath.Rel(dirPath, path)
		if err != nil {
			return err
		}

		// Normalize to forward slashes for API
		normalizedPath := strings.ReplaceAll(relPath, "\\", "/")
		files[normalizedPath] = encoded

		// Approximate size calculation similar to TS logic
		totalSize += ((len(encoded) * 3) / 4)
		return nil
	})

	if err != nil {
		return nil, err
	}

	if totalSize > MAX_UPLOAD_SIZE {
		return nil, errors.New("Build output is too large (max 50MB).")
	}

	return &CollectResult{
		Files:     files,
		TotalSize: totalSize,
	}, nil
}
