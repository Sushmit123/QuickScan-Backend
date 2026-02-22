package controllers

import (
	"net/http"

	"app/repo"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
)

type CheckoutRequest struct {
	Mobile string `json:"mobile"`
	Total  float64 `json:"total"`
	Items  []struct {
		ProductID string  `json:"product_id"`
		Quantity  int     `json:"quantity"`
		Price     float64 `json:"price"`
	} `json:"items"`
}

// Checkout godoc
// @Summary Billing checkout
// @Tags Billing
// @Accept json
// @Produce json
// @Param checkout body CheckoutRequest true "Checkout"
// @Success 200 {object} map[string]string
// @Router /api/billing/checkout [post]
func Checkout(c echo.Context) error {
	db := c.Get("db").(*pgxpool.Pool)

	var req CheckoutRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "invalid data"})
	}

	orderID, err := repo.CreateOrder(db, req.Total, req.Mobile)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "order failed"})
	}

	for _, item := range req.Items {
		err = repo.AddOrderItem(db, orderID, item.ProductID, item.Quantity, item.Price)
		_ = repo.UpdateStock(db, item.ProductID, item.Quantity)
	}

	return c.JSON(http.StatusOK, echo.Map{
		"message": "checkout success",
		"order_id": orderID,
	})
}
