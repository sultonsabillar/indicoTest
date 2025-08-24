package repository

import (
	"errors"
	"sync"

	"indico-test/internal/database"

	"gorm.io/gorm"
)

type ProductRepository struct {
	db *gorm.DB
	mu sync.RWMutex
}

func NewProductRepository(db *gorm.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

// GetProduct retrieves a product by ID
func (r *ProductRepository) GetProduct(id uint) (*database.Product, error) {
	var product database.Product
	err := r.db.First(&product, id).Error
	if err != nil {
		return nil, err
	}
	return &product, nil
}

// ReserveStock reserves stock for an order (thread-safe)
func (r *ProductRepository) ReserveStock(productID uint, quantity int) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Use database transaction for atomicity
	return r.db.Transaction(func(tx *gorm.DB) error {
		var product database.Product
		// Use FOR UPDATE clause for row-level locking in GORM v1
		if err := tx.Set("gorm:query_option", "FOR UPDATE").First(&product, productID).Error; err != nil {
			return err
		}

		if product.Stock < quantity {
			return errors.New("OUT_OF_STOCK")
		}

		// Update stock
		if err := tx.Model(&product).Update("stock", product.Stock-quantity).Error; err != nil {
			return err
		}

		return nil
	})
}

// GetStock returns current stock level
func (r *ProductRepository) GetStock(productID uint) (int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var product database.Product
	err := r.db.Select("stock").First(&product, productID).Error
	if err != nil {
		return 0, err
	}
	return product.Stock, nil
}
