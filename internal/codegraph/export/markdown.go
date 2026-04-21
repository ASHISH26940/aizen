package export

import (
	"aizen/internal/codegraph/graph"
	"aizen/internal/codegraph/ollama"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

func Markdown(g *graph.Graph, basePath string) {
	_ = os.MkdirAll(filepath.Join(basePath, "files"), os.ModePerm)

	moduleSummaries := buildModuleSummaries(g)
	indexPath := filepath.Join(basePath, "index.md")
	indexFile, err := os.Create(indexPath)
	if err != nil {
		return
	}
	defer indexFile.Close()

	_, _ = indexFile.WriteString("# Codegraph Index\n\n")
	_, _ = indexFile.WriteString("- Visual map: [solar_system.html](solar_system.html)\n\n")
	_, _ = indexFile.WriteString("## Modules\n\n")

	moduleNames := sortedModuleNames(moduleSummaries)
	for _, name := range moduleNames {
		summary := moduleSummaries[name]
		_, _ = indexFile.WriteString(fmt.Sprintf("### %s\n\n", name))
		_, _ = indexFile.WriteString(fmt.Sprintf("- Files: %d\n", len(summary.Files)))
		if len(summary.InternalDeps) > 0 {
			_, _ = indexFile.WriteString(fmt.Sprintf("- Internal connections: %s\n", strings.Join(summary.InternalDeps, ", ")))
		}
		if len(summary.ExternalDeps) > 0 {
			_, _ = indexFile.WriteString(fmt.Sprintf("- External deps: %s\n", strings.Join(summary.ExternalDeps, ", ")))
		}
		_, _ = indexFile.WriteString("\n")
	}

	_, _ = indexFile.WriteString("## Files\n\n")

	var wg sync.WaitGroup
	var indexMu sync.Mutex
	sem := make(chan struct{}, 1)

	for _, node := range g.Nodes {
		if node.Type != "file" {
			continue
		}

		wg.Add(1)

		go func(node graph.Node) {
			defer wg.Done()

			sem <- struct{}{}
			defer func() { <-sem }()

			fileName := filepath.FromSlash(node.Path + ".md")
			nodePath := filepath.Join(basePath, "files", fileName)
			_ = os.MkdirAll(filepath.Dir(nodePath), os.ModePerm)

			// read code
			codeBytes, err := os.ReadFile(node.ID)
			code := ""
			if err == nil {
				code = truncate(string(codeBytes))
			}

			// generate summary
			summary := "Summary unavailable"
			if code != "" {
				prompt := buildSummaryPrompt(node.Path, node.Module, code)
				resp, err := ollama.Generate(prompt)
				if err == nil {
					summary = strings.TrimSpace(resp)
				}
			}

			// write markdown
			f, err := os.Create(nodePath)
			if err != nil {
				return
			}
			defer f.Close()

			_, _ = f.WriteString(fmt.Sprintf("# %s\n\n", node.Path))
			_, _ = f.WriteString(fmt.Sprintf("- Module: `%s`\n", node.Module))
			_, _ = f.WriteString(fmt.Sprintf("- Source: `%s`\n\n", node.ID))

			_, _ = f.WriteString("## Summary\n\n")
			_, _ = f.WriteString(summary + "\n\n")

			internalDeps, externalDeps := fileDependencies(g, node.ID)

			_, _ = f.WriteString("## Internal Connections\n\n")
			if len(internalDeps) == 0 {
				_, _ = f.WriteString("- None\n")
			} else {
				for _, dep := range internalDeps {
					_, _ = f.WriteString(fmt.Sprintf("- `%s`\n", dep))
				}
			}
			_, _ = f.WriteString("\n")

			if len(externalDeps) > 0 {
				_, _ = f.WriteString("## External Dependencies\n\n")
				for _, dep := range externalDeps {
					_, _ = f.WriteString(fmt.Sprintf("- `%s`\n", dep))
				}
				_, _ = f.WriteString("\n")
			}

			// write to index
			indexMu.Lock()
			_, _ = indexFile.WriteString(fmt.Sprintf("- [[files/%s]]\n", filepath.ToSlash(fileName)))
			indexMu.Unlock()

		}(node)
	}

	wg.Wait()
}

type moduleSummary struct {
	Files        []string
	InternalDeps []string
	ExternalDeps []string
}

func buildModuleSummaries(g *graph.Graph) map[string]moduleSummary {
	summaries := map[string]moduleSummary{}
	nodeByID := map[string]graph.Node{}

	for _, node := range g.Nodes {
		nodeByID[node.ID] = node
		if node.Type == "file" {
			summary := summaries[node.Module]
			summary.Files = append(summary.Files, node.Path)
			summaries[node.Module] = summary
		}
	}

	for _, edge := range g.Edges {
		if edge.Type != "module_imports" && edge.Type != "depends_on_external" {
			continue
		}

		fromNode, ok := nodeByID[edge.From]
		if !ok {
			continue
		}

		targetNode, ok := nodeByID[edge.To]
		if !ok {
			continue
		}

		summary := summaries[fromNode.Module]
		if edge.Type == "module_imports" {
			summary.InternalDeps = append(summary.InternalDeps, fmt.Sprintf("%s (%d)", targetNode.Name, edge.Weight))
		} else {
			summary.ExternalDeps = append(summary.ExternalDeps, fmt.Sprintf("%s (%d)", targetNode.Name, edge.Weight))
		}
		summaries[fromNode.Module] = summary
	}

	for moduleName, summary := range summaries {
		sort.Strings(summary.Files)
		sort.Strings(summary.InternalDeps)
		sort.Strings(summary.ExternalDeps)
		summaries[moduleName] = summary
	}

	return summaries
}

func sortedModuleNames(summaries map[string]moduleSummary) []string {
	names := make([]string, 0, len(summaries))
	for name := range summaries {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func fileDependencies(g *graph.Graph, fileID string) ([]string, []string) {
	nodeByID := map[string]graph.Node{}
	for _, node := range g.Nodes {
		nodeByID[node.ID] = node
	}

	internalSet := map[string]struct{}{}
	externalSet := map[string]struct{}{}

	for _, edge := range g.Edges {
		if edge.From != fileID || edge.Type != "imports_module" {
			continue
		}

		targetNode, ok := nodeByID[edge.To]
		if !ok {
			continue
		}

		internalSet[targetNode.Name] = struct{}{}
	}

	fileNode, ok := nodeByID[fileID]
	if ok {
		for _, edge := range g.Edges {
			if edge.From != "module:"+fileNode.Module || edge.Type != "depends_on_external" {
				continue
			}

			targetNode, ok := nodeByID[edge.To]
			if !ok {
				continue
			}

			externalSet[targetNode.Name] = struct{}{}
		}
	}

	internalDeps := make([]string, 0, len(internalSet))
	for dep := range internalSet {
		internalDeps = append(internalDeps, dep)
	}
	sort.Strings(internalDeps)

	externalDeps := make([]string, 0, len(externalSet))
	for dep := range externalSet {
		externalDeps = append(externalDeps, dep)
	}
	sort.Strings(externalDeps)

	return internalDeps, externalDeps
}

func buildSummaryPrompt(filename, module, code string) string {
	return `
You are analyzing a Go file: ` + filename + `
Module: ` + module + `

Explain this file in 2 short lines:
1. What it does
2. Where it fits in the system

Constraints:
- Max 45 words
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
