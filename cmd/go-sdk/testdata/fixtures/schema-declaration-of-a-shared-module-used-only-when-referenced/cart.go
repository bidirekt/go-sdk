package petstore

import (
	"example.com/shared"
	"github.com/bidirekt/go-sdk"
)

type LineItem struct {
	Sku      string `json:"sku" bidirekt:"field"`
	Quantity int    `json:"quantity" bidirekt:"field"`
}

var _ = bidirekt.RestProvides("GET", "/cart",
	bidirekt.Response(200, []LineItem{}),
)

var _ = bidirekt.RestProvides("GET", "/customer",
	bidirekt.Response(200, shared.Customer{}),
)
