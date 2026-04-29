package platform

import (
	"github.com/gin-gonic/gin"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform/services/requests"
)

// Map containing valid routing methods
// Quick lookup to see if routing method is valid
var ValidRouteMethods = requests.ValidMethods

// Lookup if method is valid
func isValidMethod(method string) bool {
	_, ok := ValidRouteMethods[method]
	return ok
}

// Converts PAB Handler function into gin context handler
func partialHandler(p *PABApi, h handlerFunc) func(c *gin.Context) {
	return func(c *gin.Context) {
		h(p, c)
	}
}
