package petstore

import (
	"github.com/bidirekt/go-sdk"
)

type Pet struct {
	Name string `json:"name" bidirekt:"field"`
}

var _ = bidirekt.RestProvides("GET", "/pets",
	bidirekt.Response(200, []Pet{}),
)

var _ = bidirekt.RestProvides("GET", "/pets/featured",
	bidirekt.Response(200, []*Pet{}),
)

var _ = bidirekt.RestProvides("GET", "/residents",
	bidirekt.Response(200, []Pet{}, bidirekt.Named("Residents")),
)

var _ = bidirekt.RestProvides("GET", "/visitors",
	bidirekt.Response(200, []string{}, bidirekt.Named("Residents")),
)

var _ = bidirekt.RestProvides("GET", "/health",
	bidirekt.Response(200, struct {
		Status string `json:"status" bidirekt:"field"`
	}{}, bidirekt.Named("Health")),
)

var _ = bidirekt.RestProvides("GET", "/ready",
	bidirekt.Response(200, struct {
		Ready bool `json:"ready" bidirekt:"field"`
	}{}, bidirekt.Named("Health")),
)
