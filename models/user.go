package models

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Name        string `json:"name"`
	Email       string `json:"email" gorm:"unique"`
	Telephone   string `json:"telephone" gorm:"unique"`
	Description string `json:"description"`
}
