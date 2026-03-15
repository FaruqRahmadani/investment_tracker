// Package httpapi provides HTTP delivery using Echo.
package httpapi

import (
	"github.com/FaruqRahmadani/investment_tracker/internal/handlers/httpapi/controller"

	"github.com/labstack/echo/v4"
)

// RegisterRoutes registers HTTP routes on the provided Echo instance.
func RegisterRoutes(e *echo.Echo, ctrl *controller.Controller) {
	e.GET("/health", ctrl.Health.Health)
	e.GET("/portfolio", ctrl.Portfolio.Portfolio)
	e.POST("/portfolio/import", ctrl.Portfolio.ImportPortfolioBibit)
	e.GET("/fund", ctrl.Price.Fund)
	e.POST("/update", ctrl.Price.Update)
}
