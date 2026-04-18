package graph

type Node struct {
	ID       string
	Type     string
	Name     string
	Path     string
	Module   string
	External bool
}

type Edge struct {
	From   string
	To     string
	Type   string
	Weight int
}

type Graph struct {
	RepoRoot   string
	ModulePath string
	Nodes      []Node
	Edges      []Edge
}
