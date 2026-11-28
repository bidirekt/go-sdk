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

var pet = bidirekt.Query("pet")

var _ = bidirekt.GraphqlConsumes("petstore_api", pet, bidirekt.Returns(Pet{}))

var returns = bidirekt.Returns(Pet{})

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("pets"), returns)

var options = []bidirekt.GraphqlOption{bidirekt.Returns(Pet{})}

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("owners"), options...)

var name = bidirekt.Named("Pets")

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("all"), bidirekt.Returns([]Pet{}, name))

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("count"), bidirekt.Arguments(PetArgs{}))

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("adopt"),
	bidirekt.Arguments(PetArgs{}),
	bidirekt.Arguments(PetArgs{}),
	bidirekt.Returns(Pet{}),
	bidirekt.Returns(Pet{}),
)

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query(""), bidirekt.Returns(Pet{}))

var _ = bidirekt.Graph("")

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("search"),
	bidirekt.Returns([]Pet{}, bidirekt.Named("Found"), bidirekt.Named("Results")),
)

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("featured"),
	bidirekt.Returns([]Pet{}, bidirekt.Named("")),
)

func two() (Pet, bidirekt.ReturnsOption) {
	return Pet{}, nil
}

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("pair"), bidirekt.Returns(two()))
