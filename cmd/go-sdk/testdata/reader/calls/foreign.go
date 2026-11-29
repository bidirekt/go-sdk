package calls

import (
	"example.com/calls/fake"
)

var _ = bidirekt.RestProvides("GET", "/foreign")
