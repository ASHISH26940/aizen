package deploy

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type GoEntrypoint struct {
	Dir string
}

func DetectGoEntrypoints(root string) ([]GoEntrypoint, error) {
	root = strings.TrimSpace(root)
	if root == "" {
		return nil, fmt.Errorf("project directory cannot be empty")
	}

	info, err := os.Stat(root)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("project path must be a directory")
	}

	seen := map[string]bool{}
	entrypoints := []GoEntrypoint{}

	err = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			name := d.Name()
			if name == ".git" || name == "vendor" || name == "node_modules" {
				return filepath.SkipDir
			}
			return nil
		}

		if d.Name() != "main.go" {
			return nil
		}

		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		body := string(content)
		if !strings.Contains(body, "package main") || !strings.Contains(body, "func main(") {
			return nil
		}

		dir := filepath.Dir(path)
		if seen[dir] {
			return nil
		}
		seen[dir] = true
		entrypoints = append(entrypoints, GoEntrypoint{Dir: dir})
		return nil
	})
	if err != nil {
		return nil, err
	}

	return entrypoints, nil
}

func BuildGoDropBundle(projectDir, entrypointDir, appName string) (string, error) {
	tempDir, err := os.MkdirTemp("", "aizen-dokploy-drop-*")
	if err != nil {
		return "", err
	}

	binaryName := "app"
	binaryPath := filepath.Join(tempDir, binaryName)
	buildCmd := exec.Command("go", "build", "-trimpath", "-buildvcs=false", "-ldflags=-s -w", "-o", binaryPath, ".")
	buildCmd.Dir = entrypointDir
	buildCmd.Env = append(os.Environ(),
		"CGO_ENABLED=0",
		"GOOS=linux",
		"GOARCH=amd64",
	)
	output, err := buildCmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("go build failed: %s", strings.TrimSpace(string(output)))
	}

	dockerfilePath := filepath.Join(tempDir, "Dockerfile")
	dockerfile := strings.Join([]string{
		"FROM alpine:3.20",
		"RUN apk add --no-cache ca-certificates",
		"WORKDIR /app",
		"COPY " + binaryName + " /app/" + appName,
		"RUN chmod +x /app/" + appName,
		"ENV PORT=8080",
		"EXPOSE 8080",
		`CMD ["/app/` + appName + `"]`,
		"",
	}, "\n")
	if err := os.WriteFile(dockerfilePath, []byte(dockerfile), 0644); err != nil {
		return "", err
	}

	zipPath := filepath.Join(tempDir, appName+".zip")
	if err := zipFiles(zipPath, map[string]string{
		"Dockerfile": dockerfilePath,
		binaryName:   binaryPath,
	}); err != nil {
		return "", err
	}

	_ = projectDir

	return zipPath, nil
}

func zipFiles(zipPath string, files map[string]string) error {
	out, err := os.Create(zipPath)
	if err != nil {
		return err
	}
	defer out.Close()

	writer := zip.NewWriter(out)

	for name, src := range files {
		if err := addFileToZip(writer, name, src); err != nil {
			_ = writer.Close()
			return err
		}
	}

	return writer.Close()
}

func addFileToZip(writer *zip.Writer, name, src string) error {
	file, err := os.Open(src)
	if err != nil {
		return err
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return err
	}

	header, err := zip.FileInfoHeader(info)
	if err != nil {
		return err
	}
	header.Name = name
	header.Method = zip.Deflate

	entry, err := writer.CreateHeader(header)
	if err != nil {
		return err
	}

	_, err = io.Copy(entry, file)
	return err
}
