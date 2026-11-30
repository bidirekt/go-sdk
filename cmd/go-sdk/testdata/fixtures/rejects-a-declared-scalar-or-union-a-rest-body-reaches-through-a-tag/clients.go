package petstore

import (
	"github.com/bidirekt/go-sdk"
)

type DateTime string

var _ = bidirekt.Scalar[DateTime]("DateTime")

type Adopter interface {
	isAdopter()
}

type Shelter struct {
	OpenedAt DateTime `json:"openedAt" bidirekt:"field"`
}

func (Shelter) isAdopter() {}

var _ = bidirekt.Union[Adopter](Shelter{})

type Finding struct {
	Score int `json:"score" bidirekt:"field"`
}

var _ = bidirekt.Union[Finding](Shelter{})

type Payment interface {
	isPayment()
}

type Card struct {
	PaidAt DateTime `json:"paidAt" bidirekt:"field"`
}

type Pix struct {
	Key string `json:"key" bidirekt:"field"`
}

func (Card) isPayment() {}
func (Pix) isPayment()  {}

type Visit struct {
	At DateTime `json:"at" bidirekt:"field"`
}

type Checkup struct {
	DoneAt DateTime `json:"doneAt" bidirekt:"field"`
}

type Vet struct {
	SeenAt DateTime `json:"seenAt" bidirekt:"field"`
}

type Order struct {
	Payment Payment        `json:"payment" bidirekt:"field union={card: Card, pix: Pix}"`
	Visit   any            `json:"visit" bidirekt:"field type=Visit"`
	Adopter any            `json:"adopter" bidirekt:"field type=Adopter"`
	Finding any            `json:"finding" bidirekt:"field type=Finding"`
	Checks  []any          `json:"checks" bidirekt:"field type=array items=Checkup"`
	Vets    map[string]any `json:"vets" bidirekt:"field type=map values=Vet"`
}

var _ = bidirekt.RestProvides("POST", "/orders", bidirekt.Request(Order{}), bidirekt.Response(201, nil))
