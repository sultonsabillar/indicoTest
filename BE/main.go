package main

import (
	"fmt"
	"log"
	"os"

	"indico-test/internal/database"
	"indico-test/internal/handlers"
	"indico-test/internal/jobs"
	"indico-test/internal/repository"
	"indico-test/internal/services"

	"github.com/gin-gonic/gin"
)

func main() {
	// Initialize database
	db, err := database.InitDB()
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Initialize repositories
	productRepo := repository.NewProductRepository(db)
	orderRepo := repository.NewOrderRepository(db)
	transactionRepo := repository.NewTransactionRepository(db)
	settlementRepo := repository.NewSettlementRepository(db)
	jobRepo := repository.NewJobRepository(db)

	// Initialize services
	orderService := services.NewOrderService(productRepo, orderRepo)
	settlementService := services.NewSettlementService(transactionRepo, settlementRepo, jobRepo)

	// Initialize job queue
	jobQueue := make(chan jobs.Job, 1000)
	jobManager := jobs.NewJobManager(jobQueue, settlementService)

	// Start workers
	workerCount := getWorkerCount()
	jobManager.StartWorkers(workerCount)

	// Initialize handlers
	orderHandler := handlers.NewOrderHandler(orderService)
	jobHandler := handlers.NewJobHandler(jobManager)

	// Setup routes
	r := gin.Default()
	
	// Order routes
	r.POST("/orders", orderHandler.CreateOrder)
	r.GET("/orders/:id", orderHandler.GetOrder)

	// Job routes
	r.POST("/jobs/settlement", jobHandler.CreateSettlementJob)
	r.GET("/jobs/:id", jobHandler.GetJobStatus)
	r.POST("/jobs/:id/cancel", jobHandler.CancelJob)

	log.Printf("Server starting on port 8080 with %d workers", workerCount)
	r.Run(":8080")
}

func getWorkerCount() int {
	workers := os.Getenv("WORKERS")
	if workers == "" {
		return 4 // default
	}
	
	var count int
	if _, err := fmt.Sscanf(workers, "%d", &count); err != nil {
		return 4 // default on error
	}
	
	// Ensure workers are between 4 and 16
	if count < 4 {
		count = 4
	} else if count > 16 {
		count = 16
	}
	
	return count
}
