package parser

import (
	"go/ast"
	goparser "go/parser"
	"go/token"
	"sort"
	"strconv"
)

type FileInfo struct {
	Path        string
	PackageName string
	Imports     []string
	Functions   []string
	Structs     []string
	Interfaces  []string
}

func ParseFile(path string) (*FileInfo, error) {
	fset := token.NewFileSet()
	node, err := goparser.ParseFile(fset, path, nil, goparser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}

	info := &FileInfo{
		Path:        path,
		PackageName: node.Name.Name,
	}

	for _, imp := range node.Imports {
		value, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			continue
		}
		info.Imports = append(info.Imports, value)
	}

	for _, decl := range node.Decls {
		switch typed := decl.(type) {
		case *ast.FuncDecl:
			info.Functions = append(info.Functions, typed.Name.Name)
		case *ast.GenDecl:
			if typed.Tok != token.TYPE {
				continue
			}
			for _, spec := range typed.Specs {
				typeSpec, ok := spec.(*ast.TypeSpec)
				if !ok {
					continue
				}
				switch typeSpec.Type.(type) {
				case *ast.StructType:
					info.Structs = append(info.Structs, typeSpec.Name.Name)
				case *ast.InterfaceType:
					info.Interfaces = append(info.Interfaces, typeSpec.Name.Name)
				}
			}
		}
	}

	sort.Strings(info.Imports)
	sort.Strings(info.Functions)
	sort.Strings(info.Structs)
	sort.Strings(info.Interfaces)

	return info, nil
}
