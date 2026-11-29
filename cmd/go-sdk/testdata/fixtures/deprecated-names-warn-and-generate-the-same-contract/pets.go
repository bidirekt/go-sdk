package petstore

import (
	"net/http"

	"github.com/bidirekt/go-sdk"
)

type Pet struct {
	ID   int64  `json:"id" bidirekt:"field"`
	Name string `json:"name" bidirekt:"field"`
}

type Rating struct {
	Stars int `json:"stars" bidirekt:"field"`
}

var _ = bidirekt.Provides(http.MethodGet, "/pets/*",
	bidirekt.Response(http.StatusOK, Pet{}),
	bidirekt.Response(http.StatusNotFound, nil),
)

var _ = bidirekt.Consumes("reviews_api", http.MethodGet, "/ratings/*",
	bidirekt.Response(http.StatusOK, Rating{}),
)
