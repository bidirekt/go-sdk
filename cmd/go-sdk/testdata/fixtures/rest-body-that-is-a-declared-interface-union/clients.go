package petstore

import (
	"github.com/bidirekt/go-sdk"
)

type SearchResult interface {
	isSearchResult()
}

type Pet struct {
	Name string `json:"name" bidirekt:"field"`
}

type Owner struct {
	Email string `json:"email" bidirekt:"field"`
}

func (Pet) isSearchResult()   {}
func (Owner) isSearchResult() {}

var _ = bidirekt.Union[SearchResult](Pet{}, Owner{})

var _ = bidirekt.RestProvides("GET", "/search", bidirekt.Response(200, SearchResult(nil)))

var _ = bidirekt.RestProvides("GET", "/search/first", bidirekt.Response(200, (*SearchResult)(nil)))

var _ = bidirekt.RestProvides("GET", "/search/by-id", bidirekt.Response(200, map[string]SearchResult{}, bidirekt.Named("ResultsByID")))
