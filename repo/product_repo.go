package repo

import (
	"context"

	"app/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

func CreateProduct(db *pgxpool.Pool, p *models.Product) (string, error) {
	var id string
	err := db.QueryRow(
		context.Background(),
		`INSERT INTO products(barcode,name,price,quantity)
		 VALUES($1,$2,$3,$4) RETURNING id`,
		p.Barcode, p.Name, p.Price, p.Quantity,
	).Scan(&id)
	return id, err
}

func GetProductByBarcode(db *pgxpool.Pool, barcode string) (*models.Product, error) {
	row := db.QueryRow(
		context.Background(),
		`SELECT id,barcode,name,price,quantity FROM products WHERE barcode=$1`,
		barcode,
	)

	var p models.Product
	err := row.Scan(&p.ID, &p.Barcode, &p.Name, &p.Price, &p.Quantity)
	return &p, err
}

func GetAllProducts(db *pgxpool.Pool) ([]*models.Product, error) {
	rows, err := db.Query(
		context.Background(),
		`SELECT id,barcode,name,price,quantity FROM products`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []*models.Product
	for rows.Next() {
		var p models.Product
		err := rows.Scan(&p.ID, &p.Barcode, &p.Name, &p.Price, &p.Quantity)
		if err != nil {
			return nil, err
		}
		products = append(products, &p)
	}

	return products, rows.Err()
}

func UpdateProduct(db *pgxpool.Pool, id string, p *models.Product) error {
	_, err := db.Exec(
		context.Background(),
		`UPDATE products SET barcode=$1,name=$2,price=$3,quantity=$4 WHERE id=$5`,
		p.Barcode, p.Name, p.Price, p.Quantity, id,
	)
	return err
}

func DeleteProduct(db *pgxpool.Pool, id string) error {
	_, err := db.Exec(
		context.Background(),
		`DELETE FROM products WHERE id=$1`,
		id,
	)
	return err
}
