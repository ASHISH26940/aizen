package graph


type Node struct{
	ID string
	Type string
	Name string
}


type Edge struct{
	From string
	To string
	Type string
}


type Graph struct{
	Nodes []Node
	Edges []Edge
}


