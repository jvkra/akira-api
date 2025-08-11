package models

import (
	"gorm.io/gorm"
)

type RoleEnum uint

const (
	USER RoleEnum = iota
	ADMIN
)

type User struct {
	gorm.Model

	Email    *string `gorm:"type:varchar(255)" json:"email"`
	Password string  `gorm:"type:varchar(255);not null" json:"-"`
	Username string  `gorm:"type:varchar(15);unique;not null" json:"username"`

	FirstName string `gorm:"type:varchar(127);not null" json:"first_name"`
	LastName  string `gorm:"type:varchar(32);not null" json:"last_name"`

	Orders  []Order   `gorm:"foreignKey:UserID" json:"user_orders"`
	Roles   []Role    `gorm:"many2many:user_roles" json:"user_roles"`
	Address []Address `gorm:"foreignKey:UserID" json:"user_addresses"`
}

type Role struct {
	ID    uint     `gorm:"primaryKey"`
	Type  RoleEnum `gorm:"not null" json:"type"`
	Users []User   `gorm:"many2many:user_roles" json:"users"`
}
