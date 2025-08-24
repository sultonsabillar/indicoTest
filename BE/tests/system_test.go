package main

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"indico-test/internal/database"
	"indico-test/internal/repository"
	"indico-test/internal/services"

	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// TestSystemIntegration tests the complete system integration
func TestSystemIntegration(t *testing.T) {
	// Setup test database
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	assert.NoError(t, err)

	// Auto migrate
	err = db.AutoMigrate(
		&database.Product{},
		&database.Order{},
		&database.Transaction{},
		&database.Settlement{},
		&database.Job{},
	)
	assert.NoError(t, err)

	// Seed test data
	product := &database.Product{
		ID:          1,
		Name:        "Test Product",
		Description: "Test Description",
		Stock:       50,
		Price:       99.99,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	err = db.Create(product).Error
	assert.NoError(t, err)

	// Initialize repositories and services
	productRepo := repository.NewProductRepository(db)
	orderRepo := repository.NewOrderRepository(db)
	orderService := services.NewOrderService(productRepo, orderRepo)

	// Test order creation
	req := &services.CreateOrderRequest{
		ProductID: 1,
		Quantity:  1,
		BuyerID:   "test-user",
	}

	order, err := orderService.CreateOrder(req)
	assert.NoError(t, err)
	assert.NotNil(t, order)
	assert.Equal(t, uint(1), order.ProductID)
	assert.Equal(t, "test-user", order.BuyerID)

	// Verify stock was reduced
	updatedProduct, err := productRepo.GetProduct(1)
	assert.NoError(t, err)
	assert.Equal(t, 49, updatedProduct.Stock)

	// Test concurrent ordering
	t.Run("Concurrent Ordering", func(t *testing.T) {
		// Reset stock to 10
		err := db.Model(&database.Product{}).Where("id = ?", 1).Update("stock", 10).Error
		assert.NoError(t, err)

		// Create 20 concurrent orders
		var wg sync.WaitGroup
		successCount := 0
		failureCount := 0
		var mu sync.Mutex

		for i := 0; i < 20; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()

				req := &services.CreateOrderRequest{
					ProductID: 1,
					Quantity:  1,
					BuyerID:   fmt.Sprintf("user-%d", i),
				}

				_, err := orderService.CreateOrder(req)
				mu.Lock()
				if err != nil {
					failureCount++
				} else {
					successCount++
				}
				mu.Unlock()
			}()
		}

		wg.Wait()

		// Verify exactly 10 succeeded and 10 failed
		assert.Equal(t, 10, successCount)
		assert.Equal(t, 10, failureCount)

		// Verify final stock is 0
		finalProduct, err := productRepo.GetProduct(1)
		assert.NoError(t, err)
		assert.Equal(t, 0, finalProduct.Stock)
	})
}
