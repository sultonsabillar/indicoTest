package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"indico-test/internal/database"
	"indico-test/internal/handlers"
	"indico-test/internal/repository"
	"indico-test/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// setupTestDB creates an in-memory SQLite database for testing
func setupTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	assert.NoError(t, err)

	// Auto migrate tables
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
		Description: "Product with limited stock of 100",
		Stock:       100,
		Price:       99.99,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	err = db.Create(product).Error
	assert.NoError(t, err)

	return db
}

// setupTestRouter creates a test router with the order handler
func setupTestRouter(db *gorm.DB) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	// Initialize repositories and services
	productRepo := repository.NewProductRepository(db)
	orderRepo := repository.NewOrderRepository(db)
	orderService := services.NewOrderService(productRepo, orderRepo)
	orderHandler := handlers.NewOrderHandler(orderService)

	// Setup routes
	r.POST("/orders", orderHandler.CreateOrder)
	r.GET("/orders/:id", orderHandler.GetOrder)

	return r
}

// TestConcurrentOrdering tests that concurrent orders don't oversell
func TestConcurrentOrdering(t *testing.T) {
	db := setupTestDB(t)
	router := setupTestRouter(db)

	// Test parameters
	totalOrders := 500
	expectedSuccessfulOrders := 100
	expectedFailedOrders := 400

	var successfulOrders int
	var failedOrders int
	var mu sync.Mutex
	var wg sync.WaitGroup

	// Create concurrent order requests
	for i := 0; i < totalOrders; i++ {
		wg.Add(1)
		go func(orderID int) {
			defer wg.Done()

			// Create order request
			orderReq := services.CreateOrderRequest{
				ProductID: 1,
				Quantity:  1,
				BuyerID:   fmt.Sprintf("user-%d", orderID),
			}

			// Convert to JSON
			jsonData, err := json.Marshal(orderReq)
			assert.NoError(t, err)

			// Create HTTP request
			req := httptest.NewRequest("POST", "/orders", bytes.NewBuffer(jsonData))
			req.Header.Set("Content-Type", "application/json")

			// Create response recorder
			w := httptest.NewRecorder()

			// Execute request
			router.ServeHTTP(w, req)

			// Check response
			mu.Lock()
			if w.Code == http.StatusCreated {
				successfulOrders++
			} else if w.Code == http.StatusConflict {
				failedOrders++
			}
			mu.Unlock()
		}(i)
	}

	// Wait for all orders to complete
	wg.Wait()

	// Verify results
	assert.Equal(t, expectedSuccessfulOrders, successfulOrders, 
		"Expected %d successful orders, got %d", expectedSuccessfulOrders, successfulOrders)
	assert.Equal(t, expectedFailedOrders, failedOrders, 
		"Expected %d failed orders, got %d", expectedFailedOrders, failedOrders)

	// Verify final stock is 0
	var product database.Product
	err := db.First(&product, 1).Error
	assert.NoError(t, err)
	assert.Equal(t, 0, product.Stock, "Final stock should be 0")

	// Verify total orders created
	var orderCount int64
	err = db.Model(&database.Order{}).Count(&orderCount).Error
	assert.NoError(t, err)
	assert.Equal(t, int64(expectedSuccessfulOrders), orderCount, 
		"Expected %d orders in database, got %d", expectedSuccessfulOrders, orderCount)

	t.Logf("Test completed successfully:")
	t.Logf("- Total orders attempted: %d", totalOrders)
	t.Logf("- Successful orders: %d", successfulOrders)
	t.Logf("- Failed orders: %d", failedOrders)
	t.Logf("- Final stock: %d", product.Stock)
}

// TestOrderEndpoint tests the order endpoint functionality
func TestOrderEndpoint(t *testing.T) {
	db := setupTestDB(t)
	router := setupTestRouter(db)

	// Test creating a valid order
	orderReq := services.CreateOrderRequest{
		ProductID: 1,
		Quantity:  1,
		BuyerID:   "test-user",
	}

	jsonData, err := json.Marshal(orderReq)
	assert.NoError(t, err)

	req := httptest.NewRequest("POST", "/orders", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	// Test getting the order
	var response map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)

	order, exists := response["order"]
	assert.True(t, exists)

	// Verify order details
	orderMap := order.(map[string]interface{})
	assert.Equal(t, float64(1), orderMap["product_id"])
	assert.Equal(t, float64(1), orderMap["quantity"])
	assert.Equal(t, "test-user", orderMap["buyer_id"])
	assert.Equal(t, "CONFIRMED", orderMap["status"])
}

// TestOutOfStock tests the out of stock scenario
func TestOutOfStock(t *testing.T) {
	db := setupTestDB(t)
	router := setupTestRouter(db)

	// Try to order more than available stock
	orderReq := services.CreateOrderRequest{
		ProductID: 1,
		Quantity:  101, // More than available stock (100)
		BuyerID:   "test-user",
	}

	jsonData, err := json.Marshal(orderReq)
	assert.NoError(t, err)

	req := httptest.NewRequest("POST", "/orders", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusConflict, w.Code)

	var response map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "OUT_OF_STOCK", response["error"])
}
