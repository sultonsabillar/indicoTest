package database

import (
	"time"

	"gorm.io/gorm"
)

// Product represents a product with limited stock
type Product struct {
	ID          uint      `gorm:"primaryKey"`
	Name        string    `gorm:"not null"`
	Description string
	Stock       int       `gorm:"not null;check:stock >= 0"`
	Price       float64   `gorm:"not null"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// Order represents a customer order
type Order struct {
	ID        uint      `gorm:"primaryKey"`
	ProductID uint      `gorm:"not null"`
	BuyerID   string    `gorm:"not null"`
	Quantity  int       `gorm:"not null"`
	Status    string    `gorm:"not null;default:'PENDING'"`
	CreatedAt time.Time
	UpdatedAt time.Time
	
	Product Product `gorm:"foreignKey:ProductID"`
}

// Transaction represents a merchant transaction
type Transaction struct {
	ID          uint      `gorm:"primaryKey"`
	MerchantID int       `gorm:"not null;index:idx_merchant_date,priority:1"`
	Amount     float64   `gorm:"not null"`
	Date       string    `gorm:"not null;index:idx_merchant_date,priority:2"`
	Description string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// Settlement represents aggregated settlement data
type Settlement struct {
	ID         uint      `gorm:"primaryKey"`
	MerchantID int       `gorm:"not null;uniqueIndex:idx_merchant_date"`
	Date       string    `gorm:"not null;uniqueIndex:idx_merchant_date"`
	TotalAmount float64  `gorm:"not null"`
	TransactionCount int `gorm:"not null"`
	JobID      string    `gorm:"not null"`
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// Job represents a settlement job
type Job struct {
	ID          string    `gorm:"primaryKey"`
	Type        string    `gorm:"not null"`
	Status      string    `gorm:"not null;default:'QUEUED'"`
	Progress    int       `gorm:"default:0"`
	Processed   int       `gorm:"default:0"`
	Total       int       `gorm:"default:0"`
	Error       string
	DownloadURL string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   gorm.DeletedAt `gorm:"index"`
}
