package rabbitmq

import (
	"time"

	f "github.com/dangwn/points-are-bad/points-are-bad/internal/shared/functools"
)

var (
	pubTimeout = time.Second * f.GetEnv("RABBIT_PUB_TIMIEOUT", time.Duration(15))
	appName    = f.GetEnv("APP_NAME", "APP")
)
