package platform

import "github.com/gin-gonic/gin"

// AddMiddleware registers gin middleware on the API engine.
func (p *PABApi) AddMiddleware(m ...gin.HandlerFunc) {
	p.engine.Use(m...)
}
