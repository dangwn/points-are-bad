package platform

import (
	"github.com/gin-gonic/gin"
)

//******************************//
// Default handlers for PAB API //
//******************************//

type PABInfo struct {
	Id       string
	Hostname string
}

func (p *PABApi) getInfo() *PABInfo {
	if p == nil {
		return nil
	}
	return &PABInfo{
		Id:       p.id,
		Hostname: p.hostname,
	}
}

func getConfig(p *PABApi, c *gin.Context) {
	c.JSON(200, p.Config())
}

func getInfo(p *PABApi, c *gin.Context) {
	c.JSON(200, p.getInfo())
}

func health(p *PABApi, c *gin.Context) {
	c.JSON(200, gin.H{"healthy": true})
}
