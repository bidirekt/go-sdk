package petstore

import (
	"github.com/bidirekt/go-sdk"
)

type Pet struct {
	Name string `json:"name" bidirekt:"field"`
}

type NewOwner struct {
	Email string `json:"email" bidirekt:"field"`
}

var _ = bidirekt.Schema(NewOwner{}, bidirekt.GraphqlType("OwnerInput"))

var _ = bidirekt.RestConsumes("petstore_api", "POST", "/owners",
	bidirekt.Request(NewOwner{}),
	bidirekt.Response(201, nil),
)

type PetArgs struct {
	Name string `json:"name" bidirekt:"field"`
}

var _ = bidirekt.Schema(PetArgs{}, bidirekt.GraphqlType("PetInput"))

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("pet"), bidirekt.Arguments(PetArgs{}), bidirekt.Returns(Pet{}))
