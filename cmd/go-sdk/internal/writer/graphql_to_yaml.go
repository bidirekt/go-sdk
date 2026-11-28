package writer

import (
	"slices"
	"strings"

	"github.com/bidirekt/go-sdk/cmd/go-sdk/internal/model"
)

var operationKinds = []string{"query", "mutation"}

func graphqlToYaml(graphql model.Graphql) *yamlMap {
	block := &yamlMap{}
	if len(graphql.Graphs) > 0 {
		block.add(nameKey("graph"), scalar(graphql.Graphs[0].Name))
	}
	for _, kind := range operationKinds {
		ofKind := slices.DeleteFunc(slices.Clone(graphql.Operations), func(operation model.Operation) bool { return operation.Kind != kind })
		if len(ofKind) == 0 {
			continue
		}
		slices.SortStableFunc(ofKind, func(a, b model.Operation) int { return strings.Compare(a.Field, b.Field) })
		fields := &yamlMap{}
		for _, operation := range ofKind {
			fields.add(nameKey(operation.Field), operationToYaml(operation))
		}
		block.add(nameKey(kind), fields)
	}
	return block
}

func operationToYaml(operation model.Operation) *yamlMap {
	field := &yamlMap{}
	if operation.Arguments != nil {
		field.add(nameKey("arguments"), scalar(operation.Arguments.Schema))
	}
	field.add(nameKey("returns"), scalar(operation.Returns.Schema))
	return field
}
