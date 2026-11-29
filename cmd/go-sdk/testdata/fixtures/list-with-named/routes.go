package petstore

import (
	"github.com/bidirekt/go-sdk"
)

type Pet struct {
	Name string `json:"name" bidirekt:"field"`
}

var _ = bidirekt.RestProvides("GET", "/pets",
	bidirekt.Response(200, []Pet{}, bidirekt.Named("Pets")),
)

var _ = bidirekt.RestProvides("GET", "/pets/featured",
	bidirekt.Response(200, []*Pet{}, bidirekt.Named("FeaturedPets")),
)
