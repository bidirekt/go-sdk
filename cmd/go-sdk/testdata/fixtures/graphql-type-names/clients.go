package petstore

import (
	"github.com/bidirekt/go-sdk"
)

type PetID string

var _ = bidirekt.Scalar[PetID]("ID")

type PetStatus string

var _ = bidirekt.Enum[PetStatus]("AVAILABLE", "ADOPTED")

var _ = bidirekt.Schema(PetStatus(""), bidirekt.GraphqlType("Status"))

type PetFilter struct {
	Status PetStatus `json:"status" bidirekt:"field"`
	Age    int       `json:"age" bidirekt:"field scalar=Int"`
}

var _ = bidirekt.Schema(PetFilter{}, bidirekt.GraphqlType("PetFilterInput"))

type PetsArgs struct {
	Filter PetFilter `json:"filter" bidirekt:"field"`
}

type PetArgs struct {
	ID PetID `json:"id" bidirekt:"field"`
}

type Pet struct {
	ID     PetID     `json:"id" bidirekt:"field"`
	Status PetStatus `json:"status" bidirekt:"field"`
}

var _ = bidirekt.Schema(Pet{}, bidirekt.Named("PetCard"), bidirekt.GraphqlType("Pet"))

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("pet"), bidirekt.Arguments(PetArgs{}), bidirekt.Returns(Pet{}))

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("pets"), bidirekt.Arguments(PetsArgs{}), bidirekt.Returns([]Pet{}))
