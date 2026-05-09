package main

import (
	"net/http"
	"os"

	"github.com/Edx0n/reading-club-app/internal/handlers"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	h := handlers.NewBookHandler()
	e.GET("/books", h.List)
	e.GET("/books/:id", h.Get)
	e.POST("/books", h.Create)
	e.DELETE("/books/:id", h.Delete)

	port := os.Getenv("PORT")
	if port == "" { port = "8080" }
	e.Logger.Fatal(e.Start(":" + port))
}