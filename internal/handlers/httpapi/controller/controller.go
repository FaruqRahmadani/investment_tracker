// Package controller provides HTTP controllers for the httpapi package.
package controller

type Controller struct {
	Health    *HealthController
	Portfolio *PortfolioController
	Price     *PriceController
}

func NewController(health *HealthController, portfolio *PortfolioController, price *PriceController) *Controller {
	return &Controller{Health: health, Portfolio: portfolio, Price: price}
}
