package model

// A location without File has no place.
type SourceLocation struct {
	File string
	Line int
}

type Diagnostic struct {
	Message  string
	Location SourceLocation
}

type Contract struct {
	Provides Protocols
	Consumes Protocols
	Schemas  []NamedSchema
}

// A consumed block carries its provider in each of its declarations.
type Protocols struct {
	Graphql Graphql
	Rest    []Resource
}

func (this Protocols) IsEmpty() bool {
	return len(this.Graphql.Operations) == 0 && len(this.Graphql.Graphs) == 0 && len(this.Rest) == 0
}

type Resource struct {
	Provider  string
	Method    string
	Path      string
	Request   *Body
	Responses []Response
	Location  SourceLocation
}

type Response struct {
	Status int
	Body   Body
}

// A Body without Schema is written as ~.
type Body struct {
	Schema   string
	Location SourceLocation
}

// A Derived schema comes from a body, a list or a body named with bidirekt.Named: the same one declared by
// several bodies is one schema.
type NamedSchema struct {
	Name     string
	Node     Node
	Location SourceLocation
	Derived  bool
}

// Arguments, the schema of the arguments of a GraphQL field, belongs to GraphQL only.
type Node struct {
	Shape       Shape
	Arguments   string
	Optional    bool
	Nullable    bool
	Description string
}

type Shape interface {
	shape()
}

type Primitive struct {
	Type string
}

// The GraphqlType of an Object or an Enum is the name of the GraphQL type it stands for, empty when undeclared.
type Object struct {
	Properties  []Property
	GraphqlType string
}

type Array struct {
	Items Node
}

type Map struct {
	Values Node
}

type Enum struct {
	Members     []string
	GraphqlType string
}

type Union struct {
	Properties []Property
	Members    []UnionMember
}

type Ref struct {
	Schema string
}

type Scalar struct {
	Name string
}

type Property struct {
	Name     string
	Node     Node
	Location SourceLocation
}

type UnionMember struct {
	Key  string
	Node Node
}

func (Primitive) shape() {}
func (Object) shape()    {}
func (Array) shape()     {}
func (Map) shape()       {}
func (Enum) shape()      {}
func (Union) shape()     {}
func (Ref) shape()       {}
func (Scalar) shape()    {}
