package platform

import "github.com/gin-gonic/gin"

func init() {
	mode := gin.DebugMode // gin.ReleaseMode
	gin.SetMode(mode)
}
