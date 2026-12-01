package reader

import (
	"go/ast"
	"go/types"
	"strings"

	"github.com/bidirekt/go-sdk/cmd/go-sdk/internal/model"
	"golang.org/x/tools/go/packages"
)

func (this *reading) readGraphqlConsumes(pkg *packages.Package, declaration sdkCall) {
	if declaration.call.Ellipsis.IsValid() {
		this.addError(declaration.call, "options of bidirekt.GraphqlConsumes must be written in place, one by one: write them without ...")
		return
	}
	provider, readable := this.exprToString(pkg, declaration.call.Args[0])
	operation := model.Operation{Provider: provider, Location: this.location(declaration.call)}
	operationReadable := this.readOperation(pkg, declaration.call.Args[1], &operation)
	readable = operationReadable && readable
	hasReturns, inPlace := false, true
	for _, arg := range declaration.call.Args[2:] {
		call, function, found := callToSDKOption(pkg.TypesInfo, arg, "Arguments", "Returns")
		if !found {
			this.addError(arg, "%q is not an option written in place: write bidirekt.Arguments(...) or bidirekt.Returns(...) as an argument of bidirekt.GraphqlConsumes", types.ExprString(arg))
			readable, inPlace = false, false
			continue
		}
		if isMultiValueCall(pkg.TypesInfo, call) {
			hasReturns = hasReturns || function == "Returns"
			readable = false
			continue
		}
		if (function == "Arguments" && len(operation.Arguments) > 0) || (function == "Returns" && hasReturns) {
			this.addError(call, "bidirekt.GraphqlConsumes declares more than one bidirekt.%s: keep one", function)
			readable = false
			continue
		}
		if function == "Arguments" {
			arguments, argumentsReadable := this.readArguments(pkg, call.Args[0])
			operation.Arguments = []model.Reference{arguments}
			readable = argumentsReadable && readable
			continue
		}
		hasReturns = true
		returns, returnsReadable := this.readReturns(pkg, sdkCall{function: function, call: call})
		operation.Returns = []model.Reference{returns}
		readable = returnsReadable && readable
	}
	if !hasReturns && inPlace {
		this.addError(declaration.call, "bidirekt.GraphqlConsumes needs bidirekt.Returns: write the schema the call reads as bidirekt.Returns(...)")
		return
	}
	if readable && hasReturns {
		this.result.Contract.Consumes.Graphql.Operations = append(this.result.Contract.Consumes.Graphql.Operations, operation)
	}
}

func (this *reading) readOperation(pkg *packages.Package, expr ast.Expr, operation *model.Operation) bool {
	call, function, found := callToSDKOption(pkg.TypesInfo, expr, "Query", "Mutation")
	if !found {
		this.addError(expr, "%q is not an operation written in place: write bidirekt.Query(\"<field>\") or bidirekt.Mutation(\"<field>\") as an argument of bidirekt.GraphqlConsumes", types.ExprString(expr))
		return false
	}
	field, readable := this.exprToString(pkg, call.Args[0])
	if readable && field == "" {
		this.addError(call, "the field of bidirekt.%s is empty: write the name of the field the call reads", function)
		return false
	}
	operation.Kind, operation.Field = strings.ToLower(function), field
	return readable
}

func (this *reading) readArguments(pkg *packages.Package, expr ast.Expr) (model.Reference, bool) {
	reference := model.Reference{Location: this.location(expr)}
	typed := pkg.TypesInfo.Types[expr]
	written := types.Unalias(deref(typed.Type))
	named, isNamed := written.(*types.Named)
	if typed.IsNil() {
		this.addError(expr, "nil has no schema of arguments: write a value of the struct of the arguments, as bidirekt.Arguments(PetArgs{})")
		return reference, false
	}
	if _, isStruct := written.Underlying().(*types.Struct); !isNamed || !isStruct || hasMarshaler(written) {
		this.addError(expr, "cannot translate %q as the arguments: declare a struct with the arguments marked with bidirekt:\"field\" and use it in bidirekt.Arguments", typeToText(written, pkg.Types))
		return reference, false
	}
	if declaration := this.typeToGraphqlOnlyDeclaration(named.Origin().Obj()); declaration != "" {
		this.addError(expr, "cannot translate %q as the arguments: it is declared with bidirekt.%s, so declare a struct with the arguments marked with bidirekt:\"field\" and use it in bidirekt.Arguments", typeToText(written, pkg.Types), declaration)
		return reference, false
	}
	node, readable := this.typeToNode(written, typePlace{position: expr.Pos(), pkg: pkg.Types})
	if !readable {
		return reference, false
	}
	reference.Schema = node.Shape.(model.Ref).Schema
	return reference, true
}

// arguments= names its schema by its name in the contract, so only once the tags are read is the type it
// names known.
func (this *reading) readArgumentsTags() {
	byName := this.schemaNamesToTypeNames()
	for variable, node := range this.fieldNodes {
		for _, typeName := range byName[node.Arguments] {
			if declaration := this.typeToGraphqlOnlyDeclaration(typeName); declaration != "" {
				this.addErrorAt(variable.Pos(), "arguments=%s names %q, which is declared with bidirekt.%s: name a struct with the arguments marked with bidirekt:\"field\"", node.Arguments, typeToText(typeName.Type(), variable.Pkg()), declaration)
			}
		}
	}
}

// The schema of the returns is the struct or the enum it names; any other one is named after what it holds,
// as PetList or IntegerOrNull, unless bidirekt.Named names it.
func (this *reading) readReturns(pkg *packages.Package, returns sdkCall) (model.Reference, bool) {
	expr := returns.call.Args[0]
	reference := model.Reference{Location: this.location(expr)}
	name, named, readable := this.optionsToName(pkg, returns, returns.call.Args[1:])
	if !readable {
		return reference, false
	}
	typed := pkg.TypesInfo.Types[expr]
	if typed.IsNil() {
		this.addError(expr, "nil has no schema to return: write a value of the type the call reads, as bidirekt.Returns(Pet{}) or bidirekt.Returns((*Pet)(nil))")
		return reference, false
	}
	place := typePlace{position: expr.Pos(), pkg: pkg.Types}
	node, derivedName, readable := this.typeToReturnsNode(typed.Type, place)
	if !readable {
		return reference, false
	}
	if ref, isRef := node.Shape.(model.Ref); isRef && !node.Nullable {
		if named {
			this.addError(expr, "bidirekt.Returns names the schema %q, whose name bidirekt.Named cannot change: rename it with bidirekt.Schema(..., bidirekt.Named(%q))", ref.Schema, name)
			return reference, false
		}
		reference.Schema = ref.Schema
		return reference, true
	}
	if !named {
		name = derivedName
	}
	this.derivedSchemas = append(this.derivedSchemas, model.NamedSchema{Name: name, Node: node, Location: reference.Location, Derived: true})
	reference.Schema = name
	return reference, true
}

// name is the name the returns takes when it is not a struct or an enum alone.
func (this *reading) typeToReturnsNode(original types.Type, place typePlace) (model.Node, string, bool) {
	written := types.Unalias(original)
	if this.isDeclaredLeaf(written) {
		return this.typeToReturnedLeafNode(original, place)
	}
	_, isPointer := written.Underlying().(*types.Pointer)
	if !isPointer && hasMarshaler(written) {
		this.addErrorAt(place.position, "cannot translate %q as returns: encoding/json writes it with its %s, so declare it as a GraphQL scalar with bidirekt.Scalar[%s](\"<name>\")", typeToText(written, place.pkg), typeToMarshaler(written), typeToText(written, place.pkg))
		return model.Node{}, "", false
	}
	var unwrapped types.Type
	switch shape := written.Underlying().(type) {
	case *types.Pointer:
		unwrapped = shape.Elem()
	case *types.Slice:
		if !isBytes(shape) {
			unwrapped = shape.Elem()
		}
	case *types.Array:
		unwrapped = shape.Elem()
	}
	if unwrapped == nil {
		return this.typeToReturnedLeafNode(original, place)
	}
	leave, entered := this.enterInPlace(original, place)
	if !entered {
		return model.Node{}, "", false
	}
	defer leave()
	node, name, readable := this.typeToReturnsNode(unwrapped, place)
	if isPointer {
		node.Nullable = true
		return node, name + "OrNull", readable
	}
	return model.Node{Shape: model.Array{Items: node}}, name + "List", readable
}

func (this *reading) typeToReturnedLeafNode(original types.Type, place typePlace) (model.Node, string, bool) {
	if !this.isReturnedLeaf(types.Unalias(original), place) {
		return model.Node{}, "", false
	}
	node, readable := this.typeToNode(original, place)
	if !readable {
		return model.Node{}, "", false
	}
	switch shape := node.Shape.(type) {
	case model.Primitive:
		return node, strings.ToUpper(shape.Type[:1]) + shape.Type[1:], true
	case model.Scalar:
		return node, shape.Name, true
	}
	return node, node.Shape.(model.Ref).Schema, true
}

func (this *reading) isDeclaredLeaf(written types.Type) bool {
	named, isNamed := written.(*types.Named)
	if !isNamed {
		return false
	}
	_, isScalar := this.scalarNames[named.Obj()]
	return isScalar || this.isDeclaredUnion(named) || this.enumNames[named.Obj()] != ""
}

func (this *reading) isDeclaredUnion(written types.Type) bool {
	named, isNamed := written.(*types.Named)
	return isNamed && this.unionDeclarations[named.Obj()] != nil
}

func (this *reading) isReturnedLeaf(written types.Type, place typePlace) bool {
	if this.isDeclaredLeaf(written) {
		return true
	}
	_, isNamed := written.(*types.Named)
	_, isStruct := written.Underlying().(*types.Struct)
	_, isBasic := written.Underlying().(*types.Basic)
	switch {
	case isStruct && !isNamed:
		this.addErrorAt(place.position, "cannot translate an anonymous struct as returns: declare a struct with the fields of the contract marked with bidirekt:\"field\" and use it in bidirekt.Returns")
	case isStruct || isBasic:
		return true
	default:
		this.addErrorAt(place.position, "cannot translate %q as returns: return a struct, a type declared with bidirekt.Enum, bidirekt.Scalar or bidirekt.Union, a string, a number or a boolean, in a slice or behind a pointer", typeToText(written, place.pkg))
	}
	return false
}

func (this *reading) readGraph(pkg *packages.Package, declaration sdkCall) {
	name, readable := this.exprToString(pkg, declaration.call.Args[0])
	if !readable {
		return
	}
	if name == "" {
		this.addError(declaration.call, "the graph name of bidirekt.Graph is empty: write bidirekt.Graph(\"<name>\")")
		return
	}
	graph := model.Graph{Name: name, Location: this.location(declaration.call)}
	this.result.Contract.Provides.Graphql.Graphs = append(this.result.Contract.Provides.Graphql.Graphs, graph)
}
