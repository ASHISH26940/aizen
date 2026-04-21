package cmd

import (
	"aizen/internal/codegraph/export"
	"aizen/internal/codegraph/graph"
	"aizen/internal/codegraph/scanner"
	"aizen/internal/config"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

var (
	codeExportRepoPath string
	codeExportOutPath  string
)

var codeExportCmd = &cobra.Command{
	Use:   "code-export [repo-path]",
	Short: "Export a codebase graph to markdown notes",
	Args:  cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		repoPath := strings.TrimSpace(codeExportRepoPath)
		if len(args) > 0 {
			repoPath = strings.TrimSpace(args[0])
		}
		if repoPath == "" {
			repoPath = "."
		}

		absRepoPath, err := filepath.Abs(repoPath)
		if err != nil {
			fmt.Printf("Failed to resolve repo path: %v\n", err)
			return
		}

		info, err := os.Stat(absRepoPath)
		if err != nil {
			fmt.Printf("Failed to access repo path: %v\n", err)
			return
		}
		if !info.IsDir() {
			fmt.Printf("Repo path must be a directory: %s\n", absRepoPath)
			return
		}

		basePath := strings.TrimSpace(codeExportOutPath)
		if basePath == "" {
			repoName := filepath.Base(absRepoPath)
			basePath = filepath.Join(config.App.VaultPath, "codegraph", repoName)
		}

		basePath, err = filepath.Abs(basePath)
		if err != nil {
			fmt.Printf("Failed to resolve output path: %v\n", err)
			return
		}

		if err := os.MkdirAll(filepath.Join(basePath, "files"), os.ModePerm); err != nil {
			fmt.Printf("Failed to create output directory: %v\n", err)
			return
		}

		files, err := scanner.Scan(absRepoPath)
		if err != nil {
			fmt.Printf("Failed to scan repo: %v\n", err)
			return
		}

		g, err := graph.Build(absRepoPath, files)
		if err != nil {
			fmt.Printf("Failed to build graph: %v\n", err)
			return
		}

		export.Markdown(g, basePath)
		export.SolarSystem(g, basePath)

		fmt.Printf("Codegraph exported for %s to %s\n", absRepoPath, basePath)
	},
}

func init() {
	codeExportCmd.Flags().StringVar(&codeExportRepoPath, "repo", "", "Path to the codebase to scan")
	codeExportCmd.Flags().StringVar(&codeExportOutPath, "out", "", "Directory where markdown notes should be written")
	rootCmd.AddCommand(codeExportCmd)
}
