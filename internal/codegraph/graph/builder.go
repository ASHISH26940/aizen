package graph

import (
	"aizen/internal/codegraph/parser"
	"bufio"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

var noisyNameHints = []string{
	"util",
	"utils",
	"helper",
	"helpers",
	"common",
	"shared",
	"types",
	"constants",
	"config",
}

func Build(root string, files []string) (*Graph, error) {
	modulePath := readModulePath(filepath.Join(root, "go.mod"))
	g := &Graph{
		Root:        root,
		ModulePath:  modulePath,
		GeneratedAt: time.Now(),
	}

	contextFiles := map[string][]string{}
	contextDeps := map[string]map[string]int{}
	externalCounts := map[string]int{}
	stdlibCounts := map[string]int{}
	fileContextDegree := map[string]int{}

	for _, path := range files {
		info, err := parser.ParseFile(path)
		if err != nil {
			continue
		}

		relPath, err := filepath.Rel(root, path)
		if err != nil {
			relPath = path
		}
		relPath = filepath.ToSlash(relPath)

		contextName := contextFromPath(relPath)
		node := Node{
			ID:      "file:" + relPath,
			Type:    "file",
			Name:    relPath,
			Path:    relPath,
			Context: contextName,
			Layer:   "internal",
		}

		imports := make([]ImportRef, 0, len(info.Imports))
		internalContexts := make([]string, 0)
		externalDeps := make([]string, 0)
		stdlibDeps := make([]string, 0)
		seenContexts := map[string]struct{}{}
		seenExternal := map[string]struct{}{}
		seenStdlib := map[string]struct{}{}

		contextFiles[contextName] = append(contextFiles[contextName], relPath)
		g.Edges = append(g.Edges, Edge{
			From:   node.ID,
			To:     "context:" + contextName,
			Type:   "belongs_to",
			Weight: 1,
		})

		for _, imp := range info.Imports {
			layer := classifyImportLayer(modulePath, imp)
			ref := ImportRef{
				Path:  imp,
				Layer: layer,
			}

			switch layer {
			case "internal":
				targetContext := contextFromImport(modulePath, imp)
				ref.Context = targetContext
				imports = append(imports, ref)
				if targetContext == "" || targetContext == contextName {
					continue
				}
				if _, exists := seenContexts[targetContext]; exists {
					continue
				}
				seenContexts[targetContext] = struct{}{}
				internalContexts = append(internalContexts, targetContext)
				fileContextDegree[relPath]++
				g.Edges = append(g.Edges, Edge{
					From:   node.ID,
					To:     "context:" + targetContext,
					Type:   "imports_context",
					Weight: 1,
				})
				if contextDeps[contextName] == nil {
					contextDeps[contextName] = map[string]int{}
				}
				contextDeps[contextName][targetContext]++
			case "external":
				dep := dependencyRoot(imp)
				ref.Context = dep
				imports = append(imports, ref)
				if _, exists := seenExternal[dep]; exists {
					continue
				}
				seenExternal[dep] = struct{}{}
				externalDeps = append(externalDeps, dep)
				externalCounts[dep]++
			default:
				dep := dependencyRoot(imp)
				ref.Context = dep
				imports = append(imports, ref)
				if _, exists := seenStdlib[dep]; exists {
					continue
				}
				seenStdlib[dep] = struct{}{}
				stdlibDeps = append(stdlibDeps, dep)
				stdlibCounts[dep]++
			}
		}

		sort.Strings(internalContexts)
		sort.Strings(externalDeps)
		sort.Strings(stdlibDeps)

		fileSummary := FileSummary{
			Node:             node,
			PackageName:      info.PackageName,
			Imports:          imports,
			Functions:        info.Functions,
			Structs:          info.Structs,
			Interfaces:       info.Interfaces,
			InternalContexts: internalContexts,
			ExternalDeps:     externalDeps,
			StdlibDeps:       stdlibDeps,
		}

		g.Nodes = append(g.Nodes, node)
		g.Files = append(g.Files, fileSummary)
	}

	for i := range g.Nodes {
		relPath := g.Nodes[i].Path
		g.Nodes[i].Noisy = isNoisyFile(relPath, fileContextDegree[relPath])
		for j := range g.Files {
			if g.Files[j].Node.Path == relPath {
				g.Files[j].Node.Noisy = g.Nodes[i].Noisy
				break
			}
		}
	}

	contextNames := make([]string, 0, len(contextFiles))
	for name := range contextFiles {
		contextNames = append(contextNames, name)
	}
	sort.Strings(contextNames)

	for _, name := range contextNames {
		filesForContext := contextFiles[name]
		sort.Strings(filesForContext)

		g.Nodes = append(g.Nodes, Node{
			ID:      "context:" + name,
			Type:    "context",
			Name:    name,
			Path:    name,
			Context: name,
			Layer:   "internal",
		})

		dependencies := weightedRefs(contextDeps[name])
		g.Contexts = append(g.Contexts, ContextSummary{
			Name:         name,
			Files:        filesForContext,
			Dependencies: dependencies,
		})

		for _, dep := range dependencies {
			g.Edges = append(g.Edges, Edge{
				From:   "context:" + name,
				To:     "context:" + dep.Name,
				Type:   "depends_on",
				Weight: dep.Weight,
			})
		}
	}

	g.ExternalDeps = weightedRefs(externalCounts)
	g.StdlibDeps = weightedRefs(stdlibCounts)

	sort.Slice(g.Files, func(i, j int) bool {
		return g.Files[i].Node.Path < g.Files[j].Node.Path
	})
	sort.Slice(g.Nodes, func(i, j int) bool {
		return g.Nodes[i].ID < g.Nodes[j].ID
	})
	sort.Slice(g.Edges, func(i, j int) bool {
		if g.Edges[i].From == g.Edges[j].From {
			if g.Edges[i].To == g.Edges[j].To {
				return g.Edges[i].Type < g.Edges[j].Type
			}
			return g.Edges[i].To < g.Edges[j].To
		}
		return g.Edges[i].From < g.Edges[j].From
	})

	return g, nil
}

func readModulePath(goModPath string) string {
	file, err := os.Open(goModPath)
	if err != nil {
		return ""
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "module ") {
			return strings.TrimSpace(strings.TrimPrefix(line, "module "))
		}
	}

	return ""
}

func contextFromPath(relPath string) string {
	parts := strings.Split(relPath, "/")
	if len(parts) == 0 {
		return "root"
	}
	if parts[0] == "internal" && len(parts) > 1 {
		return parts[1]
	}
	if parts[0] == "cmd" {
		return "cli"
	}
	if len(parts) > 1 {
		return parts[0]
	}
	return "root"
}

func contextFromImport(modulePath, importPath string) string {
	if modulePath == "" {
		return ""
	}
	trimmed := strings.TrimPrefix(importPath, modulePath)
	trimmed = strings.TrimPrefix(trimmed, "/")
	if trimmed == "" {
		return "root"
	}
	return contextFromPath(trimmed)
}

func classifyImportLayer(modulePath, importPath string) string {
	if modulePath != "" && (importPath == modulePath || strings.HasPrefix(importPath, modulePath+"/")) {
		return "internal"
	}
	first := strings.Split(importPath, "/")[0]
	if strings.Contains(first, ".") {
		return "external"
	}
	return "stdlib"
}

func dependencyRoot(importPath string) string {
	parts := strings.Split(importPath, "/")
	if len(parts) == 0 {
		return importPath
	}
	if strings.Contains(parts[0], ".") && len(parts) >= 3 {
		return strings.Join(parts[:3], "/")
	}
	return parts[0]
}

func weightedRefs(source map[string]int) []WeightedRef {
	if len(source) == 0 {
		return nil
	}

	refs := make([]WeightedRef, 0, len(source))
	for name, weight := range source {
		refs = append(refs, WeightedRef{Name: name, Weight: weight})
	}

	sort.Slice(refs, func(i, j int) bool {
		if refs[i].Weight == refs[j].Weight {
			return refs[i].Name < refs[j].Name
		}
		return refs[i].Weight > refs[j].Weight
	})

	return refs
}

func isNoisyFile(relPath string, degree int) bool {
	base := strings.TrimSuffix(filepath.Base(relPath), filepath.Ext(relPath))
	lower := strings.ToLower(base)
	for _, hint := range noisyNameHints {
		if lower == hint || strings.Contains(lower, hint) {
			return true
		}
	}
	return degree >= 6
}
