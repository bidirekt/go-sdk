package bidirekt

type Resource struct{}

type ResourceOption interface {
	resourceOption()
}

type BodyOption interface {
	bodyOption()
}

type SchemaOption interface {
	schemaOption()
}

type GraphqlOperation struct{}

type GraphqlOption interface {
	graphqlOption()
}

type ReturnsOption interface {
	returnsOption()
}

type Name struct{}

type GraphqlTypeName struct{}

type GraphDeclaration struct{}

type SchemaDeclaration struct{}

type EnumDeclaration struct{}

type ScalarDeclaration struct{}

type UnionDeclaration struct{}

type bodyDeclaration struct{}

type schemaUse struct{}

func (bodyDeclaration) resourceOption() {}

func (schemaUse) graphqlOption() {}

func (Name) returnsOption() {}

func (Name) bodyOption() {}

func (Name) schemaOption() {}

func (GraphqlTypeName) schemaOption() {}

func RestProvides(method, path string, options ...ResourceOption) Resource {
	return Resource{}
}

func RestConsumes(provider, method, path string, options ...ResourceOption) Resource {
	return Resource{}
}

// Deprecated: use RestProvides.
func Provides(method, path string, options ...ResourceOption) Resource {
	return RestProvides(method, path, options...)
}

// Deprecated: use RestConsumes.
func Consumes(provider, method, path string, options ...ResourceOption) Resource {
	return RestConsumes(provider, method, path, options...)
}

func GraphqlConsumes(provider string, operation GraphqlOperation, options ...GraphqlOption) Resource {
	return Resource{}
}

func Query(field string) GraphqlOperation {
	return GraphqlOperation{}
}

func Mutation(field string) GraphqlOperation {
	return GraphqlOperation{}
}

func Arguments(arguments any) GraphqlOption {
	return schemaUse{}
}

func Returns(returned any, options ...ReturnsOption) GraphqlOption {
	return schemaUse{}
}

func Graph(name string) GraphDeclaration {
	return GraphDeclaration{}
}

func Request(body any, options ...BodyOption) ResourceOption {
	return bodyDeclaration{}
}

func Response(status int, body any, options ...BodyOption) ResourceOption {
	return bodyDeclaration{}
}

func Named(name string) Name {
	return Name{}
}

func GraphqlType(name string) GraphqlTypeName {
	return GraphqlTypeName{}
}

func Schema(value any, options ...SchemaOption) SchemaDeclaration {
	return SchemaDeclaration{}
}

func Enum[T ~string](values ...T) EnumDeclaration {
	return EnumDeclaration{}
}

func Scalar[T any](name string) ScalarDeclaration {
	return ScalarDeclaration{}
}

func Union[T any](members ...any) UnionDeclaration {
	return UnionDeclaration{}
}
