package petstore

import (
	"time"

	"github.com/bidirekt/go-sdk"
)

type Timestamp string

type Pet struct {
	BornAt       time.Time   `json:"bornAt" bidirekt:"field scalar=DateTime"`
	AdoptedAt    any         `json:"adoptedAt" bidirekt:"field scalar=DateTime"`
	VaccinatedAt []byte      `json:"vaccinatedAt" bidirekt:"field scalar=DateTime"`
	CheckedAt    Timestamp   `json:"checkedAt" bidirekt:"field scalar=DateTime"`
	Visits       []time.Time `json:"visits" bidirekt:"field scalar=DateTime"`
	SoldAt       *time.Time  `json:"soldAt" bidirekt:"field scalar=DateTime optional=true"`
}

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("pet"), bidirekt.Returns(Pet{}))
