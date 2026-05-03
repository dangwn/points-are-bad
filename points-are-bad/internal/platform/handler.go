package platform

import (
	"fmt"

	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform/errors"
	"github.com/gin-gonic/gin"
)

type handlerFunc func(*PABApi, *gin.Context)

func (p *PABApi) addHandler(method, path string, handler handlerFunc) (e error) {
	if !isValidMethod(method) {
		return errors.RouterError(fmt.Sprintf("%q is not a valid routing method", method))
	}
	defer func() {
		if r := recover(); r != nil {
			e = errors.RouterError(fmt.Sprintf("error adding handler %s::%s", method, path))
		}
	}()
	p.engine.Handle(method, path, partialHandler(p, handler))
	return nil
}

func (p *PABApi) addGINHandler(method, path string, handler gin.HandlerFunc) (e error) {
	if !isValidMethod(method) {
		return errors.RouterError(fmt.Sprintf("%q is not a valid routing method", method))
	}
	defer func() {
		if r := recover(); r != nil {
			e = errors.RouterError(fmt.Sprintf("error adding handler %s::%s", method, path))
		}
	}()
	p.engine.Handle(method, path, handler)
	return nil
}
