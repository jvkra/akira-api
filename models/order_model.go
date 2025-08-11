package models

import (
	"time"

	"gorm.io/gorm"
)

type OrderStatus uint8

const (
    PENDING = iota
    PROCESSED
    SHIPPED
    DELIVERED
    CANCELED
)

type Order struct {
	gorm.Model
	UserID     uint        `json:"user_id"`
	TotalPrice float32     `gorm:"decimal(10,2);not null" json:"order_total"`
    Status     OrderStatus `gorm:"defaultValue(0)" json:"order_status"`
	Date       time.Time   `json:"order_date"`
    Items      []OrderItem `gorm:"foreignKey:OrderID" json:"order_items"`
}

type OrderItem struct {
	gorm.Model
	OrderID          uint    `gorm:"foreignKey:OrderID;index" json:"order_id"`
	Quantity         uint    `gorm:"not null" json:"quantity"`
	PriceAtPurchase  float32 `gorm:"not null" json:"price_at_purchase"`
	ProductVariantID uint    `gorm:"foreignKey:ProductVariantID;index"
                              json:"variant_id"`
}
