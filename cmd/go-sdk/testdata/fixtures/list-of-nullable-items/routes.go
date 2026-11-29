package petstore

import (
	"github.com/bidirekt/go-sdk"
)

var _ = bidirekt.RestProvides("GET", "/pets",
	bidirekt.Response(200, []*Pet{}),
)
