package repositories

import (
	"github.com/jvkra/akira-api/models"
	"gorm.io/gorm"
)

type orderRepository struct {
	DB *gorm.DB
}

type OrderRepository interface {
	CreateOrder(*models.Order) error
	UpdateOrder(*models.Order) error
	DeleteOrder(*models.Order) error

	GetOrderByID(uint) (*models.Order, error)
	GetOrdersByUserID(uint) ([]models.Order, error)

    GetOrderCount() (int64, error)
    GetMostRequestedProducts([]

	GetOrdersByStatus(models.OrderStatus) ([]models.Order, error)
    GetOrderProducts(uint) ([]models.Order, error)
}

func NewOrderRepository(db *gorm.DB) OrderRepository {
	return &orderRepository{
		DB: db,
	}
}

func (o *orderRepository) CreateOrder(order *models.Order) error {
	return o.DB.Create(order).Error
}

func (o *orderRepository) DeleteOrder(order *models.Order) error {
	return o.DB.Delete(order).Error
}

func (o *orderRepository) UpdateOrder(order *models.Order) error {
	return o.DB.Updates(order).Error
}

func (o *orderRepository) GetOrderByID(orderID uint) (*models.Order, error) {
	var order models.Order

	if err := o.DB.First(&order, orderID).Error; err != nil {
		return nil, err
	}

	return &order, nil
}

func (o *orderRepository) GetOrdersByUserID(
	userID uint,
) ([]models.Order, error) {
	var orders []models.Order
	err := o.DB.Where("user_id = ?", userID).Find(&orders).Error

	if err != nil {
		return nil, err
	}

	return orders, nil
}

func (o *orderRepository) GetOrdersByStatus(
	status models.OrderStatus,
) ([]models.Order, error) {
	var orders []models.Order
	err := o.DB.Where("status = ?", status).Find(&orders).Error

	if err != nil {
		return nil, err
	}

	return orders, nil
}

func (o *orderRepository) GetOrderProducts(
    orderID uint,
) ([]models.Product, error) {
    var products []models.Product

    if err := o.DB.Where("order_id = ?").Find(&products).Error; err != nil {
        return nil, err
    }

    return products, nil
}
