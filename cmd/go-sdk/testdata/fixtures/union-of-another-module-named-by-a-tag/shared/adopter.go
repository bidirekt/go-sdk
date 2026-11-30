package shared

import (
	"github.com/bidirekt/go-sdk"
)

const Version = "1"

type Adopter interface {
	isAdopter()
}

type Owner struct {
	Email string `json:"email" bidirekt:"field"`
}

type Shelter struct {
	Name string `json:"name" bidirekt:"field"`
}

func (Owner) isAdopter()   {}
func (Shelter) isAdopter() {}

var _ = bidirekt.Union[Adopter](Owner{}, Shelter{})
