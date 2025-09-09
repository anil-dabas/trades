package routes

import (
	"trades-service/internal/handler"
	"trades-service/internal/middleware"
	"trades-service/pkg/constants"
	"trades-service/pkg/response"

	"github.com/gin-gonic/gin"
)

// SetupRoutes configures all application routes
func SetupRoutes(tradeHandler *handler.TradeHandler, candleHandler *handler.CandleHandler) *gin.Engine {
	router := gin.Default()

	// Add middleware
	router.Use(middleware.RequestContext())
	router.Use(gin.Recovery())

	// Health check endpoint
	router.GET(constants.HealthPath, func(c *gin.Context) {
		c.JSON(200, response.NewSuccessJson(c.Request.Context(), &gin.H{"status": "ok"}, 200))
	})

	// API routes
	api := router.Group(constants.CurrentBasePath)
	{
		trades := api.Group(constants.TradesPath)
		{
			trades.GET("", tradeHandler.GetTrades)
		}

		candles := api.Group(constants.CandlesPath)
		{
			candles.GET("", candleHandler.GetCandles)
		}
	}

	return router
}
