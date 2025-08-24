package jobs

import (
	"log"
	"sync"
)

// Worker processes jobs from the queue
type Worker struct {
	id                int
	jobQueue          chan Job
	settlementService SettlementService
	stopChan          chan struct{}
	wg                sync.WaitGroup
}

// NewWorker creates a new worker
func NewWorker(id int, jobQueue chan Job, settlementService SettlementService) *Worker {
	return &Worker{
		id:                id,
		jobQueue:          jobQueue,
		settlementService: settlementService,
		stopChan:          make(chan struct{}),
	}
}

// Start starts the worker
func (w *Worker) Start() {
	w.wg.Add(1)
	defer w.wg.Done()

	log.Printf("Worker %d started", w.id)

	for {
		select {
		case job := <-w.jobQueue:
			w.processJob(job)
		case <-w.stopChan:
			log.Printf("Worker %d stopped", w.id)
			return
		}
	}
}

// Stop stops the worker
func (w *Worker) Stop() {
	close(w.stopChan)
}

// Wait waits for the worker to finish
func (w *Worker) Wait() {
	w.wg.Wait()
}

// processJob processes a single job
func (w *Worker) processJob(job Job) {
	log.Printf("Worker %d processing job %s", w.id, job.ID)

	// Check if job was cancelled
	select {
	case <-job.Context.Done():
		log.Printf("Job %s was cancelled", job.ID)
		return
	default:
	}

	switch job.Type {
	case "SETTLEMENT":
		w.processSettlementJob(job)
	default:
		log.Printf("Unknown job type: %s", job.Type)
	}
}

// processSettlementJob processes a settlement job
func (w *Worker) processSettlementJob(job Job) {
	// Check for cancellation before starting
	select {
	case <-job.Context.Done():
		log.Printf("Settlement job %s was cancelled before processing", job.ID)
		return
	default:
	}

	// Process the settlement job
	err := w.settlementService.ProcessSettlementJob(job.ID)
	if err != nil {
		log.Printf("Error processing settlement job %s: %v", job.ID, err)
		return
	}

	log.Printf("Settlement job %s completed successfully", job.ID)
}
