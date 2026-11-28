package petstore

import (
	"github.com/bidirekt/go-sdk"
)

type PetArgs struct {
	ID string `json:"id" bidirekt:"field"`
}

type AdoptArgs struct {
	PetID string `json:"petId" bidirekt:"field"`
}

type ReviewsArgs struct {
	First int `json:"first" bidirekt:"field"`
}

type Review struct {
	Stars int `json:"stars" bidirekt:"field"`
}

type Pet struct {
	Name    string   `json:"name" bidirekt:"field"`
	Status  string   `json:"status" bidirekt:"field"`
	BornAt  string   `json:"bornAt,omitempty" bidirekt:"field scalar=DateTime"`
	Reviews []Review `json:"reviews" bidirekt:"field arguments=ReviewsArgs"`
}

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Mutation("adoptPet"),
	bidirekt.Arguments(AdoptArgs{}),
	bidirekt.Returns(Pet{}),
)

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("pets"), bidirekt.Returns([]Pet{}))

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("petCount"), bidirekt.Returns(0))

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("pet"),
	bidirekt.Arguments(PetArgs{}),
	bidirekt.Returns((*Pet)(nil), bidirekt.Named("MaybePet")),
)
