package petstore

import (
	"github.com/bidirekt/go-sdk"
)

type User struct {
	Name string `json:"name" bidirekt:"field"`
}

type Pet struct {
	Species string `json:"species" bidirekt:"field"`
}

type Node struct {
	ID string `json:"id" bidirekt:"field"`
}

var _ = bidirekt.Union[Node](User{}, Pet{})

type SearchResult interface {
	isSearchResult()
}

func (User) isSearchResult() {}
func (*Pet) isSearchResult() {}

var _ = bidirekt.Union[SearchResult](User{}, &Pet{})

type NodeArguments struct {
	ID string `json:"id" bidirekt:"field"`
}

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("node"),
	bidirekt.Arguments(NodeArguments{}),
	bidirekt.Returns((*Node)(nil)),
)

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("nodes"), bidirekt.Returns([]Node{}))

var _ = bidirekt.GraphqlConsumes("petstore_api", bidirekt.Query("search"), bidirekt.Returns([]SearchResult{}))
