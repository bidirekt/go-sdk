package petstore

import (
	"github.com/bidirekt/go-sdk"
)

type PetArgs struct {
	ID string `json:"id" bidirekt:"field"`
}

type PetName struct {
	Name *string `json:"name" bidirekt:"field"`
}

type PetNickname struct {
	Nickname string `json:"nickname" bidirekt:"field"`
}

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("pet"),
	bidirekt.Arguments(PetArgs{}),
	bidirekt.Returns((*PetName)(nil)),
)

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("pet"),
	bidirekt.Arguments(PetArgs{}),
	bidirekt.Returns((*PetNickname)(nil)),
)
