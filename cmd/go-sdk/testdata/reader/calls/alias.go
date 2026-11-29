package calls

import (
	"net/http"

	sdk "github.com/bidirekt/go-sdk"
)

var _ = sdk.RestProvides(http.MethodGet, "/alias",
	sdk.Response(http.StatusOK, nil),
)
