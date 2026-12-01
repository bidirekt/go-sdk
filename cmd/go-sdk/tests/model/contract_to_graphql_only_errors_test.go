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
				{Kind: "query", Field: "pet", Arguments: []model.Reference{{Schema: "PetArgs", Location: queries}}, Returns: []model.Reference{{Schema: "Owner", Location: queries}}},
				{Kind: "query", Field: "owner", Arguments: []model.Reference{{Schema: "OwnerArgs", Location: queries}}, Returns: []model.Reference{{Schema: "Owner", Location: queries}}},
			}},
		},
		Consumes: model.Protocols{Rest: []model.Resource{
			{Provider: "petstore_api", Method: "POST", Path: "/orders", Request: &model.Body{Schema: "Order", Location: clients}, Location: clients},
		}},
		Schemas: []model.NamedSchema{
			{Name: "VisitList", Node: model.Node{Shape: model.Array{Items: dateTime}}},
			{Name: "Order", Node: model.Node{Shape: model.Object{GraphqlType: "OrderInput", Properties: []model.Property{
				{Name: "prices", Node: model.Node{Shape: model.Map{Values: ref("Finding")}}},
				{Name: "adopter", Node: ref("Adopter")},
				{Name: "status", Node: ref("OrderStatus")},
			}}}},
			{Name: "OrderStatus", Node: model.Node{Shape: model.Enum{Members: []string{"placed"}, GraphqlType: "OrderStatus"}}},
			{Name: "Finding", Node: model.Node{Shape: model.Union{
				Properties: []model.Property{{Name: "score", Node: model.Node{Shape: model.Primitive{Type: "integer"}}}},
				Members:    []model.UnionMember{{Key: "Pet", Node: ref("Pet")}},
			}}},
			{Name: "Adopter", Node: model.Node{Shape: model.Union{Members: []model.UnionMember{{Key: "Shelter", Node: ref("Shelter")}}}}},
			{Name: "Shelter", Node: object(model.Property{Name: "openedAt", Node: dateTime})},
			{Name: "Pet", Node: object(model.Property{Name: "name", Node: model.Node{Shape: model.Primitive{Type: "string"}}})},
			{Name: "PetArgs", Node: model.Node{Shape: model.Ref{Schema: "PetFilter"}, Nullable: true}},
			{Name: "PetFilter", Node: model.Node{Shape: model.Object{GraphqlType: "PetFilterInput", Properties: []model.Property{{Name: "bornAfter", Node: dateTime}}}}},
			{Name: "OwnerArgs", Node: model.Node{Shape: model.Object{GraphqlType: "OwnerInput", Properties: []model.Property{{Name: "filter", Node: ref("PetFilter")}}}}},
			{Name: "Owner", Node: object(
				model.Property{Name: "__typename", Node: ref("OwnerName")},
				model.Property{Name: "pets", Node: model.Node{Shape: model.Array{Items: ref("Kennel")}}},
				model.Property{Name: "toys", Node: model.Node{Shape: model.Array{Items: ref("Toy")}}},
			)},
			{Name: "Toy", Node: object(model.Property{Name: "__typename", Node: model.Node{Shape: model.Primitive{Type: "integer"}}})},
			{Name: "OwnerName", Node: model.Node{Shape: model.Primitive{Type: "string"}}},
			{Name: "Kennel", Node: model.Node{Shape: model.Union{
				Properties: []model.Property{{Name: "__typename", Node: ref("KennelName")}},
				Members:    []model.UnionMember{{Key: "Pet", Node: ref("Pet")}},
			}}},
			{Name: "KennelName", Node: model.Node{Shape: model.Primitive{Type: "string"}}},
		},
	}

	errors := model.ContractToGraphqlOnlyErrors(contract)

	want := []model.Diagnostic{
		{Message: `the response 200 body of GET /visits reaches schemas.VisitList.items, the GraphQL scalar "DateTime", which only GraphQL accepts: a REST body cannot hold it, so use another type there`, Location: routes},
		{Message: `the request body of POST /orders consumed from "petstore_api" reaches schemas.Order, the GraphQL type name "OrderInput", which only GraphQL accepts: a REST body cannot hold it, so remove bidirekt.GraphqlType from its bidirekt.Schema`, Location: clients},
		{Message: `the request body of POST /orders consumed from "petstore_api" reaches schemas.Finding, a union with fields of its own, which only GraphQL accepts: a REST body cannot hold it, so use another type there`, Location: clients},
		{Message: `the request body of POST /orders consumed from "petstore_api" reaches schemas.Shelter.properties.openedAt, the GraphQL scalar "DateTime", which only GraphQL accepts: a REST body cannot hold it, so use another type there`, Location: clients},
		{Message: `the request body of POST /orders consumed from "petstore_api" reaches schemas.OrderStatus, the GraphQL type name "OrderStatus", which only GraphQL accepts: a REST body cannot hold it, so remove bidirekt.GraphqlType from its bidirekt.Schema`, Location: clients},
		{Message: `the arguments of query pet name "PetArgs", which is nullable: the arguments of a GraphQL field are an object that is never null, so name a struct with the arguments marked with bidirekt:"field"`, Location: queries},
		{Message: `the returns of query pet reaches schemas.Toy.properties.__typename, of type "integer": GraphQL names a type by __typename, so give the field a string type, or one declared with bidirekt.Enum to read only the names the consumer knows`, Location: queries},
		{Message: `the arguments of query owner name "OwnerArgs", which has the GraphQL type name "OwnerInput": the arguments of a GraphQL field are no GraphQL type, so remove bidirekt.GraphqlType from its bidirekt.Schema`, Location: queries},
	}
	if !reflect.DeepEqual(errors, want) {
		t.Errorf("errors:\ngot:  %#v\nwant: %#v", errors, want)
	}
}
