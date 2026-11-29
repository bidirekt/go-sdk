package app

import (
	"net/http"

	"example.com/app/routes"
	"github.com/bidirekt/go-sdk"
)

const pets = routes.Base + "/pets"

var _ = bidirekt.RestProvides(http.MethodGet, pets,
	bidirekt.Response(http.StatusOK, nil),
)

var _ = bidirekt.RestProvides(http.MethodGet, routes.Base+"/owners",
	bidirekt.Response(http.StatusOK, nil),
)
