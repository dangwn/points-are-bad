package platform

import "github.com/gin-gonic/gin"

func (p *PABApi) AddMiddleware(m ...gin.HandlerFunc) {
	p.engine.Use(m...)
}
