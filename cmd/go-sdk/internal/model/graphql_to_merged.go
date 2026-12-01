package model

import (
	"fmt"
	"slices"
	"strings"
)

func graphqlToMerged(graphql Graphql) (Graphql, []Diagnostic) {
	graphs, errors := graphsToMerged(graphql.Graphs)
	return Graphql{Operations: operationsToMerged(graphql.Operations), Graphs: graphs}, errors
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

// The bidirekt.GraphqlConsumes of the same provider, operation and field are one, which reads every arguments
// and returns they declare, as the same field declared in several contract files does.
func operationsToMerged(operations []Operation) []Operation {
	var merged []Operation
	for _, group := range ValuesToGroups(operations, func(operation Operation) [3]string {
		return [3]string{operation.Provider, operation.Kind, operation.Field}
	}) {
		operation := group[0]
		operation.Arguments, operation.Returns = nil, nil
		var arguments []Reference
		for _, each := range group {
			if len(each.Arguments) == 0 {
				arguments = append(arguments, Reference{})
			}
			arguments = append(arguments, each.Arguments...)
			operation.Returns = append(operation.Returns, each.Returns...)
		}
		if slices.ContainsFunc(arguments, func(reference Reference) bool { return reference.Schema != "" }) {
			operation.Arguments = referencesToMerged(arguments)
		}
		operation.Returns = referencesToMerged(operation.Returns)
		merged = append(merged, operation)
	}
	return merged
}

func referencesToMerged(references []Reference) []Reference {
	slices.SortStableFunc(references, func(a, b Reference) int { return strings.Compare(a.Schema, b.Schema) })
	return slices.CompactFunc(references, func(a, b Reference) bool { return a.Schema == b.Schema })
}

func graphqlToReferences(graphql Graphql) []Reference {
	var references []Reference
	for _, operation := range graphql.Operations {
		for _, arguments := range operation.Arguments {
			if arguments.Schema != "" {
				references = append(references, arguments)
			}
		}
		references = append(references, operation.Returns...)
	}
	return references
}
