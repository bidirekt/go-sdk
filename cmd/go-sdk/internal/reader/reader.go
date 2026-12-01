package reader

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"github.com/bidirekt/go-sdk/cmd/go-sdk/internal/model"
	"golang.org/x/tools/go/packages"
)

type Result struct {
	Contract model.Contract
	Errors   []model.Diagnostic
	Warnings []model.Diagnostic
}

type packageCalls struct {
	pkg   *packages.Package
	calls []sdkCall
}

type reading struct {
	project            Project
	loaded             loadedPackages
	result             Result
	schemaNames        map[*types.TypeName]string
	graphqlTypes       map[*types.TypeName]string
	schemaDeclarations []schemaDeclaration
	enumNames          map[*types.TypeName]string
	scalarNames        map[*types.TypeName]string
	unionDeclarations  map[*types.TypeName]*unionDeclaration
	unionsInOrder      []*unionDeclaration
	typeDeclarations   map[*types.TypeName]sdkCall
	unions             []unionField
	restBodies         []restBody
	schemas            map[*types.TypeName]*structSchema
	derivedSchemas     []model.NamedSchema
	embeddedNames      map[*types.TypeName]bool
	directFields       map[*types.Struct][]*directField
	jsonFields         map[*types.Struct]structFields
	fieldNodes         map[*types.Var]model.Node
	inProgress         map[string]bool
	recursiveSchemas   map[*types.TypeName]*structSchema
}

func ProjectToResult(project Project) Result {
	loaded, diagnostics := projectToLoadedPackages(project)
	if len(diagnostics) > 0 {
		return Result{Errors: diagnostics}
	}
	reading := &reading{
		project:           project,
		loaded:            loaded,
		schemaNames:       map[*types.TypeName]string{},
		graphqlTypes:      map[*types.TypeName]string{},
		enumNames:         map[*types.TypeName]string{},
		scalarNames:       map[*types.TypeName]string{},
		unionDeclarations: map[*types.TypeName]*unionDeclaration{},
		typeDeclarations:  map[*types.TypeName]sdkCall{},
		schemas:           map[*types.TypeName]*structSchema{},
		embeddedNames:     map[*types.TypeName]bool{},
		directFields:      map[*types.Struct][]*directField{},
		jsonFields:        map[*types.Struct]structFields{},
		fieldNodes:        map[*types.Var]model.Node{},
		inProgress:        map[string]bool{},
		recursiveSchemas:  map[*types.TypeName]*structSchema{},
	}
	reading.read()
	return reading.result
}

func (this *reading) read() {
	var importing []*packages.Package
	for _, pkg := range this.loaded.packages {
		if packageImportsSDK(pkg) {
			importing = append(importing, pkg)
		}
	}
	if this.stopsOnGoErrors(importing) {
		return
	}
	var declaring []packageCalls
	for _, pkg := range importing {
		declaring = append(declaring, packageCalls{pkg: pkg, calls: this.packageToCallsWithArgumentsInPlace(pkg)})
	}
	for _, each := range declaring {
		this.renameDeprecatedCallsInPlace(each)
		this.readOptionsInPlace(each)
	}
	this.readCalls(declaring, this.readSchemaDeclaration, "Schema")
	this.readCalls(declaring, this.readEnum, "Enum")
	this.readCalls(declaring, this.readScalar, "Scalar")
	this.readCalls(declaring, this.readUnion, "Union")
	var project []packageCalls
	for _, each := range declaring {
		if this.loaded.inProject[each.pkg.PkgPath] {
			project = append(project, each)
		}
	}
	this.readProjectStructs()
	this.readProjectUnions()
	this.readCalls(project, this.readResource, "RestProvides", "RestConsumes")
	this.readCalls(project, this.readGraphqlConsumes, "GraphqlConsumes")
	this.readCalls(project, this.readGraph, "Graph")
	this.readSchemaDeclarationTypes()
	this.readTagReferences()
	this.readRestBodiesThroughTags()
	this.readArgumentsTags()
	contractTypeNames := this.schemasToContractTypeNames()
	var schemaPackages []*packages.Package
	for _, typeName := range contractTypeNames {
		if pkg, found := this.loaded.byPath[typeName.Pkg().Path()]; found {
			schemaPackages = append(schemaPackages, pkg)
		}
	}
	if this.stopsOnGoErrors(schemaPackages) {
		return
	}
	this.readUnionMembers(contractTypeNames)
	this.typeNamesToContract(contractTypeNames)
}

var deprecatedToCurrent = map[string]string{
	"Provides": "RestProvides",
	"Consumes": "RestConsumes",
}

func (this *reading) renameDeprecatedCallsInPlace(each packageCalls) {
	for index, call := range each.calls {
		current, deprecated := deprecatedToCurrent[call.function]
		if !deprecated {
			continue
		}
		if this.loaded.inProject[each.pkg.PkgPath] {
			this.addWarningAt(call.call.Pos(), "bidirekt.%s is deprecated: write bidirekt.%s", call.function, current)
		}
		each.calls[index].function = current
	}
}

func (this *reading) stopsOnGoErrors(roots []*packages.Package) bool {
	goErrors := packagesToGoErrors(roots, this.project.Dir)
	if len(goErrors) > 0 {
		this.result = Result{Errors: goErrors}
	}
	return len(goErrors) > 0
}

func (this *reading) readCalls(declaring []packageCalls, read func(*packages.Package, sdkCall), functions ...string) {
	for _, each := range declaring {
		for _, call := range each.calls {
			if slices.Contains(functions, call.function) {
				read(each.pkg, call)
			}
		}
	}
}

func (this *reading) location(node ast.Node) model.SourceLocation {
	return this.locationAt(node.Pos())
}

func (this *reading) addError(node ast.Node, format string, arguments ...any) {
	this.addErrorAt(node.Pos(), format, arguments...)
}

func (this *reading) addErrorAt(position token.Pos, format string, arguments ...any) {
	this.result.Errors = append(this.result.Errors, model.Diagnostic{Message: fmt.Sprintf(format, arguments...), Location: this.locationAt(position)})
}

func (this *reading) addWarningAt(position token.Pos, format string, arguments ...any) {
	this.result.Warnings = append(this.result.Warnings, model.Diagnostic{Message: fmt.Sprintf(format, arguments...), Location: this.locationAt(position)})
}

// A file whose import block does not parse lists no import, but its syntax keeps the import spec.
func packageImportsSDK(pkg *packages.Package) bool {
	if _, found := pkg.Imports[sdkPath]; found {
		return true
	}
	for _, file := range pkg.Syntax {
		for _, spec := range file.Imports {
			if strings.Trim(spec.Path.Value, "\"`") == sdkPath {
				return true
			}
		}
	}
	return false
}

func (this *reading) schemaName(name *types.TypeName) string {
	if declared, found := this.schemaNames[name]; found {
		return declared
	}
	return name.Name()
}
