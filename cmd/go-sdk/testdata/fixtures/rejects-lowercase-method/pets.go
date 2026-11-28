package petstore

import (
	"github.com/bidirekt/go-sdk"
)

var _ = bidirekt.RestProvides("get", "/pets",
	bidirekt.Response(200, nil),
)

var _ = bidirekt.RestConsumes("petstore_api", "Post", "/pets",
	bidirekt.Response(201, nil),
)
