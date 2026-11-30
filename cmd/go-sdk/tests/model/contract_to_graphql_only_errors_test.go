package model_test

import (
	"reflect"
	"testing"

	"github.com/bidirekt/go-sdk/cmd/go-sdk/internal/model"
)

func TestRefusesWhatOnlyGraphqlAcceptsOnEveryPathABodyReaches(t *testing.T) {
	routes := model.SourceLocation{File: "/petstore/routes.go", Line: 10}
	clients := model.SourceLocation{File: "/petstore/clients.go", Line: 20}
	queries := model.SourceLocation{File: "/petstore/queries.go", Line: 30}
	dateTime := model.Node{Shape: model.Scalar{Name: "DateTime"}}
	ref := func(schema string) model.Node { return model.Node{Shape: model.Ref{Schema: schema}} }
	object := func(properties ...model.Property) model.Node {
		return model.Node{Shape: model.Object{Properties: properties}}
	}
	contract := model.Contract{
		Provides: model.Protocols{
			Rest: []model.Resource{{Method: "GET", Path: "/visits", Responses: []model.Response{{Status: 200, Body: model.Body{Schema: "VisitList"}}}, Location: routes}},
			Graphql: model.Graphql{Operations: []model.Operation{
				{Kind: "query", Field: "pet", Arguments: &model.Reference{Schema: "PetArgs", Location: queries}, Returns: model.Reference{Schema: "Owner", Location: queries}},
			}},
		},
		Consumes: model.Protocols{Rest: []model.Resource{
			{Provider: "petstore_api", Method: "POST", Path: "/orders", Request: &model.Body{Schema: "Order", Location: clients}, Location: clients},
		}},
		Schemas: []model.NamedSchema{
			{Name: "VisitList", Node: model.Node{Shape: model.Array{Items: dateTime}}},
			{Name: "Order", Node: object(
				model.Property{Name: "prices", Node: model.Node{Shape: model.Map{Values: ref("Finding")}}},
				model.Property{Name: "adopter", Node: ref("Adopter")},
			)},
			{Name: "Finding", Node: model.Node{Shape: model.Union{
				Properties: []model.Property{{Name: "score", Node: model.Node{Shape: model.Primitive{Type: "integer"}}}},
				Members:    []model.UnionMember{{Key: "Pet", Node: ref("Pet")}},
			}}},
			{Name: "Adopter", Node: model.Node{Shape: model.Union{Members: []model.UnionMember{{Key: "Shelter", Node: ref("Shelter")}}}}},
			{Name: "Shelter", Node: object(model.Property{Name: "openedAt", Node: dateTime})},
			{Name: "Pet", Node: object(model.Property{Name: "name", Node: model.Node{Shape: model.Primitive{Type: "string"}}})},
			{Name: "PetArgs", Node: model.Node{Shape: model.Ref{Schema: "PetFilter"}, Nullable: true}},
			{Name: "PetFilter", Node: object(model.Property{Name: "bornAfter", Node: dateTime})},
			{Name: "Owner", Node: object(
				model.Property{Name: "__typename", Node: ref("OwnerName")},
				model.Property{Name: "pets", Node: model.Node{Shape: model.Array{Items: ref("Kennel")}}},
			)},
			{Name: "OwnerName", Node: model.Node{Shape: model.Primitive{Type: "string"}}},
			{Name: "Kennel", Node: model.Node{Shape: model.Union{
				Properties: []model.Property{{Name: "__typename", Node: ref("KennelName")}},
				Members:    []model.UnionMember{{Key: "Pet", Node: ref("Pet")}},
			}}},
			{Name: "KennelName", Node: model.Node{Shape: model.Enum{Members: []string{"Pet"}}}},
		},
	}

	errors := model.ContractToGraphqlOnlyErrors(contract)

	want := []model.Diagnostic{
		{Message: `the response 200 body of GET /visits reaches schemas.VisitList.items, the GraphQL scalar "DateTime", which only GraphQL accepts: a REST body cannot hold it, so use another type there`, Location: routes},
		{Message: `the request body of POST /orders consumed from "petstore_api" reaches schemas.Finding, a union with fields of its own, which only GraphQL accepts: a REST body cannot hold it, so use another type there`, Location: clients},
		{Message: `the request body of POST /orders consumed from "petstore_api" reaches schemas.Shelter.properties.openedAt, the GraphQL scalar "DateTime", which only GraphQL accepts: a REST body cannot hold it, so use another type there`, Location: clients},
		{Message: `the arguments of query pet name "PetArgs", which is nullable: the arguments of a GraphQL field are an object that is never null, so name a struct with the arguments marked with bidirekt:"field"`, Location: queries},
		{Message: `the returns of query pet reaches schemas.Owner.properties.__typename, of type "string": GraphQL names a type by __typename, which is one of the names the consumer knows, so give the field a type declared with bidirekt.Enum`, Location: queries},
	}
	if !reflect.DeepEqual(errors, want) {
		t.Errorf("errors:\ngot:  %#v\nwant: %#v", errors, want)
	}
}
