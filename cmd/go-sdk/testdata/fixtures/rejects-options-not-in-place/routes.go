package petstore

import (
	"github.com/bidirekt/go-sdk"
)

var notFound = bidirekt.Response(404, nil)

var _ = bidirekt.RestProvides("GET", "/pets/*",
	bidirekt.Response(200, Pet{}),
	notFound,
)

var options = []bidirekt.ResourceOption{bidirekt.Response(200, Pet{})}

var _ = bidirekt.RestProvides("GET", "/pets", options...)

func responses() []bidirekt.ResourceOption {
	return []bidirekt.ResourceOption{bidirekt.Response(200, nil)}
}

var _ = bidirekt.RestProvides("POST", "/pets",
	bidirekt.Request(NewPet{}),
	bidirekt.Request(Pet{}),
	bidirekt.Response(201, Pet{}),
)

var name = bidirekt.Named("PetCollection")

var _ = bidirekt.RestProvides("GET", "/pets/featured",
	bidirekt.Response(200, []Pet{}, name),
)

var bodyOptions []bidirekt.BodyOption

var schemaOptions []bidirekt.SchemaOption

var _ = bidirekt.RestProvides("PUT", "/pets/*",
	bidirekt.Request(NewPet{}, bodyOptions...),
	bidirekt.Response(200, []Pet{}, bodyOptions...),
)

var _ = bidirekt.Schema(Pet{}, schemaOptions...)
