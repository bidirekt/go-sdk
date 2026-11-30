package petstore

import (
	"time"

	"github.com/bidirekt/go-sdk"
)

type DateTime string

var _ = bidirekt.Scalar[DateTime]("DateTime")

var _ = bidirekt.Scalar[time.Time]("DateTime")

type Owner struct {
	Email string `json:"email" bidirekt:"field"`
}

type Shelter struct {
	City string `json:"city" bidirekt:"field"`
}

type Adopter interface {
	isAdopter()
}

func (Owner) isAdopter()   {}
func (Shelter) isAdopter() {}

var _ = bidirekt.Union[Adopter](Owner{}, Shelter{})

type Pet struct {
	BornAt      DateTime    `json:"bornAt" bidirekt:"field"`
	Visits      []time.Time `json:"visits" bidirekt:"field"`
	SoldAt      *time.Time  `json:"soldAt" bidirekt:"field optional=true"`
	AdoptedBy   Adopter     `json:"adoptedBy" bidirekt:"field"`
	PastOwners  []Adopter   `json:"pastOwners" bidirekt:"field"`
	NextAdopter *Adopter    `json:"nextAdopter" bidirekt:"field"`
}

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("pet"), bidirekt.Returns(Pet{}))
