package petstore

import (
	"github.com/bidirekt/go-sdk"
)

var _ = bidirekt.RestProvides("GET", "/health",
	bidirekt.Response(204, nil),
)
