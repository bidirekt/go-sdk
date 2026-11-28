package petstore

import (
	"github.com/bidirekt/go-sdk"
)

type Pet struct {
	BornAt   string   `json:"bornAt" bidirekt:"field scalar=DateTime type=string"`
	Owner    any      `json:"owner" bidirekt:"field scalar=Owner union={person: Pet}"`
	SoldAt   string   `json:"soldAt" bidirekt:"field scalar="`
	Reviews  []string `json:"reviews" bidirekt:"field arguments=[]ReviewsArgs"`
	Visits   []string `json:"visits" bidirekt:"field arguments=VisitsArgs"`
	Comments []string `json:"comments" bidirekt:"field argument=CommentsArgs"`
}

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("pet"), bidirekt.Returns(Pet{}))
