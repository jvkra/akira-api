package repositories

import (
	"github.com/jvkra/akira-api/models"
	"gorm.io/gorm"
)

type productRepository struct {
	DB *gorm.DB
}

type ProductRepository interface {
	CreateProduct(*models.Product) error
	UpdateProduct(*models.Product) error
	DeleteProduct(*models.Product) error

	GetProductByID(uint) (*models.Product, error)
	GetProductByOrderID(uint) (*models.Product, error)

	GetProductsByCategorID(uint) (int64, error)
	GetProductCategoryCount(uint) (int64, error)
	GetProductsByCategoryName(string) (int64, error)

	GetAllProducts() ([]models.Product, error)
}

func (p *productRepository) CreateProduct(product *models.Product) error {
	return p.DB.Create(product).Error
}

func (p *productRepository) DeleteProduct(product *models.Product) error {
	return p.DB.Delete(product).Error
}

func (p *productRepository) UpdateProduct(product *models.Product) error {
	return p.DB.Updates(product).Error
}

func (p *productRepository) GetProductByID(
	productID uint,
) (*models.Product, error) {
	var product models.Product

	if err := p.DB.First(&product, productID).Error; err != nil {
		return nil, err
	}

	return &product, nil
}

func (p *productRepository) GetAllProducts() ([]models.Product, error) {
	var products []models.Product

	if err := p.DB.Find(&products).Error; err != nil {
		return nil, err
	}

	return products, nil
}

func (p *productRepository) GetProductsByCategoryID(
	categoryID uint,
) ([]models.Product, error) {
	var products []models.Product
	err := p.DB.
		Where("category_id = ?", categoryID).
		Find(&products).
		Error

	if err != nil {
		return nil, err
	}

	return products, nil
}

func (p *productRepository) GetProductsByCategoryName(
	category string,
) ([]models.Product, error) {
	var products []models.Product
	err := p.DB.
		Joins("JOIN categories ON products.category_id = categories.id").
		Where("categories.name = ?", category).
		Find(&products).
		Error

	if err != nil {
		return nil, err
	}

	return products, nil
}

func (p *productRepository) GetProductCategoryCount(
	categoryID uint,
) (int64, error) {
	var productCount int64
	err := p.DB.Where("category_id = ?", categoryID).
		Count(&productCount).
		Error

	if err != nil {
		return 0, err
	}

	return productCount, nil
}
