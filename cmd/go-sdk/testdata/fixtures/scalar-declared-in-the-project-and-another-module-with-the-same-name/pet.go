package petstore

import (
	"time"

	"example.com/shared"
	"github.com/bidirekt/go-sdk"
)

const ContractVersion = shared.Version

var _ = bidirekt.Scalar[time.Time]("DateTime")

var _ = bidirekt.Scalar[time.Time]("DateTime")

type Pet struct {
	Name   string    `json:"name" bidirekt:"field"`
	BornAt time.Time `json:"bornAt" bidirekt:"field"`
}

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("pet"), bidirekt.Returns(Pet{}))
