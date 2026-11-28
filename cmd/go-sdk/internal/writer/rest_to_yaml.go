package writer

import (
	"cmp"
	"slices"
	"strings"

	"github.com/bidirekt/go-sdk/cmd/go-sdk/internal/model"
)

func resourcesToSortedGroups(resources []model.Resource, resourceToKey func(model.Resource) string) [][]model.Resource {
	groups := model.ValuesToGroups(resources, resourceToKey)
	slices.SortFunc(groups, func(a, b []model.Resource) int { return strings.Compare(resourceToKey(a[0]), resourceToKey(b[0])) })
	return groups
}

func resourcesToYaml(resources []model.Resource) *yamlMap {
	endpoints := &yamlMap{}
	for _, group := range resourcesToSortedGroups(resources, func(resource model.Resource) string { return resource.Path }) {
		atPath := slices.SortedStableFunc(slices.Values(group), func(a, b model.Resource) int {
			return strings.Compare(strings.ToLower(a.Method), strings.ToLower(b.Method))
		})
		methods := &yamlMap{}
		for _, resource := range atPath {
			methods.add(nameKey(strings.ToLower(resource.Method)), resourceToYaml(resource))
		}
		endpoints.add(nameKey(group[0].Path), methods)
	}
	return endpoints
}

func resourceToYaml(resource model.Resource) *yamlMap {
	interaction := &yamlMap{}
	if resource.Request != nil {
		interaction.add(nameKey("request"), bodyToYaml(*resource.Request))
	}
	byStatus := slices.SortedStableFunc(slices.Values(resource.Responses), func(a, b model.Response) int {
		return cmp.Compare(a.Status, b.Status)
	})
	responses := &yamlMap{}
	for _, response := range byStatus {
		responses.add(statusKey(response.Status), bodyToYaml(response.Body))
	}
	interaction.add(nameKey("responses"), responses)
	return interaction
}

func bodyToYaml(body model.Body) yamlValue {
	if body.Schema == "" {
		return nullValue{}
	}
	return scalar(body.Schema)
}
