package controllers

import (
	"net/http"

	"app/models"
	"app/repo"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
)

// AddProduct godoc
// @Summary Add product
// @Tags Products
// @Accept json
// @Produce json
// @Param product body models.Product true "Product (ID will be auto-generated, ignore in request)"
// @Success 200 {object} map[string]string
// @Router /api/products [post]
func AddProduct(c echo.Context) error {
	db := c.Get("db").(*pgxpool.Pool)

	var p models.Product
	if err := c.Bind(&p); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "invalid body"})
	}

	id, err := repo.CreateProduct(db, &p)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "db error"})
	}

	return c.JSON(http.StatusOK, echo.Map{"id": id})
}

// GetProducts godoc
// @Summary Get all products or by barcode
// @Tags Products
// @Produce json
// @Param barcode path string false "Barcode (optional)"
// @Success 200 {object} []models.Product
// @Router /api/products [get]
// @Router /api/products/{barcode} [get]
func GetProducts(c echo.Context) error {
	db := c.Get("db").(*pgxpool.Pool)

	barcode := c.Param("barcode")

	// If barcode is provided, get single product
	if barcode != "" {
		product, err := repo.GetProductByBarcode(db, barcode)
		if err != nil {
			return c.JSON(http.StatusNotFound, echo.Map{"error": "not found"})
		}
		return c.JSON(http.StatusOK, product)
	}

	// If no barcode, get all products
	products, err := repo.GetAllProducts(db)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "db error"})
	}

	if products == nil {
		products = make([]*models.Product, 0)
	}

	return c.JSON(http.StatusOK, products)
}

// UpdateProduct godoc
// @Summary Update product by ID
// @Tags Products
// @Accept json
// @Produce json
// @Param id path string true "Product ID"
// @Param product body models.Product true "Product (ID will be ignored)"
// @Success 200 {object} map[string]string
// @Router /api/products/{id} [put]
func UpdateProduct(c echo.Context) error {
	db := c.Get("db").(*pgxpool.Pool)

	id := c.Param("id")

	var p models.Product
	if err := c.Bind(&p); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "invalid body"})
	}

	err := repo.UpdateProduct(db, id, &p)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "db error"})
	}

	return c.JSON(http.StatusOK, echo.Map{"message": "product updated"})
}

// DeleteProduct godoc
// @Summary Delete product by ID
// @Tags Products
// @Produce json
// @Param id path string true "Product ID"
// @Success 200 {object} map[string]string
// @Router /api/products/{id} [delete]
func DeleteProduct(c echo.Context) error {
	db := c.Get("db").(*pgxpool.Pool)

	id := c.Param("id")

	err := repo.DeleteProduct(db, id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "db error"})
	}

	return c.JSON(http.StatusOK, echo.Map{"message": "product deleted"})
}
