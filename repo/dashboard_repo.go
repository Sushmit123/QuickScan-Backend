package repo

import (
	"context"
	"time"
	"app/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

// GetTotalRevenue returns total revenue from all orders
func GetTotalRevenue(db *pgxpool.Pool) (float64, error) {
	var totalRevenue float64
	err := db.QueryRow(
		context.Background(),
		`SELECT COALESCE(SUM(total), 0) AS total_revenue FROM orders`,
	).Scan(&totalRevenue)
	return totalRevenue, err
}

// GetTotalOrders returns total number of orders
func GetTotalOrders(db *pgxpool.Pool) (int64, error) {
	var count int64
	err := db.QueryRow(
		context.Background(),
		`SELECT COUNT(*) AS total_orders FROM orders`,
	).Scan(&count)
	return count, err
}

// GetTotalProducts returns total number of products
func GetTotalProducts(db *pgxpool.Pool) (int64, error) {
	var count int64
	err := db.QueryRow(
		context.Background(),
		`SELECT COUNT(*) AS total_products FROM products`,
	).Scan(&count)
	return count, err
}

// GetLowStockCount returns count of products with quantity < 10
func GetLowStockCount(db *pgxpool.Pool) (int64, error) {
	var count int64
	err := db.QueryRow(
		context.Background(),
		`SELECT COUNT(*) AS low_stock_count FROM products WHERE quantity < 10`,
	).Scan(&count)
	return count, err
}

// GetTodayRevenue returns revenue for today only
func GetTodayRevenue(db *pgxpool.Pool) (float64, error) {
	var todayRevenue float64
	err := db.QueryRow(
		context.Background(),
		`SELECT COALESCE(SUM(total), 0) AS today_revenue 
		 FROM orders 
		 WHERE created_at::date = CURRENT_DATE`,
	).Scan(&todayRevenue)
	return todayRevenue, err
}

// GetOutOfStockCount returns count of products with quantity = 0
func GetOutOfStockCount(db *pgxpool.Pool) (int64, error) {
	var count int64
	err := db.QueryRow(
		context.Background(),
		`SELECT COUNT(*) AS out_of_stock_count FROM products WHERE quantity = 0`,
	).Scan(&count)
	return count, err
}

// GetInventoryValue returns total inventory value
func GetInventoryValue(db *pgxpool.Pool) (float64, error) {
	var inventoryValue float64
	err := db.QueryRow(
		context.Background(),
		`SELECT COALESCE(SUM(price * quantity), 0) AS inventory_value FROM products`,
	).Scan(&inventoryValue)
	return inventoryValue, err
}

// GetSalesTrend returns sales data grouped by date for line chart
func GetSalesTrend(db *pgxpool.Pool) ([]models.SalesTrendPoint, error) {
	rows, err := db.Query(
		context.Background(),
		`SELECT created_at::date::text AS order_date, SUM(total) AS total_revenue
		 FROM orders
		 GROUP BY created_at::date
		 ORDER BY created_at::date`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var trends []models.SalesTrendPoint
	for rows.Next() {
		var point models.SalesTrendPoint
		if err := rows.Scan(&point.Date, &point.TotalRevenue); err != nil {
			return nil, err
		}
		trends = append(trends, point)
	}

	return trends, rows.Err()
}

// GetTopSellingProducts returns top 10 best selling products
func GetTopSellingProducts(db *pgxpool.Pool) ([]models.TopSellingProduct, error) {
	rows, err := db.Query(
		context.Background(),
		`SELECT p.id, p.name, SUM(oi.quantity) AS total_sold
		 FROM order_items oi
		 JOIN products p ON oi.product_id = p.id
		 GROUP BY p.id, p.name
		 ORDER BY total_sold DESC
		 LIMIT 10`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []models.TopSellingProduct
	for rows.Next() {
		var product models.TopSellingProduct
		if err := rows.Scan(&product.ProductID, &product.Name, &product.TotalSold); err != nil {
			return nil, err
		}
		products = append(products, product)
	}

	return products, rows.Err()
}

// GetRevenueByDay returns revenue grouped by day
func GetRevenueByDay(db *pgxpool.Pool) ([]models.RevenueByDay, error) {
	rows, err := db.Query(
		context.Background(),
		`SELECT created_at::date::text AS day, SUM(total) AS revenue
		 FROM orders
		 GROUP BY created_at::date
		 ORDER BY created_at::date DESC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var revenues []models.RevenueByDay
	for rows.Next() {
		var rev models.RevenueByDay
		if err := rows.Scan(&rev.Day, &rev.Revenue); err != nil {
			return nil, err
		}
		revenues = append(revenues, rev)
	}

	return revenues, rows.Err()
}

// GetRevenueByMonth returns revenue grouped by month
func GetRevenueByMonth(db *pgxpool.Pool) ([]models.RevenueByMonth, error) {
	rows, err := db.Query(
		context.Background(),
		`SELECT DATE_TRUNC('month', created_at)::date::text AS month, SUM(total) AS revenue
		 FROM orders
		 GROUP BY DATE_TRUNC('month', created_at)::date
		 ORDER BY DATE_TRUNC('month', created_at)::date DESC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var revenues []models.RevenueByMonth
	for rows.Next() {
		var rev models.RevenueByMonth
		if err := rows.Scan(&rev.Month, &rev.Revenue); err != nil {
			return nil, err
		}
		revenues = append(revenues, rev)
	}

	return revenues, rows.Err()
}

// GetLowStockProducts returns products with quantity < 10
func GetLowStockProducts(db *pgxpool.Pool) ([]models.LowStockProduct, error) {
	rows, err := db.Query(
		context.Background(),
		`SELECT id, name, quantity
		 FROM products
		 WHERE quantity < 10
		 ORDER BY quantity ASC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []models.LowStockProduct
	for rows.Next() {
		var product models.LowStockProduct
		if err := rows.Scan(&product.ID, &product.Name, &product.Quantity); err != nil {
			return nil, err
		}
		products = append(products, product)
	}

	return products, rows.Err()
}

// GetOutOfStockProducts returns products with quantity = 0
func GetOutOfStockProducts(db *pgxpool.Pool) ([]models.OutOfStockProduct, error) {
	rows, err := db.Query(
		context.Background(),
		`SELECT id, name
		 FROM products
		 WHERE quantity = 0`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []models.OutOfStockProduct
	for rows.Next() {
		var product models.OutOfStockProduct
		if err := rows.Scan(&product.ID, &product.Name); err != nil {
			return nil, err
		}
		products = append(products, product)
	}

	return products, rows.Err()
}

// GetDashboardSummary returns all summary data at once
func GetDashboardSummary(db *pgxpool.Pool) (*models.DashboardSummary, error) {
	var summary models.DashboardSummary

	// Get all summary metrics in parallel-like fashion
	totalRev, err := GetTotalRevenue(db)
	if err != nil {
		return nil, err
	}
	summary.TotalRevenue = totalRev

	totalOrders, err := GetTotalOrders(db)
	if err != nil {
		return nil, err
	}
	summary.TotalOrders = totalOrders

	totalProds, err := GetTotalProducts(db)
	if err != nil {
		return nil, err
	}
	summary.TotalProducts = totalProds

	lowStock, err := GetLowStockCount(db)
	if err != nil {
		return nil, err
	}
	summary.LowStockCount = lowStock

	todayRev, err := GetTodayRevenue(db)
	if err != nil {
		return nil, err
	}
	summary.TodayRevenue = todayRev

	outOfStock, err := GetOutOfStockCount(db)
	if err != nil {
		return nil, err
	}
	summary.OutOfStockCount = outOfStock

	invValue, err := GetInventoryValue(db)
	if err != nil {
		return nil, err
	}
	summary.InventoryValue = invValue

	summary.LastUpdated = time.Now()

	return &summary, nil
}
