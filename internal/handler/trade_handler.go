package handler

import (
	"net/http"

	"trades-service/internal/models"
	"trades-service/internal/service"
	appErrors "trades-service/pkg/errors"
	"trades-service/pkg/response"
	"trades-service/pkg/validation"

	"github.com/gin-gonic/gin"
)

type TradeHandler struct {
	tradeService *service.TradeService
}

func NewTradeHandler(tradeService *service.TradeService) *TradeHandler {
	return &TradeHandler{
		tradeService: tradeService,
	}
}

// GetTrades handles GET /trades - returns last 50 trades for the specified symbol
func (h *TradeHandler) GetTrades(c *gin.Context) {
	var req models.TradeRequest

	// Bind query parameters
	if err := c.ShouldBindQuery(&req); err != nil {
		wrappedErr := appErrors.ValidationFailed("Invalid request parameters")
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

	// Get last 50 trades for the symbol (as per requirements)
	trades, err := h.tradeService.GetTradesBySymbol(c.Request.Context(), req.Symbol)
	if err != nil {
		wrappedErr := appErrors.InternalError("Failed to retrieve trades")
		c.JSON(wrappedErr.StatusCode, wrappedErr)
		return
	}

	c.JSON(http.StatusOK, response.NewSuccessJson(c.Request.Context(), &trades, http.StatusOK))
}
