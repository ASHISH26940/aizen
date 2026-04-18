package export

import (
	"aizen/internal/codegraph/graph"
	"aizen/internal/codegraph/ollama"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

func Markdown(g *graph.Graph, basePath string) {

	os.MkdirAll(filepath.Join(basePath, "files"), os.ModePerm)

	indexPath := filepath.Join(basePath, "index.md")
	indexFile, _ := os.Create(indexPath)
	defer indexFile.Close()

	indexFile.WriteString("# Codegraph Index\n\n")

	var wg sync.WaitGroup
	sem := make(chan struct{}, 4) // limit concurrency

	for _, node := range g.Nodes {
		wg.Add(1)

		go func(node graph.Node) {
			defer wg.Done()

			sem <- struct{}{}
			defer func() { <-sem }()

			name := filepath.Base(node.Name)
			fileName := name + ".md"
			nodePath := filepath.Join(basePath, "files", fileName)

			// read code
			codeBytes, err := os.ReadFile(node.ID)
			code := ""
			if err == nil {
				code = truncate(string(codeBytes))
			}

			// generate summary
			summary := "Summary unavailable"
			if code != "" {
				prompt := buildSummaryPrompt(name, code)
				resp, err := ollama.Generate(prompt)
				if err == nil {
					summary = resp
				}
			}

			// write markdown
			f, err := os.Create(nodePath)
			if err != nil {
				return
			}

			f.WriteString(fmt.Sprintf("# %s\n\n", name))

			f.WriteString("## Summary\n\n")
			f.WriteString(summary + "\n\n")

			f.WriteString("## Imports\n\n")

			for _, edge := range g.Edges {
				if edge.From == node.ID {
					link := filepath.Base(edge.To) + ".md"
					f.WriteString(fmt.Sprintf("- [[%s]]\n", link))
				}
			}

			f.Close()

			// write to index
			indexFile.WriteString(fmt.Sprintf("- [[files/%s]]\n", fileName))

		}(node)
	}

	wg.Wait()
}

func buildSummaryPrompt(filename, code string) string {
	return `
You are analyzing a Go file: ` + filename + `

Return structured summary:

Purpose:
- What this file does

Key Responsibilities:
- Main responsibilities

Important Functions:
- Function names with short description

Constraints:
- Max 120 words
- No syntax explanation
- No fluff

Code:
` + code
}

func truncate(code string) string {
	if len(code) > 3000 {
		return code[:3000]
	}
	return code
}