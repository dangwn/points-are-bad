package rabbitmq

import (
	"time"

	f "github.com/dangwn/points-are-bad/points-are-bad/internal/shared/functools"
)

var PUB_TIMEOUT time.Duration = time.Second * f.GetEnv("RABBIT_PUB_TIMIEOUT", time.Duration(15))
var APP_NAME string = f.GetEnv("APP_NAME", "APP")
