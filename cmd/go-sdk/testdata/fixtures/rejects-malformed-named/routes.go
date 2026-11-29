package petstore

import (
	"github.com/bidirekt/go-sdk"
)

var _ = bidirekt.RestProvides("GET", "/pets",
	bidirekt.Response(200, []Pet{}, bidirekt.Named("Pets"), bidirekt.Named("AllPets")),
)

var _ = bidirekt.RestProvides("GET", "/pets/featured",
	bidirekt.Response(200, []Pet{}, bidirekt.Named("")),
)

var _ = bidirekt.RestProvides("GET", "/pets/*",
	bidirekt.Response(200, Pet{}, bidirekt.Named("PetResponse")),
)

var _ = bidirekt.RestProvides("DELETE", "/pets/*",
	bidirekt.Response(204, nil, bidirekt.Named("Nothing")),
)

var _ = bidirekt.RestProvides("GET", "/pets/all",
	bidirekt.Response(200, Pets{}, bidirekt.Named("AllPets")),
)

var _ = bidirekt.RestProvides("GET", "/pets/by-name",
	bidirekt.Response(200, PetsByName{}, bidirekt.Named("PetIndex")),
)

var _ = bidirekt.RestProvides("GET", "/pets/adopted",
	bidirekt.Response(200, []Pet{}, bidirekt.Name{}),
)
