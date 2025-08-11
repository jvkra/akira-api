package models

import "gorm.io/gorm"

type Product struct {
	gorm.Model
	Name      string  `gorm:"type:varchar(127);not null" json:"product_name"`
	BasePrice float32 `gorm:"type:decimal(10, 2);not null"
                       json:"product_baseprice"`
	Variants []ProductVariant `gorm:"many2many:product_variants"
                               json:"product_variants"`
	CategoryID      uint     `json:"category_id"`
	ProductCategory Category `gorm:"foreignKey:CategoryID;not null" json:"product_category"`
}

type ProductAttribute struct {
	ID            uint   `gorm:"primaryKey"`
	Value         string `gorm:"not null" json:"product_attribute_value"`
	AttributeName string `gorm:"not null" json:"product_attribute_name"`
}

type ProductVariant struct {
	gorm.Model
	ProductID  uint               `json:"product_id"`
	Price      float32            `json:"variant_price"`
	Products   []Product          `gorm:"many2many:product_variants"`
	Attributes []ProductAttribute `gorm:"many2many:product_variant_attributes"
                                   json:"product_variant_attributes"`
}

type ProductVariantAttribute struct {
	ProductVariantID uint `gorm:"primaryKey;foreignKey:ProductVariantID;
                                   constraint:OnDelete:CASCADE"`
	ProductAttributeID uint `gorm:"primaryKey;foreignKey:ProductAttributeID;
                                   constraint:OnDelete:CASCASE"`
}

type Category struct {
    ID   uint   `gorm:"primaryKey" json:"category_id"`
	Name string `gorm:"unique;not null" json:"category_name"`
    Products []Product `gorm:"foreignKey:CategoryID" json:"category_products"`
}
