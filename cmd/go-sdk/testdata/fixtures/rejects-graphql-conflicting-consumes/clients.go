package petstore

import (
	"github.com/bidirekt/go-sdk"
)

type Pet struct {
	Name string `json:"name" bidirekt:"field"`
}

type PetArgs struct {
	ID string `json:"id" bidirekt:"field"`
}

type PetByNameArgs struct {
	Name string `json:"name" bidirekt:"field"`
}

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("pet"),
	bidirekt.Arguments(PetArgs{}),
	bidirekt.Returns((*Pet)(nil), bidirekt.Named("MaybePet")),
)

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Mutation("adoptPet"), bidirekt.Returns(Pet{}))

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("pet"),
	bidirekt.Arguments(PetByNameArgs{}),
	bidirekt.Returns(Pet{}),
)

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Mutation("adoptPet"),
	bidirekt.Arguments(PetArgs{}),
	bidirekt.Returns(Pet{}),
)

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Mutation("deletePet"), bidirekt.Returns(false))

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Mutation("deletePet"), bidirekt.Returns((*bool)(nil)))

var _ = bidirekt.GraphqlConsumes("reviews_api", bidirekt.Query("pet"), bidirekt.Returns(Pet{}))
