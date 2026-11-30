package petstore

import (
	"github.com/bidirekt/go-sdk"
)

type Kind string

var _ = bidirekt.Enum[Kind]("Pet", "Owner")

type Pet struct {
	Name string `json:"name" bidirekt:"field"`
	Kind string `json:"__typename" bidirekt:"field"`
}

type Owner struct {
	Email string `json:"email" bidirekt:"field"`
	Kind  Kind   `json:"__typename" bidirekt:"field"`
}

type Result struct {
	Kind int `json:"__typename" bidirekt:"field"`
}

var _ = bidirekt.Union[Result](Pet{}, Owner{})

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("pet"), bidirekt.Returns(Pet{}))

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("search"), bidirekt.Returns([]Result{}))
