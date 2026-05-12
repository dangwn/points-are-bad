package platform

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// PABInfo contains process-level metadata returned by the info endpoint.
type PABInfo struct {
	ID       string `json:"id"`
	Hostname string `json:"hostname"`
}

// getConfig returns the runtime API configuration.
// @Summary Get API config
// @Tags platform
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Router /config [get]
func getConfig(p *PABApi, c *gin.Context) {
	c.JSON(http.StatusOK, p.Config())
}

// getInfo returns basic process metadata.
// @Summary Get API info
// @Tags platform
// @Produce json
// @Success 200 {object} PABInfo
// @Router /info [get]
func getInfo(p *PABApi, c *gin.Context) {
	c.JSON(http.StatusOK, &PABInfo{
		ID:       p.id,
		Hostname: p.hostname,
	})
}

// health reports API liveness.
// @Summary Health check
// @Tags platform
// @Produce json
// @Success 200 {object} map[string]bool
// @Router /healthz [get]
func health(_ *PABApi, c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"healthy": true})
}
