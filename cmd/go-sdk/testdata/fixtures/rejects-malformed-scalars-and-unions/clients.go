package petstore

import (
	"github.com/bidirekt/go-sdk"
)

type Pet struct {
	Name string `json:"name" bidirekt:"field"`
}

type Owner struct {
	Email string `json:"email" bidirekt:"field"`
}

type Toy struct {
	Color string
}

type Status string

var _ = bidirekt.Enum[Status]("AVAILABLE")

var _ = bidirekt.Scalar[Status]("Status")

type DateTime string

var _ = bidirekt.Scalar[DateTime]("DateTime")

var _ = bidirekt.Scalar[DateTime]("Instant")

var _ = bidirekt.Scalar[[]string]("Tags")

type Timestamp string

var _ = bidirekt.Scalar[Timestamp]("Date Time")

type SearchResult interface {
	isSearchResult()
}

func (Pet) isSearchResult() {}

var _ = bidirekt.Union[SearchResult](Pet{}, Owner{})

var _ = bidirekt.Union[Status](Pet{})

type Animal interface {
	isAnimal()
}

var _ = bidirekt.Union[Animal]()

type Result struct{}

var members = []any{Pet{}, Owner{}}

var _ = bidirekt.Union[Result](members...)

type Finding struct {
	Score int `json:"score" bidirekt:"field"`
}

var _ = bidirekt.Union[Finding](Pet{}, &Pet{}, nil, Status(""), struct{}{}, Toy{})

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("finding"), bidirekt.Returns(Finding{}))

type Gift interface {
	isGift()
}

func (Toy) isGift() {}

var _ = bidirekt.Union[Gift](Toy{})
