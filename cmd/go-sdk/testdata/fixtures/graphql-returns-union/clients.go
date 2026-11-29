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

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("search"), bidirekt.Returns([]SearchResult{}))

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("featured"), bidirekt.Returns(SearchResult(nil)))

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("lookup"), bidirekt.Returns((*SearchResult)(nil)))

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("recent"), bidirekt.Returns((*[]SearchResult)(nil)))

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("history"), bidirekt.Returns([]*SearchResult{}))
