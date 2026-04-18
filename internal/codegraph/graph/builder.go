package graph

import "aizen/internal/codegraph/parser"


func Build(files []string)(*Graph,error){
	g:=&Graph{}

	for _,file:=range files{
		info,err:=parser.ParseFile(file)
		if err!=nil{
			continue
		}

		g.Nodes=append(g.Nodes, Node{
			ID: info.Path,
			Type: "file",
			Name: info.Path,
		})

		for _,imp:=range info.Imports{
			g.Edges=append(g.Edges, Edge{
				From:info.Path,
				To:imp,
				Type: "imports",
			})
		}
	}
	return g,nil
}

