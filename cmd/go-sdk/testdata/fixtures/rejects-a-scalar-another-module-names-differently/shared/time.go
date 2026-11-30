package shared

import (
	"time"

	"github.com/bidirekt/go-sdk"
)

const Version = "1"

var _ = bidirekt.Scalar[time.Time]("Timestamp")
