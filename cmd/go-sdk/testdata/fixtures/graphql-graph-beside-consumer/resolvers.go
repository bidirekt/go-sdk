package petstore

import (
	"github.com/bidirekt/go-sdk"
)

type Owner struct {
	Name string `json:"name" bidirekt:"field"`
}

var _ = bidirekt.Graph("petstore_graph")

var _ = bidirekt.GraphqlConsumes("owners_api", bidirekt.Query("owner"), bidirekt.Returns(Owner{}))
