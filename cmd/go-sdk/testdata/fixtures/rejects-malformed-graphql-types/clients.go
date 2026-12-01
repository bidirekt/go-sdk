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

type SearchResult interface {
	isSearchResult()
}

func (Pet) isSearchResult()   {}
func (Owner) isSearchResult() {}

var _ = bidirekt.Union[SearchResult](Pet{}, Owner{})

var _ = bidirekt.Schema(SearchResult(nil), bidirekt.GraphqlType("SearchResult"))

type Pets []Pet

var _ = bidirekt.Schema(Pets{}, bidirekt.GraphqlType("PetList"))

var _ = bidirekt.Schema(Owner{}, bidirekt.GraphqlType("Owner"), bidirekt.GraphqlType("Keeper"))

var _ = bidirekt.Schema(Pet{}, bidirekt.GraphqlType(""))

var typeName = bidirekt.GraphqlType("Pet")

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("pet"), bidirekt.Returns(Pet{}))
