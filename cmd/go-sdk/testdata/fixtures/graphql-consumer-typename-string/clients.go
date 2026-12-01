package petstore

import (
	"github.com/bidirekt/go-sdk"
)

type PetID string

var _ = bidirekt.Scalar[PetID]("ID")

type PetArgs struct {
	ID PetID `json:"id" bidirekt:"field"`
}

type Pet struct {
	Typename string  `json:"__typename" bidirekt:"field"`
	Name     *string `json:"name" bidirekt:"field"`
}

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("pet"),
	bidirekt.Arguments(PetArgs{}),
	bidirekt.Returns((*Pet)(nil)),
)
