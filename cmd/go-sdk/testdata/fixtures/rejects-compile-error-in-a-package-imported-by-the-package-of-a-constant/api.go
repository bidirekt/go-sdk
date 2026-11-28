package app

import (
	"net/http"

	"example.com/app/routes"
	"github.com/bidirekt/go-sdk"
)

var _ = bidirekt.RestProvides(http.MethodGet, routes.Pets,
	bidirekt.Response(http.StatusOK, nil),
)

var _ = bidirekt.RestProvides(http.MethodGet, "/health",
	bidirekt.Response(http.StatusOK, nil),
)
