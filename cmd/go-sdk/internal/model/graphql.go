package model

type Graphql struct {
	Operations []Operation
	Graphs     []Graph
}

// Each handler declares one Returns and at most one Arguments; once merged, an Arguments without Schema is a
// handler without arguments, written as ~.
type Operation struct {
	Provider  string
	Kind      string
	Field     string
	Arguments []Reference
	Returns   []Reference
	Location  SourceLocation
}

type Graph struct {
	Name     string
	Location SourceLocation
}
