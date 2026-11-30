package petstore

import (
	"github.com/bidirekt/go-sdk"
)

type Tree []Tree

type Categories map[string]Categories

type Lineage []*Lineage

type Forest []Groves

type Groves map[string]Forest

type Pet struct {
	Name       string     `json:"name" bidirekt:"field"`
	Family     Tree       `json:"family" bidirekt:"field"`
	Categories Categories `json:"categories" bidirekt:"field"`
	Lineage    Lineage    `json:"lineage" bidirekt:"field"`
	Forest     Forest     `json:"forest" bidirekt:"field"`
	Groves     Groves     `json:"groves" bidirekt:"field"`
}

var _ = bidirekt.RestProvides("GET", "/trees",
	bidirekt.Response(200, Tree{}),
)
