

package main

import (
	"log"
	"os"

	"app/db"
	"app/routes"

	_ "app/docs"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	echoSwagger "github.com/swaggo/echo-swagger"
)

// @title Smart Billing System API
// @version 1.0
// @description Webcam-based barcode billing system
// @host localhost:8080
// @BasePath /
func main() {

	// Load .env
	godotenv.Load()

	// DB
	pool := db.DBConfig()
	defer pool.Close()

	e := echo.New()

	// ---------- GLOBAL MIDDLEWARE ----------
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	// ✅ CORS MIDDLEWARE (IMPORTANT)
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{
			"http://localhost:5173", // Vite frontend
			"http://127.0.0.1:5173",
		},
		AllowMethods: []string{
			echo.GET,
			echo.POST,
			echo.PUT,
			echo.DELETE,
			echo.OPTIONS,
		},
		AllowHeaders: []string{
			echo.HeaderOrigin,
			echo.HeaderContentType,
			echo.HeaderAccept,
			echo.HeaderAuthorization,
		},
		AllowCredentials: false,
	}))

	// Inject DB into context
	e.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			c.Set("db", pool)
			return next(c)
		}
	})

	// Swagger
	e.GET("/swagger/*", echoSwagger.WrapHandler)

	// Health
	e.GET("/ping", func(c echo.Context) error {
		return c.JSON(200, map[string]string{"message": "pong"})
	})

	// Routes
	routes.RegisterRoutes(e)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Println("🚀 Server running on :" + port)
	log.Fatal(e.Start(":" + port))
}
