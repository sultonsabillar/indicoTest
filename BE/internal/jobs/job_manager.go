package jobs

import (
	"context"
	"fmt"
	"sync"
	"time"

	"indico-test/internal/database"
	"indico-test/internal/repository"
)

// Job represents a job to be processed
type Job struct {
	ID       string
	Type     string
	Data     interface{}
	Created  time.Time
	Cancel   context.CancelFunc
	Context  context.Context
}

// JobManager manages job processing with workers
type JobManager struct {
	jobQueue        chan Job
	settlementService SettlementService
	jobRepo         *repository.JobRepository
	workers         []*Worker
	mu              sync.RWMutex
	running         bool
}

// SettlementService interface for processing settlement jobs
type SettlementService interface {
	ProcessSettlementJob(jobID string) error
}

// NewJobManager creates a new job manager
func NewJobManager(jobQueue chan Job, settlementService SettlementService) *JobManager {
	return &JobManager{
		jobQueue:        jobQueue,
		settlementService: settlementService,
		workers:         make([]*Worker, 0),
	}
}

// StartWorkers starts the specified number of workers
func (jm *JobManager) StartWorkers(count int) {
	jm.mu.Lock()
	defer jm.mu.Unlock()

	if jm.running {
		return
	}

	jm.running = true

	for i := 0; i < count; i++ {
		worker := NewWorker(i, jm.jobQueue, jm.settlementService)
		jm.workers = append(jm.workers, worker)
		go worker.Start()
	}
}

// StopWorkers stops all workers
func (jm *JobManager) StopWorkers() {
	jm.mu.Lock()
	defer jm.mu.Unlock()

	if !jm.running {
		return
	}

	jm.running = false

	// Stop all workers
	for _, worker := range jm.workers {
		worker.Stop()
	}

	// Wait for all workers to finish
	var wg sync.WaitGroup
	for _, worker := range jm.workers {
		wg.Add(1)
		go func(w *Worker) {
			defer wg.Done()
			w.Wait()
		}(worker)
	}
	wg.Wait()

	jm.workers = make([]*Worker, 0)
}

// CreateSettlementJob creates a new settlement job
func (jm *JobManager) CreateSettlementJob() (*database.Job, error) {
	jobID := generateJobID()
	
	// Create job record
	job := &database.Job{
		ID:        jobID,
		Type:      "SETTLEMENT",
		Status:    "QUEUED",
		Progress:  0,
		Processed: 0,
		Total:     0,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := jm.jobRepo.CreateJob(job); err != nil {
		return nil, err
	}

	// Create context with cancellation
	ctx, cancel := context.WithCancel(context.Background())

	// Add job to queue
	jobItem := Job{
		ID:      jobID,
		Type:    "SETTLEMENT",
		Data:    nil,
		Created: time.Now(),
		Cancel:  cancel,
		Context: ctx,
	}

	select {
	case jm.jobQueue <- jobItem:
		return job, nil
	default:
		// Queue is full
		cancel()
		jm.jobRepo.UpdateJobError(jobID, "QUEUE_FULL")
		return nil, fmt.Errorf("job queue is full")
	}
}

// GetJobStatus returns the status of a job
func (jm *JobManager) GetJobStatus(jobID string) (*database.Job, error) {
	return jm.jobRepo.GetJob(jobID)
}

// CancelJob cancels a running job
func (jm *JobManager) CancelJob(jobID string) error {
	// Mark job as cancelled in database
	if err := jm.jobRepo.CancelJob(jobID); err != nil {
		return err
	}

	// Find and cancel the job if it's still in queue
	jm.mu.RLock()
	defer jm.mu.RUnlock()

	// Note: In a real implementation, you'd want to scan the queue
	// and cancel matching jobs. For simplicity, we'll just mark it
	// as cancelled in the database and let the worker handle it.

	return nil
}

// generateJobID generates a unique job ID
func generateJobID() string {
	return fmt.Sprintf("job_%d", time.Now().UnixNano())
}
