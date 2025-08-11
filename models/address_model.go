package models

import "gorm.io/gorm"

type Address struct {
    gorm.Model
	UserID     uint   `gorm:"not null"`
	State      string `gorm:"not null"`
	City       string `gorm:"not null"`
	PostalCode string `gorm:"not null"`
	DoorNumber string `gorm:"not null"`
	Apartment  *string
}
