package reader

import (
	"fmt"
	"go/ast"
	"go/types"
	"slices"

	"github.com/bidirekt/go-sdk/cmd/go-sdk/internal/model"
	"golang.org/x/tools/go/packages"
)

type schemaDeclaration struct {
	typeName  *types.TypeName
	call      *ast.CallExpr
	inProject bool
}

func (this *reading) readSchemaDeclaration(pkg *packages.Package, declaration sdkCall) {
	options, readable := this.optionsToValues(pkg, declaration, declaration.call.Args[1:], "Named", "GraphqlType")
	if !readable {
		return
	}
	value := declaration.call.Args[0]
	written := types.Unalias(deref(pkg.TypesInfo.Types[value].Type))
	name, named := options["Named"]
	graphqlType, graphqlTyped := options["GraphqlType"]
	if !named && !graphqlTyped {
		this.addError(declaration.call, "bidirekt.Schema needs a name: write bidirekt.Schema(%s, bidirekt.Named(\"<name>\")) for the schema, or bidirekt.GraphqlType(\"<name>\") for its GraphQL type", types.ExprString(value))
		return
	}
	typed, isNamed := written.(*types.Named)
	if !isNamed {
		this.addNotASchema(declaration.call, written, pkg.Types)
		return
	}
	typeName := typed.Obj()
	for _, earlier := range this.schemaDeclarations {
		if earlier.typeName == typeName {
			message := "bidirekt.Schema is declared more than once for %q: keep one"
			this.addError(earlier.call, message, typeName.Name())
			this.addError(declaration.call, message, typeName.Name())
			return
		}
	}
	if named {
		this.schemaNames[typeName] = name
	}
	if graphqlTyped {
		this.graphqlTypes[typeName] = graphqlType
	}
	this.schemaDeclarations = append(this.schemaDeclarations, schemaDeclaration{typeName: typeName, call: declaration.call, inProject: this.loaded.inProject[pkg.PkgPath]})
}

// A bidirekt.Schema names a struct with marked fields, a named list or map used as a body, or a type of
// bidirekt.Enum. Outside the project, a list or map may be a body only of another service. Only a struct or
// an enum stands for a GraphQL type.
func (this *reading) readSchemaDeclarationTypes() {
	for _, declaration := range this.schemaDeclarations {
		typed := declaration.typeName.Type().(*types.Named)
		_, isEnum := this.enumNames[declaration.typeName]
		_, isUnion := this.unionDeclarations[declaration.typeName]
		_, isScalar := this.scalarNames[declaration.typeName]
		if isScalar {
			this.addError(declaration.call, "bidirekt.Schema is on %q, which is declared with bidirekt.Scalar: the scalar has the name bidirekt.Scalar gives it, so remove bidirekt.Schema", declaration.typeName.Name())
			continue
		}
		_, isStruct := typed.Underlying().(*types.Struct)
		if _, graphqlTyped := this.graphqlTypes[declaration.typeName]; graphqlTyped && (isUnion || (!isEnum && !isStruct)) {
			this.addError(declaration.call, "bidirekt.GraphqlType is on %q, which is not a struct nor an enum: put it on a struct with fields marked with bidirekt:\"field\" or on a type declared with bidirekt.Enum", typeToText(typed, declaration.typeName.Pkg()))
			continue
		}
		if isEnum || isUnion {
			continue
		}
		switch shape := typed.Underlying().(type) {
		case *types.Slice, *types.Array, *types.Map:
			if this.schemas[declaration.typeName] != nil || !declaration.inProject {
				continue
			}
		case *types.Struct:
			if this.structToFields(shape).marked {
				continue
			}
		}
		this.addNotASchema(declaration.call, typed, declaration.typeName.Pkg())
	}
}

func (this *reading) addNotASchema(call *ast.CallExpr, written types.Type, from *types.Package) {
	this.addError(call, "bidirekt.Schema is on %q, which is not a schema nor an enum: put it on a struct with fields marked with bidirekt:\"field\" or on a type declared with bidirekt.Enum", typeToText(written, from))
}

func (this *reading) readEnum(pkg *packages.Package, declaration sdkCall) {
	if declaration.call.Ellipsis.IsValid() {
		this.addError(declaration.call, "values of bidirekt.Enum must be written in place, one by one: write them without ...")
		return
	}
	signature := pkg.TypesInfo.TypeOf(declaration.call.Fun).(*types.Signature)
	valueType := signature.Params().At(0).Type().(*types.Slice).Elem()
	named, isNamed := types.Unalias(valueType).(*types.Named)
	if !isNamed {
		this.addError(declaration.call, "values of bidirekt.Enum have no named type: declare a string type, as type PetStatus string, and give the values that type")
		return
	}
	typeName := named.Obj()
	if len(declaration.call.Args) == 0 {
		this.addError(declaration.call, "bidirekt.Enum of %q has no values: write the values of the enum as its arguments", typeName.Name())
		return
	}
	var members []string
	readable := true
	for _, arg := range declaration.call.Args {
		member, isString := this.exprToString(pkg, arg)
		switch {
		case !isString:
			readable = false
		case member == "":
			this.addError(arg, "a value of bidirekt.Enum is empty: write the value or remove it")
			readable = false
		case slices.Contains(members, member):
			this.addError(arg, "value %q is declared more than once in bidirekt.Enum: keep one", member)
			readable = false
		}
		members = append(members, member)
	}
	if !this.declaresType(typeName, declaration) || !readable {
		return
	}
	name := this.schemaName(typeName)
	this.enumNames[typeName] = name
	this.schemas[typeName] = &structSchema{
		schema:   model.NamedSchema{Name: name, Node: model.Node{Shape: model.Enum{Members: members}}, Location: this.location(declaration.call)},
		declared: this.loaded.inProject[pkg.PkgPath],
	}
}

func (this *reading) readScalar(pkg *packages.Package, declaration sdkCall) {
	written := types.Unalias(callToTypeArgument(pkg.TypesInfo, declaration.call))
	name, readable := this.exprToString(pkg, declaration.call.Args[0])
	named, isNamed := written.(*types.Named)
	switch {
	case !readable:
		return
	case !isNamed:
		this.addError(declaration.call, "bidirekt.Scalar is on %q, which is not a named type: declare one, as type DateTime string, and write bidirekt.Scalar[DateTime](%q)", typeToText(written, pkg.Types), name)
		return
	case !schemaNamePattern.MatchString(name):
		this.addError(declaration.call, "cannot read %q as the name of bidirekt.Scalar: write the name of the GraphQL scalar, as bidirekt.Scalar[%s](\"DateTime\")", name, typeToText(written, pkg.Types))
		return
	}
	typeName := named.Obj()
	if earlier, declared := this.scalarNames[typeName]; declared {
		if earlier != name {
			message := fmt.Sprintf("bidirekt.Scalar gives %q two names, %q and %q, but a contract field carries one scalar name: keep one", typeName.Name(), earlier, name)
			this.addError(this.typeDeclarations[typeName].call, "%s", message)
			this.addError(declaration.call, "%s", message)
		}
		return
	}
	if this.declaresType(typeName, declaration) {
		this.scalarNames[typeName] = name
	}
}

// A type takes one of bidirekt.Enum, bidirekt.Scalar and bidirekt.Union, once.
func (this *reading) declaresType(typeName *types.TypeName, declaration sdkCall) bool {
	earlier, declared := this.typeDeclarations[typeName]
	if !declared {
		this.typeDeclarations[typeName] = declaration
		return true
	}
	message := fmt.Sprintf("%q is declared with bidirekt.%s and bidirekt.%s: keep one", typeName.Name(), earlier.function, declaration.function)
	if earlier.function == declaration.function {
		message = fmt.Sprintf("bidirekt.%s is declared more than once for %q: keep one", declaration.function, typeName.Name())
	}
	this.addError(earlier.call, "%s", message)
	this.addError(declaration.call, "%s", message)
	return false
}

func callToTypeArgument(info *types.Info, call *ast.CallExpr) types.Type {
	function := ast.Unparen(call.Fun)
	if index, isIndex := function.(*ast.IndexExpr); isIndex {
		function = index.X
	}
	if selector, isSelector := function.(*ast.SelectorExpr); isSelector {
		function = selector.Sel
	}
	return info.Instances[function.(*ast.Ident)].TypeArgs.At(0)
}
