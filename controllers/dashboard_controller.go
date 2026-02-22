package controllers

import (
	"net/http"

	"app/repo"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
)

// GetDashboardSummary godoc
// @Summary Get all dashboard summary cards
// @Tags Dashboard
// @Produce json
// @Success 200 {object} models.DashboardSummary
// @Router /api/dashboard/summary [get]
func GetDashboardSummary(c echo.Context) error {
	db := c.Get("db").(*pgxpool.Pool)

	summary, err := repo.GetDashboardSummary(db)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, summary)
}

// GetTotalRevenue godoc
// @Summary Get total revenue (all time)
// @Tags Dashboard
// @Produce json
// @Success 200 {object} models.TotalRevenueResponse
// @Router /api/dashboard/total-revenue [get]
func GetTotalRevenue(c echo.Context) error {
	db := c.Get("db").(*pgxpool.Pool)

	totalRevenue, err := repo.GetTotalRevenue(db)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, echo.Map{"total_revenue": totalRevenue})
}

// GetTotalOrders godoc
// @Summary Get total orders (bills generated)
// @Tags Dashboard
// @Produce json
// @Success 200 {object} models.TotalOrdersResponse
// @Router /api/dashboard/total-orders [get]
func GetTotalOrders(c echo.Context) error {
	db := c.Get("db").(*pgxpool.Pool)

	totalOrders, err := repo.GetTotalOrders(db)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, echo.Map{"total_orders": totalOrders})
}

// GetTotalProducts godoc
// @Summary Get total products count
// @Tags Dashboard
// @Produce json
// @Success 200 {object} models.TotalProductsResponse
// @Router /api/dashboard/total-products [get]
func GetTotalProducts(c echo.Context) error {
	db := c.Get("db").(*pgxpool.Pool)

	totalProducts, err := repo.GetTotalProducts(db)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, echo.Map{"total_products": totalProducts})
}

// GetLowStockCount godoc
// @Summary Get low stock product count (quantity < 10)
// @Tags Dashboard
// @Produce json
// @Success 200 {object} models.LowStockCountResponse
// @Router /api/dashboard/low-stock-count [get]
func GetLowStockCount(c echo.Context) error {
	db := c.Get("db").(*pgxpool.Pool)

	lowStockCount, err := repo.GetLowStockCount(db)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, echo.Map{"low_stock_count": lowStockCount})
}

// GetTodayRevenue godoc
// @Summary Get today's revenue only
// @Tags Dashboard
// @Produce json
// @Success 200 {object} models.TodayRevenueResponse
// @Router /api/dashboard/today-revenue [get]
func GetTodayRevenue(c echo.Context) error {
	db := c.Get("db").(*pgxpool.Pool)

	todayRevenue, err := repo.GetTodayRevenue(db)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, echo.Map{"today_revenue": todayRevenue})
}

// GetSalesTrend godoc
// @Summary Get sales trend data (date-wise revenue for line chart)
// @Tags Dashboard
// @Produce json
// @Success 200 {object} models.SalesTrendResponse
// @Router /api/dashboard/sales-trend [get]
func GetSalesTrend(c echo.Context) error {
	db := c.Get("db").(*pgxpool.Pool)

	trends, err := repo.GetSalesTrend(db)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, echo.Map{"data": trends})
}

// GetTopSellingProducts godoc
// @Summary Get top 10 selling products (for bar chart)
// @Tags Dashboard
// @Produce json
// @Success 200 {object} models.TopSellingProductsResponse
// @Router /api/dashboard/top-selling-products [get]
func GetTopSellingProducts(c echo.Context) error {
	db := c.Get("db").(*pgxpool.Pool)

	products, err := repo.GetTopSellingProducts(db)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, echo.Map{"products": products})
}

// GetRevenueByDay godoc
// @Summary Get revenue grouped by day
// @Tags Dashboard
// @Produce json
// @Success 200 {object} models.RevenueByDayResponse
// @Router /api/dashboard/revenue-by-day [get]
func GetRevenueByDay(c echo.Context) error {
	db := c.Get("db").(*pgxpool.Pool)

	revenues, err := repo.GetRevenueByDay(db)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, echo.Map{"data": revenues})
}

// GetRevenueByMonth godoc
// @Summary Get revenue grouped by month
// @Tags Dashboard
// @Produce json
// @Success 200 {object} models.RevenueByMonthResponse
// @Router /api/dashboard/revenue-by-month [get]
func GetRevenueByMonth(c echo.Context) error {
	db := c.Get("db").(*pgxpool.Pool)

	revenues, err := repo.GetRevenueByMonth(db)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, echo.Map{"data": revenues})
}

// GetLowStockProducts godoc
// @Summary Get list of low stock products (quantity < 10)
// @Tags Dashboard
// @Produce json
// @Success 200 {object} models.LowStockProductsResponse
// @Router /api/dashboard/low-stock-products [get]
func GetLowStockProducts(c echo.Context) error {
	db := c.Get("db").(*pgxpool.Pool)

	products, err := repo.GetLowStockProducts(db)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}

	count := int64(len(products))

	return c.JSON(http.StatusOK, echo.Map{
		"products": products,
		"count":    count,
	})
}

// GetOutOfStockProducts godoc
// @Summary Get list of out of stock products (quantity = 0)
// @Tags Dashboard
// @Produce json
// @Success 200 {object} models.OutOfStockProductsResponse
// @Router /api/dashboard/out-of-stock-products [get]
func GetOutOfStockProducts(c echo.Context) error {
	db := c.Get("db").(*pgxpool.Pool)

	products, err := repo.GetOutOfStockProducts(db)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}

	count := int64(len(products))

	return c.JSON(http.StatusOK, echo.Map{
		"products": products,
		"count":    count,
	})
}

// GetInventoryValue godoc
// @Summary Get total inventory value
// @Tags Dashboard
// @Produce json
// @Success 200 {object} models.InventoryValueResponse
// @Router /api/dashboard/inventory-value [get]
func GetInventoryValue(c echo.Context) error {
	db := c.Get("db").(*pgxpool.Pool)

	inventoryValue, err := repo.GetInventoryValue(db)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, echo.Map{"inventory_value": inventoryValue})
}
