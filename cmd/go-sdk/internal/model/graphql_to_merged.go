package model

import (
	"fmt"
	"slices"
)

func graphqlToMerged(graphql Graphql) (Graphql, []Diagnostic) {
	graphs, errors := graphsToMerged(graphql.Graphs)
	operations, operationErrors := operationsToMerged(graphql.Operations)
	return Graphql{Operations: operations, Graphs: graphs}, slices.Concat(errors, operationErrors)
}

// Every bidirekt.Graph of a service declares the one graph it is part of.
func graphsToMerged(graphs []Graph) ([]Graph, []Diagnostic) {
	if len(graphs) == 0 {
		return nil, nil
	}
	var errors []Diagnostic
	first := graphs[0]
	for _, other := range graphs[1:] {
		if other.Name == first.Name {
			continue
		}
		message := fmt.Sprintf("the graph is declared as %q and %q: declare one graph name in every bidirekt.Graph", first.Name, other.Name)
		errors = append(errors, Diagnostic{Message: message, Location: first.Location}, Diagnostic{Message: message, Location: other.Location})
	}
	return []Graph{first}, errors
}

// The bidirekt.GraphqlConsumes of the same provider, operation and field are one, and declare the same
// arguments and returns.
func operationsToMerged(operations []Operation) ([]Operation, []Diagnostic) {
	var merged []Operation
	var errors []Diagnostic
	for _, group := range ValuesToGroups(operations, func(operation Operation) [3]string {
		return [3]string{operation.Provider, operation.Kind, operation.Field}
	}) {
		first := group[0]
		named := fmt.Sprintf("%s %s consumed from %q", first.Kind, first.Field, first.Provider)
		for _, other := range group[1:] {
			errors = append(errors, usesToConflicts("arguments", first.Arguments, other.Arguments, first, other, named)...)
			errors = append(errors, usesToConflicts("returns", &first.Returns, &other.Returns, first, other, named)...)
		}
		merged = append(merged, first)
	}
	return merged, errors
}

func usesToConflicts(use string, firstUse, otherUse *Reference, first, other Operation, named string) []Diagnostic {
	switch {
	case firstUse == nil && otherUse == nil:
		return nil
	case firstUse == nil || otherUse == nil:
		message := fmt.Sprintf("%s of %s is declared in one bidirekt.GraphqlConsumes and not in another: declare the same %s in every bidirekt.GraphqlConsumes", use, named, use)
		return []Diagnostic{{Message: message, Location: useToLocation(firstUse, first)}, {Message: message, Location: useToLocation(otherUse, other)}}
	case firstUse.Schema == otherUse.Schema:
		return nil
	}
	message := fmt.Sprintf("%s of %s is declared as %q and %q: declare the same %s in every bidirekt.GraphqlConsumes", use, named, firstUse.Schema, otherUse.Schema, use)
	return []Diagnostic{{Message: message, Location: firstUse.Location}, {Message: message, Location: otherUse.Location}}
}

func useToLocation(use *Reference, operation Operation) SourceLocation {
	if use == nil {
		return operation.Location
	}
	return use.Location
}

func graphqlToReferences(graphql Graphql) []Reference {
	var references []Reference
	for _, operation := range graphql.Operations {
		if operation.Arguments != nil {
			references = append(references, *operation.Arguments)
		}
		references = append(references, operation.Returns)
	}
	return references
}
