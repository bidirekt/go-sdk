package petstore

import (
	"github.com/bidirekt/go-sdk"
)

type PetTypename string

var _ = bidirekt.Enum[PetTypename]("Pet")

type PetArgs struct {
	ID string `json:"id" bidirekt:"field"`
}

type Pet struct {
	Typename PetTypename `json:"__typename" bidirekt:"field"`
	Name     *string     `json:"name" bidirekt:"field"`
}

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("pet"),
	bidirekt.Arguments(PetArgs{}),
	bidirekt.Returns((*Pet)(nil)),
)
