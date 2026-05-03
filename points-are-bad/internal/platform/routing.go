package platform

import (
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform/services/requests"
	"github.com/gin-gonic/gin"
)

var validRouteMethods = requests.ValidMethods

func isValidMethod(method string) bool {
	_, ok := validRouteMethods[method]
	return ok
}

func partialHandler(p *PABApi, h handlerFunc) func(c *gin.Context) {
	return func(c *gin.Context) {
		h(p, c)
	}
}
