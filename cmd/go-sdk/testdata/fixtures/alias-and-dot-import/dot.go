package petstore

import (
	. "github.com/bidirekt/go-sdk"
)

var _ = RestProvides("POST", "/pets",
	Request(nil),
	Response(201, nil),
)
