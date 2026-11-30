package reader

import (
	"go/token"
	"go/types"

	"github.com/bidirekt/go-sdk/cmd/go-sdk/internal/model"
)

type typePlace struct {
	position token.Pos
	pkg      *types.Package
	union    *model.Union
	body     bool
}

func (this *reading) fieldToNode(field *directField) model.Node {
	if cached, found := this.fieldNodes[field.variable]; found {
		return cached
	}
	written := field.variable.Type()
	options := field.tag.options
	node, byTag := fieldToTagNode(field)
	switch {
	case byTag:
	case options.union != nil && !reachesInterface(written, map[types.Type]bool{}):
		this.addErrorAt(field.variable.Pos(), "cannot place the union= in %q: write it on a field whose type, items or values are an interface", typeToText(written, field.variable.Pkg()))
	default:
		node, _ = this.typeToNode(written, typePlace{position: field.variable.Pos(), pkg: field.variable.Pkg(), union: options.union})
	}
	if field.omitEmpty || field.omitZero {
		node.Nullable = false
	}
	node.Optional = field.omitZero || (field.omitEmpty && isOmittedWhenEmpty(written))
	if options.optional != nil {
		node.Optional = *options.optional
	}
	if options.nullable != nil {
		node.Nullable = *options.nullable
	}
	node.Description = options.description
	node.Arguments = options.arguments
	this.fieldNodes[field.variable] = node
	return node
}

// The tag decides a marked field first: unreadable, type=, scalar= and ,string write it in place of its Go
// type; byTag is false when the field is written from its Go type, with the members union= lists.
func fieldToTagNode(field *directField) (model.Node, bool) {
	written := field.variable.Type()
	options := field.tag.options
	switch {
	case len(field.tag.errors) > 0:
		return model.Node{}, true
	case options.declared != nil:
		node := *options.declared
		node.Nullable = isPointer(written)
		return node, true
	case options.scalar != "":
		return typeToScalarNode(written, options.scalar), true
	case field.quoted:
		return model.Node{Shape: model.Primitive{Type: "string"}, Nullable: isPointer(written)}, true
	}
	return model.Node{}, false
}

// A scalar replaces the type the list and the pointers hold.
func typeToScalarNode(written types.Type, name string) model.Node {
	switch shape := types.Unalias(written).Underlying().(type) {
	case *types.Pointer:
		node := typeToScalarNode(shape.Elem(), name)
		node.Nullable = true
		return node
	case *types.Slice:
		if !isBytes(shape) {
			return model.Node{Shape: model.Array{Items: typeToScalarNode(shape.Elem(), name)}}
		}
	case *types.Array:
		return model.Node{Shape: model.Array{Items: typeToScalarNode(shape.Elem(), name)}}
	}
	return model.Node{Shape: model.Scalar{Name: name}}
}

// A slice, array or map type that contains itself is a schema of its own, a ref where it contains itself.
func (this *reading) typeToNode(original types.Type, place typePlace) (model.Node, bool) {
	collection, isCollection := typeToNamedCollection(original)
	if isCollection && this.isRecursive(collection) {
		return this.recursiveToRef(collection, place)
	}
	leave, entered := this.enterInPlace(original, place)
	if !entered {
		return model.Node{}, false
	}
	node, readable := this.typeToNodeInPlace(original, place)
	leave()
	if !isCollection || this.recursiveSchemas[collection.Obj()] == nil {
		return node, readable
	}
	schema := this.recursiveSchemas[collection.Obj()]
	schema.schema.Node = node
	this.schemas[collection.Obj()] = schema
	return model.Node{Shape: model.Ref{Schema: schema.schema.Name}}, readable
}

func typeToNamedCollection(original types.Type) (*types.Named, bool) {
	named, isNamed := types.Unalias(original).(*types.Named)
	if !isNamed {
		return nil, false
	}
	switch named.Underlying().(type) {
	case *types.Slice, *types.Array, *types.Map:
		return named, true
	}
	return nil, false
}

// A collection is recursive once it is met inside itself, while it is written in place.
func (this *reading) isRecursive(collection *types.Named) bool {
	return this.recursiveSchemas[collection.Obj()] != nil || this.inProgress[types.TypeString(collection, nil)]
}

func (this *reading) recursiveToRef(collection *types.Named, place typePlace) (model.Node, bool) {
	if collection.TypeArgs().Len() > 0 {
		this.addErrorAt(place.position, "cannot translate recursive generic type %q: declare it without type parameters, as type Tree []Tree, and use it instead", typeToText(collection, place.pkg))
		return model.Node{}, false
	}
	typeName := collection.Obj()
	schema := this.recursiveSchemas[typeName]
	if schema == nil {
		schema = &structSchema{schema: model.NamedSchema{Name: this.schemaName(typeName), Location: this.locationAt(typeName.Pos())}}
		this.recursiveSchemas[typeName] = schema
	}
	schema.referenced = true
	return model.Node{Shape: model.Ref{Schema: schema.schema.Name}}, true
}

func (this *reading) typeToNodeInPlace(original types.Type, place typePlace) (model.Node, bool) {
	written := types.Unalias(original)
	if pointer, isPointer := written.Underlying().(*types.Pointer); isPointer {
		node, readable := this.typeToNode(pointer.Elem(), place)
		node.Nullable = true
		return node, readable
	}
	if named, isNamed := written.(*types.Named); isNamed {
		if isJSONNumber(named) {
			return primitiveNode("number"), true
		}
		if enum, found := this.enumNames[named.Obj()]; found {
			this.schemas[named.Obj()].referenced = true
			return model.Node{Shape: model.Ref{Schema: enum}}, true
		}
		if scalar, found := this.scalarNames[named.Obj()]; found {
			return model.Node{Shape: model.Scalar{Name: scalar}}, true
		}
		if union, found := this.unionDeclarations[named.Obj()]; found {
			if place.union != nil {
				this.addErrorAt(place.position, "%q is declared with bidirekt.Union, which lists its members: remove union= from the field", typeToText(original, place.pkg))
				return model.Node{}, false
			}
			schema := this.unionToSchema(union)
			schema.referenced = true
			return model.Node{Shape: model.Ref{Schema: schema.schema.Name}}, true
		}
	}
	if hasMarshaler(written) {
		return this.untranslatable(original, place)
	}
	switch shape := written.Underlying().(type) {
	case *types.Basic:
		return this.basicToNode(original, shape, place)
	case *types.Slice:
		if isBytes(shape) {
			return this.untranslatable(original, place)
		}
		items, readable := this.typeToNode(shape.Elem(), place)
		return model.Node{Shape: model.Array{Items: items}}, readable
	case *types.Array:
		items, readable := this.typeToNode(shape.Elem(), place)
		return model.Node{Shape: model.Array{Items: items}}, readable
	case *types.Map:
		if basic, isBasic := shape.Key().Underlying().(*types.Basic); !isBasic || basic.Info()&types.IsString == 0 {
			if place.body {
				this.addErrorAt(place.position, "cannot translate %q in a body: a map key must be a string, so give the map a string key type", typeToText(original, place.pkg))
				return model.Node{}, false
			}
			this.addErrorAt(place.position, "cannot translate %q to a contract type: a map key must be a string, or declare it with bidirekt:\"field type=map values=<type>\"", typeToText(original, place.pkg))
			return model.Node{}, false
		}
		values, readable := this.typeToNode(shape.Elem(), place)
		return model.Node{Shape: model.Map{Values: values}}, readable
	case *types.Struct:
		return this.structTypeToNode(written, shape, place)
	case *types.Interface:
		if place.union != nil {
			this.unions = append(this.unions, unionField{written: original, methods: shape, union: *place.union, position: place.position, pkg: place.pkg})
			return model.Node{Shape: *place.union}, true
		}
	}
	return this.untranslatable(original, place)
}

func (this *reading) basicToNode(written types.Type, basic *types.Basic, place typePlace) (model.Node, bool) {
	info := basic.Info()
	switch {
	case basic.Kind() == types.Invalid:
		return model.Node{}, false
	case info&types.IsBoolean != 0:
		return primitiveNode("boolean"), true
	case info&types.IsString != 0:
		return primitiveNode("string"), true
	case info&types.IsInteger != 0:
		return primitiveNode("integer"), true
	case info&types.IsFloat != 0:
		return primitiveNode("number"), true
	}
	return this.untranslatable(written, place)
}

func (this *reading) structTypeToNode(written types.Type, fields *types.Struct, place typePlace) (model.Node, bool) {
	named, isNamed := written.(*types.Named)
	if !isNamed {
		if !this.structToFields(fields).marked {
			this.addErrorAt(place.position, "cannot translate an anonymous struct without marked fields: mark the fields of the contract with bidirekt:\"field\"")
			return model.Node{}, false
		}
		return this.structToObject(fields, ""), true
	}
	if named.TypeArgs().Len() > 0 {
		this.addErrorAt(place.position, "cannot translate generic type %q: declare a struct without type parameters, with its fields marked with bidirekt:\"field\", and use it as the type", typeToText(written, place.pkg))
		return model.Node{}, false
	}
	schema := this.namedToSchema(named)
	if schema == nil {
		typeName := named.Obj()
		if typeName.Pkg() != nil && !this.loaded.local[typeName.Pkg().Path()] {
			this.addErrorAt(place.position, "cannot translate struct %q of package %q: declare a struct of your own with the fields of the contract marked with bidirekt:\"field\"", typeName.Name(), typeName.Pkg().Path())
			return model.Node{}, false
		}
		this.addErrorAt(place.position, "cannot translate struct %q: mark the fields of the contract with bidirekt:\"field\"", typeName.Name())
		return model.Node{}, false
	}
	schema.referenced = true
	return model.Node{Shape: model.Ref{Schema: schema.schema.Name}}, true
}

// A struct is a ref to its schema; any other named type is written in place, so one that contains
// itself would never end.
func (this *reading) enterInPlace(original types.Type, place typePlace) (func(), bool) {
	named, isNamed := types.Unalias(original).(*types.Named)
	if !isNamed {
		return func() {}, true
	}
	if _, isStruct := named.Underlying().(*types.Struct); isStruct {
		return func() {}, true
	}
	instance := types.TypeString(named, nil)
	if this.inProgress[instance] {
		this.addErrorAt(place.position, "cannot translate recursive type %q: only a struct can contain itself, so declare a struct with its fields marked with bidirekt:\"field\" and use it instead", typeToText(original, place.pkg))
		return nil, false
	}
	this.inProgress[instance] = true
	return func() { delete(this.inProgress, instance) }, true
}

func (this *reading) untranslatable(written types.Type, place typePlace) (model.Node, bool) {
	if place.body {
		this.addErrorAt(place.position, "cannot translate %q in a body: %sdeclare a struct with the fields of the contract marked with bidirekt:\"field\" and use it in the body", typeToText(written, place.pkg), marshalerToReason(written))
		return model.Node{}, false
	}
	this.addErrorAt(place.position, "cannot translate %q to a contract type: declare it with bidirekt:\"field type=<type>\"", typeToText(written, place.pkg))
	return model.Node{}, false
}

func hasMarshaler(written types.Type) bool {
	return typeToMarshaler(written) != ""
}

func typeToMarshaler(written types.Type) string {
	written = types.Unalias(written)
	for _, method := range []string{"MarshalJSON", "MarshalText"} {
		for _, candidate := range []types.Type{written, types.NewPointer(written)} {
			if types.NewMethodSet(candidate).Lookup(nil, method) != nil {
				return method
			}
		}
	}
	return ""
}

func marshalerToReason(written types.Type) string {
	if method := typeToMarshaler(written); method != "" {
		return "encoding/json writes it with its " + method + ", so "
	}
	return ""
}

func isJSONNumber(named *types.Named) bool {
	typeName := named.Obj()
	return typeName.Pkg() != nil && typeName.Pkg().Path() == "encoding/json" && typeName.Name() == "Number"
}

func isPointer(written types.Type) bool {
	_, pointer := written.Underlying().(*types.Pointer)
	return pointer
}

func isOmittedWhenEmpty(written types.Type) bool {
	switch written.Underlying().(type) {
	case *types.Basic, *types.Slice, *types.Map, *types.Pointer, *types.Interface:
		return true
	}
	return false
}

func primitiveNode(name string) model.Node {
	return model.Node{Shape: model.Primitive{Type: name}}
}

func typeToText(written types.Type, from *types.Package) string {
	return types.TypeString(written, func(pkg *types.Package) string {
		if pkg == from {
			return ""
		}
		return pkg.Name()
	})
}
