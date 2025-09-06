package controllers

import (
	"net/http"

	"github.com/KiHo1734/Golang-Learning/models"

	"github.com/KiHo1734/Golang-Learning/database"

	"github.com/labstack/echo/v4"
)

// Create User
func CreateUser(c echo.Context) error {
	var user models.User
	if err := c.Bind(&user); err != nil {
		return c.JSON(http.StatusBadRequest, err.Error())
	}

	result := database.DB.Create(&user)
	if result.Error != nil {
		return c.JSON(http.StatusInternalServerError, result.Error)
	}
	return c.JSON(http.StatusCreated, user)
}

// Get All Users
func GetUsers(c echo.Context) error {
	var users []models.User
	database.DB.Find(&users)
	return c.JSON(http.StatusOK, users)
}

// Get User by ID
func GetUser(c echo.Context) error {
	id := c.Param("id")
	var user models.User
	result := database.DB.First(&user, id)
	if result.Error != nil {
		return c.JSON(http.StatusNotFound, "User not found")
	}
	return c.JSON(http.StatusOK, user)
}

// Update User
func UpdateUser(c echo.Context) error {
	id := c.Param("id")
	var user models.User
	if err := database.DB.First(&user, id).Error; err != nil {
		return c.JSON(http.StatusNotFound, "User not found")
	}

	if err := c.Bind(&user); err != nil {
		return c.JSON(http.StatusBadRequest, err.Error())
	}

	database.DB.Save(&user)
	return c.JSON(http.StatusOK, user)
}

// Delete User
func DeleteUser(c echo.Context) error {
	id := c.Param("id")
	result := database.DB.Delete(&models.User{}, id)
	if result.RowsAffected == 0 {
		return c.JSON(http.StatusNotFound, "User not found")
	}
	return c.JSON(http.StatusOK, "Deleted")
}
