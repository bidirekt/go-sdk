package petstore

import (
	"github.com/bidirekt/go-sdk"
)

type Status string

var _ = bidirekt.Enum[Status]("AVAILABLE", "SOLD")

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("status"), bidirekt.Returns((*Status)(nil)))

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("statuses"), bidirekt.Returns([]Status{}))
