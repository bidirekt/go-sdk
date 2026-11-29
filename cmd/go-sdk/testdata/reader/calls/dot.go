package calls

import (
	. "github.com/bidirekt/go-sdk"
)

var _ = RestConsumes("petstore_reviews", "POST", "/dot",
	Request(nil),
	Response(201, nil),
)
