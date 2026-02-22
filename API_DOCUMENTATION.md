# Dashboard API Documentation

## Overview

Complete set of REST API endpoints for the SmartBilling Dashboard with all summary cards, charts, and stock monitoring features.

---

## 🔷 SUMMARY CARDS APIs

### 1️⃣ Get Dashboard Summary (All Data)

**Endpoint:** `GET /api/dashboard/summary`

**Description:** Returns all dashboard metrics in a single request
**Response:**

```json
{
  "total_revenue": 45000.5,
  "total_orders": 125,
  "total_products": 50,
  "low_stock_count": 8,
  "today_revenue": 2300.75,
  "out_of_stock_count": 2,
  "inventory_value": 75000.0,
  "last_updated": "2026-02-20T10:30:45Z"
}
```

---

### 2️⃣ Total Revenue (All Time)

**Endpoint:** `GET /api/dashboard/total-revenue`

**Description:** Get total revenue from all orders
**Response:**

```json
{
  "total_revenue": 45000.5
}
```

---

### 3️⃣ Total Orders (Bills Generated)

**Endpoint:** `GET /api/dashboard/total-orders`

**Description:** Get total count of orders/bills generated
**Response:**

```json
{
  "total_orders": 125
}
```

---

### 4️⃣ Total Products

**Endpoint:** `GET /api/dashboard/total-products`

**Description:** Get total count of products in inventory
**Response:**

```json
{
  "total_products": 50
}
```

---

### 5️⃣ Low Stock Count

**Endpoint:** `GET /api/dashboard/low-stock-count`

**Description:** Get count of products with quantity < 10
**Response:**

```json
{
  "low_stock_count": 8
}
```

---

### 6️⃣ Today Revenue Only

**Endpoint:** `GET /api/dashboard/today-revenue`

**Description:** Get revenue for today only
**Response:**

```json
{
  "today_revenue": 2300.75
}
```

---

## 📊 CHART SECTION APIs

### 7️⃣ Sales Trend (Line Chart)

**Endpoint:** `GET /api/dashboard/sales-trend`

**Description:** Get sales data grouped by date for line chart visualization
**Response:**

```json
{
  "data": [
    {
      "date": "2026-02-15",
      "total_revenue": 1500.0
    },
    {
      "date": "2026-02-16",
      "total_revenue": 2000.0
    },
    {
      "date": "2026-02-17",
      "total_revenue": 1800.0
    },
    {
      "date": "2026-02-18",
      "total_revenue": 2300.5
    },
    {
      "date": "2026-02-19",
      "total_revenue": 2400.0
    }
  ]
}
```

---

### 8️⃣ Top Selling Products (Bar Chart)

**Endpoint:** `GET /api/dashboard/top-selling-products`

**Description:** Get top 10 best selling products by quantity sold
**Response:**

```json
{
  "products": [
    {
      "product_id": "p1",
      "name": "Product A",
      "total_sold": 250
    },
    {
      "product_id": "p2",
      "name": "Product B",
      "total_sold": 180
    },
    {
      "product_id": "p3",
      "name": "Product C",
      "total_sold": 150
    },
    {
      "product_id": "p4",
      "name": "Product D",
      "total_sold": 120
    },
    {
      "product_id": "p5",
      "name": "Product E",
      "total_sold": 95
    }
  ]
}
```

---

### 9️⃣ Revenue by Day

**Endpoint:** `GET /api/dashboard/revenue-by-day`

**Description:** Get revenue grouped by day in descending order
**Response:**

```json
{
  "data": [
    {
      "day": "2026-02-20",
      "revenue": 3500.0
    },
    {
      "day": "2026-02-19",
      "revenue": 2400.0
    },
    {
      "day": "2026-02-18",
      "revenue": 2300.5
    },
    {
      "day": "2026-02-17",
      "revenue": 1800.0
    },
    {
      "day": "2026-02-16",
      "revenue": 2000.0
    }
  ]
}
```

---

### 🔟 Revenue by Month

**Endpoint:** `GET /api/dashboard/revenue-by-month`

**Description:** Get revenue grouped by month in descending order
**Response:**

```json
{
  "data": [
    {
      "month": "2026-02-01",
      "revenue": 25000.0
    },
    {
      "month": "2026-01-01",
      "revenue": 20000.5
    },
    {
      "month": "2025-12-01",
      "revenue": 18500.0
    }
  ]
}
```

---

## 📦 STOCK MONITORING SECTION

### 1️⃣1️⃣ Low Stock Products

**Endpoint:** `GET /api/dashboard/low-stock-products`

**Description:** Get full list of products with quantity < 10
**Response:**

```json
{
  "products": [
    {
      "id": "p1",
      "name": "Product A",
      "quantity": 3
    },
    {
      "id": "p2",
      "name": "Product B",
      "quantity": 5
    },
    {
      "id": "p3",
      "name": "Product C",
      "quantity": 7
    },
    {
      "id": "p4",
      "name": "Product D",
      "quantity": 9
    }
  ],
  "count": 4
}
```

---

### 1️⃣2️⃣ Out of Stock Products

**Endpoint:** `GET /api/dashboard/out-of-stock-products`

**Description:** Get list of products with quantity = 0
**Response:**

```json
{
  "products": [
    {
      "id": "p10",
      "name": "Product X"
    },
    {
      "id": "p11",
      "name": "Product Y"
    }
  ],
  "count": 2
}
```

---

### 1️⃣3️⃣ Inventory Value

**Endpoint:** `GET /api/dashboard/inventory-value`

**Description:** Get total inventory value (sum of price \* quantity)
**Response:**

```json
{
  "inventory_value": 75000.0
}
```

---

## Files Created

### 1. Models (`models/dashboard.go`)

- Response structures for all dashboard APIs
- Summary card models
- Chart data models
- Stock monitoring models

### 2. Repository (`repo/dashboard_repo.go`)

- Database query functions
- All SQL queries implemented as Go functions
- Efficient data fetching from PostgreSQL

### 3. Controller (`controllers/dashboard_controller.go`)

- 13 API handler functions
- Swagger documentation annotations
- Error handling

### 4. Routes (`routes/routes.go`)

- Updated with 13 new dashboard endpoints
- Organized by category (Summary, Charts, Stock Monitoring)

---

## Usage Notes

1. **All endpoints use GET method** - No request body needed
2. **All responses are JSON formatted**
3. **Error responses follow pattern:**
   ```json
   {
     "error": "error message"
   }
   ```
4. **Base URL:** `http://localhost:8080`
5. **Full URL examples:**
   - `http://localhost:8080/api/dashboard/summary`
   - `http://localhost:8080/api/dashboard/sales-trend`
   - `http://localhost:8080/api/dashboard/low-stock-products`

---

## Frontend Integration

Example usage in frontend:

```javascript
// Get all summary data
fetch("http://localhost:8080/api/dashboard/summary")
  .then((res) => res.json())
  .then((data) => console.log(data));

// Get sales trend for chart
fetch("http://localhost:8080/api/dashboard/sales-trend")
  .then((res) => res.json())
  .then((data) => {
    // Use data.data array for chart x-axis (dates) and y-axis (revenue)
  });

// Get top products
fetch("http://localhost:8080/api/dashboard/top-selling-products")
  .then((res) => res.json())
  .then((data) => {
    // Use data.products for bar chart
  });
```

---

## Database Requirements

The database must have these tables:

- `orders` (with `id`, `created_at`, `total`, `mobile`)
- `products` (with `id`, `name`, `quantity`, `price`)
- `order_items` (with `order_id`, `product_id`, `quantity`, `price`)

All queries use standard PostgreSQL syntax.
