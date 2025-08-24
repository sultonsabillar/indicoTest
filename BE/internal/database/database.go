package database

import (
	"fmt"
	"log"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func InitDB() (*gorm.DB, error) {
	host := getEnv("DB_HOST", "localhost")
	port := getEnv("DB_PORT", "5432")
	user := getEnv("DB_USER", "postgres")
	password := getEnv("DB_PASSWORD", "password")
	dbname := getEnv("DB_NAME", "indico_test")

	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Auto migrate tables
	err = db.AutoMigrate(
		&Product{},
		&Order{},
		&Transaction{},
		&Settlement{},
		&Job{},
	)
	if err != nil {
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}

	// Seed initial data if tables are empty
	if err := seedInitialData(db); err != nil {
		log.Printf("Warning: failed to seed initial data: %v", err)
	}

	return db, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func seedInitialData(db *gorm.DB) error {
	// Check if products table is empty
	var count int64
	db.Model(&Product{}).Count(&count)
	if count > 0 {
		return nil // Already seeded
	}

	// Create initial product with limited stock
	product := &Product{
		ID:          1,
		Name:        "Limited Product",
		Description: "Product with limited stock of 100",
		Stock:       100,
		Price:       99.99,
	}

	if err := db.Create(product).Error; err != nil {
		return fmt.Errorf("failed to create initial product: %w", err)
	}

	// Create dummy transactions (1 million rows)
	if err := createDummyTransactions(db); err != nil {
		return fmt.Errorf("failed to create dummy transactions: %w", err)
	}

	return nil
}

func createDummyTransactions(db *gorm.DB) error {
	// Create 1 million dummy transactions
	batchSize := 10000
	totalRows := 1000000

	for i := 0; i < totalRows; i += batchSize {
		transactions := make([]Transaction, 0, batchSize)
		
		for j := 0; j < batchSize && i+j < totalRows; j++ {
			merchantID := (i + j) % 100 + 1 // 100 different merchants
			date := fmt.Sprintf("2024-%02d-%02d", 
				((i+j)/30)%12+1, // month 1-12
				((i+j)%30)+1)     // day 1-30
			
			transaction := Transaction{
				ID:          uint(i + j + 1),
				MerchantID:  merchantID,
				Amount:      float64(((i+j)%1000)+1) * 10.0, // Random amount
				Date:        date,
				Description: fmt.Sprintf("Transaction %d", i+j+1),
			}
			transactions = append(transactions, transaction)
		}

		if err := db.CreateInBatches(transactions, batchSize).Error; err != nil {
			return fmt.Errorf("failed to create batch %d: %w", i/batchSize, err)
		}
	}

	return nil
}
