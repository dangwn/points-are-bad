package gateway

import (
	"net/http"

	"github.com/dangwn/points-are-bad/points-are-bad/config"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform"
	"github.com/gin-gonic/gin"
)

// getPredictStatusHandler proxies the predict service status to admin users.
// @Summary Get predictor status
// @Tags admin
// @Security ApiKeyAuth
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Failure 401 {string} string
// @Failure 502 {string} string
// @Router /admin/predict/status [get]
func getPredictStatusHandler(p *platform.PABApi, c *gin.Context) {
	if !requireCurrentUserAdmin(c) {
		return
	}

	url := config.PredictAPIURL + "/predict/status"
	resp := p.Client.Get(url, nil)
	if resp.RequestError != nil {
		c.AbortWithStatus(http.StatusBadGateway)
		p.Logger.Debug(resp.RequestError)
		return
	}

	var body map[string]interface{}
	if err := resp.Scan(&body); err != nil {
		c.AbortWithStatus(http.StatusBadGateway)
		p.Logger.Debug(err)
		return
	}
	c.JSON(resp.Status, body)
}

// refreshPredictorHandler proxies a predictor refresh request for admin users.
// @Summary Refresh predictor
// @Tags admin
// @Security ApiKeyAuth
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Failure 401 {string} string
// @Failure 502 {string} string
// @Router /admin/predict/refresh [post]
func refreshPredictorHandler(p *platform.PABApi, c *gin.Context) {
	if !requireCurrentUserAdmin(c) {
		return
	}

	url := config.PredictAPIURL + "/predict/refresh"
	resp := p.Client.Post(url, struct{}{}, nil)
	if resp.RequestError != nil {
		c.AbortWithStatus(http.StatusBadGateway)
		p.Logger.Debug(resp.RequestError)
		return
	}

	var body map[string]interface{}
	if err := resp.Scan(&body); err != nil {
		c.AbortWithStatus(http.StatusBadGateway)
		p.Logger.Debug(err)
		return
	}
	c.JSON(resp.Status, body)
}

// postPredictHandler proxies a prediction request for admin users.
// @Summary Run prediction
// @Tags admin
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Failure 400 {string} string
// @Failure 401 {string} string
// @Failure 502 {string} string
// @Router /admin/predict [post]
func postPredictHandler(p *platform.PABApi, c *gin.Context) {
	if !requireCurrentUserAdmin(c) {
		return
	}

	var payload map[string]interface{}
	if err := c.BindJSON(&payload); err != nil {
		c.AbortWithStatus(http.StatusBadRequest)
		p.Logger.Debug(err)
		return
	}

	url := config.PredictAPIURL + "/predict"
	resp := p.Client.Post(url, payload, nil)
	if resp.RequestError != nil {
		c.AbortWithStatus(http.StatusBadGateway)
		p.Logger.Debug(resp.RequestError)
		return
	}

	var body map[string]interface{}
	if err := resp.Scan(&body); err != nil {
		c.AbortWithStatus(http.StatusBadGateway)
		p.Logger.Debug(err)
		return
	}
	c.JSON(resp.Status, body)
}
