package petstore

import (
	"time"

	"github.com/bidirekt/go-sdk"
)

type Pet struct {
	Name string `json:"name" bidirekt:"field"`
}

type Status string

type Tree []Tree

type Tags []string

func (Tags) MarshalJSON() ([]byte, error) {
	return []byte(`"tags"`), nil
}

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("pet"), bidirekt.Returns(Pet{}, bidirekt.Named("Animal")))

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("byName"), bidirekt.Returns(map[string]Pet{}))

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("first"), bidirekt.Returns(struct {
	Name string `json:"name" bidirekt:"field"`
}{}))

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("now"), bidirekt.Returns(time.Time{}))

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("nothing"), bidirekt.Returns(nil))

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("status"), bidirekt.Arguments(Status("")), bidirekt.Returns(Pet{}))

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("pets"), bidirekt.Arguments([]Pet{}), bidirekt.Returns([]Pet{}))

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("tree"), bidirekt.Returns(Tree{}))

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("tags"), bidirekt.Returns(Tags{}))
