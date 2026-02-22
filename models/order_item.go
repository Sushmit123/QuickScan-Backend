package models

type OrderItem struct {
	OrderID   string
	ProductID string
	Quantity  int
	Price     float64
}
