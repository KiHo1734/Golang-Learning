package main

import (
	"log"

	"github.com/KiHo1734/Golang-Learning/database"
	"github.com/KiHo1734/Golang-Learning/models"
	"github.com/KiHo1734/Golang-Learning/routes"
	"github.com/labstack/echo/v4"
)

func main() {
	// Connect DB
	database.Connect()
	database.DB.AutoMigrate(&models.User{})

	// Echo server
	e := echo.New()

	routes.Routes(e)

	log.Println("Server started at :8080")
	e.Start(":8080")
}
