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
	"indico-test/internal/jobs"
	"indico-test/internal/repository"
	"indico-test/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// setupIntegrationTestDB creates an in-memory SQLite database for integration testing
func setupIntegrationTestDB(t *testing.T) *gorm.DB {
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
		Name:        "Integration Test Product",
		Description: "Product for integration testing",
		Stock:       100,
		Price:       99.99,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	err = db.Create(product).Error
	assert.NoError(t, err)

	// Create some dummy transactions for settlement testing
	for i := 1; i <= 1000; i++ {
		transaction := &database.Transaction{
			ID:          uint(i),
			MerchantID:  (i % 10) + 1, // 10 different merchants
			Amount:      float64(i) * 10.0,
			Date:        "2024-01-01",
			Description: fmt.Sprintf("Test Transaction %d", i),
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}
		err = db.Create(transaction).Error
		assert.NoError(t, err)
	}

	return db
}

// setupIntegrationTestRouter creates a complete test router with all handlers
func setupIntegrationTestRouter(db *gorm.DB) (*gin.Engine, *jobs.JobManager) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	// Initialize repositories
	productRepo := repository.NewProductRepository(db)
	orderRepo := repository.NewOrderRepository(db)
	transactionRepo := repository.NewTransactionRepository(db)
	settlementRepo := repository.NewSettlementRepository(db)
	jobRepo := repository.NewJobRepository(db)

	// Initialize services
	orderService := services.NewOrderService(productRepo, orderRepo)
	settlementService := services.NewSettlementService(transactionRepo, settlementRepo, jobRepo)

	// Initialize job queue and manager
	jobQueue := make(chan jobs.Job, 100)
	jobManager := jobs.NewJobManager(jobQueue, settlementService)

	// Initialize handlers
	orderHandler := handlers.NewOrderHandler(orderService)
	jobHandler := handlers.NewJobHandler(jobManager)
	healthHandler := handlers.NewHealthHandler()

	// Setup routes
	r.POST("/orders", orderHandler.CreateOrder)
	r.GET("/orders/:id", orderHandler.GetOrder)
	r.POST("/jobs/settlement", jobHandler.CreateSettlementJob)
	r.GET("/jobs/:id", jobHandler.GetJobStatus)
	r.POST("/jobs/:id/cancel", jobHandler.CancelJob)
	r.GET("/health", healthHandler.HealthCheck)
	r.GET("/ready", healthHandler.ReadyCheck)

	return r, jobManager
}

// TestCompleteSystemIntegration tests the entire system end-to-end
func TestCompleteSystemIntegration(t *testing.T) {
	db := setupIntegrationTestDB(t)
	router, jobManager := setupIntegrationTestRouter(db)

	// Start workers
	jobManager.StartWorkers(2)
	defer jobManager.StopWorkers()

	t.Run("Health Check", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/health", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, "healthy", response["status"])
	})

	t.Run("Order Creation and Retrieval", func(t *testing.T) {
		// Create order
		orderReq := services.CreateOrderRequest{
			ProductID: 1,
			Quantity:  1,
			BuyerID:   "integration-test-user",
		}

		jsonData, err := json.Marshal(orderReq)
		assert.NoError(t, err)

		req := httptest.NewRequest("POST", "/orders", bytes.NewBuffer(jsonData))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusCreated, w.Code)

		// Get order
		req = httptest.NewRequest("GET", "/orders/1", nil)
		w = httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var response map[string]interface{}
		err = json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.NotNil(t, response["order"])
	})

	t.Run("Settlement Job Creation and Monitoring", func(t *testing.T) {
		// Create settlement job
		req := httptest.NewRequest("POST", "/jobs/settlement", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusAccepted, w.Code)
		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.NotEmpty(t, response["job_id"])

		jobID := response["job_id"].(string)

		// Monitor job progress
		time.Sleep(1 * time.Second) // Give job time to start

		req = httptest.NewRequest("GET", "/jobs/"+jobID, nil)
		w = httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		err = json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.NotEmpty(t, response["status"])
	})

	t.Run("Concurrent Order Processing", func(t *testing.T) {
		// Reset stock to 50 for this test
		var product database.Product
		err := db.First(&product, 1).Error
		assert.NoError(t, err)
		err = db.Model(&product).Update("stock", 50).Error
		assert.NoError(t, err)

		// Create 100 concurrent orders
		totalOrders := 100
		expectedSuccess := 50
		expectedFailure := 50

		var successfulOrders int
		var failedOrders int
		var mu sync.Mutex
		var wg sync.WaitGroup

		for i := 0; i < totalOrders; i++ {
			wg.Add(1)
			go func(orderID int) {
				defer wg.Done()

				orderReq := services.CreateOrderRequest{
					ProductID: 1,
					Quantity:  1,
					BuyerID:   fmt.Sprintf("concurrent-user-%d", orderID),
				}

				jsonData, err := json.Marshal(orderReq)
				assert.NoError(t, err)

				req := httptest.NewRequest("POST", "/orders", bytes.NewBuffer(jsonData))
				req.Header.Set("Content-Type", "application/json")
				w := httptest.NewRecorder()

				router.ServeHTTP(w, req)

				mu.Lock()
				if w.Code == http.StatusCreated {
					successfulOrders++
				} else if w.Code == http.StatusConflict {
					failedOrders++
				}
				mu.Unlock()
			}(i)
		}

		wg.Wait()

		// Verify results
		assert.Equal(t, expectedSuccess, successfulOrders,
			"Expected %d successful orders, got %d", expectedSuccess, successfulOrders)
		assert.Equal(t, expectedFailure, failedOrders,
			"Expected %d failed orders, got %d", expectedFailure, failedOrders)

		// Verify final stock is 0
		var finalProduct database.Product
		err = db.First(&finalProduct, 1).Error
		assert.NoError(t, err)
		assert.Equal(t, 0, finalProduct.Stock, "Final stock should be 0")
	})

	t.Run("Job Cancellation", func(t *testing.T) {
		// Create a job
		req := httptest.NewRequest("POST", "/jobs/settlement", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusAccepted, w.Code)
		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		jobID := response["job_id"].(string)

		// Cancel the job
		req = httptest.NewRequest("POST", "/jobs/"+jobID+"/cancel", nil)
		w = httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		err = json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, "Job cancelled successfully", response["message"])
	})
}

// TestSystemPerformance tests system performance under load
func TestSystemPerformance(t *testing.T) {
	db := setupIntegrationTestDB(t)
	router, jobManager := setupIntegrationTestRouter(db)

	// Start workers
	jobManager.StartWorkers(4)
	defer jobManager.StopWorkers()

	// Performance test with 200 concurrent orders
	totalOrders := 200
	expectedSuccess := 100
	expectedFailure := 100

	var successfulOrders int
	var failedOrders int
	var mu sync.Mutex
	var wg sync.WaitGroup

	startTime := time.Now()

	for i := 0; i < totalOrders; i++ {
		wg.Add(1)
		go func(orderID int) {
			defer wg.Done()

			orderReq := services.CreateOrderRequest{
				ProductID: 1,
				Quantity:  1,
				BuyerID:   fmt.Sprintf("perf-user-%d", orderID),
			}

			jsonData, err := json.Marshal(orderReq)
			assert.NoError(t, err)

			req := httptest.NewRequest("POST", "/orders", bytes.NewBuffer(jsonData))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			mu.Lock()
			if w.Code == http.StatusCreated {
				successfulOrders++
			} else if w.Code == http.StatusConflict {
				failedOrders++
			}
			mu.Unlock()
		}(i)
	}

	wg.Wait()
	duration := time.Since(startTime)

	// Performance assertions
	assert.Equal(t, expectedSuccess, successfulOrders)
	assert.Equal(t, expectedFailure, failedOrders)
	assert.Less(t, duration, 5*time.Second, "Performance test should complete within 5 seconds")

	// Calculate orders per second
	ordersPerSecond := float64(totalOrders) / duration.Seconds()
	t.Logf("Performance: %.2f orders per second", ordersPerSecond)
	assert.Greater(t, ordersPerSecond, 50.0, "Should process at least 50 orders per second")
}
