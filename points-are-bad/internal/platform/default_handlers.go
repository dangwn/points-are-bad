package platform

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type pabInfo struct {
	ID       string `json:"id"`
	Hostname string `json:"hostname"`
}

func getConfig(p *PABApi, c *gin.Context) {
	c.JSON(http.StatusOK, p.Config())
}

func getInfo(p *PABApi, c *gin.Context) {
	c.JSON(http.StatusOK, &pabInfo{
		ID:       p.id,
		Hostname: p.hostname,
	})
}

func health(_ *PABApi, c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"healthy": true})
}
