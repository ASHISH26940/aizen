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

type Options struct {
	IncludeLocalSummary bool
	HideNoisyFiles      bool
	MaxContextEdges     int
	MaxDependencyList   int
}

func Markdown(g *graph.Graph, basePath string, options Options) error {
	if options.MaxContextEdges <= 0 {
		options.MaxContextEdges = 5
	}
	if options.MaxDependencyList <= 0 {
		options.MaxDependencyList = 10
	}

	if err := os.MkdirAll(filepath.Join(basePath, "contexts"), os.ModePerm); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(basePath, "files"), os.ModePerm); err != nil {
		return err
	}

	summaries := map[string]string{}
	if options.IncludeLocalSummary {
		summaries = generateLocalSummaries(g, options)
	}

	if err := writeIndex(g, basePath, options); err != nil {
		return err
	}
	if err := writeContextNotes(g, basePath, options); err != nil {
		return err
	}
	if err := writeFileNotes(g, basePath, options, summaries); err != nil {
		return err
	}

	return nil
}

func writeIndex(g *graph.Graph, basePath string, options Options) error {
	indexPath := filepath.Join(basePath, "index.md")
	file, err := os.Create(indexPath)
	if err != nil {
		return err
	}
	defer file.Close()

	totalFiles := len(g.Files)
	visibleFiles := 0
	noisyFiles := 0
	for _, item := range g.Files {
		if item.Node.Noisy {
			noisyFiles++
			if options.HideNoisyFiles {
				continue
			}
		}
		visibleFiles++
	}

	file.WriteString("# Codegraph Index\n\n")
	file.WriteString("## Overview\n\n")
	file.WriteString(fmt.Sprintf("- Root: `%s`\n", g.Root))
	file.WriteString(fmt.Sprintf("- Module: `%s`\n", safeText(g.ModulePath, "(unknown)")))
	file.WriteString(fmt.Sprintf("- Contexts: %d\n", len(g.Contexts)))
	file.WriteString(fmt.Sprintf("- Files: %d visible / %d total\n", visibleFiles, totalFiles))
	file.WriteString(fmt.Sprintf("- Noisy files collapsed: %d\n", noisyFiles))
	file.WriteString("- Graph lens: bounded contexts + filtered file notes + separated dependencies\n\n")

	file.WriteString("## Contexts\n\n")
	for _, context := range g.Contexts {
		file.WriteString(fmt.Sprintf("- [[contexts/%s]]\n", noteSlug(context.Name)))
	}

	file.WriteString("\n## External Dependencies\n\n")
	for _, dep := range limitWeightedRefs(g.ExternalDeps, options.MaxDependencyList) {
		file.WriteString(fmt.Sprintf("- `%s` (%d)\n", dep.Name, dep.Weight))
	}

	file.WriteString("\n## Standard Library Hotspots\n\n")
	for _, dep := range limitWeightedRefs(g.StdlibDeps, options.MaxDependencyList) {
		file.WriteString(fmt.Sprintf("- `%s` (%d)\n", dep.Name, dep.Weight))
	}

	return nil
}

func writeContextNotes(g *graph.Graph, basePath string, options Options) error {
	for _, context := range g.Contexts {
		path := filepath.Join(basePath, "contexts", noteSlug(context.Name)+".md")
		file, err := os.Create(path)
		if err != nil {
			return err
		}

		file.WriteString(fmt.Sprintf("# %s\n\n", context.Name))
		file.WriteString("## Summary\n\n")
		file.WriteString(fmt.Sprintf("- Files: %d\n", len(context.Files)))
		file.WriteString("- Role: bounded context inferred from path structure\n\n")

		file.WriteString("## Strongest Connections\n\n")
		dependencies := limitWeightedRefs(context.Dependencies, options.MaxContextEdges)
		if len(dependencies) == 0 {
			file.WriteString("- No strong outbound context links detected.\n")
		} else {
			for _, dep := range dependencies {
				file.WriteString(fmt.Sprintf("- [[contexts/%s]] (%d)\n", noteSlug(dep.Name), dep.Weight))
			}
		}

		file.WriteString("\n## Files\n\n")
		for _, relPath := range context.Files {
			item := findFile(g, relPath)
			if item == nil {
				continue
			}
			if options.HideNoisyFiles && item.Node.Noisy {
				continue
			}
			file.WriteString(fmt.Sprintf("- [[files/%s]]\n", noteSlug(relPath)))
		}

		file.Close()
	}

	return nil
}

func writeFileNotes(g *graph.Graph, basePath string, options Options, summaries map[string]string) error {
	for _, item := range g.Files {
		if options.HideNoisyFiles && item.Node.Noisy {
			continue
		}

		path := filepath.Join(basePath, "files", noteSlug(item.Node.Path)+".md")
		file, err := os.Create(path)
		if err != nil {
			return err
		}

		file.WriteString(fmt.Sprintf("# %s\n\n", item.Node.Path))
		file.WriteString("## Placement\n\n")
		file.WriteString(fmt.Sprintf("- Context: [[contexts/%s]]\n", noteSlug(item.Node.Context)))
		file.WriteString(fmt.Sprintf("- Package: `%s`\n", safeText(item.PackageName, "(unknown)")))
		file.WriteString(fmt.Sprintf("- Layer: `%s`\n", item.Node.Layer))
		file.WriteString(fmt.Sprintf("- Noisy utility candidate: `%t`\n\n", item.Node.Noisy))

		if summary := strings.TrimSpace(summaries[item.Node.Path]); summary != "" {
			file.WriteString("## Local Summary\n\n")
			file.WriteString(summary + "\n\n")
		}

		file.WriteString("## Internal Relationships\n\n")
		if len(item.InternalContexts) == 0 {
			file.WriteString("- No cross-context internal imports detected.\n")
		} else {
			for _, context := range item.InternalContexts {
				file.WriteString(fmt.Sprintf("- [[contexts/%s]]\n", noteSlug(context)))
			}
		}

		file.WriteString("\n## Entities\n\n")
		writeListOrFallback(file, item.Functions, "- No exported function-level entities captured.")
		file.WriteString("\n### Structs\n\n")
		writeListOrFallback(file, item.Structs, "- No structs captured.")
		file.WriteString("\n### Interfaces\n\n")
		writeListOrFallback(file, item.Interfaces, "- No interfaces captured.")

		file.WriteString("\n## External Dependencies\n\n")
		writeCodeListOrFallback(file, item.ExternalDeps, "- None")
		file.WriteString("\n## Standard Library\n\n")
		writeCodeListOrFallback(file, item.StdlibDeps, "- None")

		file.Close()
	}

	return nil
}

func generateLocalSummaries(g *graph.Graph, options Options) map[string]string {
	client := ollama.NewClient()
	results := map[string]string{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, 2)

	for _, item := range g.Files {
		if options.HideNoisyFiles && item.Node.Noisy {
			continue
		}

		wg.Add(1)
		go func(item graph.FileSummary) {
			defer wg.Done()

			sem <- struct{}{}
			defer func() { <-sem }()

			codePath := filepath.Join(g.Root, filepath.FromSlash(item.Node.Path))
			code, err := os.ReadFile(codePath)
			if err != nil {
				return
			}

			prompt := buildSummaryPrompt(item, truncate(string(code)))
			summary, err := client.Generate(prompt)
			if err != nil {
				return
			}

			mu.Lock()
			results[item.Node.Path] = summary
			mu.Unlock()
		}(item)
	}

	wg.Wait()
	return results
}

func buildSummaryPrompt(item graph.FileSummary, code string) string {
	return "You are generating a compact Obsidian code note.\n" +
		"Return 3 short bullets only.\n" +
		"Focus on purpose, key logic, and why this file matters architecturally.\n" +
		"Do not explain syntax.\n\n" +
		fmt.Sprintf("File: %s\nContext: %s\nPackage: %s\n\nCode:\n%s", item.Node.Path, item.Node.Context, item.PackageName, code)
}

func truncate(code string) string {
	if len(code) > 5000 {
		return code[:5000]
	}
	return code
}

func noteSlug(value string) string {
	replacer := strings.NewReplacer("/", "__", "\\", "__", " ", "_", ":", "_")
	return replacer.Replace(value)
}

func limitWeightedRefs(items []graph.WeightedRef, max int) []graph.WeightedRef {
	if len(items) <= max {
		return items
	}
	return items[:max]
}

func findFile(g *graph.Graph, relPath string) *graph.FileSummary {
	for i := range g.Files {
		if g.Files[i].Node.Path == relPath {
			return &g.Files[i]
		}
	}
	return nil
}

func writeListOrFallback(file *os.File, items []string, fallback string) {
	if len(items) == 0 {
		file.WriteString(fallback + "\n")
		return
	}

	sorted := append([]string(nil), items...)
	sort.Strings(sorted)
	for _, item := range sorted {
		file.WriteString(fmt.Sprintf("- `%s`\n", item))
	}
}

func writeCodeListOrFallback(file *os.File, items []string, fallback string) {
	if len(items) == 0 {
		file.WriteString(fallback + "\n")
		return
	}
	for _, item := range items {
		file.WriteString(fmt.Sprintf("- `%s`\n", item))
	}
}

func safeText(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}
