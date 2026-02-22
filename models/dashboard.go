package models

import "time"

// Card summary responses
type SummaryCard struct {
	Label string      `json:"label"`
	Value interface{} `json:"value"`
	Icon  string      `json:"icon,omitempty"`
}

type TotalRevenueResponse struct {
	TotalRevenue float64 `json:"total_revenue"`
}

type TotalOrdersResponse struct {
	TotalOrders int64 `json:"total_orders"`
}

type TotalProductsResponse struct {
	TotalProducts int64 `json:"total_products"`
}

type LowStockCountResponse struct {
	LowStockCount int64 `json:"low_stock_count"`
}

type TodayRevenueResponse struct {
	TodayRevenue float64 `json:"today_revenue"`
}

// Low stock product details
type LowStockProduct struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Quantity int    `json:"quantity"`
}

type LowStockProductsResponse struct {
	Products []LowStockProduct `json:"products"`
	Count    int64             `json:"count"`
}

// Out of stock product details
type OutOfStockProduct struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type OutOfStockProductsResponse struct {
	Products []OutOfStockProduct `json:"products"`
	Count    int64               `json:"count"`
}

// Inventory value
type InventoryValueResponse struct {
	InventoryValue float64 `json:"inventory_value"`
}

// Sales trend - line chart data
type SalesTrendPoint struct {
	Date        string  `json:"date"`
	TotalRevenue float64 `json:"total_revenue"`
}

type SalesTrendResponse struct {
	Data []SalesTrendPoint `json:"data"`
}

// Top selling products - bar chart data
type TopSellingProduct struct {
	Name       string `json:"name"`
	TotalSold  int64  `json:"total_sold"`
	ProductID  string `json:"product_id,omitempty"`
}

type TopSellingProductsResponse struct {
	Products []TopSellingProduct `json:"products"`
}

// Revenue by day
type RevenueByDay struct {
	Day     string  `json:"day"`
	Revenue float64 `json:"revenue"`
}

type RevenueByDayResponse struct {
	Data []RevenueByDay `json:"data"`
}

// Revenue by month
type RevenueByMonth struct {
	Month   string  `json:"month"`
	Revenue float64 `json:"revenue"`
}

type RevenueByMonthResponse struct {
	Data []RevenueByMonth `json:"data"`
}

// Dashboard summary - all cards in one response
type DashboardSummary struct {
	TotalRevenue    float64 `json:"total_revenue"`
	TotalOrders     int64   `json:"total_orders"`
	TotalProducts   int64   `json:"total_products"`
	LowStockCount   int64   `json:"low_stock_count"`
	TodayRevenue    float64 `json:"today_revenue"`
	OutOfStockCount int64   `json:"out_of_stock_count"`
	InventoryValue  float64 `json:"inventory_value"`
	LastUpdated     time.Time `json:"last_updated"`
}
