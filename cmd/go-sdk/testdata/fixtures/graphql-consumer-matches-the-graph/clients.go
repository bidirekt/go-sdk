package petstore

import (
	"github.com/bidirekt/go-sdk"
)

type Status string

var _ = bidirekt.Enum[Status]("AVAILABLE", "SOLD")

type PetArgs struct {
	ID string `json:"id" bidirekt:"field"`
}

type ReviewsArgs struct {
	First int `json:"first" bidirekt:"field"`
}

type Review struct {
	Stars int `json:"stars" bidirekt:"field"`
}

type Pet struct {
	Name    *string  `json:"name" bidirekt:"field"`
	Status  Status   `json:"status" bidirekt:"field"`
	BornAt  string   `json:"bornAt" bidirekt:"field scalar=DateTime"`
	Reviews []Review `json:"reviews" bidirekt:"field arguments=ReviewsArgs"`
}

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("pet"),
	bidirekt.Arguments(PetArgs{}),
	bidirekt.Returns((*Pet)(nil)),
)

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("petCount"), bidirekt.Returns(0))

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("statuses"), bidirekt.Returns([]Status{}))
