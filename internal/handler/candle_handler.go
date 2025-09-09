package handler

import (
	"errors"
	"net/http"

	"trades-service/internal/config"
	"trades-service/internal/models"
	"trades-service/internal/service"
	"trades-service/pkg/constants"
	appErrors "trades-service/pkg/errors"
	"trades-service/pkg/response"
	"trades-service/pkg/validation"

	"github.com/gin-gonic/gin"
)

type CandleHandler struct {
	candleService *service.CandleService
	config        *config.Config
}

func NewCandleHandler(candleService *service.CandleService, cfg *config.Config) *CandleHandler {
	return &CandleHandler{
		candleService: candleService,
		config:        cfg,
	}
}

// GetCandles handles GET /candles - generates candles on-demand from trades
func (h *CandleHandler) GetCandles(c *gin.Context) {
	var req models.CandleRequest

	// Bind query parameters
	req.Symbol = c.Query(constants.SymbolParam)
	req.Interval = c.DefaultQuery(constants.IntervalParam, constants.DefaultInterval)

	// Validate symbol is required
	if req.Symbol == "" {
		wrappedErr := appErrors.ValidationFailed("symbol is required")
		c.JSON(wrappedErr.StatusCode, wrappedErr)
		return
	}

	// Validate the request
	if validationErrors := req.Validate(); len(validationErrors) > 0 {
		message := validation.FormatValidationErrors(validationErrors)
		wrappedErr := appErrors.ValidationFailed(message)
		c.JSON(wrappedErr.StatusCode, wrappedErr)
		return
	}

	// Generate candles on-demand from trades (no caching)
	candles, err := h.candleService.GetCandles(c.Request.Context(), req.Symbol, req.Interval)
	if err != nil {
		var appErr appErrors.Error
		if errors.As(err, &appErr) {
			c.JSON(appErr.StatusCode, appErr)
		} else {
			wrappedErr := appErrors.InternalError("Failed to generate candles")
			c.JSON(wrappedErr.StatusCode, wrappedErr)
		}
		return
	}

	c.JSON(http.StatusOK, response.NewSuccessJson(c.Request.Context(), &candles, http.StatusOK))
}
