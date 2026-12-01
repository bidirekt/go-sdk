package reader

import (
	"fmt"
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/packages"
)

var optionsInPlace = map[string][]string{
	"RestProvides":    {"Request", "Response"},
	"RestConsumes":    {"Request", "Response"},
	"GraphqlConsumes": {"Query", "Mutation", "Arguments", "Returns"},
	"Request":         {"Named"},
	"Response":        {"Named"},
	"Schema":          {"Named", "GraphqlType"},
	"Returns":         {"Named"},
}

func (this *reading) packageToCallsWithArgumentsInPlace(pkg *packages.Package) []sdkCall {
	var calls []sdkCall
	for _, call := range packageToCalls(pkg) {
		if isMultiValueCall(pkg.TypesInfo, call.call) {
			this.addError(call.call, "arguments of bidirekt.%s must be written in place, one by one: write them instead of %q", call.function, types.ExprString(call.call.Args[0]))
			continue
		}
		calls = append(calls, call)
	}
	return calls
}

func (this *reading) readOptionsInPlace(each packageCalls) {
	info := each.pkg.TypesInfo
	inPlace := map[*ast.CallExpr]bool{}
	for _, call := range each.calls {
		for _, arg := range call.call.Args {
			if option, _, found := callToSDKOption(info, arg, optionsInPlace[call.function]...); found {
				inPlace[option] = true
			}
		}
	}
	for _, call := range each.calls {
		if inPlace[call.call] {
			continue
		}
		switch call.function {
		case "Request", "Response":
			this.addError(call.call, "bidirekt.%s must be written in place, as an argument of bidirekt.RestProvides or bidirekt.RestConsumes", call.function)
		case "Named":
			this.addError(call.call, "bidirekt.Named must be written in place, as an argument of bidirekt.Request, bidirekt.Response, bidirekt.Schema or bidirekt.Returns")
		case "GraphqlType":
			this.addError(call.call, "bidirekt.GraphqlType must be written in place, as an argument of bidirekt.Schema")
		case "Query", "Mutation", "Arguments", "Returns":
			this.addError(call.call, "bidirekt.%s must be written in place, as an argument of bidirekt.GraphqlConsumes", call.function)
		}
	}
}

// optionsToName reads the one bidirekt.Named an owner may take: named is false without it.
func (this *reading) optionsToName(pkg *packages.Package, owner sdkCall, options []ast.Expr) (name string, named bool, readable bool) {
	values, readable := this.optionsToValues(pkg, owner, options, "Named")
	name, named = values["Named"]
	return name, named, readable
}

var optionNames = map[string]string{"Named": "the schema", "GraphqlType": "the GraphQL type"}

// optionsToValues reads the options of functions an owner may take, each once, by function: a function
// without an option is absent.
func (this *reading) optionsToValues(pkg *packages.Package, owner sdkCall, options []ast.Expr, functions ...string) (map[string]string, bool) {
	if owner.call.Ellipsis.IsValid() {
		this.addError(owner.call, "options of bidirekt.%s must be written in place, one by one: write them without ...", owner.function)
		return nil, false
	}
	values, readable := map[string]string{}, true
	for _, option := range options {
		call, function, found := callToSDKOption(pkg.TypesInfo, option, functions...)
		if !found {
			var written []string
			for _, function := range functions {
				written = append(written, fmt.Sprintf("bidirekt.%s(\"<name>\")", function))
			}
			this.addError(option, "%q is not an option written in place: write %s as an argument of bidirekt.%s", types.ExprString(option), strings.Join(written, " or "), owner.function)
			readable = false
			continue
		}
		value, isString := this.exprToString(pkg, call.Args[0])
		_, declared := values[function]
		switch {
		case !isString:
			readable = false
		case declared:
			this.addError(call, "bidirekt.%s is declared more than once in this bidirekt.%s: keep one", function, owner.function)
			readable = false
		case value == "":
			this.addError(call, "bidirekt.%s is empty: write the name of %s", function, optionNames[function])
			readable = false
		}
		values[function] = value
	}
	return values, readable
}
