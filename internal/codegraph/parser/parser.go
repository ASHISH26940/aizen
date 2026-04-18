package parser

import (
	"go/parser"
	"go/token"
)


type FileInfo struct{
	Path string
	Imports []string
}


func ParseFile(path string)(*FileInfo,error){
	fset:=token.NewFileSet()
	node,err:=parser.ParseFile(fset,path,nil,parser.ImportsOnly)
	if err!=nil{
		return nil,err
	}

	var imports []string
	for _,imp:=range node.Imports{
		imports=append(imports, imp.Path.Value)
	}

	return &FileInfo{
		Path: path,
		Imports: imports,
	},nil
}


