package graph

import (
	"aizen/internal/codegraph/parser"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func Build(root string, files []string) (*Graph, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}

	g := &Graph{
		RepoRoot:   absRoot,
		ModulePath: readModulePath(absRoot),
	}

	moduleNodes := map[string]Node{}
	externalNodes := map[string]Node{}
	moduleEdges := map[string]*Edge{}
	externalEdges := map[string]*Edge{}

	for _, file := range files {
		info, err := parser.ParseFile(file)
		if err != nil {
			continue
		}

		relPath, err := filepath.Rel(absRoot, info.Path)
		if err != nil {
			relPath = info.Path
		}
		relPath = filepath.ToSlash(relPath)
		moduleName := deriveModule(relPath)

		g.Nodes = append(g.Nodes, Node{
			ID:     info.Path,
			Type:   "file",
			Name:   filepath.Base(info.Path),
			Path:   relPath,
			Module: moduleName,
		})

		moduleID := "module:" + moduleName
		moduleNodes[moduleID] = Node{
			ID:     moduleID,
			Type:   "module",
			Name:   moduleName,
			Path:   moduleName,
			Module: moduleName,
		}

		g.Edges = append(g.Edges, Edge{
			From:   info.Path,
			To:     moduleID,
			Type:   "belongs_to",
			Weight: 1,
		})

		for _, imp := range info.Imports {
			importPath := strings.Trim(imp, "\"")

			if internalModule, ok := resolveInternalModule(importPath, g.ModulePath); ok {
				targetModuleID := "module:" + internalModule
				moduleNodes[targetModuleID] = Node{
					ID:     targetModuleID,
					Type:   "module",
					Name:   internalModule,
					Path:   internalModule,
					Module: internalModule,
				}

				g.Edges = append(g.Edges, Edge{
					From:   info.Path,
					To:     targetModuleID,
					Type:   "imports_module",
					Weight: 1,
				})

				key := moduleID + "->" + targetModuleID
				if moduleEdges[key] == nil {
					moduleEdges[key] = &Edge{
						From:   moduleID,
						To:     targetModuleID,
						Type:   "module_imports",
						Weight: 0,
					}
				}
				moduleEdges[key].Weight++
				continue
			}

			externalName := summarizeExternalImport(importPath)
			externalID := "external:" + externalName
			externalNodes[externalID] = Node{
				ID:       externalID,
				Type:     "external",
				Name:     externalName,
				Path:     importPath,
				Module:   externalName,
				External: true,
			}

			key := moduleID + "->" + externalID
			if externalEdges[key] == nil {
				externalEdges[key] = &Edge{
					From:   moduleID,
					To:     externalID,
					Type:   "depends_on_external",
					Weight: 0,
				}
			}
			externalEdges[key].Weight++
		}
	}

	g.Nodes = append(g.Nodes, sortedNodes(moduleNodes)...)
	g.Nodes = append(g.Nodes, sortedNodes(externalNodes)...)
	g.Edges = append(g.Edges, sortedEdges(moduleEdges)...)
	g.Edges = append(g.Edges, sortedEdges(externalEdges)...)

	return g, nil
}

func readModulePath(root string) string {
	data, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		return ""
	}

	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "module ") {
			return strings.TrimSpace(strings.TrimPrefix(line, "module "))
		}
	}

	return ""
}

func deriveModule(relPath string) string {
	parts := strings.Split(relPath, "/")
	if len(parts) == 0 {
		return "root"
	}

	switch parts[0] {
	case "internal", "pkg":
		if len(parts) > 1 {
			return parts[0] + "/" + parts[1]
		}
	case "cmd":
		if len(parts) > 1 && parts[1] != "" {
			return "cmd/" + parts[1]
		}
	case ".":
		return "root"
	default:
		if parts[0] != "" {
			return parts[0]
		}
	}

	return "root"
}

func resolveInternalModule(importPath, modulePath string) (string, bool) {
	if modulePath == "" || !strings.HasPrefix(importPath, modulePath) {
		return "", false
	}

	trimmed := strings.TrimPrefix(importPath, modulePath)
	trimmed = strings.TrimPrefix(trimmed, "/")
	if trimmed == "" {
		return "root", true
	}

	return deriveModule(filepath.ToSlash(trimmed)), true
}

func summarizeExternalImport(importPath string) string {
	parts := strings.Split(importPath, "/")
	if len(parts) >= 2 && strings.Contains(parts[0], ".") {
		return parts[0] + "/" + parts[1]
	}
	return parts[0]
}

func sortedNodes(values map[string]Node) []Node {
	out := make([]Node, 0, len(values))
	for _, value := range values {
		out = append(out, value)
	}

	sort.Slice(out, func(i, j int) bool {
		return out[i].ID < out[j].ID
	})

	return out
}

func sortedEdges(values map[string]*Edge) []Edge {
	out := make([]Edge, 0, len(values))
	for _, value := range values {
		out = append(out, *value)
	}

	sort.Slice(out, func(i, j int) bool {
		if out[i].From == out[j].From {
			return out[i].To < out[j].To
		}
		return out[i].From < out[j].From
	})

	return out
}
