package main

import (
	"example.com/petstore/pets"
	"github.com/bidirekt/go-sdk"
)

var _ = bidirekt.RestProvides("GET", "/pets/*",
	bidirekt.Response(200, pets.Pet{}),
)

func main() {}
