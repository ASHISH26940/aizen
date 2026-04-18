package cmd

import (
	"aizen/internal/codegraph/export"
	"aizen/internal/codegraph/graph"
	"aizen/internal/codegraph/scanner"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

var codeExportCmd = &cobra.Command{
	Use:   "code-export",
	Short: "Export codegraph to markdown memory",
	Run: func(cmd *cobra.Command, args []string) {

		basePath := "/home/lockhead/Documents/memory-store/aizen/memory/codegraph"

		os.MkdirAll(filepath.Join(basePath, "files"), os.ModePerm)

		wd, _ := os.Getwd()
		files, _ := scanner.Scan(wd)
		g, _ := graph.Build(files)

		export.Markdown(g,basePath)

		fmt.Println("Codegraph exported to memory.")
	},
}


func exportGraphToMarkdown(g *graph.Graph, basePath string) {

	// 1. Create index.md
	indexPath := filepath.Join(basePath, "index.md")
	indexFile, _ := os.Create(indexPath)
	defer indexFile.Close()

	indexFile.WriteString("# Codegraph Index\n\n")

	// 2. Create file nodes
	for _, node := range g.Nodes {

		name := filepath.Base(node.Name)
		fileName := name + ".md"

		nodePath := filepath.Join(basePath, "files", fileName)
		f, _ := os.Create(nodePath)

		defer f.Close()

		f.WriteString(fmt.Sprintf("# %s\n\n", name))
		f.WriteString("## Imports\n\n")

		// find edges
		for _, edge := range g.Edges {
			if edge.From == node.ID {
				link := filepath.Base(edge.To) + ".md"
				f.WriteString(fmt.Sprintf("- [[%s]]\n", link))
			}
		}

		// write link in index
		indexFile.WriteString(fmt.Sprintf("- [[files/%s]]\n", fileName))
	}
}


func init(){
	rootCmd.AddCommand(codeExportCmd)
}