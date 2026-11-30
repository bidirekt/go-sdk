package petstore

import (
	"github.com/bidirekt/go-sdk"
)

type Money struct {
	Amount   int    `json:"amount" bidirekt:"field"`
	Currency string `json:"currency" bidirekt:"field"`
}

var _ = bidirekt.Scalar[Money]("Money")

type Pet struct {
	Price Money `json:"price" bidirekt:"field"`
}

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("pet"), bidirekt.Returns(Pet{}))
