package petstore

import (
	"github.com/bidirekt/go-sdk"
)

type DateTime string

var _ = bidirekt.Scalar[DateTime]("DateTime")

type Status string

var _ = bidirekt.Enum[Status]("AVAILABLE", "SOLD")

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Mutation("deletePet"), bidirekt.Returns(false))

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("tags"), bidirekt.Returns([]string{}))

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("now"), bidirekt.Returns(DateTime("")))

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("status"), bidirekt.Returns(Status("")))

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("petCount"), bidirekt.Returns((*int)(nil)))

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("visits"), bidirekt.Returns([]*DateTime{}))

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("closedAt"),
	bidirekt.Returns((*DateTime)(nil), bidirekt.Named("InstantOrNull")),
)
