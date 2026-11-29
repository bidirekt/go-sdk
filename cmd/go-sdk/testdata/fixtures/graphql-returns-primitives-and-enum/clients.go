package petstore

import (
	"github.com/bidirekt/go-sdk"
)

type Status string

var _ = bidirekt.Enum[Status]("AVAILABLE", "SOLD")

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Mutation("deletePet"), bidirekt.Returns(false))

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("tags"), bidirekt.Returns([]string{}))

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("status"), bidirekt.Returns(Status("")))

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("petCount"), bidirekt.Returns((*int)(nil)))

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("nickname"),
	bidirekt.Returns((*string)(nil), bidirekt.Named("NicknameOrNull")),
)

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("weight"), bidirekt.Returns(0.0))
