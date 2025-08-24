package repository

import (
	"indico-test/internal/database"
	"gorm.io/gorm"
)

type TransactionRepository struct {
	db *gorm.DB
}

func NewTransactionRepository(db *gorm.DB) *TransactionRepository {
	return &TransactionRepository{db: db}
}

// GetTransactionsBatch retrieves transactions in batches for settlement
func (r *TransactionRepository) GetTransactionsBatch(offset, limit int) ([]database.Transaction, error) {
	var transactions []database.Transaction
	err := r.db.Offset(offset).Limit(limit).Order("merchant_id, date").Find(&transactions).Error
	return transactions, err
}

// GetTotalTransactions returns total count of transactions
func (r *TransactionRepository) GetTotalTransactions() (int64, error) {
	var count int64
	err := r.db.Model(&database.Transaction{}).Count(&count).Error
	return count, err
}

// GetTransactionsByMerchantAndDate gets transactions for specific merchant and date
func (r *TransactionRepository) GetTransactionsByMerchantAndDate(merchantID int, date string) ([]database.Transaction, error) {
	var transactions []database.Transaction
	err := r.db.Where("merchant_id = ? AND date = ?", merchantID, date).Find(&transactions).Error
	return transactions, err
}
