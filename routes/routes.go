package routes

import (
	"github.com/KiHo1734/Golang-Learning/controllers"
	"github.com/labstack/echo/v4"
)

func Routes(e *echo.Echo) {
	// User routes
	userGroup := e.Group("/users")
	userGroup.POST("", controllers.CreateUser)
	userGroup.GET("", controllers.GetUsers)
	userGroup.GET("/:id", controllers.GetUser)
	userGroup.PUT("/:id", controllers.UpdateUser)
	userGroup.DELETE("/:id", controllers.DeleteUser)
}
