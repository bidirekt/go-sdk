package petstore

import (
	"github.com/bidirekt/go-sdk"
)

type Money struct {
	Amount int `json:"amount" bidirekt:"field"`
}

var _ = bidirekt.Scalar[Money]("Money")

var _ = bidirekt.Schema(Money{}, bidirekt.Named("Price"))

type Pet struct {
	Name string `json:"name" bidirekt:"field"`
}

type Owner struct {
	Email string `json:"email" bidirekt:"field"`
}

type Found interface {
	isFound()
}

func (Pet) isFound()   {}
func (Owner) isFound() {}
func (Money) isFound() {}

var _ = bidirekt.Union[Found](Pet{}, Money{})

type Adopter interface {
	isAdopter()
}

func (Owner) isAdopter() {}

var _ = bidirekt.Union[Adopter](Owner{})

type Shelter struct {
	AdoptedBy Adopter `json:"adoptedBy" bidirekt:"field union={owner: Owner}"`
}

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("found"), bidirekt.Arguments(Money{}), bidirekt.Returns(Shelter{}))

type Finding struct {
	Score int `json:"score" bidirekt:"field"`
}

var _ = bidirekt.Union[Finding](Pet{})

type Kennel struct {
	Pets []Pet `json:"pets" bidirekt:"field arguments=Finding"`
}

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("finding"), bidirekt.Arguments(Finding{}), bidirekt.Returns(Kennel{}))
