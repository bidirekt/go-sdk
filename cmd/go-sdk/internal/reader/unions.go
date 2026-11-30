package reader

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"github.com/bidirekt/go-sdk/cmd/go-sdk/internal/model"
	"golang.org/x/tools/go/packages"
)

type unionDeclaration struct {
	typeName  *types.TypeName
	members   []unionMember
	call      *ast.CallExpr
	pkg       *types.Package
	inProject bool
}

type unionMember struct {
	written  types.Type
	position token.Pos
}

type unionField struct {
	written  types.Type
	methods  *types.Interface
	union    model.Union
	position token.Pos
	pkg      *types.Package
}

func reachesInterface(written types.Type, visited map[types.Type]bool) bool {
	if visited[written] {
		return false
	}
	visited[written] = true
	switch shape := written.Underlying().(type) {
	case *types.Interface:
		return true
	case *types.Pointer:
		return reachesInterface(shape.Elem(), visited)
	case *types.Slice:
		return reachesInterface(shape.Elem(), visited)
	case *types.Array:
		return reachesInterface(shape.Elem(), visited)
	case *types.Map:
		return reachesInterface(shape.Elem(), visited)
	}
	return false
}

// A member of union= is a schema by its name in the contract: a struct of the contract that implements the
// field's interface, by value or by pointer. A name no schema declares is left to the check of every
// reference.
func (this *reading) readUnionMembers(contractTypeNames []*types.TypeName) {
	known := map[string]bool{}
	structs := map[string][]types.Type{}
	for _, typeName := range contractTypeNames {
		name := this.schemas[typeName].schema.Name
		known[name] = true
		if _, isStruct := typeName.Type().Underlying().(*types.Struct); isStruct {
			structs[name] = append(structs[name], typeName.Type())
		}
	}
	for _, derived := range this.derivedSchemas {
		known[derived.Name] = true
	}
	for _, field := range this.unions {
		for _, member := range field.union.Members {
			name := member.Node.Shape.(model.Ref).Schema
			memberTypes, isStruct := structs[name]
			if !isStruct && known[name] {
				this.addErrorAt(field.position, "the union= lists %q, which is not a struct: list structs with fields marked with bidirekt:\"field\"", name)
			}
			for _, memberType := range memberTypes {
				if !implementsByValueOrPointer(memberType, field.methods) {
					this.addErrorAt(field.position, "the union= lists %q, which does not implement %q: add the methods of %q to %q or to its pointer", name, typeToText(field.written, field.pkg), typeToText(field.written, field.pkg), typeToText(memberType, field.pkg))
				}
			}
		}
	}
}

func (this *reading) readUnion(pkg *packages.Package, declaration sdkCall) {
	if declaration.call.Ellipsis.IsValid() {
		this.addError(declaration.call, "members of bidirekt.Union must be written in place, one by one: write them without ...")
		return
	}
	written := types.Unalias(callToTypeArgument(pkg.TypesInfo, declaration.call))
	named, isNamed := written.(*types.Named)
	methods, isInterface := written.Underlying().(*types.Interface)
	_, isStruct := written.Underlying().(*types.Struct)
	if !isNamed || (!isInterface && !isStruct) || named.TypeArgs().Len() > 0 {
		this.addError(declaration.call, "bidirekt.Union is on %q, which is not an interface nor a struct: declare the union as an interface its members implement, or as a struct with the fields they share marked with bidirekt:\"field\"", typeToText(written, pkg.Types))
		return
	}
	if len(declaration.call.Args) == 0 {
		this.addError(declaration.call, "bidirekt.Union of %q has no members: write a value of each member as its arguments, as bidirekt.Union[%s](Pet{}, Owner{})", named.Obj().Name(), named.Obj().Name())
		return
	}
	union := &unionDeclaration{typeName: named.Obj(), call: declaration.call, pkg: pkg.Types, inProject: this.loaded.inProject[pkg.PkgPath]}
	readable := true
	for _, arg := range declaration.call.Args {
		typed := pkg.TypesInfo.Types[arg]
		member := types.Unalias(deref(typed.Type))
		switch {
		case typed.IsNil():
			this.addError(arg, "nil is not a member of bidirekt.Union: write a value of the struct of the member, as Pet{}")
			readable = false
		case !isNamedStruct(member):
			this.addError(arg, "bidirekt.Union of %q lists %q, which is not a named struct: list structs with fields marked with bidirekt:\"field\"", named.Obj().Name(), typeToText(member, pkg.Types))
			readable = false
		case slices.ContainsFunc(union.members, func(earlier unionMember) bool { return types.Identical(earlier.written, member) }):
			this.addError(arg, "bidirekt.Union of %q lists %q more than once: keep one", named.Obj().Name(), typeToText(member, pkg.Types))
			readable = false
		case isInterface && !implementsByValueOrPointer(member, methods):
			this.addError(arg, "bidirekt.Union of %q lists %q, which does not implement it: add the methods of %q to %q or to its pointer", named.Obj().Name(), typeToText(member, pkg.Types), named.Obj().Name(), typeToText(member, pkg.Types))
			readable = false
		}
		union.members = append(union.members, unionMember{written: member, position: arg.Pos()})
	}
	if this.declaresType(named.Obj(), declaration) && readable {
		this.unionDeclarations[named.Obj()] = union
		this.unionsInOrder = append(this.unionsInOrder, union)
	}
}

// A union of the project is written even when nothing references it, as a struct is.
func (this *reading) readProjectUnions() {
	for _, union := range this.unionsInOrder {
		if union.inProject {
			this.unionToSchema(union)
		}
	}
}

// Each member is a ref to the schema of its struct, keyed by that schema's name; a struct union keeps its
// marked fields as the properties every member has.
func (this *reading) unionToSchema(union *unionDeclaration) *structSchema {
	if schema, found := this.schemas[union.typeName]; found {
		return schema
	}
	schema := &structSchema{
		schema:   model.NamedSchema{Name: this.schemaName(union.typeName), Location: this.location(union.call)},
		declared: union.inProject,
	}
	this.schemas[union.typeName] = schema
	outer := this.inProgress
	this.inProgress = map[string]bool{}
	defer func() { this.inProgress = outer }()
	shape := model.Union{}
	if fields, isStruct := union.typeName.Type().Underlying().(*types.Struct); isStruct {
		shape.Properties = this.structToObject(fields, schema.schema.Name).Shape.(model.Object).Properties
	}
	for _, member := range union.members {
		node, readable := this.typeToNode(member.written, typePlace{position: member.position, pkg: union.pkg})
		if !readable {
			continue
		}
		ref, isRef := node.Shape.(model.Ref)
		if !isRef {
			this.addErrorAt(member.position, "bidirekt.Union of %q lists %q, which is declared with bidirekt.Scalar: list structs with fields marked with bidirekt:\"field\"", union.typeName.Name(), typeToText(member.written, union.pkg))
			continue
		}
		shape.Members = append(shape.Members, model.UnionMember{Key: ref.Schema, Node: node})
	}
	schema.schema.Node = model.Node{Shape: shape}
	return schema
}

func implementsByValueOrPointer(member types.Type, methods *types.Interface) bool {
	return types.Implements(member, methods) || types.Implements(types.NewPointer(member), methods)
}

func isNamedStruct(written types.Type) bool {
	_, isNamed := written.(*types.Named)
	_, isStruct := written.Underlying().(*types.Struct)
	return isNamed && isStruct
}
