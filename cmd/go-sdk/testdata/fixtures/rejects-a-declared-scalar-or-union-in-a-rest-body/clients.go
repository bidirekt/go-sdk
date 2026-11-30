package petstore

import (
	"github.com/bidirekt/go-sdk"
)

type DateTime string

var _ = bidirekt.Scalar[DateTime]("DateTime")

type Money struct {
	Amount int `json:"amount" bidirekt:"field"`
}

var _ = bidirekt.Scalar[Money]("Money")

type Owner struct {
	Email string `json:"email" bidirekt:"field"`
}

type Adopter interface {
	isAdopter()
}

func (Owner) isAdopter() {}

var _ = bidirekt.Union[Adopter](Owner{})

type Finding struct {
	Score int `json:"score" bidirekt:"field"`
}

var _ = bidirekt.Union[Finding](Owner{})

type Vet struct {
	SeenAt DateTime `json:"seenAt" bidirekt:"field"`
}

type Keeper interface {
	isKeeper()
}

func (Vet) isKeeper() {}

var _ = bidirekt.Union[Keeper](Vet{})

type Stamps struct {
	CreatedAt DateTime `json:"createdAt" bidirekt:"field"`
}

type Pet struct {
	Stamps
	BornAt    DateTime            `json:"bornAt" bidirekt:"field type=string"`
	Visits    []DateTime          `json:"visits" bidirekt:"field"`
	Prices    map[string]*Money   `json:"prices" bidirekt:"field"`
	AdoptedBy Adopter             `json:"adoptedBy" bidirekt:"field"`
	Keeper    Keeper              `json:"keeper" bidirekt:"field"`
	Owner     *Owner              `json:"owner" bidirekt:"field"`
	Notes     map[string][]string `json:"notes" bidirekt:"field"`
}

type Shelter struct {
	Pets []Pet `json:"pets" bidirekt:"field"`
}

var _ = bidirekt.RestProvides("POST", "/pets", bidirekt.Request(Pet{}), bidirekt.Response(201, Shelter{}))

var _ = bidirekt.RestProvides("GET", "/findings", bidirekt.Response(200, []Finding{}))

var _ = bidirekt.RestConsumes("petstore_api", "GET", "/money", bidirekt.Response(200, Money{}))
