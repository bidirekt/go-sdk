package petstore

import (
	"github.com/bidirekt/go-sdk"
)

type Status string

var _ = bidirekt.Enum[Status]("available", "sold")

type ReviewsArgs struct {
	First int `json:"first" bidirekt:"field"`
}

type Review struct {
	Stars int `json:"stars" bidirekt:"field"`
}

type Order struct {
	PaidAt  string   `json:"paidAt" bidirekt:"field scalar=DateTime"`
	Reviews []Review `json:"reviews" bidirekt:"field arguments=ReviewsArgs"`
	Parent  *Order   `json:"parent" bidirekt:"field"`
	Kind    string   `json:"__typename" bidirekt:"field"`
}

type Pet struct {
	Reviews []Review `json:"reviews" bidirekt:"field arguments=Status"`
}

var _ = bidirekt.RestProvides("POST", "/orders", bidirekt.Request(Order{}), bidirekt.Response(201, nil))

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("pet"), bidirekt.Returns(Pet{}))
