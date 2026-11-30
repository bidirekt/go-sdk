package petstore

import (
	"github.com/bidirekt/go-sdk"
)

type Adopter interface {
	isAdopter()
}

type Owner struct {
	Email string `json:"email" bidirekt:"field"`
}

type Shelter struct {
	Name string `json:"name" bidirekt:"field"`
}

func (Owner) isAdopter()    {}
func (*Shelter) isAdopter() {}

var _ = bidirekt.Union[Adopter](Owner{}, Shelter{})

type Node struct{}

var _ = bidirekt.Union[Node](Owner{}, Shelter{})

type Pet struct {
	Name      string  `json:"name" bidirekt:"field"`
	AdoptedBy Adopter `json:"adoptedBy" bidirekt:"field"`
	Seen      []Node  `json:"seen" bidirekt:"field"`
	Previous  any     `json:"previous" bidirekt:"field type=Adopter"`
}

var _ = bidirekt.RestProvides("POST", "/pets", bidirekt.Request(Pet{}), bidirekt.Response(201, nil))
