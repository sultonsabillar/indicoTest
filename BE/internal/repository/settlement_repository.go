package repository

import (
	"indico-test/internal/database"

	"gorm.io/gorm"
)

type SettlementRepository struct {
	db *gorm.DB
}

func NewSettlementRepository(db *gorm.DB) *SettlementRepository {
	return &SettlementRepository{db: db}
}

// UpsertSettlement creates or updates settlement data
func (r *SettlementRepository) UpsertSettlement(settlement *database.Settlement) error {
	// For GORM v1, use a simple upsert approach
	var existingSettlement database.Settlement
	result := r.db.Where("merchant_id = ? AND date = ?", settlement.MerchantID, settlement.Date).First(&existingSettlement)

	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			// Record doesn't exist, create new one
			return r.db.Create(settlement).Error
		}
		return result.Error
	}

	// Record exists, update it
	return r.db.Model(&existingSettlement).Updates(map[string]interface{}{
		"total_amount":      settlement.TotalAmount,
		"transaction_count": settlement.TransactionCount,
		"job_id":            settlement.JobID,
		"updated_at":        settlement.UpdatedAt,
	}).Error
}

// GetSettlementsByJobID retrieves settlements for a specific job
func (r *SettlementRepository) GetSettlementsByJobID(jobID string) ([]database.Settlement, error) {
	var settlements []database.Settlement
	err := r.db.Where("job_id = ?", jobID).Find(&settlements).Error
	return settlements, err
}
