package model

type Graphql struct {
	Operations []Operation
	Graphs     []Graph
}

type Operation struct {
	Provider  string
	Kind      string
	Field     string
	Arguments *Reference
	Returns   Reference
	Location  SourceLocation
}

type Graph struct {
	Name     string
	Location SourceLocation
}
