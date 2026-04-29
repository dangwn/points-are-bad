package platform

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform/errors"
)

// PAB API Handler function defintion
type handlerFunc func(*PABApi, *gin.Context)

// Private method to add a context handler to the PAB engine
// If the provided handler has an invalid method or has the same path as a handler
// that has already been provided, the recovered panic will return an error
func (p *PABApi) addHandler(method, path string, handler handlerFunc) (e error) {
	if !isValidMethod(method) {
		e = errors.RouterError(fmt.Sprintf(`"%s" not a valid routing method`, method))
		return
	}
	defer func() {
		if err := recover(); err != nil {
			e = errors.RouterError(fmt.Sprintf("error adding handler %s::%s", method, path))
		}
	}()
	p.engine.Handle(method, path, partialHandler(p, handler))

	return nil
}
