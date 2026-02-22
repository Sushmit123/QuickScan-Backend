package routes

import (
	"app/controllers"

	"github.com/labstack/echo/v4"
)

func RegisterRoutes(e *echo.Echo) {
	api := e.Group("/api")

	// Product endpoints
	api.POST("/products", controllers.AddProduct)
	api.GET("/products", controllers.GetProducts)  // Get all products
	api.GET("/products/:barcode", controllers.GetProducts)  // Get by barcode
	api.PUT("/products/:id", controllers.UpdateProduct)  // Update product
	api.DELETE("/products/:id", controllers.DeleteProduct)  // Delete product

	// Billing endpoints
	api.POST("/billing/checkout", controllers.Checkout)

	// Dashboard endpoints - Summary Cards
	api.GET("/dashboard/summary", controllers.GetDashboardSummary)
	api.GET("/dashboard/total-revenue", controllers.GetTotalRevenue)
	api.GET("/dashboard/total-orders", controllers.GetTotalOrders)
	api.GET("/dashboard/total-products", controllers.GetTotalProducts)
	api.GET("/dashboard/low-stock-count", controllers.GetLowStockCount)
	api.GET("/dashboard/today-revenue", controllers.GetTodayRevenue)

	// Dashboard endpoints - Charts
	api.GET("/dashboard/sales-trend", controllers.GetSalesTrend)
	api.GET("/dashboard/top-selling-products", controllers.GetTopSellingProducts)
	api.GET("/dashboard/revenue-by-day", controllers.GetRevenueByDay)
	api.GET("/dashboard/revenue-by-month", controllers.GetRevenueByMonth)

	// Dashboard endpoints - Stock Monitoring
	api.GET("/dashboard/low-stock-products", controllers.GetLowStockProducts)
	api.GET("/dashboard/out-of-stock-products", controllers.GetOutOfStockProducts)
	api.GET("/dashboard/inventory-value", controllers.GetInventoryValue)
}
