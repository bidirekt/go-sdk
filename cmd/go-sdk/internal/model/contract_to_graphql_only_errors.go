package model

import "fmt"

// ContractToGraphqlOnlyErrors refuses what the broker refuses at publish: a REST body reaching a GraphQL-only
// key, GraphQL arguments that are not an object that is never null or that carry a GraphQL type name, and a
// GraphQL __typename that is not a string or an enum. Each schema is walked once per protocol, reported for the
// first body that reaches it.
func ContractToGraphqlOnlyErrors(contract Contract) []Diagnostic {
	schemas := map[string]Node{}
	for _, schema := range contract.Schemas {
		schemas[schema.Name] = schema.Node
	}
	rest := graphqlOnlyWalk{schemas: schemas, visited: map[string]bool{}}
	graphql := graphqlOnlyWalk{schemas: schemas, visited: map[string]bool{}, graphql: true}
	for _, protocols := range []Protocols{contract.Provides, contract.Consumes} {
		for _, resource := range protocols.Rest {
			if resource.Request != nil {
				rest.visitBody(*resource.Request, resourceToUse(resource, "the request body"), resource.Location)
			}
			for _, response := range resource.Responses {
				rest.visitBody(response.Body, resourceToUse(resource, fmt.Sprintf("the response %d body", response.Status)), resource.Location)
			}
		}
		for _, operation := range protocols.Graphql.Operations {
			named := fmt.Sprintf("%s %s", operation.Kind, operation.Field)
			if operation.Provider != "" {
				named += fmt.Sprintf(" consumed from %q", operation.Provider)
			}
			for _, arguments := range operation.Arguments {
				graphql.refuseArguments(arguments.Schema, "the arguments of "+named, arguments.Location)
				graphql.visit(arguments.Schema, "the arguments of "+named, arguments.Location)
			}
			for _, returns := range operation.Returns {
				graphql.visit(returns.Schema, "the returns of "+named, returns.Location)
			}
		}
	}
	return append(rest.errors, graphql.errors...)
}

func resourceToUse(resource Resource, body string) string {
	use := fmt.Sprintf("%s of %s %s", body, resource.Method, resource.Path)
	if resource.Provider != "" {
		use += fmt.Sprintf(" consumed from %q", resource.Provider)
	}
	return use
}

type graphqlOnlyWalk struct {
	schemas map[string]Node
	visited map[string]bool
	graphql bool
	errors  []Diagnostic
}

func (this *graphqlOnlyWalk) visitBody(body Body, use string, fallback SourceLocation) {
	location := body.Location
	if location.File == "" {
		location = fallback
	}
	this.visit(body.Schema, use, location)
}

func (this *graphqlOnlyWalk) visit(name, use string, location SourceLocation) {
	node, declared := this.schemas[name]
	if this.visited[name] || !declared {
		return
	}
	this.visited[name] = true
	this.walk(node, "schemas."+name, use, location)
}

func (this *graphqlOnlyWalk) walk(node Node, path, use string, location SourceLocation) {
	if this.graphql && node.Arguments != "" {
		this.refuseArguments(node.Arguments, fmt.Sprintf("the arguments= at %s, reached by %s,", path, use), location)
	}
	if this.graphql {
		this.refuseTypenameNotStringOrEnum(node, path, use, location)
	} else {
		this.refuseOutsideGraphql(node, path, use, location)
	}
	switch shape := node.Shape.(type) {
	case Ref:
		this.visit(shape.Schema, use, location)
	case Object:
		for _, property := range shape.Properties {
			this.walk(property.Node, path+".properties."+property.Name, use, location)
		}
	case Array:
		this.walk(shape.Items, path+".items", use, location)
	case Map:
		this.walk(shape.Values, path+".values", use, location)
	case Union:
		for _, property := range shape.Properties {
			this.walk(property.Node, path+".properties."+property.Name, use, location)
		}
		for _, member := range shape.Members {
			this.walk(member.Node, path+".members."+member.Key, use, location)
		}
	}
}

func (this *graphqlOnlyWalk) refuseOutsideGraphql(node Node, path, use string, location SourceLocation) {
	refuse := func(at, what, fix string) {
		this.errors = append(this.errors, Diagnostic{
			Message:  fmt.Sprintf("%s reaches %s, %s, which only GraphQL accepts: a REST body cannot hold it, so %s", use, at, what, fix),
			Location: location,
		})
	}
	var properties []Property
	switch shape := node.Shape.(type) {
	case Scalar:
		refuse(path, fmt.Sprintf("the GraphQL scalar %q", shape.Name), "use another type there")
	case Object:
		properties = shape.Properties
		if shape.GraphqlType != "" {
			refuse(path, fmt.Sprintf("the GraphQL type name %q", shape.GraphqlType), "remove bidirekt.GraphqlType from its bidirekt.Schema")
		}
	case Enum:
		if shape.GraphqlType != "" {
			refuse(path, fmt.Sprintf("the GraphQL type name %q", shape.GraphqlType), "remove bidirekt.GraphqlType from its bidirekt.Schema")
		}
	case Union:
		properties = shape.Properties
		if len(shape.Properties) > 0 {
			refuse(path, "a union with fields of its own", "use another type there")
		}
	}
	if node.Arguments != "" {
		refuse(path, "the arguments of a GraphQL field", "remove arguments= there")
	}
	for _, property := range properties {
		if property.Name == "__typename" {
			refuse(path+".properties.__typename", "the field a GraphQL type is named by", "rename the field there")
		}
	}
}

// A type name is read as one of the names the consumer knows, an enum, or as any name, a string; written in
// place or by ref. Refs that end nowhere are left to the check of every reference.
func (this *graphqlOnlyWalk) refuseTypenameNotStringOrEnum(node Node, path, use string, location SourceLocation) {
	var properties []Property
	switch shape := node.Shape.(type) {
	case Object:
		properties = shape.Properties
	case Union:
		properties = shape.Properties
	}
	for _, property := range properties {
		if property.Name != "__typename" {
			continue
		}
		end, _, ends := this.endOfRefs(property.Node)
		_, isEnum := end.Shape.(Enum)
		primitive, isPrimitive := end.Shape.(Primitive)
		if ends && !isEnum && (!isPrimitive || primitive.Type != "string") {
			this.errors = append(this.errors, Diagnostic{
				Message:  fmt.Sprintf("%s reaches %s.properties.__typename, of type %q: GraphQL names a type by __typename, so give the field a string type, or one declared with bidirekt.Enum to read only the names the consumer knows", use, path, shapeToType(end.Shape)),
				Location: location,
			})
		}
	}
}

// The refs from name end on the schema of the arguments; a nullable link anywhere on the way makes them nullable.
// A name no schema declares is left to the check of every reference.
func (this *graphqlOnlyWalk) refuseArguments(name, use string, location SourceLocation) {
	node, declared := this.schemas[name]
	if !declared {
		return
	}
	end, nullable, ends := this.endOfRefs(node)
	if !ends {
		return
	}
	object, isObject := end.Shape.(Object)
	what := ""
	if !isObject {
		what = fmt.Sprintf("of type %q", shapeToType(end.Shape))
	} else if nullable {
		what = "nullable"
	}
	if isObject && !nullable && object.GraphqlType != "" {
		this.errors = append(this.errors, Diagnostic{
			Message:  fmt.Sprintf("%s name %q, which has the GraphQL type name %q: the arguments of a GraphQL field are no GraphQL type, so remove bidirekt.GraphqlType from its bidirekt.Schema", use, name, object.GraphqlType),
			Location: location,
		})
	}
	if what != "" {
		this.errors = append(this.errors, Diagnostic{
			Message:  fmt.Sprintf("%s name %q, which is %s: the arguments of a GraphQL field are an object that is never null, so name a struct with the arguments marked with bidirekt:\"field\"", use, name, what),
			Location: location,
		})
	}
}

// endOfRefs follows the refs from node to the node they end on; nullable tells whether a link on the way, node
// itself included, is nullable. Refs that reach a name no schema declares, or loop, end nowhere.
func (this *graphqlOnlyWalk) endOfRefs(node Node) (end Node, nullable, ends bool) {
	nullable, followed := node.Nullable, map[string]bool{}
	for {
		ref, isRef := node.Shape.(Ref)
		if !isRef {
			return node, nullable, true
		}
		target, declared := this.schemas[ref.Schema]
		if !declared || followed[ref.Schema] {
			return Node{}, false, false
		}
		followed[ref.Schema] = true
		node = target
		nullable = nullable || node.Nullable
	}
}

func shapeToType(shape Shape) string {
	switch shape := shape.(type) {
	case Primitive:
		return shape.Type
	case Array:
		return "array"
	case Map:
		return "map"
	case Enum:
		return "enum"
	case Union:
		return "union"
	case Scalar:
		return "scalar"
	}
	return "ref"
}
