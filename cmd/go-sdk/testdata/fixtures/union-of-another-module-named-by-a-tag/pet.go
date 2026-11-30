package petstore

import (
	"example.com/shared"
	"github.com/bidirekt/go-sdk"
)

const ContractVersion = shared.Version

type Pet struct {
	Name      string `json:"name" bidirekt:"field"`
	AdoptedBy any    `json:"adoptedBy" bidirekt:"field type=Adopter"`
}

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("pet"), bidirekt.Returns(Pet{}))
