package petstore

import (
	"github.com/bidirekt/go-sdk"
)

type Pet struct {
	Name string `json:"name" bidirekt:"field"`
}

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("pets"), bidirekt.Returns([]Pet{}))

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("maybePets"), bidirekt.Returns((*[]Pet)(nil)))

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("sparsePets"), bidirekt.Returns([]*Pet{}))

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("anyPets"), bidirekt.Returns((*[]*Pet)(nil)))

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("featuredPets"),
	bidirekt.Returns([]*Pet{}, bidirekt.Named("FeaturedPets")),
)

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("pet"), bidirekt.Returns((*Pet)(nil)))

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Mutation("adoptPet"), bidirekt.Returns((*Pet)(nil)))
