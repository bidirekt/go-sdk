package petstore

import (
	"github.com/bidirekt/go-sdk"
)

type Pet struct {
	Name string `json:"name" bidirekt:"field"`
}

var _ = bidirekt.RestConsumes("petstore_api", "GET", "/pets/*", bidirekt.Response(200, Pet{}))

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("pet"), bidirekt.Returns(Pet{}))

var _ = bidirekt.GraphqlConsumes("owners_api", bidirekt.Query("pet"), bidirekt.Returns(Pet{}))

var _ = bidirekt.RestProvides("GET", "/health", bidirekt.Response(204, nil))
