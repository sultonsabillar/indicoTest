package repository

import (
	"indico-test/internal/database"
	"gorm.io/gorm"
)

type OrderRepository struct {
	db *gorm.DB
}

func NewOrderRepository(db *gorm.DB) *OrderRepository {
	return &OrderRepository{db: db}
}

// CreateOrder creates a new order
func (r *OrderRepository) CreateOrder(order *database.Order) error {
	return r.db.Create(order).Error
}

// GetOrder retrieves an order by ID
func (r *OrderRepository) GetOrder(id uint) (*database.Order, error) {
	var order database.Order
	err := r.db.Preload("Product").First(&order, id).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}
