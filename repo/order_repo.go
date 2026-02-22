package repo

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

func CreateOrder(db *pgxpool.Pool, total float64, mobile string) (string, error) {
	var id string
	err := db.QueryRow(
		context.Background(),
		`INSERT INTO orders(total,mobile) VALUES($1,$2) RETURNING id`,
		total, mobile,
	).Scan(&id)
	return id, err
}

func AddOrderItem(db *pgxpool.Pool, orderID, productID string, qty int, price float64) error {
	_, err := db.Exec(
		context.Background(),
		`INSERT INTO order_items(order_id,product_id,quantity,price)
		 VALUES($1,$2,$3,$4)`,
		orderID, productID, qty, price,
	)
	return err
}

func UpdateStock(db *pgxpool.Pool, productID string, qty int) error {
	_, err := db.Exec(
		context.Background(),
		`UPDATE products SET quantity=quantity-$1 WHERE id=$2`,
		qty, productID,
	)
	return err
}
