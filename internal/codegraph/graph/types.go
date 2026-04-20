package graph

import "time"

type Node struct {
	ID      string
	Type    string
	Name    string
	Path    string
	Context string
	Layer   string
	Noisy   bool
}

type Edge struct {
	From   string
	To     string
	Type   string
	Weight int
}

type ImportRef struct {
	Path    string
	Layer   string
	Context string
}

type FileSummary struct {
	Node             Node
	PackageName      string
	Imports          []ImportRef
	Functions        []string
	Structs          []string
	Interfaces       []string
	InternalContexts []string
	ExternalDeps     []string
	StdlibDeps       []string
}

type WeightedRef struct {
	Name   string
	Weight int
}

type ContextSummary struct {
	Name         string
	Files        []string
	Dependencies []WeightedRef
}

type Graph struct {
	Root         string
	ModulePath   string
	GeneratedAt  time.Time
	Nodes        []Node
	Edges        []Edge
	Files        []FileSummary
	Contexts     []ContextSummary
	ExternalDeps []WeightedRef
	StdlibDeps   []WeightedRef
}
