package app

import (
	"net/http"

	"example.com/app/routes"
	"github.com/bidirekt/go-sdk"
)

const healthPath = routes.Health

var _ = bidirekt.RestProvides(http.MethodGet, healthPath,
	bidirekt.Response(http.StatusOK, nil),
)
