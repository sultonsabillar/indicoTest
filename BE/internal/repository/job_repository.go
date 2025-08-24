package repository

import (
	"indico-test/internal/database"

	"gorm.io/gorm"
)

type JobRepository struct {
	db *gorm.DB
}

func NewJobRepository(db *gorm.DB) *JobRepository {
	return &JobRepository{db: db}
}

// CreateJob creates a new job
func (r *JobRepository) CreateJob(job *database.Job) error {
	return r.db.Create(job).Error
}

// GetJob retrieves a job by ID
func (r *JobRepository) GetJob(id string) (*database.Job, error) {
	var job database.Job
	err := r.db.First(&job, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &job, nil
}

// UpdateJobStatus updates job status and progress
func (r *JobRepository) UpdateJobStatus(id string, status string, progress, processed, total int) error {
	return r.db.Model(&database.Job{}).Where("id = ?", id).Updates(map[string]interface{}{
		"status":    status,
		"progress":  progress,
		"processed": processed,
		"total":     total,
	}).Error
}

// UpdateJobError updates job with error
func (r *JobRepository) UpdateJobError(id string, error string) error {
	return r.db.Model(&database.Job{}).Where("id = ?", id).Updates(map[string]interface{}{
		"status": "FAILED",
		"error":  error,
	}).Error
}

// UpdateJobDownloadURL updates job with download URL
func (r *JobRepository) UpdateJobDownloadURL(id string, downloadURL string) error {
	return r.db.Model(&database.Job{}).Where("id = ?", id).Updates(map[string]interface{}{
		"status":       "COMPLETED",
		"progress":     100,
		"download_url": downloadURL,
	}).Error
}

// CancelJob marks job as cancelled
func (r *JobRepository) CancelJob(id string) error {
	return r.db.Model(&database.Job{}).Where("id = ?", id).Update("status", "CANCELLED").Error
}
